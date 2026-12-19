"""Evaluate independent D7 wire tensions with the two-axis bridge frozen."""
import csv
from itertools import product
from statistics import mean

import numpy as np

from d7_bridge import KEYS, OTHERS, ROOT, SOLVERS, VEL, check
from d7_joint import TERMS, training
from d7_polar import validate as polar
from d7_reactive import report, whole
from d7_refit import check_strike, held_rows, run_analysis

STAGES = ("isolated", "joint", "polar", "tension")
IDS = range(len(STAGES))


def validate(rows, ids=IDS):
    data = check(rows, ids, "Stage", full=True)
    with (ROOT/"d7-polar.csv").open() as f:
        previous = polar(csv.DictReader(f))
    for idx, r in data.items():
        h, k, v, solver, stage = idx
        check_strike(data, idx, r)
        assert all(r[f] >= 0 for f in (*TERMS, "ShapeCost"))
        assert abs(sum(r[f] for f in TERMS)-r["JointCost"]) < 1e-12
        assert (r["JointCost"] > 0) == (v != h)
        if k == 98 or v == 32 or v == h:
            assert r["RemoteLevel"] == r["RemoteDecay"] == 0
        if v == h or (v == 32 and k != 98):
            assert r["ShapeCost"] == 0
        n = int(r["Wires"])
        assert n in (2, 3)
        cents = [r[f"Wire{j}"] for j in (1, 2, 3)]
        ratios = [r[f"Tension{j}"] for j in (1, 2, 3)]
        assert cents[:n] == sorted(cents[:n]) and max(map(abs, cents)) <= 12+1e-9
        assert min(ratios[:n]) > 0
        if n == 2:
            assert cents[2] == ratios[2] == 0
        for j in (1, 2, 3):
            for field in (f"Wire{j}", f"Tension{j}"):
                assert r[field] == data[h, 98, h, "modal", stage][field]
        if stage < 3:
            assert ratios[:n] == [1]*n
            for field, value in previous[idx].items():
                assert abs(r[field]-value) <= 1e-12*max(1, abs(value)), (idx, field, r[field], value)
            continue
        control = data[h, k, v, solver, 2]
        for field in ("Frequency", "Mass", "Q", "Trial", "Ratio", "AxisCents", "StringHz",
                      "StringLoss", "DampingScale", "ShiftCents", "Hz", "Loss"):
            assert r[field] == control[field]
        assert 0 < r["SideReceiverEnergy"] <= r["ReceiverEnergy"]
        assert r["SideReceiverEnergy"] <= r["SideEnergy"] <= r["Stored"]+r["WireLoss"]+1e-12
    for v in VEL:
        assert objective(data, v, 3) <= objective(data, v, 2)+1e-12
    return data


def objective(data, held, stage):
    return training(data, held, stage)+training(data, held, stage, "ShapeCost")


def compare(data, dynamics, keys):
    groups = [held_rows(data, stage, dynamics, keys) for stage in IDS]
    print("dynamics", tuple(dynamics), "keys", tuple(keys))
    for stage, rows in zip(STAGES, groups):
        print(stage, end=" ")
        report(rows)
    for name, ref in zip(STAGES, groups[:3]):
        print("tension vs", name, "change %, improved / total",
              100*(mean(map(whole, groups[3]))/mean(map(whole, ref))-1),
              sum(whole(a) < whole(b) for a, b in zip(groups[3], ref)), "/", len(ref))


def summarize(data, modes):
    assert len(modes) == 18
    assert {(int(r["Held"]), r["Solver"], int(r["Stage"])) for r in modes} == set(
        product(VEL, SOLVERS, IDS[1:]))
    print(len(data), "strikes. Maximum total and common residual, maximum contact gain (J)")
    print(max(abs(r["Stored"]+r["WireLoss"]+r["BridgeLoss"]-r["Work"]) for r in data.values()),
          max(abs(r["Sent"]-r["Returned"]-r["Dissipated"]-r["FinalStorage"]) for r in data.values()),
          max(r["Rebound"]+r["Work"]-r["Input"] for r in data.values()))
    for v in VEL:
        r = data[v, 98, v, "modal", 3]
        n = int(r["Wires"])
        print("held", v, "D7 center Hz, offsets, relative tension changes (%)", r["Hz"],
              *np.round([r[f"Wire{j+1}"] for j in range(n)]+[100*(r[f"Tension{j+1}"]-1) for j in range(n)], 6))
        for stage in (2, 3):
            print(STAGES[stage], "train joint, shape, total",
                  training(data, v, stage), training(data, v, stage, "ShapeCost"), objective(data, v, stage))
            for keys in ([98], OTHERS, KEYS):
                rows = held_rows(data, stage, [v], keys)
                print(v, STAGES[stage], len(keys), "keys", end=" ")
                report(rows)
    for dyn, keys in (((80, 127), OTHERS), ((80, 127), [98]), (VEL, [98]), (VEL, KEYS)):
        compare(data, dyn, keys)
    for solver in SOLVERS:
        for keys in ([98], KEYS):
            print(solver, len(keys), "keys whole", *(mean(map(whole, held_rows(
                data, s, VEL, keys, [solver]))) for s in IDS))
    for m in modes:
        assert all(np.isfinite(float(x)) for k, x in m.items() if k != "Solver" and x != "")
        v, solver, stage = int(m["Held"]), m["Solver"], int(m["Stage"])
        order = int(m["Order"])
        assert order == data[v, 98, v, solver, stage]["Wires"]*min(stage, 2)
        if stage == 1:
            continue
        hz = [float(m[f"Hz{i+1}"]) for i in range(order)]
        print(v, solver, STAGES[stage], "Hz, span, max shift, model tail 3, sixth/first, recorded tail 3, sixth/first",
              *np.round(hz+[max(hz)-min(hz)]+[float(m[f]) for f in
                        ("MaxShiftHz", "ModelTail3", "ModelSixth", "RecordingTail3", "RecordingSixth")], 6))


if __name__ == "__main__":
    run_analysis(__doc__, "d7-tension", IDS, validate, summarize)
