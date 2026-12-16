#!/usr/bin/env python3
"""Compare global retuning with independent fits on Meta Upright."""

import sys
from pathlib import Path

import numpy as np
from curves import seed, smooth, warp
from study import bank, models, render


def reference(d):
    x = np.load(d / "raw.npy")[:, :, :48000].astype(float)
    x[75:, 0] = x[75:, 1]
    return x


def rms(x):
    return np.sqrt((x[..., :9600] ** 2).mean(axis=-1))


def errors(ref, y):
    # Per-strike level matching, averaged over 4096-sample Hann frames.
    def frames(x):
        z = x / rms(x)[..., None]
        rows = np.lib.stride_tricks.sliding_window_view(z, 4096, axis=-1)[
            ..., ::2048, :
        ]
        return abs(np.fft.rfft(rows * np.hanning(4096), axis=-1)[..., :1024])

    result = []
    for i in range(len(ref)):
        a, b = frames(ref[i]), frames(y[i])
        result.append(
            np.linalg.norm(a - b, axis=-1) / np.maximum(1.0, np.linalg.norm(a, axis=-1))
        )
    return np.array(result)


def summary(d, m, name, ref, y):
    e = errors(ref, y)
    np.save(d / f"{m}-{name}-errors", e)
    print(
        m,
        name,
        "anchor/held/held attack",
        *[
            round(float(v), 5)
            for v in (e[:, [0, 2, 3]].mean(), e[:75, 1].mean(), e[:75, 1, :2].mean())
        ],
        flush=True,
    )
    return e


def run(d):
    ref = reference(d)
    origin = seed(bank("dwg"))
    shared = smooth(origin)
    # Regularize only 10% toward the surface, and cap the displacement.
    local = origin + np.clip(0.1 * (shared - origin), [-0.5, -0.05], [0.5, 0.05])
    for m in models:
        b = bank(m)
        x = np.load(d / f"{m}-original.npy")
        base = summary(d, m, "original", ref, x)
        if m == "dwg":
            rot = summary(d, m, "rotated", ref, np.load(d / "rotated.npy"))
            fb = summary(d, m, "fallback", ref, np.load(d / "fallback.npy"))
            for tag, a, z in [("rotate", rot, base), ("fallback", fb, rot)]:
                diff = (a[:75, 1] - z[:75, 1]).mean(axis=1)
                print(
                    tag,
                    "wins losses largest abs",
                    sum(diff < -1e-6),
                    sum(diff > 1e-6),
                    abs(diff).max(),
                )
        for name, t in [("shared", shared), ("local", local)]:
            rows = warp(m, b, origin, t)
            y = render(d, m, rows)
            np.save(d / f"{m}-{name}", y)
            summary(d, m, name, ref, y)


if __name__ == "__main__":
    run(Path(sys.argv[1]))
