#!/usr/bin/env python3
"""Replay F4/E5 at two rates with denser timing and previously unused tails."""

import csv
import gzip
import json
import sys
import wave
from pathlib import Path

import numpy as np
from fit_dwg import FS, Target, quality, render
from focus import APPROVED, NAME, RATES
from verify_dwg import GOAL, V


def levels(x, sr, t, h):
    half = sr // 10
    idx = np.rint(t * sr).astype(int)[:, None] + np.arange(-half, half)
    frames = x[:, idx]
    initial = np.mean(x[:, :half] ** 2, axis=1)[:, None]
    return 10 * np.log10(np.maximum(np.mean(frames**2, axis=-1) / initial, 1e-14))


def useful(x, h, t):
    # Check harmonic energy against the two interleaved bands. A 200 ms
    # Hann window gives the same 5 Hz spacing at every measurement.
    idx = np.rint(t * FS).astype(int)[:, None] + np.arange(-4800, 4800)
    w = np.hanning(9600)
    power = abs(np.fft.rfft(x[:, idx] * w)) ** 2 * 2 / (9600 * (w @ w))

    def band(offset):
        center = np.rint((h[:6] + offset * h[0]) / 5).astype(int)
        return power[:, :, center[:, None] + np.arange(-2, 3)].sum(-1)

    signal = band(0)
    bg = (band(0.5) + band(-0.5)) / 2
    clean = np.where(signal > 5 * bg, signal - bg, 0).sum(-1)
    return (clean > np.mean(x[:, :4800] ** 2, axis=1)[:, None] * 1e-6) & (
        clean > 0.15 * np.mean(x[:, idx] ** 2, axis=-1)
    )


def score(d, out):
    writer = csv.writer(out, lineterminator="\n")
    writer.writerow(
        [
            "midi",
            "rate",
            "exchange",
            "cost",
            "test_level",
            "test_partial",
            "dense_db",
            "extra_db",
            "extra_frames",
            "peak",
            "min_velocity_step_db",
            "max_calibration_error_db",
        ]
    )
    for n in (65, 76):
        target = Target(d, NAME, n)
        xs = []
        for j in range(3):
            with wave.open(str(d / NAME / f"I{n}-{j}.wav")) as f:
                xs.append(
                    np.frombuffer(f.readframes(f.getnframes()), "<i2").astype(float)
                )
        x = np.stack(xs)
        t = np.arange(21, int(x.shape[1] / 4800)) * 0.1
        good = useful(x, target.h, t)
        ref = levels(x, FS, t, target.h)
        for rate in (None, *RATES):
            root = d / str(rate) if rate else d
            key = (
                json.loads(gzip.decompress(APPROVED.read_bytes()))[str(n)]
                if rate is None
                else json.loads((root / f"{NAME}-{n}.json").read_text())["key"]
            )
            for sr in [48000, 44100]:
                y = render(root, n, [key], rate=sr, seconds=7)[0].astype(float)
                err = abs(levels(y, sr, t, target.h) - ref)
                if sr == 48000:
                    m, _ = target.score(y[:, : 5 * FS])
                    cost = quality(m, m)[1]
                    metrics = [cost, *m[:, 6:8].mean(0)]
                else:
                    metrics = [""] * 3
                power, peak = render(root, n, [key], V, sr, 0.2, True)[0].T
                extra = good & (t > 5.1)
                vals = [
                    *metrics,
                    err[good & (t < 5)].mean(),
                    err[extra].mean(),
                    extra.sum(),
                    peak.max(),
                    np.diff(10 * np.log10(power)).min(),
                    abs(10 * np.log10(power / GOAL**2)).max(),
                ]
                writer.writerow(
                    [
                        n,
                        sr,
                        "approved" if rate is None else rate,
                        *[round(float(a), 5) if a != "" else "" for a in vals],
                    ]
                )
                out.flush()


if __name__ == "__main__":
    score(Path(sys.argv[1]), sys.stdout)
