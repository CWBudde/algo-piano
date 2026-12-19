"""Trace mechanical work and acoustic cancellation in the frozen D7 joint fit."""
import argparse
import base64
import csv
from itertools import product
import json
from pathlib import Path
from statistics import mean

import numpy as np

from d7_bridge import BAND, KEYS, OTHERS, ROOT, SOLVERS, VEL, features, write

TIMES = (5, 20, 100, 200, 400, 800, 1000)
PORTS = ("Active", "D7", "Other")
RATE = 48000
ID = ("Held", "Key", "Velocity", "Solver")


def db(x):
    return 10*np.log10(x)


def amplitude(x):
    return 20*np.log10(abs(x).max())


def bridge_response(r, hz):
    # Midpoint oscillator response between the summed, time-weighted
    # port midpoint and the common effort, omitting fixed gain factors.
    t = 2*np.tan(np.pi*r["Frequency"]/RATE)
    omega = 2*np.tan(np.pi*hz/RATE)
    return 1/(r["Mass"]*np.hypot(t/r["Q"], omega-t*t/omega))


def spectral_work(streams, main_hz):
    # Parseval on the complete unwindowed second. Cross power is signed.
    # The port wave coordinates already have units of sqrt(joule).
    assert streams.shape == (8, RATE)
    f = np.fft.rfft(streams.reshape(2, 4, RATE), axis=-1)/np.sqrt(RATE)
    f[:, :, 1:-1] *= np.sqrt(2)
    effort, flow, inc, out = f.transpose(1, 0, 2)
    exchange = (effort*flow.conj()).real
    wires = abs(out)**2-abs(inc)**2
    band = slice(2351, 2400)
    # Both efforts are constant multiples of the shared midpoint
    # velocity. The shared damper dissipates a constant times its square.
    # Its fractional spectral distribution therefore follows effort power.
    power = (abs(effort)**2).sum(axis=0)
    main = abs(np.arange(len(power))-main_hz) <= 50
    return dict(Drive=power.sum(), MainDrive=power[main].sum(), NetWork=exchange.sum(), NetWire=wires.sum(),
                BandWork=exchange[:, band].sum(), BandWire=wires[:, band].sum(),
                BandDrive=(abs(effort[:, band])**2).sum(),
                BandPrimary=exchange[0, band].sum(), BandSecondary=exchange[1, band].sum())


def radiation(raw, ratio):
    # Original 400 ms window, 0.1 Hz bins. Build the receiver from the
    # individual wires before either projection or the common board.
    n = (len(raw)-1)//2
    def fft(x):
        return np.fft.rfft(x[:19200]*np.hanning(19200), n=480000)[:34000]
    total = fft(raw[0])
    main = amplitude(total[12000:])
    bands = np.stack([fft(x)[BAND] for x in raw[1:]]).reshape(2, n, -1)
    weights = np.array([1., ratio])/np.hypot(1., ratio)
    projected = bands*weights[:, None, None]
    axes = projected.sum(axis=1)
    recv = axes.sum(axis=0)
    rest = total[BAND]-recv
    # Triangle bounds at fixed weights and main peak. Also bound any
    # unit-norm axis projection at fixed wire phases (Cauchy-Schwarz).
    ideal = np.abs(projected).sum(axis=(0, 1))
    by_axis = np.abs(axes).sum(axis=0)
    unrestricted = np.linalg.norm(bands.sum(axis=1), axis=0)
    return dict(Dry=amplitude(total[BAND])-main, Receiver=amplitude(recv)-main,
                Rest=amplitude(rest)-main, WireBound=amplitude(ideal)-main,
                AxisBound=amplitude(by_axis)-main, Primary=amplitude(axes[0])-main,
                Secondary=amplitude(axes[1])-main,
                PanelBound=amplitude(abs(recv)+abs(rest))-main,
                Aligned=amplitude(ideal+abs(rest))-main,
                ProjectionBound=amplitude(unrestricted+abs(rest))-main)


def read_id(r):
    return (int(r["Held"]), int(r["Key"]), int(r["Velocity"]), r["Solver"])


def controls():
    with (ROOT/"d7-unison.csv").open() as f:
        return {read_id(r): r for r in csv.DictReader(f) if r["Stage"] == "5" and int(r["Key"]) in OTHERS}


