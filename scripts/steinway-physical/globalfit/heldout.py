#!/usr/bin/env python3
"""Compare missing-key estimates without seeing any layer of the missing pitch."""

import sys
from pathlib import Path

import numpy as np
from curves import curve
from evaluate import reference, rms
from levels import law
from study import et


def report(label, y, scale):
    # Exclude endpoints, test all three recorded anchors together.
    err = []
    for i in range(1, len(y) - 1):
        keep = np.arange(len(y)) != i
        global_fit = [curve(z, scale, keep=keep)[i] for z in y.T]
        err.append(
            abs(
                np.array(
                    [
                        np.median(y[keep], axis=0),
                        0.5 * (y[i - 1] + y[i + 1]),
                        global_fit,
                    ]
                )
                - y[i]
            )
        )
    print(
        label, "flat/adjacent/trend MAE (median)", np.median(err, axis=(0, 2)).round(4)
    )


def test(root):
    x = reference(root)
    level = 20 * np.log10(rms(x))
    true = level[:75, 1] - level[:, 3].max()
    fixed = np.full((88, 127), 0.405 * 3000 / 32768)
    for name, p in {"fixed": fixed, **law(x)}.items():
        diff = 20 * np.log10(p[:75, 55] * 32768 / 3000) - true
        print(
            name,
            "absolute median/p90, centered median",
            np.percentile(abs(diff), [50, 90]).round(3),
            round(np.median(abs(diff - np.median(diff))), 3),
        )
    # Restrict to A0–B6. No source reuse, no substitution at C7.
    a = x[:75, [0, 2, 3], :]
    report("level dB", level[:75, [0, 2, 3]], 2)
    report("decay dB", 20 * np.log10(rms(a[:, :, 9600:]) / rms(a)), 2)
    power = abs(np.fft.rfft(a[:, :, :9600] * np.hanning(9600))) ** 2
    b = np.log2((power @ (np.arange(4801) * 5)) / power.sum(axis=-1) / et[:75, None])
    report("centroid octaves", b, 0.15)
    report("hard-soft octaves", b[:, 2:] - b[:, :1], 0.15)
    # Integrate the low and high partial groups relative to pitch.
    order = np.arange(4801) * 5 / et[:75, None, None]
    energy = (power * (order >= 3.5)).sum(axis=-1) / power.sum(axis=-1)
    report("upper partial share dB", 10 * np.log10(energy + 1e-5), 3)


if __name__ == "__main__":
    test(Path(sys.argv[1]))
