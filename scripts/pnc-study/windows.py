#!/usr/bin/env python3
"""Sensitivity to time windows, onset jitter and changing spectral balance."""

import sys
from pathlib import Path

import numpy as np

from triads import aligned, analyze, data, db, residual, write


def energy(x, a, b):
    return np.mean(x[48 * a : 48 * b] ** 2)


def decay_time(x):
    rms = db(np.mean(x[:72000].reshape(-1, 480) ** 2, axis=1))
    # First 30 ms continuously below peak minus 20 dB after peak.
    peak = np.argmax(rms)
    return 10 * (
        peak
        + next(
            (
                i
                for i in range(len(rms) - peak - 2)
                if max(rms[peak + i : peak + i + 3]) < rms[peak] - 20
            ),
            len(rms) - peak,
        )
    )


def audit(r, y, x):
    fit = analyze(y, x, train_seconds=0.080)
    z = aligned(fit, x).sum(0)
    out = dict(
        r,
        train80=fit["fit_train_db"],
        late80=fit["fit_test_db"],
        chord_drop_ms=decay_time(y),
        sum_drop_ms=decay_time(z),
    )
    for a, b in [(0, 80), (150, 300), (400, 800), (800, 1200), (1200, 1500)]:
        w = slice(48 * a, 48 * b)
        out[f"residual_{a}"] = residual(y, z, w)
        out[f"level_{a}"] = db(energy(y, a, b) / energy(y, 0, 80))
        out[f"delta_{a}"] = db(energy(y, a, b) / energy(z, a, b))
    return out


if __name__ == "__main__":
    root = Path(sys.argv[1])
    write(
        root / "windows.csv",
        [
            audit(r, y, x)
            for path in sorted(root.glob("*/A2Chord.npz"))
            for reg in ("A2", "A3")
            for r, y, x in data(path.parent, reg)
        ],
    )
