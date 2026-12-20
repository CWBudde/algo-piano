"""Measure the shared bridge response and reconstruct power transfer during archived strikes."""
import argparse
import base64
import csv
from itertools import product
import json
from pathlib import Path
from statistics import mean

import numpy as np

from d7_bridge import KEYS, OTHERS, ROOT, SOLVERS, VEL, write
from d7_level import COMPARE, STAGES, validate as level_data

FS = 48000
BAND = slice(2351, 2400)
D7 = 3
ID = ("Held", "Key", "Velocity", "Solver", "Stage")
COEFF = tuple(f"C{k}_{i}" for k in KEYS for i in (1, 2))


def identity(row):
    return tuple(row[k] if k == "Solver" else int(row[k]) for k in ID)


def modes(r):
    t = 2*np.tan(np.pi*np.array([r["Frequency"], r["Frequency2"]])/FS)
    return t, t/np.array([r["Q"], r["Q2"]])


def response(f, t, d):
    """Steady-state midpoint velocity per unit projected drive. Positive frequencies only."""
    s = 2j*np.tan(np.pi*np.asarray(f)[..., None]/FS)
    return 1/(s+d+t*t/s)


def finite_velocity(drive, f, t, d, p, q):
    # Both state differences include an endpoint term for a non-periodic
    # strike. Keep it separate from the steady-state mobility.
    s = 2j*np.tan(np.pi*f[:, None]/FS)
    correction = (1+s/2)*(p-t*q/s)
    return response(f, t, d)*(drive-correction)


def db(power):
    return 10*np.log10(power)


def energy(x):
    return 2*np.sum(abs(x)**2)/FS


