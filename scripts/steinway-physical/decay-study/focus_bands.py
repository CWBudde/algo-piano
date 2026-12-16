#!/usr/bin/env python3
"""Track which partial carries the late energy on the two focus keys."""

import csv
import gzip
import json
import sys
from pathlib import Path

import numpy as np
from fit_dwg import FS, VEL, Target, render
from focus import APPROVED, NAME
from focus_long import original


def measure(d):
    writer = csv.writer(sys.stdout, lineterminator="\n")
    writer.writerow(
        [
            "midi",
            "velocity",
            "source",
            "time",
            "relative_db",
            "fundamental_pct",
            "second_pct",
            "third_pct",
        ]
    )
    for n in (65, 76):
        h = Target(d, NAME, n).h
        bins = np.rint(h[:3, None] / 5).astype(int) + np.arange(-2, 3)
        w = np.hanning(9600)
        approved = json.loads(gzip.decompress(APPROVED.read_bytes()))[str(n)]
        trial = json.loads((d / "0.45" / f"{NAME}-{n}.json").read_text())["key"]
        for name, x in [
            ("source", original(d, n)),
            ("approved", render(d, n, [approved], seconds=10)[0]),
            ("0.45", render(d / "0.45", n, [trial], seconds=10)[0]),
        ]:
            for t in (3.0, 4.0, 5.3, 7.2, 9.0):
                mid = round(t * FS)
                z = x[:, mid - 4800 : mid + 4800]
                power = abs(np.fft.rfft(z * w)) ** 2
                share = 100 * power[:, bins].sum(-1) / power.sum(-1, keepdims=True)
                level = 10 * np.log10(
                    np.maximum(np.mean(z**2, axis=-1), 1e-18)
                    / np.mean(x[:, :4800] ** 2, axis=-1)
                )
                for i, v in enumerate(VEL):
                    writer.writerow(
                        [n, v, name, t, round(float(level[i]), 2), *share[i].round(2)]
                    )


if __name__ == "__main__":
    measure(Path(sys.argv[1]))
