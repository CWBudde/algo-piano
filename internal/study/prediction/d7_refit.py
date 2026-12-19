"""Check the coupled string recalibration against the frozen D7 experiment."""
import argparse
import csv
from itertools import product
from pathlib import Path
from statistics import mean

import numpy as np

from d7_bridge import (KEYS, OTHERS, ROOT, SOLVERS, VEL, check, receiver_modes,
                       recordings, reduce_stream, write)
from d7_reactive import GRID, TRIALS, report, select, whole

STAGES = ("isolated", "frozen", "refit")
IDS = range(len(STAGES))


def check_strike(data, idx, r):
    h, k, v, solver, stage = idx
    assert r["Coupling"] == 0
    assert 0 <= r["FinalStorage"] <= r["PeakStorage"] <= r["Input"]
    assert r["FinalStorage"] <= r["Stored"] and 0 <= r["Dissipated"] <= r["BridgeLoss"]
    assert 0 <= r["Returned"] <= r["Sent"]
    assert abs(r["Sent"]-r["Returned"]-r["Dissipated"]-r["FinalStorage"]) < 1e-10
    assert (r["TrainCost"] > 0) == (v != h)
    ref = data[h, k, v, solver, 0]
    for field in ("HammerKg", "UnisonKg", "Input", "Strength", "Cents", "Wires"):
        assert r[field] == ref[field]
    assert abs(r["ShiftCents"]) <= 16 and .125 <= r["DampingScale"] <= 1.5
    assert abs(1200*np.log2(r["StringHz"]/ref["StringHz"])-r["ShiftCents"]) < 1e-9
    assert r["StringLoss"] > 0
    for field in ("StringHz", "StringLoss", "ShiftCents", "DampingScale"):
        assert r[field] == data[h, k, h, "modal", stage][field]


def validate(rows):
    data = check(rows, IDS, "Stage", full=True)
    with (ROOT/"d7-reactive.csv").open() as f:
        previous = check(csv.DictReader(f), TRIALS, "Trial")
    choices = {h: select(previous, TRIALS, h, True) for h in VEL}
    controls = 0
    for (h, k, v, solver, stage), r in data.items():
        trial = choices[h] if stage else 0
        assert r["Trial"] == trial and (r["Frequency"], r["Mass"], r["Q"]) == GRID[trial]
        check_strike(data, (h, k, v, solver, stage), r)
        if stage != 2:
            assert r["ShiftCents"] == 0 and r["DampingScale"] == 1
            old = previous.get((h, k, v, solver, trial))
            if old is not None:
                for field, value in old.items():
                    assert abs(r[field]-value) <= 1e-12*max(1, abs(value)), (h, k, v, solver, stage, field)
                controls += 1
    assert controls == 180
    for held in VEL:
        assert training(data, held, 2) <= training(data, held, 1)+1e-12
    return data


def training(data, held, stage):
    return mean(r["TrainCost"] for (h, _, v, _, s), r in data.items()
                if h == held and v != held and s == stage)


def held_rows(data, stage, dynamics, keys, solvers=SOLVERS):
    return [data[v, k, v, solver, stage] for v, k, solver in product(dynamics, keys, solvers)]


