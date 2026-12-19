"""Measure D7 sympathetic transfer from a seven-key physical simulation."""
import argparse
import base64
import csv
import hashlib
from itertools import product
import json
from pathlib import Path
from statistics import mean, median

import numpy as np

from d7_modes import (CENTER, LAYERS, baseband, frequencies, poles, stack,
                      treble_audio, treble_start, windows)

ROOT = Path(__file__).parent
KEYS = dict(enumerate(("B6", "C7", "Db7", "D7", "Eb7", "E7", "F7"), 95))
VEL = dict(zip((32, 80, 127), LAYERS))
OTHERS = tuple(k for k in KEYS if k != 98)
SOLVERS = ("modal", "dwg")
RATES = (0, .25, .5, 1, 2, 4, 8, 16, 32, 64)
BAND = slice(23510, 23991)


def spectrum(x):
    # First 400 ms. Leave microphone gains intact until pooling powers.
    return abs(np.fft.rfft(x[:19200]*np.hanning(19200)[:, None], n=480000, axis=0))[:34000]**2


def features(x, main_decay=False):
    p = spectrum(x)
    band = p[BAND].sum(axis=1)
    peak = p[12000:].sum(axis=1).max()
    late = spectrum(x[19200:])
    later = late[BAND].sum()
    result = {"Level": 10*np.log10(band.max()/peak),
              "Peak": 2351+band.argmax()/10,
              "Decay": 10*np.log10(later/band.sum())}
    if main_decay:
        # Keep the 100 Hz band fixed around the opening peak for both windows.
        center = 12000+p[12000:].sum(axis=1).argmax()
        window = slice(center-500, center+501)
        result["MainDecay"] = 10*np.log10(late[window].sum()/p[window].sum())
        result["MainHz"] = center/10
    return result, np.sqrt(band/band.sum()), p


def recordings(directory, main_decay=False):
    archive = json.loads((ROOT/"d7-modes.json").read_text())["inputs"]
    refs, bands = {}, {}
    for k, v in product(KEYS, VEL):
        path = directory/f"Piano.{VEL[v]}.{KEYS[k]}.aiff"
        start = treble_start(treble_audio(path, filtered=True))
        x = treble_audio(path, filtered=False)[start:]
        f, shape, p = features(x, main_decay)
        if path.name in archive:
            old = archive[path.name]
            assert hashlib.sha256(path.read_bytes()).hexdigest() == old["sha256"]
            assert start/48 == old["start_ms"] and abs(f["Level"]-old["d7_over_main_db"]) < 1e-6
        f["Left"], f["Right"] = 2351+p[BAND].argmax(axis=0)/10
        f["Margin"] = 10*np.log10(p[BAND].sum()/spectrum(x[120000:])[BAND].sum())
        refs[k, v] = f, shape
        if k != 98:
            bands[k, v] = baseband(x.mean(axis=1, keepdims=True), CENTER)
    return refs, bands


def reduce_stream(work, refs, parameter="Coupling"):
    lines = (work/"log").read_text().splitlines()
    assert lines[0] == (ROOT/"contact-refit.log.txt").read_text().splitlines()[0]
    assert len(lines) == 4 and {int(line.split()[0]) for line in lines[1:]} == set(VEL)
    with (work/"runs.jsonl").open() as stream:
        yield from reduce_lines(stream, refs, parameter)


def reduce_lines(stream, refs, parameter):
    baseline = {}
    for line in stream:
        row = json.loads(line)
        k, v = row["Key"], row["Velocity"]
        x = np.frombuffer(base64.b64decode(row.pop("Data"), validate=True), "<f8").reshape(2, 48000).T
        assert np.isfinite(x).all()
        ref, shape = refs[k, v]
        pred, y, p = features(x[:, :1], parameter != "Coupling")
        idx = row["Held"], k, v, row["Solver"]
        main = p[12000:].max()
        if row[parameter] == 0:
            baseline[idx] = main
        row["MainChange"] = 10*np.log10(main/baseline[idx])
        row.update({"Src"+name: val for name, val in ref.items()})
        row.update(pred)
        row["Shape"] = np.linalg.norm(shape-y)
        # Retain only the complex narrow band in memory for the
        # pooled receiver analysis. No waveform goes in the archive.
        receiver = None
        if k != 98 and v == row["Held"]:
            if row[parameter] == 0:
                assert not x[:, 1].any()
            else:
                receiver = baseband(x, CENTER)
                assert np.linalg.norm(receiver[:, 1]) > 0
        yield row, receiver


