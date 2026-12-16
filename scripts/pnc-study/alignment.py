#!/usr/bin/env python3
"""Fit the relative timing and levels of three isolated notes in a recorded triad.

All inputs must have a common time origin and gain convention. A positive lag
places the solo later in the chord. Shifts use zero padding and linear
interpolation, so they cannot wrap the release into the attack. The offsets
maximize waveform agreement and can absorb phase, pitch and microphone
differences. Treat them as effective delays, especially on periodic material.
Independent performances, pedal, tuning and room differences can all increase
the residual. It cannot identify sympathetic resonance by itself.
"""

import numpy as np
from scipy.optimize import nnls
from scipy.signal import correlate


def _shift(x, lag):
    n = len(x)
    i = int(np.floor(lag))
    f = lag - i
    buf = np.pad(x, (max(i, 0) + 1, max(-i, 0)))
    k = max(-i, 0)
    return (1 - f) * buf[k + 1 : k + n + 1] + f * buf[k : k + n]


class _Template:
    """Precompute the Gram matrices for all pairs of adjacent delays."""

    def __init__(self, x, samples, limit):
        self.limit = limit
        self.data = np.pad(x[: samples + limit], (limit, 0))

        def sums(v):
            c = np.cumsum(np.r_[0.0, v])
            return c[samples:] - c[:-samples]

        self.energy = sums(self.data**2)
        self.cross = sums(self.data[1:] * self.data[:-1])

    def best(self, target, separation):
        # Search the positive cone of each adjacent pair. Two nonnegative
        # coefficients correspond exactly to a gain and a fractional delay.
        # The boundary optima are the ordinary integer-delay projections.
        c = correlate(self.data, target, mode="valid", method="fft")
        e, p = self.energy, self.cross
        valid = e > e.max() * 1e-12
        g = np.divide(c.clip(0), e, out=np.zeros_like(c), where=valid)
        score = c * g
        pos = np.arange(len(c), dtype=float)
        det = e[:-1] * e[1:] - p**2
        a = c[:-1] * e[1:] - c[1:] * p
        b = c[1:] * e[:-1] - c[:-1] * p
        interior = (
            valid[:-1] & valid[1:] & (det > 1e-10 * e[:-1] * e[1:]) & (a > 0) & (b > 0)
        )
        idx = np.flatnonzero(interior)
        total = a[idx] + b[idx]
        pos[idx] += b[idx] / total
        g[idx] = total / det[idx]
        score[idx] = (c[idx] * a[idx] + c[idx + 1] * b[idx]) / det[idx]
        best = score.argmax()
        if score[best] <= 0:
            return 0.0, 0.0, 0.0
        alt = score[np.abs(pos - pos[best]) >= separation].max(initial=0.0)
        return self.limit - pos[best], g[best], 1 - alt / score[best]


def analyze(chord, solos, sr=48000, train_seconds=0.300):
    """Return one flat row for a two-second chord and three isolated solos.

    raw, timing and fit respectively compare against the unaltered sum, the
    delayed sum at unity gain, and the same delays with independent fitted
    nonnegative gains. Scores are 20 log10(RMS(error)/RMS(chord)) within each
    window, floored at -240 dB. Lower is better. Default fit on [0, 300) ms.
    Test on [400, 1500) ms to exclude shared solo samples and padded edges
    under any ±60 ms shifts. Timing uses the lags from the joint fit.

    lag_ms_i and gain_i use input order (1–3). bound_i flags a solution
    within one sample of the search limit. margin_i is the relative drop in
    projected energy for the best competing delay peak >=1 ms away with the
    other notes fixed. Small margins indicate ambiguous delays. The margin is
    a diagnostic, not a probability. Coordinate descent can find local optima.
    """
    chord = np.asarray(chord, dtype=float)
    solos = np.asarray(solos, dtype=float)
    if sr <= 0 or chord.shape != (2 * sr,) or solos.shape != (3, 2 * sr):
        raise ValueError("expected a two-second mono chord and three matching solos")
    if not np.isfinite(chord).all() or not np.isfinite(solos).all():
        raise ValueError("nonfinite audio")
    n, limit, separation = (
        round(train_seconds * sr),
        round(0.060 * sr),
        round(0.001 * sr),
    )
    test = slice(round(0.400 * sr), round(1.500 * sr))
    y = chord[:n]
    if not y.any() or not chord[test].any() or not solos[:, :n].any(axis=1).all():
        raise ValueError("silent analysis window")
    templates = [_Template(x, n, limit) for x in solos]
    lags, gains = np.zeros(3), np.zeros(3)
    shifted = solos[:, :n].copy()
    # Fit the loudest solo first, then revisit all three against the
    # residual left by the other two. Jointly update levels after each pass.
    order = sorted(range(3), key=lambda i: -np.sum(shifted[i] ** 2))
    for _ in range(12):
        previous, levels = lags.copy(), gains.copy()
        for i in order:
            gains[i] = 0.0
            target = y - (gains[:, None] * shifted).sum(axis=0)
            lags[i], gains[i], _ = templates[i].best(target, separation)
            shifted[i] = _shift(solos[i, : n + limit], lags[i])[:n]
        gains, _ = nnls(shifted.T, y)
        if np.max(np.abs(previous - lags)) < 1e-6 and np.allclose(
            levels, gains, rtol=1e-7
        ):
            break
    row = {}
    residual = y - (gains[:, None] * shifted).sum(axis=0)
    for i, template in enumerate(templates):
        _, _, margin = template.best(residual + gains[i] * shifted[i], separation)
        row[f"lag_ms_{i + 1}"] = float(lags[i] * 1000 / sr)
        row[f"gain_{i + 1}"] = float(gains[i])
        row[f"margin_{i + 1}"] = float(margin) if gains[i] > 0 else 0.0
        row[f"bound_{i + 1}"] = int(abs(lags[i]) >= limit - 1)

    delayed = np.stack([_shift(x, lag) for x, lag in zip(solos, lags)])
    for name, estimate in (
        ("raw", solos.sum(axis=0)),
        ("timing", delayed.sum(axis=0)),
        ("fit", (gains[:, None] * delayed).sum(axis=0)),
    ):
        for window, part in (("train", slice(n)), ("test", test)):
            ratio = np.sum((estimate[part] - chord[part]) ** 2) / np.sum(
                chord[part] ** 2
            )
            row[f"{name}_{window}_db"] = float(10 * np.log10(max(1e-24, ratio)))
    return row