def summarize(data, modes):
    assert len(modes) == 12
    assert {(int(r["Held"]), r["Solver"], int(r["Stage"])) for r in modes} == set(
        product(VEL, SOLVERS, IDS[1:]))
    for r in modes:
        assert all(np.isfinite(float(x)) for k, x in r.items() if k != "Solver" and x != "")
    print(len(data), "strikes. Maximum total and common residual, maximum contact gain (J)")
    print(max(abs(r["Stored"]+r["WireLoss"]+r["BridgeLoss"]-r["Work"]) for r in data.values()),
          max(abs(r["Sent"]-r["Returned"]-r["Dissipated"]-r["FinalStorage"]) for r in data.values()),
          max(r["Rebound"]+r["Work"]-r["Input"] for r in data.values()))
    for v in VEL:
        print("held", v, "mean training objective", *(training(data, v, stage) for stage in IDS))
        print("key cents damping, held whole error and main Hz for each stage")
        for k in KEYS:
            r = data[v, k, v, "modal", 2]
            groups = [held_rows(data, stage, [v], [k]) for stage in IDS]
            print(KEYS[k], r["ShiftCents"], r["DampingScale"],
                  *np.round([mean(map(whole, g)) for g in groups], 5), "Hz", r["SrcMainHz"],
                  *np.round([mean(x["MainHz"] for x in g) for g in groups], 2))
    for label, dyn, keys in (("pp", [32], OTHERS), ("mf", [80], OTHERS), ("ff", [127], OTHERS),
                             ("mf+ff", (80, 127), OTHERS), ("direct mf+ff", (80, 127), [98]),
                             ("direct all", VEL, [98]), ("all", VEL, KEYS)):
        groups = [held_rows(data, stage, dyn, keys) for stage in IDS]
        print(label)
        for stage, group in zip(STAGES, groups):
            print(stage, end=" ")
            report(group)
        for stage, ref in zip(STAGES, groups[:2]):
            print("refit vs", stage, "change %, improved / total",
                  100*(mean(map(whole, groups[2]))/mean(map(whole, ref))-1),
                  sum(whole(a) < whole(b) for a, b in zip(groups[2], ref)), "/", len(ref))
    # Break down the residual without dropping any key from the scores.
    def gap(dynamics, keys):
        return sum(whole(data[v, k, v, s, 2])-whole(data[v, k, v, s, 0])
                   for v, k, s in product(dynamics, keys, SOLVERS))

    print("soft share of overall gap", gap([32], KEYS)/gap(VEL, KEYS))
    print("ff Db7 share of mf+ff neighbor gap", gap([127], [97])/gap((80, 127), OTHERS))
    for stage in IDS:
        rows = held_rows(data, stage, [127], [97])
        print("ff Db7", STAGES[stage], "main decay recorded/model, bridge and shared loss/work",
              rows[0]["SrcMainDecay"], mean(r["MainDecay"] for r in rows),
              mean(r["BridgeLoss"]/r["Work"] for r in rows), mean(r["Dissipated"]/r["Work"] for r in rows))
    for solver in SOLVERS:
        for keys, dynamics in ((OTHERS, (80, 127)), (KEYS, VEL)):
            print(solver, tuple(dynamics), "whole",
                  *(mean(map(whole, held_rows(data, s, dynamics, keys, [solver]))) for s in IDS))
    for r in modes:
        if int(r["Stage"]) == 2:
            print("receiver", r["Held"], r["Solver"], r["TotalResidual"], r["RecordedMonoResidual"])


def measure(folder, iowa, stem, ids, validator):
    refs, recorded = recordings(iowa, main_decay=True)
    rows, traces = [], {}
    for r, trace in reduce_stream(folder, refs, "Stage"):
        rows.append(r)
        if trace is not None:
            traces[r["Held"], r["Key"], r["Velocity"], r["Solver"], r["Stage"]] = trace
    data = validator(rows)
    modes = receiver_modes(data, traces, recorded, ids, "Stage")
    write(folder/f"{stem}-modes.csv", modes)
    write(folder/f"{stem}.csv", sorted(rows, key=lambda x: (
        x["Held"], x["Key"], x["Velocity"], x["Solver"], x["Stage"])))


def run_analysis(description, stem, ids, validator, summary, audit=None):
    parser = argparse.ArgumentParser(description=description)
    parser.add_argument("--work", type=Path, help="directory with runs.jsonl and log")
    parser.add_argument("--iowa", type=Path, help="Iowa stereo AIFFs")
    args = parser.parse_args()
    folder = args.work or ROOT
    if args.work:
        if not args.iowa:
            parser.error("--work needs --iowa")
        if audit is not None:
            audit(folder, args.iowa)
        measure(folder, args.iowa, stem, ids, validator)
    with (folder/f"{stem}.csv").open() as f, (folder/f"{stem}-modes.csv").open() as g:
        summary(validator(csv.DictReader(f)), list(csv.DictReader(g)))


if __name__ == "__main__":
    run_analysis(__doc__, "d7-refit", IDS, validate, summarize)