def analyze(r, ref):
    h, k, v, solver, stage = identity(r)
    for field in ("Work", "ReceiverEnergy", "BandDrive", "BandWork", "Loss2", "Dissipated",
                  "FinalStorage", "Stored", "WireLoss", "BridgeLoss", "Mono", "Power"):
        assert r[field] == ref[field], (h, k, v, solver, stage, field)
    x = np.frombuffer(base64.b64decode(r["Data"], validate=True), "<f8").reshape(12, FS)
    assert np.isfinite(x).all()
    # First two channels are acoustic. The others are mechanical signals.
    c = np.array(r["Coefficients"])
    assert c.shape == (7, 2)
    t, d = modes(ref)
    fft = np.fft.rfft(x[2:], axis=1).T
    u, e, mid = fft[:, :7], fft[:, 7], fft[:, 8:]
    f = np.arange(1, FS//2)
    predicted = finite_velocity(u[1:-1] @ c, f, t, d, np.array(r["FinalP"]), np.array(r["FinalQ"]))
    residual = np.linalg.norm(predicted-mid[1:-1])/np.linalg.norm(mid[1:-1])
    assert residual < 1e-10, residual
    assert np.linalg.norm(mid @ c[D7]-e) < 1e-10*np.linalg.norm(e)
    # Loss in the two modes and work returned to the receiver use
    # distinct conjugate signals, observed independently of the DFT.
    losses = 2*d*np.sum(x[-2:]**2, axis=1)
    assert np.allclose(losses, [ref["Dissipated"]-ref["Loss2"], ref["Loss2"]], rtol=1e-10, atol=0)
    drive = energy(e[BAND])
    work = -4*np.vdot(e[BAND], u[BAND, D7]).real/FS
    assert abs(drive/ref["BandDrive"]-1) < 1e-9 and abs(work/ref["BandWork"]-1) < 1e-9
    # Split the receiver reaction into exact complex contributions.
    # These are terms of the same closed-loop solution, not new strikes.
    a = k-95
    y = response(np.arange(BAND.start, BAND.stop), t, d)
    contributions = (y*c[D7]) @ c.T
    source = contributions[:, a]*u[BAND, a]
    total = np.sum(contributions*u[BAND], axis=1)
    other = total-contributions[:, D7]*u[BAND, D7]
    separate = np.sum(abs(y*c[D7]*c[a]), axis=1)*abs(u[BAND, a])
    direct = energy(source)
    main = ref["MainHz"]
    diag = response(main, t, d) @ (c[a]**2)
    loss = 2*d*np.sum(abs(mid[abs(np.arange(len(mid))-main)<=50])**2, axis=0)*2/FS
    hammer = r["Work"]
    return dict(zip(ID, identity(r)), **dict(zip(COEFF, c.ravel())),
                ModeResidual=residual, DriveResidual=abs(drive/ref["BandDrive"]-1),
                WorkResidual=abs(work/ref["BandWork"]-1),
                MainReal=diag.real, MainImag=diag.imag, MainLoss=sum(loss)/hammer,
                FlowDB=db(energy(u[BAND, a])/hammer),
                GainDB=db(direct/energy(u[BAND, a])),
                InterferenceDB=db(direct/energy(separate)),
                NeighborsDB=db(energy(other)/direct),
                ReceiverDB=db(energy(total)/energy(other)),
                EndpointDB=db(drive/energy(total)),
                DriveDB=db(drive/hammer), WorkDB=db(work/hammer))


def measure(folder, refs):
    log = (folder/"log").read_text().splitlines()
    assert log[0] == (ROOT/"contact-refit.log.txt").read_text().splitlines()[0]
    assert len(log) == 4 and {int(x.split()[0]) for x in log[1:]} == set(VEL)
    with (folder/"runs.jsonl").open() as f:
        for line in f:
            r = json.loads(line)
            yield analyze(r, refs[identity(r)])


def coefficients(row):
    return np.array([row[k] for k in COEFF]).reshape(len(KEYS), 2)


def cross_response(f, c, ref):
    """From each key to D7, independent of the drive spectrum."""
    return (response(f, *modes(ref))*c[D7]) @ c.T


def validate(rows, refs):
    data = {}
    for row in rows:
        idx = identity(row)
        h, k, v, solver, stage = idx
        assert idx not in data
        r = {f: float(x) for f, x in row.items() if f not in ID}
        assert np.isfinite(list(r.values())).all()
        ref = refs[idx]
        assert 0 < r["MainLoss"] <= ref["Dissipated"]/ref["Work"]+1e-12
        c = coefficients(r)
        a = k-min(KEYS)
        diag = response(ref["MainHz"], *modes(ref)) @ (c[a]**2)
        assert abs(diag-complex(r["MainReal"], r["MainImag"])) < 1e-12
        # The measured power gain is a weighted mean over the 49 bins.
        gains = db(abs(cross_response(np.arange(BAND.start, BAND.stop), c, ref)[:, a])**2)
        assert gains.min()-1e-10 <= r["GainDB"] <= gains.max()+1e-10
        assert 0 < r["MainReal"] and r["InterferenceDB"] <= 1e-10
        assert 0 <= r["ModeResidual"] < 1e-10
        for field in ("Drive", "Work"):
            assert 0 <= r[field+"Residual"] < 1e-9
            assert abs(r[field+"DB"]-db(ref["Band"+field]/ref["Work"])) < 1e-8
        assert abs(sum(r[f+"DB"] for f in ("Flow", "Gain", "Neighbors", "Receiver", "Endpoint"))-r["DriveDB"]) < 1e-9
        data[idx] = r
    assert set(data) == set(product(VEL, OTHERS, (80, 127), SOLVERS, COMPARE))
    for (h, k, v, solver, stage), r in data.items():
        assert all(r[f] == data[h, 95, 80, solver, stage][f] for f in COEFF)
    return data


def sweep(data, refs):
    # The coupling matrix does not depend on strike velocity or on
    # which key is struck. Retain all six paths and both solvers.
    f = np.arange(1800, 3000.5, .5)
    band = (f >= BAND.start) & (f <= BAND.stop-1)
    paths = [k-min(KEYS) for k in OTHERS]
    samples = [1850, 2100, 2200, 2351, 2375, 2399, 2425, 2612.5, 2925, 2987.5]
    print("holdout, fixed fit mean cross response dB at", samples)
    curves = {}
    for h in VEL:
        ids = [(h, 95, 80, solver, 6) for solver in SOLVERS]
        y = [cross_response(f, coefficients(data[i]), refs[i])[:, paths] for i in ids]
        curves[h] = db(abs(np.concatenate(y, axis=1))**2)
        print(h, np.round(curves[h][np.isin(f, samples)].mean(axis=1), 3))
    diff = curves[127][band]-curves[80][band]
    print("ff minus mf holdout cross response range within D7, dB", diff.min(), diff.max())


def summarize(data, refs):
    print(len(data), "strikes, maximum relative errors in mode velocities, drive and net work")
    print(*(max(r[f+"Residual"] for r in data.values()) for f in ("Mode", "Drive", "Work")))
    print("largest two-mode cancellation in dB", min(r["InterferenceDB"] for r in data.values()))
    sweep(data, refs)
    print("holdout, velocity, fixed fit, source and model D7 ratios, main change, D7 over isolated main (dB)")
    for h, v in product(VEL, (80, 127)):
        rows = [refs[h, k, v, solver, 6] for k in OTHERS for solver in SOLVERS]
        print(h, v, *np.round(np.mean([[r["SrcLevel"], r["Level"], r["MainChange"],
                                       r["Level"]+r["MainChange"]] for r in rows], axis=0), 5))
    print("held velocity fit | source flow, gain, mode interference, neighbors, receiver, endpoint, drive, work dB | bridge and main loss %, main decay error, D7 level error")
    for h, v, stage in product(VEL, (80, 127), COMPARE):
        ids = list(product([h], OTHERS, [v], SOLVERS, [stage]))
        print(h, v, STAGES[stage], *np.round([mean(data[i][f+"DB"] for i in ids) for f in
              ("Flow", "Gain", "Interference", "Neighbors", "Receiver", "Endpoint", "Drive", "Work")]+[
              mean(100*refs[i]["Dissipated"]/refs[i]["Work"] for i in ids),
              mean(100*data[i]["MainLoss"] for i in ids),
              mean(abs(refs[i]["MainDecay"]-refs[i]["SrcMainDecay"]) for i in ids),
              mean(abs(refs[i]["Level"]-refs[i]["SrcLevel"]) for i in ids)], 4))
    print("held key fit | real and imaginary self response x1000, bridge and main loss %, decay bias, peak change, D7 level bias, flow, gain, work")
    for h, k, stage in product((80, 127), OTHERS, (5, 6)):
        ids = [(h, k, h, solver, stage) for solver in SOLVERS]
        print(h, KEYS[k], STAGES[stage], *np.round(np.mean([[
            1000*data[i]["MainReal"], 1000*data[i]["MainImag"], 100*refs[i]["Dissipated"]/refs[i]["Work"],
            100*data[i]["MainLoss"], refs[i]["MainDecay"]-refs[i]["SrcMainDecay"], refs[i]["MainChange"],
            refs[i]["Level"]-refs[i]["SrcLevel"], data[i]["FlowDB"], data[i]["GainDB"], data[i]["WorkDB"]]
            for i in ids], axis=0), 5))


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--work", type=Path)
    args = parser.parse_args()
    with (ROOT/"d7-level.csv").open() as f:
        refs = level_data(csv.DictReader(f))
    path = (args.work or ROOT)/"d7-mobility.csv"
    if args.work:
        rows = sorted(measure(args.work, refs), key=identity)
        validate(rows, refs)
        write(path, rows)
    with path.open() as f:
        summarize(validate(csv.DictReader(f), refs), refs)
