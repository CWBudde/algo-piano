"""Audit the shared reactive bridge and compare held dynamics with resistive coupling."""
import argparse
import csv
from itertools import product
from pathlib import Path
from statistics import mean, median

import numpy as np

from d7_bridge import (KEYS, OTHERS, RATES, ROOT, SOLVERS, VEL, check,
                       receiver_modes, recordings, reduce_stream, write)

GRID = [(0, 0, 0), *product((1800, 2200, 2400, 2600, 3000), (.04, .16, .64, 2.56), (12, 120, 600))]
TRIALS = range(len(GRID))


def audit(data, baseline):
    for idx, r in data.items():
        trial = int(idx[-1])
        assert r["Coupling"] == 0
        assert (r["Frequency"], r["Mass"], r["Q"]) == GRID[trial]
        assert 0 <= r["FinalStorage"] <= r["PeakStorage"] <= r["Input"]
        assert r["FinalStorage"] <= r["Stored"]
        assert 0 <= r["Dissipated"] <= r["BridgeLoss"]
        assert 0 <= r["Returned"] <= r["Sent"]
        assert abs(r["Sent"]-r["Returned"]-r["FinalStorage"]-r["Dissipated"]) < 1e-10
        if trial:
            assert min(r["Returned"], r["PeakStorage"], r["Dissipated"]) > 0
        else:
            assert r["Sent"] == r["PeakStorage"] == 0
            # Every field of the old control, including calibration and
            # both normalized spectral losses, must agree.
            for field, value in baseline[idx].items():
                assert abs(r[field]-value) <= 1e-12*max(1, abs(value)), (idx, field, r[field], value)


def cost(r, joint):
    error = abs(r["Level"]-r["SrcLevel"])
    if joint:
        error += abs(r["Decay"]-r["SrcDecay"]) + abs(r["MainChange"])
    return error


def select(data, candidates, held, joint):
    scores = {c: [] for c in candidates}
    for (h, k, v, _, c), row in data.items():
        if h == held and k != 98 and v != held and v in (80, 127):
            scores[c].append(cost(row, joint))
    return min(candidates, key=lambda c: mean(scores[c]))


def held_rows(data, choices, dynamics, keys=OTHERS, solvers=SOLVERS):
    return [data[v, k, v, s, choices[v]] for v, k, s in product(dynamics, keys, solvers)]


def whole(r):
    return (r["Mono"]+r["Power"])/2


def report(rows):
    def mae(name):
        return mean(abs(r[name]-r["Src"+name]) for r in rows)

    values = dict(level=mean(r["Level"] for r in rows), levelMAE=mae("Level"),
                  decay=mean(r["Decay"] for r in rows), decayMAE=mae("Decay"),
                  main=mean(r["MainChange"] for r in rows),
                  fixed=mean(r["MainChange"]+r["Level"] for r in rows),
                  shape=mean(r["Shape"] for r in rows),
                  bridge=mean(r["BridgeLoss"]/r["Work"] for r in rows),
                  receiver=median(r["ReceiverEnergy"]/r["Work"] for r in rows),
                  whole=mean(map(whole, rows)))
    if "MainDecay" in rows[0]:
        values.update(mainDecay=mean(r["MainDecay"] for r in rows), mainDecayMAE=mae("MainDecay"),
                      mainHzMAE=mae("MainHz"),
                      peak=mean(r["PeakStorage"]/r["Work"] for r in rows),
                      damping=mean(r["Dissipated"]/r["Work"] for r in rows))
        if rows[0]["Sent"]:
            values["returned"] = mean(r["Returned"]/r["Sent"] for r in rows)
    print(" ".join(f"{k}={v:.6f}" for k, v in values.items()))


