"""Audit simultaneous bridge and string calibration against the fixed-bridge refit."""
import csv
from itertools import product
from statistics import mean

import numpy as np

from d7_bridge import KEYS, OTHERS, ROOT, SOLVERS, VEL, check
from d7_reactive import GRID, report, whole
from d7_refit import STAGES as BASE, check_strike, held_rows, run_analysis, validate as refit

STAGES = (*BASE, "joint")
IDS = range(len(STAGES))
TERMS = ("Spectral", "Pitch", "Sustain", "PeakChange", "RemoteLevel", "RemoteDecay")


def training(data, held, stage, field="JointCost"):
    return mean(r[field] for (h, _, v, _, a), r in data.items() if h == held and v != h and stage == a)


def validate(rows):
    data = check(rows, IDS, "Stage", full=True)
    with (ROOT/"d7-refit.csv").open() as f:
        previous = refit(csv.DictReader(f))
    for idx, r in data.items():
        h, k, v, solver, stage = idx
        check_strike(data, idx, r)
        if stage < 3:
            for field, value in previous[idx].items():
                assert abs(r[field]-value) <= 1e-12*max(1, abs(value)), (idx, field, r[field], value)
        else:
            assert 1800 <= r["Frequency"] <= 3000 and .04 <= r["Mass"] <= 2.56 and 12 <= r["Q"] <= 600
            assert 0 < r["Returned"] < r["Sent"] and r["Dissipated"] > 0
            for field in ("Frequency", "Mass", "Q", "Trial"):
                assert r[field] == data[h, 98, h, "modal", 3][field]
            if r["Trial"] != 61:
                assert r["Trial"] in range(1, len(GRID))
                assert (r["Frequency"], r["Mass"], r["Q"]) == GRID[int(r["Trial"])]
        assert all(r[f] >= 0 for f in TERMS)
        assert abs(sum(r[f] for f in TERMS)-r["JointCost"]) < 1e-12
        assert (r["JointCost"] > 0) == (v != h)
        if k == 98 or v == 32 or v == h:
            assert r["RemoteLevel"] == r["RemoteDecay"] == 0
    for h in VEL:
        assert training(data, h, 3) <= min(training(data, h, 1), training(data, h, 2))+1e-12
    return data


def summaries(data, dynamics, keys):
    groups = [held_rows(data, stage, dynamics, keys) for stage in IDS]
    print(tuple(dynamics), tuple(keys))
    for stage, group in zip(STAGES, groups):
        print(stage, end=" ")
        report(group)
    for name, ref in zip(STAGES[:3], groups[:3]):
        print("joint vs", name, "change %, improved / total",
              100*(mean(map(whole, groups[3]))/mean(map(whole, ref))-1),
              sum(whole(a) < whole(b) for a, b in zip(groups[3], ref)), "/", len(ref))


def summarize(data, modes):
    assert len(modes) == 18
    assert {(int(r["Held"]), r["Solver"], int(r["Stage"])) for r in modes} == set(
        product(VEL, SOLVERS, IDS[1:]))
    for r in modes:
        assert all(np.isfinite(float(x)) for k, x in r.items() if k != "Solver" and x != "")
    print(len(data), "strikes. Maximum total and common residual, maximum contact gain (J)")
    print(max(abs(r["Stored"]+r["WireLoss"]+r["BridgeLoss"]-r["Work"]) for r in data.values()),
          max(abs(r["Sent"]-r["Returned"]-r["Dissipated"]-r["FinalStorage"]) for r in data.values()),
          max(r["Rebound"]+r["Work"]-r["Input"] for r in data.values()))
    for v in VEL:
        r = data[v, 98, v, "modal", 3]
        print("held", v, "Hz, kg, Q", r["Frequency"], r["Mass"], r["Q"])
        print("mean training costs", *TERMS, "total")
        for stage in IDS:
            print(STAGES[stage], *np.round([training(data, v, stage, f) for f in (*TERMS, "JointCost")], 6))
        print("key cents damping, held whole error for each stage, recorded and joint main Hz, decay, bridge loss/work")
        for k in KEYS:
            groups = [held_rows(data, stage, [v], [k]) for stage in IDS]
            rows = groups[-1]
            r = rows[0]
            print(KEYS[k], r["ShiftCents"], r["DampingScale"],
                  *np.round([mean(map(whole, g)) for g in groups], 5), r["SrcMainHz"],
                  *np.round([mean(x[f] for x in rows) for f in ("MainHz", "SrcMainDecay", "MainDecay")], 3),
                  round(mean(x["BridgeLoss"]/x["Work"] for x in rows), 4))
        for stage in IDS:
            rows = held_rows(data, stage, [v], KEYS)
            print("all seven", v, STAGES[stage], "whole, main decay MAE",
                  mean(map(whole, rows)), mean(abs(r["MainDecay"]-r["SrcMainDecay"]) for r in rows))
        summaries(data, [v], OTHERS)
    for dyn, keys in (((80, 127), OTHERS), ((80, 127), [98]), (VEL, [98]), (VEL, KEYS)):
        summaries(data, dyn, keys)
    for solver in SOLVERS:
        for keys, dynamics in ((OTHERS, (80, 127)), (KEYS, VEL)):
            print(solver, tuple(dynamics), "whole",
                  *(mean(map(whole, held_rows(data, s, dynamics, keys, [solver]))) for s in IDS))
    for stage in IDS:
        rows = held_rows(data, stage, [127], [97])
        print("ff Db7", STAGES[stage], "main decay recorded/model, bridge and shared loss/work",
              rows[0]["SrcMainDecay"], mean(r["MainDecay"] for r in rows),
              mean(r["BridgeLoss"]/r["Work"] for r in rows), mean(r["Dissipated"]/r["Work"] for r in rows))
    for r in modes:
        if int(r["Stage"]) == 3:
            print("receiver", r["Held"], r["Solver"], r["TotalResidual"], r["RecordedMonoResidual"])


if __name__ == "__main__":
    run_analysis(__doc__, "d7-joint", IDS, validate, summarize)
