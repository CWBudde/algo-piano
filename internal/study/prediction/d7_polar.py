"""Measure two-axis bridge coupling against the single-axis joint fit."""
import csv
from itertools import product
from statistics import mean

import numpy as np

from d7_bridge import KEYS, OTHERS, ROOT, SOLVERS, VEL, check
from d7_joint import TERMS, training, validate as joint
from d7_reactive import report, whole
from d7_refit import check_strike, held_rows, run_analysis

STAGES = ("isolated", "joint", "polar")
IDS = range(len(STAGES))


def validate(rows):
    data = check(rows, IDS, "Stage", full=True)
    with (ROOT/"d7-joint.csv").open() as f:
        previous = joint(csv.DictReader(f))
    for idx, r in data.items():
        h, k, v, solver, stage = idx
        check_strike(data, idx, r)
        assert all(r[f] >= 0 for f in TERMS)
        assert abs(sum(r[f] for f in TERMS)-r["JointCost"]) < 1e-12
        assert (r["JointCost"] > 0) == (v != h)
        if k == 98 or v == 32 or v == h:
            assert r["RemoteLevel"] == r["RemoteDecay"] == 0
        if stage != 2:
            assert r["Ratio"] == r["AxisCents"] == r["SideEnergy"] == r["SideReceiverEnergy"] == 0
            for field, value in previous[h, k, v, solver, 3 if stage else 0].items():
                if field != "Stage":
                    assert abs(r[field]-value) <= 1e-12*max(1, abs(value)), (idx, field, r[field], value)
            continue
        assert r["Ratio"] in (.15, .35, .6, .85) and abs(r["AxisCents"]) in (1.5, 3, 6, 12)
        for field in ("Ratio", "AxisCents"):
            assert r[field] == data[h, 98, h, "modal", 2][field]
        for field in ("Trial", "Mass", "Frequency", "Q", "StringHz", "StringLoss",
                      "DampingScale", "ShiftCents", "Hz", "Loss"):
            assert r[field] == data[h, k, v, solver, 1][field]
        assert 0 < r["SideReceiverEnergy"] <= r["ReceiverEnergy"]
        assert r["SideReceiverEnergy"] <= r["SideEnergy"] <= r["Stored"]+r["WireLoss"]+1e-12
    return data


def comparison(data, dynamics, keys):
    print("held", tuple(dynamics), tuple(keys))
    groups = [held_rows(data, stage, dynamics, keys) for stage in IDS]
    for name, rows in zip(STAGES, groups):
        print(name, end=" ")
        report(rows)
    print("mean secondary share of wire work and of D7 energy",
          mean(r["SideEnergy"]/r["Work"] for r in groups[2]),
          mean(r["SideReceiverEnergy"]/r["ReceiverEnergy"] for r in groups[2]))
    for name, ref in zip(STAGES, groups[:2]):
        print("polar vs", name, "change %, improved / total",
              100*(mean(map(whole, groups[2]))/mean(map(whole, ref))-1),
              sum(whole(a) < whole(b) for a, b in zip(groups[2], ref)), "/", len(ref))


def summarize(data, modes):
    assert len(modes) == 12
    assert {(int(r["Held"]), r["Solver"], int(r["Stage"])) for r in modes} == set(
        product(VEL, SOLVERS, IDS[1:]))
    print(len(data), "strikes. Maximum total and common residual, maximum contact gain (J)")
    print(max(abs(r["Stored"]+r["WireLoss"]+r["BridgeLoss"]-r["Work"]) for r in data.values()),
          max(abs(r["Sent"]-r["Returned"]-r["Dissipated"]-r["FinalStorage"]) for r in data.values()),
          max(r["Rebound"]+r["Work"]-r["Input"] for r in data.values()))
    for v in VEL:
        r = data[v, 98, v, "modal", 2]
        print("held", v, "ratio, cents, joint and polar training objective", r["Ratio"], r["AxisCents"],
              training(data, v, 1), training(data, v, 2))
        for stage in IDS:
            rows = held_rows(data, stage, [v], KEYS)
            print("all seven", v, STAGES[stage], "whole, main decay MAE",
                  mean(map(whole, rows)), mean(abs(r["MainDecay"]-r["SrcMainDecay"]) for r in rows))
        comparison(data, [v], OTHERS)
    for dyn, keys in (((80, 127), OTHERS), ((80, 127), [98]), (VEL, [98]), (VEL, KEYS)):
        comparison(data, dyn, keys)
    for solver in SOLVERS:
        for keys, dynamics in ((OTHERS, (80, 127)), (KEYS, VEL)):
            print(solver, tuple(dynamics), "whole",
                  *(mean(map(whole, held_rows(data, s, dynamics, keys, [solver]))) for s in IDS))
    for stage in IDS:
        rows = held_rows(data, stage, [127], [97])
        print("ff Db7", STAGES[stage], "main decay recorded/model, bridge and shared loss/work",
              rows[0]["SrcMainDecay"], mean(r["MainDecay"] for r in rows),
              mean(r["BridgeLoss"]/r["Work"] for r in rows), mean(r["Dissipated"]/r["Work"] for r in rows))
    for m in modes:
        assert all(np.isfinite(float(x)) for k, x in m.items() if k != "Solver" and x != "")
        v, solver, stage = int(m["Held"]), m["Solver"], int(m["Stage"])
        order = int(m["Order"])
        assert order == data[v, 98, v, solver, stage]["Wires"]*stage
        for label in ("Model", "Recording"):
            assert 0 <= float(m[label+"Tail6"]) <= float(m[label+"Tail5"]) <= float(m[label+"Tail3"]) <= 1
        print(v, solver, STAGES[stage], "tail 3, 5, 6 and sixth/first, model then recording",
              *np.round([float(m[p+f]) for p in ("Model", "Recording") for f in
                         ("Tail3", "Tail5", "Tail6", "Sixth")], 7))
        if stage == 2:
            print("receiver Hz, decay, maximum span shift Hz",
                  *np.round([float(m[f"{field}{i+1}"]) for field in ("Hz", "Decay") for i in range(order)]
                            + [float(m["MaxShiftHz"])], 4))


if __name__ == "__main__":
    run_analysis(__doc__, "d7-polar", IDS, validate, summarize)
