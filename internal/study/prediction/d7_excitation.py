"""Trace stage-six force, bridgeward launch and first return under unchanged contact."""
import argparse
import base64
import csv
from itertools import product
import json
from pathlib import Path

import numpy as np

from d7_bridge import KEYS, OTHERS, ROOT, SOLVERS, VEL, write
from d7_mobility import BAND, FS, ID, db, energy, identity, level_data


def analyze(r, ref):
    for field in ("Input", "Rebound", "Work", "ReceiverEnergy", "BandDrive", "BandWork",
                  "Loss2", "Dissipated", "FinalStorage", "Stored", "WireLoss", "BridgeLoss",
                  "Mono", "Power"):
        assert r[field] == ref[field], (identity(r), field)
    x = np.frombuffer(base64.b64decode(r["Data"], validate=True), "<f8").reshape(10, FS)
    nw = r["ActiveWires"]
    assert np.isfinite(x).all() and (x[2:5] >= 0).all() and not x[2+nw:5].any()
    force = x[2:5].sum(axis=0)
    active = np.flatnonzero(force)
    fft = np.fft.rfft(np.vstack([force, x[5:]]))
    f, launch, reflected, first, all_returns, flow = fft[:, BAND]
    center = round(ref["StringHz"])
    main = fft[0, center-24:center+25]
    impulse = force.sum()/FS
    work = r["Work"]
    def level(z):
        return db(energy(z)/work)
    return dict(zip(ID, identity(r)), **{k: r[k] for k in (
                "ActiveWires", "LaunchWork", "FirstWork", "AllReturnWork", "MaxSpeedError")},
                Work=work, PeakN=force.max(), Impulse=impulse,
                LoadedMS=1000*len(active)/FS, LastMS=1000*(active[-1]+1)/FS,
                Episodes=1+int(np.sum(np.diff(active)>1)),
                ForceDB=level(f), MainDB=level(main), ShapeDB=db(np.mean(abs(f)**2)/(FS*impulse)**2),
                LaunchDB=level(launch), ReflectedDB=level(reflected),
                FirstMidDB=level((launch+reflected)/2),
                ReturnDB=level(first), AllReturnDB=level(all_returns),
                FlowDB=level(flow), RatioDB=ref["Level"], SourceDB=ref["SrcLevel"])


def validate(rows, refs, mobility):
    data = {}
    for row in rows:
        idx = identity(row)
        assert idx not in data
        r = {k: float(v) for k, v in row.items() if k not in ID}
        assert np.isfinite(list(r.values())).all()
        ref = refs[idx]
        assert 0 < r["Work"] == ref["Work"]
        assert 0 <= r["MaxSpeedError"] < 1e-10
        assert abs(r["LaunchWork"]+r["AllReturnWork"]-ref["Work"]) < 1e-12
        assert r["ActiveWires"] in (1, 2, 3) and r["PeakN"] > 0
        assert 0 < r["LoadedMS"] <= r["LastMS"] < 1000 and r["Episodes"] >= 1
        # The observed rebound is away from the wires.
        impulse = np.sqrt(2*ref["HammerKg"])*(np.sqrt(ref["Input"])+np.sqrt(ref["Rebound"]))
        assert abs(impulse-r["Impulse"]) < 1e-12, (idx, impulse, r["Impulse"])
        assert abs(r["ForceDB"]-r["ShapeDB"]-db(2*FS*(BAND.stop-BAND.start)*impulse**2/r["Work"])) < 1e-9
        assert r["ShapeDB"] <= 0
        assert abs(r["FlowDB"]-float(mobility[idx]["FlowDB"])) < 1e-10
        assert r["RatioDB"] == ref["Level"] and r["SourceDB"] == ref["SrcLevel"]
        data[idx] = r
    assert set(data) == set(product(VEL, OTHERS, (80, 127), SOLVERS, (6,)))
    return data


def measure(folder, refs):
    log = (folder/"log").read_text().splitlines()
    assert log[0] == (ROOT/"contact-refit.log.txt").read_text().splitlines()[0]
    assert len(log) == 4 and {int(x.split()[0]) for x in log[1:]} == set(VEL)
    with (folder/"runs.jsonl").open() as f:
        for line in f:
            r = json.loads(line)
            yield analyze(r, refs[identity(r)])


def summarize(data):
    fields = ("ShapeDB", "ForceDB", "MainDB", "LaunchDB", "ReflectedDB", "ReturnDB", "AllReturnDB",
              "FirstMidDB", "FlowDB", "RatioDB", "SourceDB", "LoadedMS")
    print("mf to ff", *fields)
    for h in VEL:
        for keys, solvers in [(OTHERS, SOLVERS), *((OTHERS, [s]) for s in SOLVERS),
                              *(([k], SOLVERS) for k in OTHERS)]:
            delta = [[data[h, k, 127, s, 6][f]-data[h, k, 80, s, 6][f] for f in fields]
                     for k, s in product(keys, solvers)]
            print(h, KEYS[keys[0]] if len(keys) == 1 else "all",
                  solvers[0] if len(solvers) == 1 else "both", *np.round(np.mean(delta, axis=0), 4))
    for field in ("LaunchDB", "ReflectedDB", "ReturnDB", "FirstMidDB", "FlowDB"):
        errors = []
        for h, k, s in product(VEL, OTHERS, SOLVERS):
            lo, hi = (data[h, k, v, s, 6] for v in (80, 127))
            errors.append(abs((hi[field]-lo[field])-(hi["ForceDB"]-lo["ForceDB"])))
        print(field, "mean / max absolute difference from force change (dB)", np.mean(errors), max(errors))
    for h in VEL:
        rows = [(data[h, k, 80, s, 6], data[h, k, 127, s, 6]) for k, s in product(OTHERS, SOLVERS)]
        change = np.array([[db(hi["Work"]/lo["Work"]), db((hi["Impulse"]/lo["Impulse"])**2),
                            hi["ForceDB"]-lo["ForceDB"]-hi["MainDB"]+lo["MainDB"],
                            hi["RatioDB"]-lo["RatioDB"]] for lo, hi in rows])
        print(h, "work, squared impulse, force contrast, acoustic ratio, mean absolute disagreement",
              *np.round(change.mean(axis=0), 5), np.mean(abs(change[:, 2]-change[:, 3])))
    print("max speed and work residuals", max(r["MaxSpeedError"] for r in data.values()),
          max(abs(r["LaunchWork"]+r["AllReturnWork"]-r["Work"]) for r in data.values()))


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--work", type=Path)
    args = parser.parse_args()
    with (ROOT/"d7-level.csv").open() as f:
        refs = level_data(csv.DictReader(f))
    with (ROOT/"d7-mobility.csv").open() as f:
        mobility = {identity(r): r for r in csv.DictReader(f)}
    path = (args.work or ROOT)/"d7-excitation.csv"
    if args.work:
        rows = sorted(measure(args.work, refs), key=identity)
        validate(rows, refs, mobility)
        write(path, rows)
    with path.open() as f:
        summarize(validate(csv.DictReader(f), refs, mobility))
