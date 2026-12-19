"""Separate polarization-dependent mechanical transfer from acoustic observation."""
import csv
from itertools import product
from statistics import mean

import numpy as np

from d7_bridge import KEYS, OTHERS, ROOT, SOLVERS, VEL
from d7_reactive import whole
from d7_refit import held_rows, run_analysis
from d7_tension import STAGES as BASE, objective, validate as tension

STAGES = (*BASE, "coupling", "radiation", "both")
IDS = range(len(STAGES))
COMPARE = range(3, len(STAGES))
ENERGY = ("Rebound", "Work", "WireLoss", "BridgeLoss", "Stored", "ReceiverEnergy",
          "SideEnergy", "SideReceiverEnergy", "Sent", "Returned", "Dissipated",
          "PeakStorage", "FinalStorage")


def validate(rows, ids=IDS):
    data = tension(rows, ids)
    with (ROOT/"d7-tension.csv").open() as f:
        previous = tension(csv.DictReader(f))
    for idx, r in data.items():
        h, k, v, solver, stage = idx
        b, a = r["BridgeRatio"], r["RadiationRatio"]
        if stage < 4:
            assert b == a == r["Ratio"]
            for field, value in previous[idx].items():
                assert abs(r[field]-value) <= 1e-12*max(1, abs(value)), (idx, field)
            continue
        control = data[h, k, v, solver, 3]
        for field in ("Wire1", "Wire2", "Wire3", "Tension1", "Tension2", "Tension3"):
            assert r[field] == control[field]
        assert b in (.05, .15, .35, .6, 1, 2)
        assert a in (-4, -2, -1, -.35, 0, .15, .35, .6, 1, 2, 4)
        for field in ("BridgeRatio", "RadiationRatio"):
            assert r[field] == data[h, 98, h, "modal", stage][field]
        if stage == 4:
            assert a == control["Ratio"]
        if stage == 5:
            assert b == control["Ratio"]
        for earlier in range(3, int(stage)):
            other = data[h, k, v, solver, earlier]
            if b == other["BridgeRatio"]:
                assert all(r[f] == other[f] for f in ENERGY)
    for h in VEL:
        old, coupling, radiation, both = [objective(data, h, s) for s in COMPARE]
        assert max(coupling, radiation) <= old+1e-12
        assert both <= min(coupling, radiation)+1e-12
    return data


def summarize(data, modes):
    assert len(modes) == len(VEL)*len(SOLVERS)*(len(STAGES)-1)
    assert {(int(r["Held"]), r["Solver"], int(r["Stage"])) for r in modes} == set(
        product(VEL, SOLVERS, IDS[1:]))
    print(len(data), "strikes. Maximum total and common residual, maximum contact gain (J)")
    print(max(abs(r["Stored"]+r["WireLoss"]+r["BridgeLoss"]-r["Work"]) for r in data.values()),
          max(abs(r["Sent"]-r["Returned"]-r["Dissipated"]-r["FinalStorage"]) for r in data.values()),
          max(r["Rebound"]+r["Work"]-r["Input"] for r in data.values()))
    print("held, stage, mechanical and radiation ratios, training objective, held secondary work fraction")
    for h, stage in product(VEL, COMPARE):
        r = data[h, 98, h, "modal", stage]
        side = mean(x["SideEnergy"]/x["Work"] for x in held_rows(data, stage, [h], KEYS))
        print(h, STAGES[stage], r["BridgeRatio"], r["RadiationRatio"], objective(data, h, stage), side)
    print("held, mean whole-note error", *STAGES)
    for dyn in ([32], [80], [127], [80, 127], VEL):
        print(tuple(dyn), *np.round([mean(map(whole, held_rows(data, s, dyn, KEYS)))
                                    for s in IDS], 6))
    print("stage, whole, change %, improvements, shape, absolute errors (D7 level and decay, main Hz and decay)")
    for name, dyn, keys, solvers in (
            ("all", VEL, KEYS, SOLVERS), ("direct", VEL, [98], SOLVERS),
            ("neighbors mf ff", (80, 127), OTHERS, SOLVERS),
            *((s, VEL, KEYS, [s]) for s in SOLVERS),
            *((f"{v} {label}", [v], keys, SOLVERS) for v in VEL
              for label, keys in (("direct", [98]), ("neighbors", OTHERS)))):
        ref = held_rows(data, 3, dyn, keys, solvers)
        print(name, len(ref))
        for stage in COMPARE:
            rows = held_rows(data, stage, dyn, keys, solvers)
            err = mean(map(whole, rows))
            print(STAGES[stage], *np.round([err, 100*(err/mean(map(whole, ref))-1)], 6),
                  sum(whole(a) < whole(b) for a, b in zip(rows, ref)),
                  *np.round([mean(r["Shape"] for r in rows)]+[
                      mean(abs(r[f]-r["Src"+f]) for r in rows)
                      for f in ("Level", "Decay", "MainHz", "MainDecay")], 5))
    print("held, solver, stage, span Hz, max shift Hz, total and recorded tail 3 and sixth/first")
    for m in modes:
        assert all(np.isfinite(float(x)) for k, x in m.items() if k != "Solver" and x != "")
        v, solver, stage = int(m["Held"]), m["Solver"], int(m["Stage"])
        order = int(m["Order"])
        assert order == data[v, 98, v, solver, stage]["Wires"]*min(stage, 2)
        if stage < 3 or v == 32:
            continue
        hz = [float(m[f"Hz{i+1}"]) for i in range(order)]
        print(v, solver, STAGES[stage], *np.round([max(hz)-min(hz)]+[
            float(m[f]) for f in ("MaxShiftHz", "ModelTail3", "ModelSixth",
                                  "RecordingTail3", "RecordingSixth")], 6))


if __name__ == "__main__":
    run_analysis(__doc__, "d7-direction", IDS, validate, summarize)