def expected(rates=RATES, full=False):
    for held, k, v, solver, rate in product(VEL, KEYS, VEL, SOLVERS, rates):
        if full or held == v or (v != 32 and k != 98):
            yield held, k, v, solver, rate


def check(rows, rates=RATES, parameter="Coupling", full=False):
    data = {}
    for r in rows:
        t = int(r["Held"]), int(r["Key"]), int(r["Velocity"]), r["Solver"], float(r[parameter])
        assert t not in data
        x = {name: float(value) for name, value in r.items() if name != "Solver"}
        assert np.isfinite(list(x.values())).all()
        assert x["WireLoss"] >= 0 and x["BridgeLoss"] >= 0 and x["Stored"] >= 0
        assert abs(x["Stored"]+x["WireLoss"]+x["BridgeLoss"]-x["Work"]) < 1e-10
        assert x["Input"] >= x["Rebound"]+x["Work"]-1e-10
        assert (x["ReceiverEnergy"] > 0) == (t[1] == 98 or t[4] > 0)
        assert (x["Mono"] > 0 and x["Power"] > 0) == (t[0] == t[2])
        data[t] = x
    assert set(data) == set(expected(rates, full))
    return data


def pick(data, held):
    # Fit the shared mechanical rate only to the six other keys at
    # available mf/ff training dynamics. pp can approach background.
    def cost(rate):
        return mean(abs(r["Level"]-r["SrcLevel"]) for (h, k, v, _, c), r in data.items()
                    if h == held and k != 98 and v != held and v != 32 and c == rate)
    return min(RATES, key=cost)


def residue(y, order):
    singular = np.linalg.svd(windows(y, 64), compute_uv=False)
    return np.linalg.norm(singular[order:])/np.linalg.norm(singular)


def receiver_modes(data, traces, recorded, rates=RATES, parameter="Coupling"):
    result = []
    for held, solver, rate in product(VEL, SOLVERS, rates[1:]):
        ids = [(held, k, held, solver, rate) for k in OTHERS]
        # Normalize separately so a loud struck key cannot dominate.
        y = stack({i: traces[i][:, 1:] for i in ids}, ids)
        total = stack({i: traces[i][:, :1] for i in ids}, ids)
        mono = stack(recorded, [(k, held) for k in OTHERS])
        strike = data[ids[0]]
        n = int(strike["Wires"])
        if strike.get("Ratio", 0) > 0:
            n *= 2
        z = poles(y, n)
        row = dict(Held=held, Solver=solver, Coupling=rate, Order=n,
                   Residual=residue(y, n), TotalResidual=residue(total, n),
                   RecordedMonoResidual=residue(mono, n))
        if parameter != "Coupling":
            row[parameter] = row.pop("Coupling")
            row["ExtraResidual"] = residue(total, n+1)
            row["RecordedExtraResidual"] = residue(mono, n+1)
        if "Ratio" in strike:
            # A requested model order does not establish that the modes
            # carry appreciable signal. Check the summed output separately.
            for label, signal in (("Model", total), ("Recording", mono)):
                singular = np.linalg.svd(windows(signal, 64), compute_uv=False)
                for order in (3, 5, 6):
                    row[f"{label}Tail{order}"] = np.linalg.norm(singular[order:])/np.linalg.norm(singular)
                row[f"{label}Sixth"] = singular[5]/singular[0]
            row["MaxShiftHz"] = abs(frequencies(poles(y, n, 48))-frequencies(z)).max()
        for i, (f, loss) in enumerate(zip(frequencies(z), -z.real), 1):
            row[f"Hz{i}"] = f
            row[f"Decay{i}"] = loss
        result.append(row)
    return result


