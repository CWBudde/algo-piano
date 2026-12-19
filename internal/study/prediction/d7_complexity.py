"""Does fitting the rank-three residual recover the weaker D7 components?"""
import base64
import csv
import json
from itertools import product
from statistics import mean

import numpy as np

from d7_bridge import KEYS, OTHERS, ROOT, SOLVERS, VEL, residue
from d7_modes import CENTER, baseband, stack, treble_audio, treble_start
from d7_direction import STAGES as BASE, validate as direction
from d7_joint import training
from d7_reactive import whole
from d7_refit import held_rows, run_analysis
from d7_tension import objective

STAGES = (*BASE, "coupling+tail", "radiation+tail", "both+tail")
IDS = range(len(STAGES))
COMPARE = range(4, 10)
WEIGHT = .125


def audit(folder, iowa, stages=STAGES):
    # Independently check Go's real symmetric eigensolve with a complex
    # SVD of the actual training signals before discarding the waveforms.
    targets, groups, reported = {}, {}, {}
    for v in (80, 127):
        band = {}
        for k in OTHERS:
            x = treble_audio(iowa/f"Piano.{VEL[v]}.{KEYS[k]}.aiff", filtered=True)
            band[k] = baseband(x[treble_start(x):].mean(axis=1, keepdims=True), CENTER)
        targets[v] = residue(stack(band, OTHERS), 3)
    with (folder/"runs.jsonl").open() as f:
        for line in f:
            r = json.loads(line)
            h, k, v, s = r["Held"], r["Key"], r["Velocity"], r["Stage"]
            if v in (32, h) or k == 98 or s < 3:
                continue
            idx = h, v, r["Solver"], s
            y = np.frombuffer(base64.b64decode(r["Data"], validate=True), "<f8")[:48000]
            groups.setdefault(idx, {})[k] = baseband(y[:, None], CENTER)
            reported[idx] = r["TrainTail3"]
            assert abs(targets[v]-r["TargetTail3"]) < 1e-9
    assert len(groups) == 4*len(SOLVERS)*(len(stages)-3)
    error = max(abs(residue(stack(g, OTHERS), 3)-reported[i]) for i, g in groups.items())
    print("NumPy training targets", targets, "groups", len(groups), "max model difference", error)
    assert error < 1e-9


def score(data, h, stage):
    return objective(data, h, stage)+training(data, h, stage, "TailCost")


def check_tail(data, idx, r):
    h, k, v, solver, stage = idx
    if stage < 3 or v in (32, h) or k == 98:
        assert r["TrainTail3"] == r["TargetTail3"] == r["TailCost"] == 0
        return
    model, target = r["TrainTail3"], r["TargetTail3"]
    assert 0 < target < 1 and 0 <= model <= 1
    assert target == data[h, OTHERS[0], v, "modal", 3]["TargetTail3"]
    assert model == data[h, OTHERS[0], v, solver, stage]["TrainTail3"]
    eligible = len(OTHERS)*(2 if h == 32 else 1)
    expected = WEIGHT * 2*len(KEYS)/eligible * abs(model-target)
    assert abs(r["TailCost"]-expected) < 1e-12


def validate(rows):
    data = direction(rows, IDS)
    with (ROOT/"d7-direction.csv").open() as f:
        previous = direction(csv.DictReader(f))
    for idx, r in data.items():
        h, k, v, solver, stage = idx
        if stage < 7:
            for field, value in previous[idx].items():
                assert abs(r[field]-value) <= 1e-12*max(1, abs(value)), (idx, field)
        if stage == 7:
            assert r["RadiationRatio"] == r["Ratio"]
        if stage == 8:
            assert r["BridgeRatio"] == r["Ratio"]
        check_tail(data, idx, r)
    for h in VEL:
        for stage in (4, 5, 6):
            assert objective(data, h, stage) <= objective(data, h, stage+3)+1e-12
            assert score(data, h, stage+3) <= score(data, h, stage)+1e-12
        assert max(score(data, h, s) for s in (7, 8)) <= score(data, h, 3)+1e-12
        assert score(data, h, 9) <= min(score(data, h, s) for s in (7, 8))+1e-12
    return data


