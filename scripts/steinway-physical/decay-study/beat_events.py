#!/usr/bin/env python3
"""Measure all renders at the reference recording's dip and crest times."""

import csv
import json
import sys
from pathlib import Path

import numpy as np
from beat_fit import approved
from beat_source import extract
from fit_dwg import VEL, Target, render
from focus import NAME


def compare(d):
    with Path(__file__).with_name("beat_source.csv").open() as f:
        rows = list(csv.DictReader(f))
    out = csv.writer(sys.stdout, lineterminator="\n")
    out.writerow(
        [
            "midi",
            "velocity",
            "partial",
            "event",
            "time_s",
            "source",
            "approved",
            "seed",
            "experiment",
        ]
    )
    root = d / "0.45"
    for n in (65, 76):
        h = Target(d, NAME, n).h[:3]
        name = f"{NAME}-{n}.json"
        data = []
        for path, key in [
            (d, approved(n)),
            (root, json.loads((d / "seed" / name).read_text())["key"]),
            (root, json.loads((root / name).read_text())["key"]),
        ]:
            x = render(path, n, [key], seconds=11)[0].astype(float)
            x /= np.sqrt(np.mean(x[:, :4800] ** 2, axis=1, keepdims=True))
            t, z = extract(x, h)
            data.append(20 * np.log10(abs(z) / np.sqrt(2)))
        for r in rows:
            if int(r["midi"]) != n:
                continue
            idx = (
                list(VEL).index(int(r["velocity"])),
                np.argmin(abs(t - float(r["time_s"]))),
                int(r["partial"]) - 1,
            )
            out.writerow(
                [
                    n,
                    r["velocity"],
                    r["partial"],
                    r["event"],
                    r["time_s"],
                    r["db"],
                    *[round(y[idx], 2) for y in data],
                ]
            )


if __name__ == "__main__":
    compare(Path(sys.argv[1]))