def measure(folder):
    lines = (folder/"log").read_text().splitlines()
    assert lines[0] == (ROOT/"contact-refit.log.txt").read_text().splitlines()[0]
    assert len(lines) == 4 and {int(l.split()[0]) for l in lines[1:]} == set(VEL)
    refs = controls()
    strikes, ledger = [], []
    with (folder/"runs.jsonl").open() as stream:
        for line in stream:
            r = json.loads(line)
            ref = refs[read_id(r)]
            signal = np.frombuffer(base64.b64decode(r.pop("Data"), validate=True), "<f8").reshape(-1, RATE)
            n = r["Wires"]
            assert signal.shape == (11+2*n, RATE) and np.isfinite(signal).all()
            energies = r.pop("Windows")
            identity = {f: r[f] for f in ID}
            for w in energies:
                row = identity.copy()
                for port in PORTS:
                    row.update({port+f: val for f, val in w.pop(port).items()})
                ledger.append({**row, **w})
            for f in ("HammerKg", "UnisonKg", "TrainCost", "StringLoss", "ShapeCost"):
                assert r.pop(f) == 0
            raw = signal[2:3+2*n]
            r.update(radiation(raw, r["RadiationRatio"]))
            f, _, _ = features(signal[0, :, None], main_decay=True)
            r.update(f)
            r.update(spectral_work(signal[-8:], r["MainHz"]))
            r["SrcLevel"] = float(ref["SrcLevel"])
            r["SrcDecay"] = float(ref["SrcDecay"])
            strikes.append(r)
    validate(strikes, ledger)
    write(folder/"d7-energy.csv", sorted(strikes, key=read_id))
    write(folder/"d7-energy-windows.csv", sorted(ledger, key=lambda x: (*read_id(x), x["MS"])))


def numeric(row):
    x = {name: float(value) for name, value in row.items() if name != "Solver"}
    assert np.isfinite(list(x.values())).all()
    return x


def validate(rows, windows):
    refs = controls()
    data, times = {}, {}
    for r in rows:
        key = read_id(r)
        assert key not in data
        x = data[key] = numeric(r)
        for f in x.keys() & refs[key].keys():
            assert abs(x[f]-float(refs[key][f])) < 1e-12*max(1., abs(x[f])), (key, f)
        assert x["Drive"] >= x["MainDrive"] > 0 and x["Drive"] >= x["BandDrive"] > 0
        assert x["NetWork"] > 0 and x["BandWork"] > 0
        assert x["PeakJ"] > 0 and 0 < x["PeakMS"] <= 1000
        assert abs(x["BandWork"]-x["BandPrimary"]-x["BandSecondary"]) < 1e-12
        assert x["WireBound"]+1e-9 >= x["AxisBound"] >= x["Receiver"]-1e-9
        assert x["Aligned"]+1e-9 >= x["PanelBound"] >= x["Dry"]-1e-9
        assert x["ProjectionBound"]+1e-9 >= x["PanelBound"]
    assert set(data) == set(product(VEL, OTHERS, VEL, SOLVERS))
    for w in windows:
        key, ms = read_id(w), int(w["MS"])
        assert (key, ms) not in times
        x = times[key, ms] = numeric(w)
        residual = x["CommonLost"]+x["CommonStored"]
        for p in PORTS:
            work = x[p+"In"]-x[p+"Back"]
            residual += work
            if p == "Active":
                work += x["Hammer"]
            assert abs(work-x[p+"LocalLoss"]-x[p+"WireLoss"]-x[p+"Stored"]) < 1e-10
        assert abs(residual) < 1e-10
        assert x["D7Stored"] <= data[key]["PeakJ"]+1e-12
    assert set(times) == set(product(data, TIMES))
    for key, r in data.items():
        w = times[key, 1000]
        assert abs(w["Hammer"]-r["Work"]) < 1e-12
        assert abs(w["D7In"]-w["D7Back"]-r["NetWork"]) < 1e-12
        # ReceiverEnergy includes the one-pole load's final storage.
        # NetWire excludes that small endpoint term.
        local_storage = r["ReceiverEnergy"]-r["NetWire"]
        assert -1e-15 <= local_storage <= w["D7Stored"]+1e-15
        assert abs(w["D7LocalLoss"]+local_storage+r["NetWire"]-r["NetWork"]) < 1e-12
        assert abs(w["CommonLost"]-r["Dissipated"]) < 1e-12
    return data, times


