#!/usr/bin/env python3
"""Optimize held-note beating in the damper-linked Yamaha study."""

import gzip
import json
import sys
from pathlib import Path

import numpy as np
from fit_dwg import FS, Target, quality, render, search, update
from focus import APPROVED, NAME
from focus_long import original

WIDTH = 18
SECONDS = 8.5
# Skip historical test centers and additional late checkpoints.
GRID = (
    np.array([i for i in range(16, 85) if i not in (24, 30, 40, 49, 57, 66, 75, 82)])
    / 10
)


def approved(n):
    return json.loads(gzip.decompress(APPROVED.read_bytes()))[str(n)]


def extract(x, t, h):
    """Hann-windowed band levels including the three unisons and local noise."""
    idx = np.rint(t * FS).astype(int)[:, None] + np.arange(-4800, 4800)
    w = np.hanning(9600)
    y = x[:, idx].astype(float)
    ref = np.mean(x[:, :4800].astype(float) ** 2, axis=1)[:, None]
    total = 10 * np.log10(np.maximum(np.mean(y * y, axis=-1) / ref, 1e-14))
    # Retain only the bins around each partial. A 200ms window gives 5Hz bins.
    bins_fft = np.fft.rfft(y * w)
    spec = abs(bins_fft) ** 2
    center = np.rint(h[:3] / 5).astype(int)
    z = bins_fft[:, :, center] * np.exp(-2j * np.pi * t[:, None] * h[:3])
    z /= np.maximum(abs(z), 1e-14)
    # A centered second phase difference cancels static phase and carrier
    # detuning. Only compare symmetric windows spanning the same time.
    phase = z[:, 2:] * z[:, :-2] * z[:, 1:-1].conj() ** 2

    def band(offset):
        bins = np.rint((h[:3] + offset * h[0]) / 5).astype(int)[:, None] + np.arange(
            -2, 3
        )
        return spec[:, :, bins].sum(-1) * 2 / (len(w) * (w @ w)) / ref[:, :, None]

    p = band(0)
    noise = (band(-0.5) + band(0.5)) / 2
    return total, 10 * np.log10(np.maximum(p, 1e-14)), p > 5 * noise, phase


class Beat:
    def __init__(self, d, n, phase_weight=0):
        self.phase_weight = phase_weight
        self.target = Target(d, NAME, n)
        self.n = n
        self.level, self.part, ok, self.phase = extract(
            original(d, n), GRID, self.target.h
        )
        self.valid = ok & (self.part > -58)
        self.reliable = self.valid.any(-1) & (self.level > -58)
        self.base = np.array(
            json.loads((d / "seed" / f"{NAME}-{n}.json").read_text())["base"]
        )

    def score(self, wave):
        m, r = self.target.score(wave[:, : 5 * FS])
        level, part, _, phase = extract(wave, GRID, self.target.h)
        delta = np.where(self.reliable, level - self.level, 0.0)

        # A soft measurement floor keeps a quiet null from dominating the solve.
        def floor(db):
            return 10 * np.log10(10 ** (db / 10) + 10**-5.8)

        err = floor(part) - floor(self.part)
        idx = 1 if self.n == 65 else 0
        lead = err[:, :, idx]
        ok = self.valid[:, :, idx]
        # Fit changes across the null as well as levels. Use a longer 0.3–0.5s
        # spacing so that the residual distinguishes rising and falling flanks.
        change = np.where(ok[:, 3:] & ok[:, :-3], lead[:, 3:] - lead[:, :-3], 0.0)
        if self.n == 65:
            ratio = np.where(
                self.valid[:, :, 1] & self.valid[:, :, 2], lead - err[:, :, 2], 0.0
            )
        else:
            ratio = np.zeros_like(lead)
        focus = np.where(ok, lead, 0.0)
        other = np.where(self.valid, err, 0.0).reshape(3, -1)
        penalty = np.maximum(
            0, m[:, 1:4] - self.base[:, 1:4] - [0.003, 0.009, 0.20]
        ) * [350, 300, 9]
        residual = np.column_stack(
            [
                r,
                penalty,
                4 * (m[:, 0] - self.base[:, 0]),
                0.105 * delta,
                0.115 * focus,
                0.12 * change,
                0.09 * ratio,
                0.045 * other,
            ]
        )
        if self.phase_weight:
            valid = (
                ok[:, 2:] & ok[:, 1:-1] & ok[:, :-2] & (abs(np.diff(GRID, n=2)) < 1e-6)
            )
            dp = np.where(valid, phase[:, :, idx] - self.phase[:, :, idx], 0)
            residual = np.column_stack(
                [residual, self.phase_weight * dp.real, self.phase_weight * dp.imag]
            )
        # Include the early spectral and level fit in selection, plus the same
        # temporal terms used in the Jacobian. No late test data enter here.
        cost = float(np.mean(np.sum(residual**2, axis=1)))
        return (m, cost), residual


def solve(d, n, steps, phase=False):
    root = d / "0.45"
    name = f"{NAME}-{n}.json"
    seed = json.loads((d / "seed" / name).read_text())["key"]
    obj = Beat(d, n, 1.4 if phase else 0)

    def evaluate(points):
        for i in range(0, len(points), 4):
            rows = [update(seed, z, orders=3) for z in points[i : i + 4]]
            for row, y in zip(rows, render(root, n, rows, seconds=SECONDS)):
                yield row, *obj.score(y)

    x = np.zeros(9 + 3 * WIDTH)
    best, (score, cost), _ = next(evaluate([x]))
    if phase:
        # Seed unison spacing close to the observed dominant pair, varying
        # only relative tuning. The zero-offset trial remains eligible.
        pair = 0.29 if n == 76 else 0.13
        loops = np.array(seed["Loops"])
        gap = loops[0, 0] - loops[2, 0]
        x[0] = (np.sign(gap) * pair - gap) / 0.16
        x[2] = -x[0]
    assert quality(score, obj.base)[0]
    print(n, "seed", cost, flush=True)
    for step, row, (m, value) in search(x, WIDTH, evaluate, steps):
        if quality(m, obj.base)[0] and value < cost:
            best, score, cost = row, m, value
            print(n, step, round(cost, 3), score.mean(0).round(3), flush=True)
    (d / f"{'phase' if phase else 'fit'}-{n}.json").write_text(
        json.dumps(
            {"key": best, "score": score.tolist(), "cost": cost}, allow_nan=False
        )
    )


if __name__ == "__main__":
    solve(
        Path(sys.argv[1]), int(sys.argv[2]), int(sys.argv[3]), phase=len(sys.argv) > 4
    )
