#!/usr/bin/env python3
"""Replay saved study banks and summarize withheld strikes per key."""

import csv
import gzip
import json
import sys
from pathlib import Path

import numpy as np
from evaluate import errors, reference, rms
from study import models, notes, render


def verify(d):
    ref = reference(d)
    source = 20 * np.log10(rms(ref[:75, 1]) / rms(ref[:, 3]).max())
    with (d / "withheld.csv").open("w", newline="") as f:
        out = csv.writer(f)
        out.writerow(
            [
                "model",
                "midi",
                "original_db_error",
                "fitted_db_error",
                "original_spectrum",
                "fitted_spectrum",
            ]
        )
        for m in models:
            with gzip.open(d / f"{m}-study.json.gz") as z:
                b = json.load(z)
            y = render(d, m, [b[str(n)] for n in notes[:75]], notes[:75], vs=[56])
            x = np.load(d / f"{m}-original.npy")[:75, 1:2]
            before, after = [
                abs(20 * np.log10(rms(a[:, 0]) * 32768 / 3000) - source) for a in [x, y]
            ]
            e0, e1 = [errors(ref[:75, 1:2], a).mean(axis=(1, 2)) for a in [x, y]]
            for i, n in enumerate(notes[:75]):
                out.writerow([m, n, before[i], after[i], e0[i], e1[i]])
            print(
                m,
                "level median, wins, worst fitted key/dB",
                np.median(before),
                np.median(after),
                sum(after < before),
                21 + np.argmax(after),
                after.max(),
            )
            print(m, "mean spectrum", e0.mean(), e1.mean())
            if not (
                np.median(after) < np.median(before) and e1.mean() <= e0.mean() + 0.001
            ):
                raise ValueError("study regression")


if __name__ == "__main__":
    verify(Path(sys.argv[1]))