def summarize(data, modes):
    assert len(modes) == len(VEL)*len(SOLVERS)*(len(STAGES)-1)
    assert {(int(r["Held"]), r["Solver"], int(r["Stage"])) for r in modes} == set(
        product(VEL, SOLVERS, IDS[1:]))
    print(len(data), "strikes. Maximum total and common residual, maximum contact gain (J)")
    print(max(abs(r["Stored"]+r["WireLoss"]+r["BridgeLoss"]-r["Work"]) for r in data.values()),
          max(abs(r["Sent"]-r["Returned"]-r["Dissipated"]-r["FinalStorage"]) for r in data.values()),
          max(r["Rebound"]+r["Work"]-r["Input"] for r in data.values()))
    print("stage, ratios by pp/mf/ff holdout, ranges of projection angles (degrees)")
    for stage in COMPARE:
        d = np.array([[data[h, 98, h, "modal", stage][f] for f in ("BridgeRatio", "RadiationRatio")]
                      for h in VEL])
        print(STAGES[stage], d.tolist(), *np.round(np.ptp(np.degrees(np.arctan(d)), axis=0), 3))
    print("held, stage, old objective, tail MAE, new objective, held whole-note error")
    for h, stage in product(VEL, COMPARE):
        print(h, STAGES[stage], *np.round([objective(data, h, stage),
              training(data, h, stage, "TailCost")/WEIGHT, score(data, h, stage),
              mean(map(whole, held_rows(data, stage, [h], KEYS)))], 6))
    print("mean whole-note error", *STAGES)
    print(*np.round([mean(map(whole, held_rows(data, s, VEL, KEYS))) for s in IDS], 6))
    print("stage, whole, change %, improved, tied, shape, absolute errors (main Hz, main decay, D7 level, decay)")
    for name, dyn, keys, solvers in (
            ("all", VEL, KEYS, SOLVERS), ("direct", VEL, [98], SOLVERS),
            ("neighbors mf ff", (80, 127), OTHERS, SOLVERS),
            *((s, VEL, KEYS, [s]) for s in SOLVERS)):
        print(name)
        for stage in COMPARE:
            rows = held_rows(data, stage, dyn, keys, solvers)
            ref = held_rows(data, stage-3 if stage >= 7 else stage, dyn, keys, solvers)
            err = mean(map(whole, rows))
            print(STAGES[stage], *np.round([err, 100*(err/mean(map(whole, ref))-1)], 6),
                  sum(whole(a) < whole(b) for a, b in zip(rows, ref)),
                  sum(whole(a) == whole(b) for a, b in zip(rows, ref)),
                  *np.round([mean(r["Shape"] for r in rows)]+[
                      mean(abs(r[f]-r["Src"+f]) for r in rows)
                      for f in ("MainHz", "MainDecay", "Level", "Decay")], 5))
    print("held, solver, stage, span Hz, max shift Hz, total and recorded tail 3 and sixth/first")
    for m in modes:
        assert all(np.isfinite(float(x)) for k, x in m.items() if k != "Solver" and x != "")
        v, solver, stage = int(m["Held"]), m["Solver"], int(m["Stage"])
        order = int(m["Order"])
        assert order == data[v, 98, v, solver, stage]["Wires"]*min(stage, 2)
        if stage < 4 or v == 32:
            continue
        hz = [float(m[f"Hz{i+1}"]) for i in range(order)]
        print(v, solver, STAGES[stage], *np.round([max(hz)-min(hz)]+[
            float(m[f]) for f in ("MaxShiftHz", "ModelTail3", "ModelSixth",
                                  "RecordingTail3", "RecordingSixth")], 6))


if __name__ == "__main__":
    run_analysis(__doc__, "d7-complexity", IDS, validate, summarize, audit)
