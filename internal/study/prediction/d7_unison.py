"""Compare joint D7 tension and direction calibration with sequential fitting."""
import csv
from functools import partial
from itertools import product
from statistics import mean

import numpy as np

from d7_bridge import KEYS, OTHERS, ROOT, SOLVERS, VEL
from d7_complexity import WEIGHT, audit, check_tail, score, validate as complexity
from d7_joint import training
from d7_reactive import whole
from d7_refit import held_rows, run_analysis
from d7_tension import STAGES as BASE, objective, validate as tension

STAGES = (*BASE, "sequential", "joint unison")
IDS = range(len(STAGES))
COMPARE = (4, 5)
CONTROL = (0, 1, 2, 3, 9)


def validate(rows):
    data = tension(rows, IDS)
    with (ROOT/"d7-complexity.csv").open() as f:
        previous = complexity(csv.DictReader(f))
    for idx, r in data.items():
        h, k, v, solver, stage = idx
        check_tail(data, idx, r)
        if stage < 5:
            old = previous[h, k, v, solver, CONTROL[int(stage)]]
            for field, value in old.items():
                if field != "Stage":
                    assert abs(r[field]-value) <= 1e-12*max(1, abs(value)), (idx, field)
            continue
        assert r["BridgeRatio"] in (.05, .15, .35, .6, 1, 2)
        assert r["RadiationRatio"] in (-4, -2, -1, -.35, 0, .15, .35, .6, 1, 2, 4)
        for field in ("BridgeRatio", "RadiationRatio"):
            assert r[field] == data[h, 98, h, "modal", 5][field]
        # Verify the same stiff-string law on the old and new wire settings.
        old = data[h, k, v, solver, 4]
        for j in range(1, int(r["Wires"])+1):
            wire, ratio = f"Wire{j}", f"Tension{j}"
            ref = data[h, k, v, solver, 2][wire]
            before, after = [np.expm1((x[wire]-ref)*np.log(2)/600) for x in (old, r)]
            assert abs((old[ratio]-1)*after-(r[ratio]-1)*before) < 1e-13
            assert abs(after) > 1e-12 or abs(r[ratio]-1) < 1e-12
    for h in VEL:
        assert score(data, h, 5) <= score(data, h, 4)+1e-12
    return data


def summarize(data, modes):
    report_energy(data, modes, STAGES)
    print("held, stage, offsets, spread, ratios, base cost, tail MAE, full cost, training tails")
    for h, stage in product(VEL, COMPARE):
        r = data[h, 98, h, "modal", stage]
        wires = [r[f"Wire{j}"] for j in range(1, int(r["Wires"])+1)]
        print(h, STAGES[stage], np.round(wires, 5), round(max(wires)-min(wires), 5),
              r["BridgeRatio"], r["RadiationRatio"], *np.round([objective(data, h, stage),
              training(data, h, stage, "TailCost")/WEIGHT, score(data, h, stage)], 6),
              {v: round(mean(data[h, OTHERS[0], v, s, stage]["TrainTail3"] for s in SOLVERS), 6)
               for v in (80, 127) if v != h})
    for stage in COMPARE:
        d = np.array([[data[h, 98, h, "modal", stage][f] for f in ("BridgeRatio", "RadiationRatio")]
                      for h in VEL])
        print(STAGES[stage], "angle ranges", *np.round(np.ptp(np.degrees(np.arctan(d)), axis=0), 3))
    report_predictions(data, modes, STAGES, COMPARE, baseline=4)


def report_energy(data, modes, stages):
    assert len(modes) == len(VEL)*len(SOLVERS)*(len(stages)-1)
    assert {(int(r["Held"]), r["Solver"], int(r["Stage"])) for r in modes} == set(
        product(VEL, SOLVERS, range(1, len(stages))))
    print(len(data), "strikes. Maximum total and common residual, maximum contact gain (J)")
    print(max(abs(r["Stored"]+r["WireLoss"]+r["BridgeLoss"]-r["Work"]) for r in data.values()),
          max(abs(r["Sent"]-r["Returned"]-r["Dissipated"]-r["FinalStorage"]) for r in data.values()),
          max(r["Rebound"]+r["Work"]-r["Input"] for r in data.values()))


def report_predictions(data, modes, stages, compare, baseline):
    print("whole-note mean by stage", *np.round([mean(map(whole, held_rows(data, s, VEL, KEYS)))
                                                 for s in range(len(stages))], 6))
    print("whole, change %, improvements, shape, absolute errors (main Hz, main decay, D7 level, decay), mean D7 level and reference")
    for name, dyn, keys, solvers in (
            ("all", VEL, KEYS, SOLVERS), ("direct", VEL, [98], SOLVERS),
            ("neighbors mf ff", (80, 127), OTHERS, SOLVERS),
            *((s, VEL, KEYS, [s]) for s in SOLVERS),
            *((f"{v} {label}", [v], keys, SOLVERS) for v in VEL
              for label, keys in (("all", KEYS), ("direct", [98]), ("neighbors", OTHERS)))):
        ref = held_rows(data, baseline, dyn, keys, solvers)
        print(name, len(ref))
        for stage in compare:
            rows = held_rows(data, stage, dyn, keys, solvers)
            err = mean(map(whole, rows))
            print(stages[stage], *np.round([err, 100*(err/mean(map(whole, ref))-1)], 6),
                  sum(whole(a) < whole(b) for a, b in zip(rows, ref)),
                  *np.round([mean(r["Shape"] for r in rows)]+[
                      mean(abs(r[f]-r["Src"+f]) for r in rows)
                      for f in ("MainHz", "MainDecay", "Level", "Decay")]+[
                      mean(r[f] for r in rows) for f in ("Level", "SrcLevel")], 5))
    print("held, solver, stage, span Hz, max shift Hz, total and recorded tail 3 and sixth/first")
    for m in modes:
        assert all(np.isfinite(float(x)) for k, x in m.items() if k != "Solver" and x != "")
        v, solver, stage = int(m["Held"]), m["Solver"], int(m["Stage"])
        order = int(m["Order"])
        assert order == data[v, 98, v, solver, stage]["Wires"]*min(stage, 2)
        if stage not in compare or v == 32:
            continue
        hz = [float(m[f"Hz{i+1}"]) for i in range(order)]
        print(v, solver, stages[stage], *np.round([max(hz)-min(hz)]+[
            float(m[f]) for f in ("MaxShiftHz", "ModelTail3", "ModelSixth",
                                  "RecordingTail3", "RecordingSixth")], 6))


if __name__ == "__main__":
    run_analysis(__doc__, "d7-unison", IDS, validate, summarize, partial(audit, stages=STAGES))