def summarize(reactive, modes, resistive):
    audit(reactive, resistive)
    assert len(modes) == len(VEL)*len(SOLVERS)*(len(TRIALS)-1)
    assert {(int(m["Held"]), m["Solver"], int(m["Trial"])) for m in modes} == set(
        product(VEL, SOLVERS, TRIALS[1:]))
    for m in modes:
        assert all(np.isfinite(float(x)) for k, x in m.items() if k != "Solver" and x != "")
    print(len(reactive), "strikes. Maximum total and common residual, maximum contact gain (J)")
    print(max(abs(r["Stored"]+r["WireLoss"]+r["BridgeLoss"]-r["Work"]) for r in reactive.values()),
          max(abs(r["Sent"]-r["Returned"]-r["Dissipated"]-r["FinalStorage"]) for r in reactive.values()),
          max(r["Rebound"]+r["Work"]-r["Input"] for r in reactive.values()))
    off = dict.fromkeys(VEL, 0)
    for v in VEL:
        rows = held_rows(reactive, off, [v])
        print("recorded", v, "level, decay, main decay", *(mean(r[k] for r in rows) for k in
                                                          ("SrcLevel", "SrcDecay", "SrcMainDecay")))
    conditions = [("off", reactive, off)]
    for joint in (False, True):
        for name, data, grid in (("resistive", resistive, RATES), ("reactive", reactive, TRIALS)):
            picks = {v: select(data, grid, v, joint) for v in VEL}
            conditions.append((name+(" joint" if joint else " level"), data, picks))
    for label, data, picks in conditions:
        print(label, picks)
        for v in VEL:
            print(v, GRID[picks[v]] if data is reactive else picks[v], end=" ")
            report(held_rows(data, picks, [v]))
        print("mf+ff", end=" ")
        report(held_rows(data, picks, (80, 127)))
        for dynamics, keys in (((80, 127), OTHERS), ((80, 127), (98,)), (VEL, KEYS)):
            rows = held_rows(data, picks, dynamics, keys)
            ref = held_rows(data, off, dynamics, keys)
            print(tuple(dynamics), tuple(keys), "whole, change %, improved, total",
                  mean(map(whole, rows)), 100*(mean(map(whole, rows))/mean(map(whole, ref))-1),
                  sum(whole(r) < whole(b) for r, b in zip(rows, ref)), len(rows))
        if label == "reactive joint":
            for s in SOLVERS:
                print(s, "mf+ff", end=" ")
                report(held_rows(data, picks, (80, 127), solvers=[s]))
            for row in modes:
                if int(row["Trial"]) == picks[int(row["Held"])]:
                    print(row)

    # Inspect the tradeoff across the grid. Never use held scores to
    # choose a bridge for prediction.
    baseline = mean(map(whole, held_rows(reactive, off, (80, 127))))
    print("Fixed settings improving mf+ff neighbors in hindsight (trial, Hz/kg/Q, whole, level MAE)")
    for trial in TRIALS[1:]:
        rows = held_rows(reactive, dict.fromkeys(VEL, trial), (80, 127))
        score = mean(map(whole, rows))
        if score < baseline:
            print(trial, GRID[trial], score, mean(cost(r, False) for r in rows))


def measure(folder, iowa):
    rows, traces = [], {}
    refs, recorded = recordings(iowa, main_decay=True)
    for r, trace in reduce_stream(folder, refs, "Trial"):
        rows.append(r)
        if trace is not None:
            traces[r["Held"], r["Key"], r["Velocity"], r["Solver"], r["Trial"]] = trace
    data = check(rows, TRIALS, "Trial")
    modes = receiver_modes(data, traces, recorded, TRIALS, "Trial")
    write(folder/"d7-reactive-modes.csv", modes)
    write(folder/"d7-reactive.csv", sorted(rows, key=lambda x: (
        x["Held"], x["Key"], x["Velocity"], x["Solver"], x["Trial"])))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--work", type=Path, help="directory with runs.jsonl and log")
    parser.add_argument("--iowa", type=Path, help="Iowa stereo AIFFs")
    args = parser.parse_args()
    folder = args.work or ROOT
    if args.work:
        if not args.iowa:
            parser.error("--work needs --iowa")
        measure(folder, args.iowa)
    with (ROOT/"d7-bridge.csv").open() as f:
        resistive = check(csv.DictReader(f))
    with (folder/"d7-reactive.csv").open() as f, (folder/"d7-reactive-modes.csv").open() as g:
        summarize(check(csv.DictReader(f), TRIALS, "Trial"), list(csv.DictReader(g)), resistive)


if __name__ == "__main__":
    main()