def summarize(data, modes):
    assert len(modes) == len(VEL)*len(SOLVERS)*(len(RATES)-1)
    assert {(int(r["Held"]), r["Solver"], float(r["Coupling"])) for r in modes} == set(
        product(VEL, SOLVERS, RATES[1:]))
    for row in modes:
        assert all(np.isfinite(float(x)) for k, x in row.items() if k != "Solver" and x != "")
    print(len(data), "strikes. Maximum energy residual and maximum hammer gain in joules")
    print(max(abs(x["Stored"]+x["BridgeLoss"]+x["WireLoss"]-x["Work"]) for x in data.values()),
          max(x["Rebound"]+x["Work"]-x["Input"] for x in data.values()))
    for held in VEL:
        chosen = pick(data, held)
        print("held", held, "selected", chosen, "D7 wires, Hz, cents, strength, loss",
              *(data[held, 98, held, "modal", 0][x] for x in ("Wires", "Hz", "Cents", "Strength", "Loss")))
        print("rate train_dB_MAE held_dB_MAE level_dB peak_Hz decay_dB shape whole_neighbors whole_D7")
        for c in RATES:
            train = [r for (h, k, v, _, rate), r in data.items() if h == held and v != held and rate == c]
            group = [data[held, k, held, s, c] for k, s in product(OTHERS, SOLVERS)]
            direct = [data[held, 98, held, s, c] for s in SOLVERS]
            values = [mean(abs(r["Level"]-r["SrcLevel"]) for r in g) for g in (train, group)]
            values += [mean(r[f] for r in group) for f in ("Level", "Peak", "Decay", "Shape")]
            values += [mean((r["Mono"]+r["Power"])/2 for r in g) for g in (group, direct)]
            print(c, *np.round(values, 5))
        print("key margin L/R peak, level source/modal/dwg, decay source/modal/dwg")
        for k in OTHERS:
            a, b = [data[held, k, held, s, chosen] for s in SOLVERS]
            print(k, *np.round([a["SrcMargin"], a["SrcLeft"], a["SrcRight"], a["SrcLevel"], a["Level"], b["Level"],
                                a["SrcDecay"], a["Decay"], b["Decay"]], 2))
        for row in modes:
            if int(row["Held"]) == held and float(row["Coupling"]) == chosen:
                print(row)
        group = [data[held, k, held, s, chosen] for k, s in product(OTHERS, SOLVERS)]
        print("source mean level, peak, decay", *np.round([mean(r[f] for r in group) for f in
                                                         ("SrcLevel", "SrcPeak", "SrcDecay")], 3))
        print("mean main peak change dB", mean(r["MainChange"] for r in group))
        print("median receiver energy / wire work", median(r["ReceiverEnergy"]/r["Work"] for r in group))
        for c in (0, chosen):
            rows = [data[held, k, held, s, c] for k, s in product(OTHERS, SOLVERS)]
            print(c, "mean bridge loss / wire work", mean(r["BridgeLoss"]/r["Work"] for r in rows))
    choices = {v: pick(data, v) for v in VEL}
    for dynamics in ((80, 127), tuple(VEL)):
        for keys in (OTHERS, (98,), tuple(KEYS)):
            scores = [mean(data[v, k, v, s, choices[v] if enabled else 0][field]
                           for v, k, s, field in product(dynamics, keys, SOLVERS, ("Mono", "Power")))
                      for enabled in (False, True)]
            print(dynamics, keys, *scores, "change (%)", 100*(scores[1]/scores[0]-1))


def write(path, rows):
    with path.open("x") as f:
        out = csv.DictWriter(f, fieldnames=list(dict.fromkeys(k for row in rows for k in row)), lineterminator="\n")
        out.writeheader()
        out.writerows(rows)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--work", type=Path, help="directory with runs.jsonl and log")
    parser.add_argument("--iowa", type=Path, help="Iowa stereo AIFFs")
    args = parser.parse_args()
    folder = args.work or ROOT
    scores, modes = folder/"d7-bridge.csv", folder/"d7-bridge-modes.csv"
    if args.work:
        if not args.iowa:
            parser.error("--work needs --iowa")
        rows, traces = [], {}
        refs, recorded = recordings(args.iowa)
        for r, trace in reduce_stream(folder, refs):
            rows.append(r)
            if trace is not None:
                traces[r["Held"], r["Key"], r["Velocity"], r["Solver"], r["Coupling"]] = trace
        data = check(rows)
        write(modes, receiver_modes(data, traces, recorded))
        write(scores, sorted(rows, key=lambda x: (x["Held"], x["Key"], x["Velocity"], x["Solver"], x["Coupling"])))
    with scores.open() as f, modes.open() as g:
        summarize(check(csv.DictReader(f)), list(csv.DictReader(g)))


if __name__ == "__main__":
    main()
