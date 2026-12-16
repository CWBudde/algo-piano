#!/usr/bin/env python3
"""Measure how well one isolated strike predicts another on the same key.

Run after extract.py with the same data directory. Each row represents one
unordered pair of distinct takes. Fit both directions and average the two dB
scores for each pair to avoid privileging the quieter or earlier take.
The attack determines one delay and a nonnegative gain. The late audio never
affects the fit. Scores use 20 log10(RMS(error)/RMS(target)), lower is better.

Human velocities are estimates and even an equal label need not imply equal
hammer speed. Disk2 has only adjacent velocity comparisons. The observations
reuse takes and their distributions over keys differ. Treat them as context
for chord residuals, not an independent sample, a bound or a measurement of
string coupling. The archive's repeated-note sequences are excluded.
"""

import csv
import sys
from itertools import combinations
from pathlib import Path

import numpy as np

from alignment import _shift, _Template
from prepare import ACOUSTIC, KEYS, clean, onset

RATE = 48000
TRAIN = 14400
LIMIT = 2880
TEST = slice(19200, 72000)


def trim(x):
    start = max(0, onset(x) - 384)
    if len(x) - start < TEST.stop + LIMIT:
        raise ValueError("insufficient audio for the full lag range")
    return np.pad(x[start:], (0, start))


def score(y, x):
    lag, gain, margin = _Template(x, TRAIN, LIMIT).best(y[:TRAIN], RATE // 1000)
    shifted = _shift(x, lag)
    row = {
        "lag_ms": lag * 1000 / RATE,
        "gain": gain,
        "margin": margin,
        "bound": int(abs(lag) >= LIMIT - 1),
    }
    for window, part in (("train", slice(TRAIN)), ("test", TEST)):
        energy = np.sum(y[part] ** 2)
        if energy <= 0:
            raise ValueError("silent analysis window")
        for label, estimate in (
            ("raw", x),
            ("timing", shifted),
            ("fit", gain * shifted),
        ):
            ratio = np.sum((estimate[part] - y[part]) ** 2) / energy
            row[f"{label}_{window}_db"] = 10 * np.log10(max(1e-24, ratio))
    return row


def pairs(root):
    for piano in ACOUSTIC:
        for label, midi in KEYS.items():
            path = root / piano / f"{label}.npz"
            if not path.exists():
                continue
            with np.load(path) as take:
                v = take["v"]
                signals = [trim(s) for s in clean(take["x"])]
            for i, j in combinations(range(len(v)), 2):
                delta = abs(int(v[i]) - int(v[j]))
                if piano == "Disk2":
                    if delta != 10:
                        continue
                    group = "adjacent10"
                elif delta <= 5:
                    group = "exact" if delta == 0 else "near1to5"
                else:
                    continue
                pair = {
                    "piano": piano,
                    "label": label,
                    "midi": midi,
                    "group": group,
                    "i": i,
                    "j": j,
                    "velocity_i": v[i],
                    "velocity_j": v[j],
                    "delta": delta,
                }
                a = score(signals[j], signals[i])
                b = score(signals[i], signals[j])
                for key in a:
                    if key.endswith("_db"):
                        pair[key] = (a[key] + b[key]) / 2
                    pair["i_to_j_" + key] = a[key]
                    pair["j_to_i_" + key] = b[key]
                yield pair


def main(root):
    rows = list(pairs(root))
    with (root / "repeats.csv").open("w", newline="") as out:
        writer = csv.DictWriter(out, fieldnames=list(rows[0]))
        writer.writeheader()
        writer.writerows(rows)
    print(
        "piano group pairs keys median_raw_db median_timing_db fit_test_db_q25_q50_q75"
    )
    for piano in ACOUSTIC:
        for group in ("exact", "near1to5", "within5", "adjacent10"):
            subset = [
                r
                for r in rows
                if r["piano"] == piano
                and (r["group"] == group or (group == "within5" and r["delta"] <= 5))
            ]
            if not subset:
                continue
            raw, timing, fit = [
                [r[f"{name}_test_db"] for r in subset]
                for name in ("raw", "timing", "fit")
            ]
            print(
                piano,
                group,
                len(subset),
                len({r["label"] for r in subset}),
                round(np.median(raw), 3),
                round(np.median(timing), 3),
                *np.round(np.percentile(fit, [25, 50, 75]), 3),
            )


if __name__ == "__main__":
    main(Path(sys.argv[1]))
