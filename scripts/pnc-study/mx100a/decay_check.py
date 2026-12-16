#!/usr/bin/env python3
"""Check packed Modal banks at six offsets with isolated, held strikes."""

import csv
import sys
from pathlib import Path

import numpy as np
from fit import KEYS, V, load
from long_decay import BASE, CHECK, levels, median


def reference(folder):
    z = np.load(folder / "observations.npz")
    valid = np.isfinite(z["levels"]).sum(axis=0) >= 3
    return np.where(valid, median(z["levels"]), np.nan)


def check(folder, revised):
    previous = load(BASE)
    current = load(revised)
    assert sorted(current) == KEYS
    for k in KEYS:
        for a, b in zip(previous[k]["Poles"], current[k]["Poles"], strict=True):
            assert a["Hz"] == b["Hz"] and b["Rate"] > 0
    target = reference(folder)
    old = levels(folder, previous)
    new = levels(folder, current)
    for lo, hi in [(21, 48), (48, 60), (60, 72), (72, 84), (84, 109), (21, 109)]:
        region = slice(lo - 21, hi - 21)
        print(lo, hi - 1, "valid", np.isfinite(target[region]).sum(axis=(0, 1)))
        for name, data in [("reference", target), ("previous", old), ("new", new)]:
            selected = np.where(np.isfinite(target[region]), data[region], np.nan)
            print(
                name,
                median(selected, (0, 1)).round(2),
                "MAE",
                np.nanmean(abs(selected - target[region]), axis=(0, 1)).round(2),
            )
    with (folder / "decay.csv").open("w", newline="") as f:
        writer = csv.writer(f, lineterminator="\n")
        writer.writerow(
            ["key", "velocity", "seconds", "reference_db", "previous_db", "new_db"]
        )
        for i, k in enumerate(KEYS):
            for j, v in enumerate(V):
                for m, t in enumerate(CHECK):
                    writer.writerow(
                        [
                            k,
                            v,
                            t,
                            *[
                                round(float(x[i, j, m]), 4)
                                if np.isfinite(x[i, j, m])
                                else ""
                                for x in [target, old, new]
                            ],
                        ]
                    )


if __name__ == "__main__":
    check(Path(sys.argv[1]), Path(sys.argv[2]))
