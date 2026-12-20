"""Profile resonance placement with fixed mechanics and a training decay constraint."""
import argparse
import csv
from itertools import product
from pathlib import Path
from statistics import mean

import numpy as np

from d7_bridge import KEYS, OTHERS, ROOT, SOLVERS, VEL, check, recordings, reduce_stream, write
from d7_complexity import check_tail
from d7_joint import training
from d7_level import check_terms, validate as level_data
from d7_pair import FROZEN
from d7_reactive import whole
from d7_refit import check_strike, held_rows
from d7_spatial import SHAPES, check_spatial_cost

STAGES = (6, 7)
POINTS = sorted(set(range(1800, 3001, 100)) | set(range(2300, 2451, 25)))
FIELDS = ("Frequency", "Frequency2", "Transfer", "Ratio", "Decay", "Peak", "Spectral")


def pair(row):
    return row["Frequency"], row["Frequency2"]


def select(rows):
    return min((r for r in rows if r["Decay"] <= rows[0]["Decay"]), key=lambda r: r["Transfer"])


def check_grid(rows, seed):
    """Reconstruct the refinement centers and deterministic search order."""
    seen = set()
    for step in (None, 25, 6.25):
        if step is None:
            axes = [[f, *POINTS] for f in seed]
        else:
            center = pair(select(rows[:len(seen)]))
            axes = [[f+i*step for i in range(-2, 3)] for f in center]
        for point in product(*axes):
            if point in seen or min(point) < 1800 or max(point) > 3000:
                continue
            assert len(seen) < len(rows) and pair(rows[len(seen)]) == point
            seen.add(point)
    assert len(rows) == len(seen)


def validate_profile(profile, data):
    groups = {h: [] for h in VEL}
    for r in profile:
        rows = groups[int(r["Held"])]
        assert int(r["Index"]) == len(rows)
        row = {f: float(r[f]) for f in FIELDS}
        assert all(np.isfinite(x) and x >= 0 for x in row.values())
        rows.append(row)
    for h, rows in groups.items():
        check_grid(rows, pair(data[h, 98, h, "modal", 6]))
        for stage, r in zip(STAGES, (rows[0], select(rows))):
            assert pair(r) == pair(data[h, 98, h, "modal", stage])
            # Reconstruct the training summaries from the separate replay
            # of the old and selected pair. No held strike enters these means.
            for field, term, weight in (("Transfer", "FixedLevelCost", .012),
                                        ("Ratio", "RemoteLevel", .012),
                                        ("Decay", "Sustain", .02),
                                        ("Peak", "PeakChange", .005),
                                        ("Spectral", "Spectral", 1)):
                assert abs(r[field]-training(data, h, stage, term)/weight) < 1e-10, (h, stage, field)
    return groups


def validate(rows, profile, archived):
    data = {**archived, **check(rows, (7,), "Stage", full=True)}
    for h, k, v, solver in product(VEL, KEYS, VEL, SOLVERS):
        idx = h, k, v, solver, 7
        r = data[idx]
        ref = data[h, k, v, solver, 6]
        check_strike(data, idx, r)
        check_terms(idx, r)
        check_tail(data, idx, r)
        check_spatial_cost(idx, r)
        for f in (*FROZEN, *SHAPES, "Mass", "Mass2", "Q", "Q2"):
            assert r[f] == ref[f], (idx, f)
        for f in ref:
            if f.startswith("Src"):
                assert abs(r[f]-ref[f]) < 1e-10
        assert pair(r) == pair(data[h, 98, h, "modal", 7])
        assert r["Trial"] == (ref["Trial"] if r["Frequency"] == ref["Frequency"] else 61)
    return data, validate_profile(profile, data)


def measure(work, iowa, archived):
    refs, _ = recordings(iowa, main_decay=True)
    profiles, rows = [], []
    for r, _ in reduce_stream(work, refs, "Stage"):
        for i, p in enumerate(r.pop("Profile", [])):
            profiles.append(dict(Held=r["Held"], Index=i, **p))
        rows.append(r)
    replay = check(rows, (0, 6, 7), "Stage", full=True)
    for idx, r in replay.items():
        if idx[-1] in (0, 6):
            for f, x in archived[idx].items():
                assert abs(r[f]-x) <= 1e-12*max(1, abs(x)), (idx, f)
    selected = sorted((r for r in rows if r["Stage"] == 7),
                      key=lambda r: (r["Held"], r["Key"], r["Velocity"], r["Solver"]))
    validate(selected, profiles, archived)
    write(work/"d7-placement-grid.csv", sorted(profiles, key=lambda x: (x["Held"], x["Index"])))
    write(work/"d7-placement.csv", selected)


def frontier(rows):
    best = float("inf")
    for r in sorted(rows, key=lambda x: (x["Decay"], x["Transfer"])):
        if r["Transfer"] < best:
            yield r
            best = r["Transfer"]


