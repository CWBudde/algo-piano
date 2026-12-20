"""Measure spatial and uniform bridge coupling on the same held strikes."""
import csv
from functools import partial
from itertools import product
from statistics import mean

import numpy as np

from d7_bridge import KEYS, OTHERS, ROOT, VEL, check
from d7_complexity import audit, check_tail, score
from d7_joint import TERMS, training
from d7_pair import FROZEN, PARAMS, IDS as PAIR_IDS
from d7_reactive import whole
from d7_refit import check_strike, held_rows, run_analysis
from d7_unison import report_energy, report_predictions

STAGES = ("isolated", "joint", "polar", "pair", "spatial")
IDS = range(len(STAGES))
COMPARE = (3, 4)
SHAPES = ("Slope1", "Curve1", "Slope2", "Curve2")


def check_spatial_cost(idx, r):
    h, k, v, _, _ = idx
    assert 0 < r["Loss2"] < r["Dissipated"]
    assert 0 <= r["Storage2"] <= r["FinalStorage"]
    if k == 98:
        assert r["BandDrive"] == r["BandWork"] == 0
    else:
        assert r["BandDrive"] > 0 and r["BandWork"] > 0
    assert all(r[f] >= 0 for f in (*TERMS, "ShapeCost"))
    assert abs(sum(r[f] for f in TERMS)-r["JointCost"]) < 1e-12
    assert (r["JointCost"] > 0) == (v != h)
    if v == h or (v == 32 and k != 98):
        assert r["ShapeCost"] == 0
    if k == 98 or v in (32, h):
        assert r["RemoteLevel"] == r["RemoteDecay"] == 0


def validate(rows):
    data = check(rows, IDS, "Stage", full=True)
    with (ROOT/"d7-pair.csv").open() as f:
        previous = check(csv.DictReader(f), PAIR_IDS, "Stage", full=True)
    for idx, r in data.items():
        h, k, v, solver, stage = idx
        check_strike(data, idx, r)
        check_tail(data, idx, r)
        if stage < 4:
            assert all(r[f] == 0 for f in SHAPES)
            old = previous[h, k, v, solver, 5 if stage == 3 else stage]
            for f, val in old.items():
                if f != "Stage":
                    assert abs(r[f]-val) <= 1e-12*max(1, abs(val)), (idx, f)
            continue
        base = data[h, k, v, solver, 3]
        for f in (*PARAMS, *FROZEN, "Trial"):
            assert r[f] == base[f], (idx, f)
        for f in SHAPES:
            assert r[f] == data[h, 98, h, "modal", stage][f]
            assert abs(r[f]) <= 1.875 and (8*r[f]).is_integer()
        check_spatial_cost(idx, r)
    for h in VEL:
        assert score(data, h, 4) <= score(data, h, 3)+1e-12
    return data


def summarize(data, modes, stages=STAGES, compare=COMPARE, baseline=3):
    report_energy(data, modes, stages)
    print("held, stage, slopes and curves, training cost, spectral, remote level, decay, shape, complexity")
    for h, stage in product(VEL, compare):
        r = data[h, 98, h, "modal", stage]
        print(h, stages[stage], *np.round([r[f] for f in SHAPES]+[score(data, h, stage)]+[
            training(data, h, stage, f) for f in ("Spectral", "RemoteLevel", "RemoteDecay", "ShapeCost", "TailCost")], 6))
    print("held, stage, mean D7 band drive and net work relative to hammer work in dB")
    for h, stage in product((80, 127), compare):
        rows = held_rows(data, stage, [h], OTHERS)
        print(h, stages[stage], *np.round([mean(10*np.log10(x[f]/x["Work"]) for x in rows)
                                           for f in ("BandDrive", "BandWork")], 5))
    print("held, key, stage, whole, main pitch MAE Hz, main decay MAE dB, D7 signed level error dB")
    for h, k, stage in product((80, 127), OTHERS, compare):
        rows = held_rows(data, stage, [h], [k])
        print(h, KEYS[k], stages[stage], *np.round([mean(map(whole, rows)),
              mean(abs(r["MainHz"]-r["SrcMainHz"]) for r in rows),
              mean(abs(r["MainDecay"]-r["SrcMainDecay"]) for r in rows),
              mean(r["Level"]-r["SrcLevel"] for r in rows)], 5))
    print("soft F7, whole, second mode dissipation as % of work, pitch MAE and main decay")
    for stage in compare:
        rows = held_rows(data, stage, [32], [101])
        print(stages[stage], *np.round([mean(map(whole, rows)),
              mean(100*r["Loss2"]/r["Work"] for r in rows),
              mean(abs(r["MainHz"]-r["SrcMainHz"]) for r in rows),
              mean(r["MainDecay"] for r in rows), rows[0]["SrcMainDecay"]], 6))
    report_predictions(data, modes, stages, compare, baseline=baseline)


if __name__ == "__main__":
    run_analysis(__doc__, "d7-spatial", IDS, validate, summarize, partial(audit, stages=STAGES))
