#!/usr/bin/env python3
"""Measure tuning and partial stretch from prepared WAVs. No audio output."""

import json
import sys
from pathlib import Path

import numpy as np
from fit import KEYS, MX, NAMES, OBS, wav
from scipy.interpolate import CubicSpline
from scipy.optimize import least_squares
from scipy.signal.windows import tukey

K = np.array(KEYS)
O = np.array(OBS) - K[0]


def estimate(x, key):
    pitch = 440 * 2 ** ((key - 69) / 12)
    length = 192000
    mag = abs(np.fft.rfft(x * tukey(48000, 0.1), length))
    mag = (mag / mag.max(axis=1, keepdims=True)).mean(axis=0)
    if key > max(OBS):
        # Sparse upper spectra support a fundamental estimate only.
        lo, hi = np.rint(4 * pitch * 2 ** (np.array([-75, 75]) / 1200)).astype(int)
        idx = lo + mag[lo : hi + 1].argmax()
        return 1200 * np.log2(idx / (4 * pitch)), np.nan
    # Search a comb in (fundamental cents, B). Limit the upper orders
    # to avoid matching partial n to n+1 on low keys.
    n = np.arange(1, min(16, int(14500 / pitch)) + 1)
    b = np.geomspace(1e-5, min(0.04, 3 / n[-1] ** 3), 180)
    stretch = np.sqrt((1 + b[:, None] * n**2) / (1 + b[:, None]))
    tune = np.arange(-65, 66)
    hz = pitch * n * stretch[:, None, :] * 2 ** (tune[:, None] / 1200)
    score = np.log1p(100 * mag[np.rint(4 * hz).astype(int)]).sum(axis=2)
    i, j = np.unravel_index(score.argmax(), score.shape)
    # Refine with local peak frequencies. Ignore weak or absent partials.
    peaks = []
    for order, center in zip(n, hz[i, j]):
        radius = min(pitch * 0.32, max(3, center * 0.004))
        lo, hi = np.rint(4 * np.array([center - radius, center + radius])).astype(int)
        idx = lo + mag[lo : hi + 1].argmax()
        if idx in (lo, hi) or mag[idx] < 0.006:
            continue
        a, m, c = np.log(mag[idx - 1 : idx + 2])
        peaks.append((order, (idx + 0.5 * (a - c) / (a - 2 * m + c)) / 4))
    if len(peaks) < 3:
        return np.nan, np.nan
    order, freq = np.array(peaks).T
    cents = 1200 * np.log2(freq / (order * pitch))

    def error(params):
        t, logb = params
        return (
            t
            + 600 * np.log2((1 + np.exp(logb) * order**2) / (1 + np.exp(logb)))
            - cents
        )

    fit = least_squares(
        error,
        [tune[j], np.log(b[i])],
        loss="soft_l1",
        bounds=([-66, np.log(1e-5)], [66, np.log(0.04)]),
        f_scale=2,
    )
    good = abs(fit.fun) < 5
    if good.sum() < 3 or fit.active_mask.any() or np.median(abs(fit.fun)) > 4:
        return np.nan, np.nan
    return fit.x[0], fit.x[1] / np.log(2)


def measure(folder, sources):
    profiles = {}
    for name, paths in sources.items():
        data = np.full((88, 2), np.nan)
        for k in OBS if name == MX else KEYS:
            path = folder / paths["middle" if 48 <= k <= 83 else "outer"]
            x = np.stack([wav(path, k, i) for i in range(3)])
            data[k - 21] = estimate(x, k)
        profiles[name] = data
    return profiles


def curve(refs, keys):
    knots = np.r_[np.arange(21, keys[-1], 9), keys[-1]]
    basis = CubicSpline(knots, np.eye(len(knots)), bc_type="natural")(keys)
    return (
        basis
        @ least_squares(
            lambda c: (basis @ c - refs).ravel(),
            np.zeros(len(knots)),
            loss="soft_l1",
            f_scale=1 if len(keys) == 88 else 0.1,
        ).x
    )


def study(profiles, sources):
    mx = profiles[MX][O]
    meta = profiles["meta-upright"]
    print("key, cents, B x 1e6, MX minus Meta cents, B ratio")
    for key, row, donor in zip(OBS, mx, meta[O]):
        print(
            key, row[0], 1e6 * 2 ** row[1], row[0] - donor[0], 2 ** (row[1] - donor[1])
        )
    splice = meta.copy()
    splice[O] = mx
    edges = np.isin(K[:-1], OBS) | np.isin(K[1:], OBS)
    for d in [meta, splice]:
        steps = abs(np.diff(d[:, 0]))[edges]
        print("median and max seam", np.median(steps), steps.max())
    for col, keys in enumerate([K, K[K <= max(OBS)]]):
        scores = []
        for target in NAMES:
            refs = np.stack(
                [profiles[n][: len(keys), col] for n in NAMES if n != target]
            )
            y = profiles[target][: len(keys), col]
            assert np.isfinite(refs).all() and np.isfinite(y).all()
            roots = sources[target]["roots"]
            used = {(i, r) for k in OBS for i, r in enumerate(roots[str(k)])}
            test = np.array(
                [
                    all((i, r) not in used for i, r in enumerate(roots[str(k)]))
                    for k in keys
                ]
            )
            prior = curve(refs, keys)
            adjusted = prior + np.median(y[O] - prior[O])
            # Compare with copying one entire nearest reference.
            nearest = refs[np.argmin(np.mean(abs(refs[:, O] - y[O]), axis=1))]
            aligned = nearest + np.median(y[O] - nearest[O])
            errors = abs(
                np.column_stack([nearest, aligned, prior, adjusted]) - y[:, None]
            )
            print(col, target, test.sum(), errors[test].mean(axis=0))
            scores.append(np.column_stack([keys[test], errors[test]]))
        pooled = np.vstack(scores)
        print("pooled", len(pooled), pooled[:, 1:].mean(axis=0))
        for lo, hi in [(21, 47), (48, 56), (57, 76), (77, 108)]:
            region = pooled[(pooled[:, 0] >= lo) & (pooled[:, 0] <= hi), 1:]
            if len(region):
                print(lo, hi, len(region), region.mean(axis=0))


if __name__ == "__main__":
    sources = json.loads(Path(__file__).with_name("sources.json").read_text())
    study(measure(Path(sys.argv[1]), sources), sources)
