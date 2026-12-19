"""Compare the archived, refitted single and two-mode D7 bridges."""
import csv
from functools import partial
from itertools import product
from statistics import mean

import numpy as np

from d7_bridge import KEYS, OTHERS, ROOT, SOLVERS, VEL, check
from d7_complexity import audit, check_tail, score
from d7_energy import read_id
from d7_joint import TERMS, training
from d7_unison import report_energy, report_predictions
from d7_refit import check_strike, held_rows, run_analysis

STAGES = ("isolated", "joint", "polar", "archived", "single", "pair")
IDS = range(len(STAGES))
COMPARE = (3, 4, 5)
PARAMS = ("Mass", "Frequency", "Q", "Mass2", "Frequency2", "Q2")
FROZEN = ("AxisCents", "BridgeRatio", "RadiationRatio", "Ratio", "StringHz", "StringLoss",
          "ShiftCents", "DampingScale", "Hz", "Loss", "Tension1", "Tension2", "Tension3",
          "Wire1", "Wire2", "Wire3")


def previous():
    with (ROOT/"d7-unison.csv").open() as f:
        control = {(*read_id(r), int(r["Stage"])): r for r in csv.DictReader(f)}
    with (ROOT/"d7-energy.csv").open() as f:
        energy = {read_id(r): r for r in csv.DictReader(f)}
    return control, energy


def validate(rows):
    data = check(rows, IDS, "Stage", full=True)
    control, energy = previous()
    for idx, r in data.items():
        h, k, v, solver, stage = idx
        check_strike(data, idx, r)
        check_tail(data, idx, r)
        if stage <= 3:
            old = control[h, k, v, solver, 5 if stage == 3 else stage]
            for f, val in old.items():
                if f not in ("Solver", "Stage"):
                    assert abs(r[f]-float(val)) <= 1e-12*max(1, abs(float(val))), (idx, f)
        if stage < 5:
            assert all(r[f] == 0 for f in ("Mass2", "Frequency2", "Q2", "Loss2", "Storage2"))
        else:
            assert .04 <= r["Mass2"] <= 2.56 and 1800 <= r["Frequency2"] <= 3000
            assert 12 <= r["Q2"] <= 600
            assert 0 < r["Loss2"] < r["Dissipated"]
            assert 0 <= r["Storage2"] <= r["FinalStorage"]
        if stage < 3 or k == 98:
            assert r["BandDrive"] == r["BandWork"] == 0
        else:
            assert r["BandDrive"] > 0 and r["BandWork"] > 0
            if stage == 3:
                ref = energy[h, k, v, solver]
                for f in ("BandDrive", "BandWork"):
                    assert abs(r[f]/float(ref[f])-1) < 1e-8, (idx, f)
        if stage < 3:
            continue
        assert .04 <= r["Mass"] <= 2.56 and 1800 <= r["Frequency"] <= 3000 and 12 <= r["Q"] <= 600
        for f in PARAMS:
            assert r[f] == data[h, 98, h, "modal", stage][f]
        for f in FROZEN:
            assert r[f] == data[h, k, v, solver, 3][f]
        assert all(r[f] >= 0 for f in (*TERMS, "ShapeCost"))
        assert abs(sum(r[f] for f in TERMS)-r["JointCost"]) < 1e-12
        assert (r["JointCost"] > 0) == (v != h)
        if v == h or (v == 32 and k != 98):
            assert r["ShapeCost"] == 0
        if k == 98 or v == 32 or v == h:
            assert r["RemoteLevel"] == r["RemoteDecay"] == 0
    for h in VEL:
        assert score(data, h, 4) <= score(data, h, 3)+1e-12
    return data


def summarize(data, modes):
    report_energy(data, modes, STAGES)
    print("held, stage, M1 f1 Q1 M2 f2 Q2, train, spectral, remote level, decay, shape, complexity, percent work dissipated (both, second)")
    for h, stage in product(VEL, COMPARE):
        r = data[h, 98, h, "modal", stage]
        rows = held_rows(data, stage, [h], KEYS)
        print(h, STAGES[stage], *np.round([r[f] for f in PARAMS]+[score(data, h, stage)]+[
            training(data, h, stage, f) for f in ("Spectral", "RemoteLevel", "RemoteDecay", "ShapeCost", "TailCost")]+[
            100*mean(x[f]/x["Work"] for x in rows) for f in ("Dissipated", "Loss2")], 6))
    print("held, stage, mean band drive and work relative to hammer work in dB")
    for h, stage in product(VEL, COMPARE):
        rows = held_rows(data, stage, [h], OTHERS)
        print(h, STAGES[stage], *np.round([mean(10*np.log10(x[f]/x["Work"]) for x in rows)
                                           for f in ("BandDrive", "BandWork")], 5))
    report_predictions(data, modes, STAGES, COMPARE, baseline=4)


if __name__ == "__main__":
    run_analysis(__doc__, "d7-pair", IDS, validate, summarize, partial(audit, stages=STAGES))