def summarize(data, profiles):
    print("training only", *FIELDS)
    for h, rows in profiles.items():
        base = rows[0]
        feasible = [r for r in rows if r["Decay"] <= base["Decay"]]
        better = [r for r in feasible if r["Transfer"] < base["Transfer"]]
        print(h, len(rows), "pairs,", len(feasible), "meet decay bound,", len(better),
              "also improve transfer,", len(list(frontier(rows))), "on frontier")
        print("also preserve spectral error", sum(r["Spectral"] <= base["Spectral"] for r in better))
        print("lowest transfer error with extra decay allowance of 0.5, 1, 2 and 4 dB",
              *np.round([min(r["Transfer"] for r in rows if r["Decay"] <= base["Decay"]+margin)
                         for margin in (.5, 1, 2, 4)], 5))
        for label, r in (("base", base), ("selected", select(rows)),
                         ("best transfer", min(rows, key=lambda x: x["Transfer"])),
                         ("best decay", min(rows, key=lambda x: x["Decay"]))):
            print(h, label, *np.round([r[f] for f in FIELDS], 6))
    print("held predictions: whole, main decay MAE, absolute peak change, absolute pitch error (cents)")
    for dyn, solvers in [([h], SOLVERS) for h in VEL]+[(VEL, [s]) for s in SOLVERS]+[(VEL, SOLVERS)]:
        base = held_rows(data, 6, dyn, KEYS, solvers)
        for stage in STAGES:
            rows = held_rows(data, stage, dyn, KEYS, solvers)
            print(list(dyn), solvers, stage, *np.round(np.mean([[
                whole(r), abs(r["MainDecay"]-r["SrcMainDecay"]), abs(r["MainChange"]),
                abs(1200*np.log2(r["MainHz"]/r["SrcMainHz"]))] for r in rows], axis=0), 6),
                "improved", sum(whole(a) < whole(b) for a, b in zip(rows, base)), "/", len(rows))
    print("held neighbors: fixed MAE, ratio MAE, ratio bias, main change, net work, drive, D7 decay MAE, main decay MAE, whole")
    for h, keys, stage in product((80, 127), (OTHERS, *((k,) for k in OTHERS)), STAGES):
        rows = held_rows(data, stage, [h], keys)
        print(h, "mean" if keys == OTHERS else KEYS[keys[0]], stage, *np.round(np.mean([[
            abs(r["Level"]+r["MainChange"]-r["SrcLevel"]), abs(r["Level"]-r["SrcLevel"]),
            r["Level"]-r["SrcLevel"], r["MainChange"], 10*np.log10(r["BandWork"]/r["Work"]),
            10*np.log10(r["BandDrive"]/r["Work"]), abs(r["Decay"]-r["SrcDecay"]),
            abs(r["MainDecay"]-r["SrcMainDecay"]), whole(r)] for r in rows], axis=0), 5))
    print("held change in D7 peak relative to isolated main, change in main peak, ratio gain (dB)")
    for h in (80, 127):
        for solver in SOLVERS:
            def bias(stage):
                rows = held_rows(data, stage, [h], OTHERS, [solver])
                return np.mean([[r["Level"]+r["MainChange"], r["MainChange"], r["Level"]]
                                for r in rows], axis=0)
            print(h, solver, *np.round(bias(7)-bias(6), 5))
    print("same fit, loud minus medium: recorded ratio, modeled ratio, net work (dB)")
    for h, stage in product(VEL, STAGES):
        def averages(v):
            rows = [data[h, k, v, s, stage] for k, s in product(OTHERS, SOLVERS)]
            return np.mean([[r["SrcLevel"], r["Level"], 10*np.log10(r["BandWork"]/r["Work"])]
                            for r in rows], axis=0)
        print(h, stage, *np.round(averages(127)-averages(80), 5))
    selected = [r for i, r in data.items() if i[-1] == 7]
    print("max total and bridge energy residuals (J)",
          max(abs(r["Stored"]+r["WireLoss"]+r["BridgeLoss"]-r["Work"]) for r in selected),
          max(abs(r["Sent"]-r["Returned"]-r["Dissipated"]-r["FinalStorage"]) for r in selected))


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--work", type=Path)
    parser.add_argument("--iowa", type=Path)
    args = parser.parse_args()
    with (ROOT/"d7-level.csv").open() as f:
        archived = level_data(csv.DictReader(f))
    folder = args.work or ROOT
    if args.work:
        if not args.iowa:
            parser.error("--work requires --iowa")
        measure(folder, args.iowa, archived)
    with (folder/"d7-placement.csv").open() as f, (folder/"d7-placement-grid.csv").open() as g:
        summarize(*validate(csv.DictReader(f), csv.DictReader(g), archived))
