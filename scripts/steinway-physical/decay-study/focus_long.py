#!/usr/bin/env python3
"""Check late extrapolation against the original, uncropped Headroom recordings."""

import csv
import gzip
import json
import subprocess
import sys
from pathlib import Path

import numpy as np
from fit_dwg import FS, Target, read, render
from focus import APPROVED, NAME, RATES
from focus_score import levels, useful


def original(d, n):
    anchor = {65: 66, 76: 75}[n]
    rate = round(FS * 2 ** ((n - anchor) / 12))
    raw = (d / NAME).resolve().parent / "raw"
    xs = []
    for j, v in enumerate([1, 3, 5]):
        src = raw / f"HEADROOM%20PIANO%20LEVEL{v}%20CLOSE%20{anchor}.flac"
        # Both selected roots have zero onset trim in the preparation log.
        cmd = [
            "ffmpeg",
            "-v",
            "error",
            "-i",
            src,
            "-af",
            f"highpass=f=155,highpass=f=155,aresample=48000,asetrate={rate},aresample=48000",
            "-ac",
            "1",
            "-f",
            "f32le",
            "-",
        ]
        x = np.frombuffer(subprocess.check_output(cmd), "<f4").astype(float)
        ref = read(d / NAME / f"I{n}-{j}.wav")
        corr = np.corrcoef(x[: len(ref)], ref)[0, 1]
        if corr < 0.9999:
            raise ValueError(f"wrong source timing {n} {v} {corr}")
        xs.append(x[: 11 * FS])
    return np.stack(xs)


def study(d):
    writer = csv.writer(sys.stdout, lineterminator="\n")
    writer.writerow(["midi", "velocity", "time", "reference", "approved", *RATES])
    for n in (65, 76):
        h = Target(d, NAME, n).h
        x = original(d, n)
        t = np.arange(52, 101) / 10
        ok = useful(x, h, t)
        ref = levels(x, FS, t, h)
        curves = []
        for rate in (None, *RATES):
            root = d / str(rate) if rate else d
            key = (
                json.loads(gzip.decompress(APPROVED.read_bytes()))[str(n)]
                if rate is None
                else json.loads((root / f"{NAME}-{n}.json").read_text())["key"]
            )
            y = render(root, n, [key], seconds=11)[0].astype(float)
            curves.append(levels(y, FS, t, h))
        for j, k in zip(*np.where(ok)):
            writer.writerow(
                [
                    n,
                    [32, 80, 127][j],
                    t[k],
                    round(ref[j, k], 4),
                    *[round(y[j, k], 4) for y in curves],
                ]
            )
        for keep in (ok, ok & (t >= 6.5)):
            print(
                n,
                keep.sum(),
                [round(float(np.mean(abs(y - ref)[keep])), 2) for y in curves],
                file=sys.stderr,
            )


if __name__ == "__main__":
    study(Path(sys.argv[1]))