def summarize(data, times):
    print("Predictions, checkpoints", len(data), len(times))
    def rows(h, v, keys=OTHERS, solvers=SOLVERS):
        return [data[h, k, v, s] for k, s in product(keys, solvers)]
    def avg(group, f):
        return mean(f(x) for x in group)
    print("relative common response, ff vs mf fit, dB")
    for hz in (2351, 2375, 2399):
        print(hz, 20*np.log10(bridge_response(rows(127, 127)[0], hz)/
                              bridge_response(rows(80, 127)[0], hz)))
    print("held, played, mean dB relative to hammer work (net, D7 band, wire band, drive),"
          " D7 peak level, reference, decay and reference")
    for h, v in product(VEL, VEL):
        g = rows(h, v)
        print(h, v, *np.round([avg(g, lambda x: db(x[f]/x["Work"]))
                               for f in ("NetWork", "BandWork", "BandWire", "BandDrive")]+[
            mean(x[f] for x in g) for f in ("Level", "SrcLevel", "Decay", "SrcDecay")], 4))
    for h in VEL:
        g = rows(h, h)
        print("held", h, "percent of work (shared loss, net, wire, peak, band, band wire, band damper)")
        print(*np.round([100*mean(x[f]/x["Work"] for x in g) for f in
                         ("Dissipated", "NetWork", "NetWire", "PeakJ", "BandWork", "BandWire")]+[
                         100*avg(g, lambda x: x["Dissipated"]/x["Work"]*x["BandDrive"]/x["Drive"])], 7))
        print("percent of shared damping near main and D7",
              *(100*mean(x[f]/x["Drive"] for x in g) for f in ("MainDrive", "BandDrive")))
        print("mean percent of band work into wires", 100*avg(g, lambda x: x["BandWire"]/x["BandWork"]))
        print("receiver time of peak storage ms", avg(g, lambda x: x["PeakMS"]))
        print("ms, percent work (active out, common loss, D7 incoming, back, local, wire, storage)")
        for ms in TIMES:
            pairs = [(data[key]["Work"], times[key, ms]) for key in product([h], OTHERS, [h], SOLVERS)]
            print(ms, *np.round([100*mean((y["ActiveBack"]-y["ActiveIn"])/work for work, y in pairs)]+[
                100*mean(y[f]/work for work, y in pairs)
                for f in ("CommonLost", "D7In", "D7Back", "D7LocalLoss", "D7WireLoss", "D7Stored")], 7))
        print("mean dB (wire bound, axis bound, receiver, other, panel bound, dry, final,"
              " source, aligned, unit projection bound)")
        print(*np.round([mean(r[f] for r in g) for f in
                         ("WireBound", "AxisBound", "Receiver", "Rest", "PanelBound",
                          "Dry", "Level", "SrcLevel", "Aligned", "ProjectionBound")], 4))
        print("group, net and band work in dB, level, source, phase headroom, board effect, decay and source")
        for label, group in [(s, rows(h, h, solvers=[s])) for s in SOLVERS]+[
                (KEYS[k], rows(h, h, keys=[k])) for k in OTHERS]:
            print(label, *np.round([mean(db(x[f]/x["Work"]) for x in group) for f in ("NetWork", "BandWork")]+[
                mean(x[f] for x in group) for f in ("Level", "SrcLevel")]+[
                avg(group, lambda x: x["Aligned"]-x["Dry"]), avg(group, lambda x: x["Level"]-x["Dry"]),
                avg(group, lambda x: x["Decay"]), avg(group, lambda x: x["SrcDecay"])], 3))


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--work", type=Path, help="directory with runs.jsonl and log")
    args = parser.parse_args()
    folder = args.work or ROOT
    if args.work:
        measure(folder)
    with (folder/"d7-energy.csv").open() as a, (folder/"d7-energy-windows.csv").open() as b:
        summarize(*validate(csv.DictReader(a), csv.DictReader(b)))
