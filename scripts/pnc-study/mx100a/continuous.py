#!/usr/bin/env python3
"""Separate the first 100 ms of the MX strikes from freely ringing string modes."""

import gzip
import json
import sys
from pathlib import Path

import numpy as np
from attack_study import HIGH, describe, predict
from fit import KEYS, MX, NAMES, OBS, calibrate, load, render, wav
from scale_study import K, O, curve, measure

HERE = Path(__file__).resolve().parent
SOURCES = json.loads((HERE / "sources.json").read_text())
N = 24
ORDERS = np.arange(1, N + 1)
TIME = np.arange(7680) / 48000
TAPER = np.clip(TIME / 0.016, 0, 1)
TAPER = TAPER**3 * (4 - 3 * TAPER + 14 * TAPER**2 * (1 - TAPER) ** 2)


def smooth(y, penalty, confidence=None):
    """Minimize weighted squared error plus squared jumps between semitones."""
    d = np.diff(np.eye(len(y)), axis=0)
    w = np.ones(len(y)) if confidence is None else confidence
    return np.linalg.solve(np.diag(w) + penalty * d.T @ d, w[:, None] * y)


def scale(profiles):
    def aligned(column, keys):
        prior = curve(np.stack([profiles[n][: len(keys), column] for n in NAMES]), keys)
        return prior + np.median(profiles[MX][O, column] - prior[O])

    cents = aligned(0, K)
    b = aligned(1, K[K <= 76])
    # Above E5 the comb estimator is unreliable. Continue the end slope,
    # gradually leveling off. Only a few partials remain in band here.
    extension = np.arange(1, 109 - 76)
    slope = (b[-1] - b[-7]) / 6
    logb = np.r_[b, b[-1] + slope * 20 * (1 - np.exp(-extension / 20))]
    return cents, logb


def partials(k, cents, logb):
    b = 2**logb
    return (
        440
        * 2 ** ((k - 69 + cents / 100) / 12)
        * ORDERS
        * np.sqrt((1 + b * ORDERS**2) / (1 + b))
    )


def envelopes(x, hz):
    # Estimate partial amplitudes in windows centered at 50, 350 and 750 ms.
    segments = x.reshape(3, 10, 4800)[:, [0, 3, 7]]
    power = abs(np.fft.rfft(segments * np.hanning(4800))) ** 2
    edges = np.clip(
        np.round(
            np.r_[hz[0] / 2, (hz[1:] + hz[:-1]) / 2, hz[-1] + hz[0] / 2] / 10
        ).astype(int),
        0,
        1200,
    )
    energy = np.diff(
        np.pad(power.cumsum(2), ((0, 0), (0, 0), (1, 0)))[:, :, edges], axis=2
    )
    normalized = energy / power[:, :1, :1200].sum(axis=2, keepdims=True)
    total = np.mean(segments**2, axis=2)
    return 10 * np.log10(1e-8 + normalized), 10 * np.log10(total / total[:, :1] + 1e-9)


def references(folder, profiles, cents, logb):
    attack, partial, totals = {}, [], []
    for name in [*NAMES, MX]:
        xs, ps, ts = [], [], []
        for k in OBS if name == MX else KEYS:
            i = k - 21
            path = folder / SOURCES[name]["middle" if 48 <= k <= 83 else "outer"]
            x = np.stack([wav(path, k, j) for j in range(3)])
            xs.append(describe(x, k))
            if name != MX:
                tuning, stiffness = profiles[name][i]
                hz = partials(k, tuning, stiffness if k <= 76 else logb[i])
                a, t = envelopes(x, hz)
                ps.append(a)
                ts.append(t)
        attack[name] = np.stack(xs)
        if name != MX:
            partial.append(ps)
            totals.append(ts)
    pooled, _, personal = predict(np.stack([attack[n] for n in NAMES]), O, attack[MX])
    # Keep the more reliable pooled shape, with the instrument's velocity tilt.
    target = 0.75 * pooled + 0.25 * personal
    target[:, :, HIGH] = personal[:, :, HIGH]
    ref = np.median(partial, axis=0)
    total = np.median(totals, axis=0)
    # Dataset medians alone are noisy at individual keys.
    ref = smooth(ref.reshape(88, -1), 2).reshape(ref.shape)
    total = smooth(total.reshape(88, -1), 4).reshape(total.shape)
    return target, ref, total


def modes(note):
    poles = note["Poles"]
    f, r = np.array([(p["Hz"], p["Rate"]) for p in poles]).T
    c = np.array([p["X"] for p in poles]) + 1j * np.array([p["Y"] for p in poles])
    return f, r, c


def basis(f, r):
    return np.exp(TIME[:, None] * (2j * np.pi * f - r))


def fit_key(k, note, profile, cents, logb, target, ref, total):
    oldf, oldr, oldc = modes(note)
    oldb = profile[1] if k <= 76 else logb
    original = partials(k, profile[0], oldb)
    tuned = partials(k, cents, logb)
    # Move each family together, retaining the relative offsets inside it.
    f = oldf * np.interp(oldf, original, tuned / original)
    audio = (basis(f, oldr) @ oldc).real
    amp = np.sqrt(np.mean((audio[:4800] * TAPER[:4800, None]) ** 2, axis=0))
    oldc /= amp
    # Regularize only inferred attack shapes. Preserve measured layer phases.
    if k not in OBS:
        observed = describe((audio * TAPER[:, None]).T, k)
        bins = np.searchsorted(
            [1.5, 2.5, 3.5, 4.5, 6.5, 9.5, 13.5, 19.5, 29.5], f / tuned[0]
        )
        gain = 20 * np.log10((target[:, :10] + 0.002) / (observed[:, :10] + 0.002))
        gain = 0.7 * np.clip(gain[:, bins].T, -10, 10)
        hf = np.clip((f - 1700) / 1000, 0, 1)
        tilt = np.clip(target[:, HIGH] - observed[:, HIGH], -13, 13)
        gain += hf[:, None] * (tilt - gain) * 0.8
        oldc *= 10 ** (gain / 20)
    early = (basis(f, oldr) @ oldc).real
    early /= np.sqrt(np.mean((early[:4800] * TAPER[:4800, None]) ** 2, axis=0))
    count = int((tuned < 11500).sum())
    h = tuned[:count]
    # Fit the ringing part to population partial losses with a mild double decay.
    levels = ref[:, :, :count]
    loss = np.median(levels[:, 1] - levels[:, 2], axis=0)
    overall = np.median(total[:, 1] - total[:, 2])
    rate = np.clip((0.7 * loss + 0.3 * overall) / (0.4 * 8.686), 0.55, 13)
    # Phase-align layers using the fitted recording delays, including the
    # pulse phase rotation used by the engine for intermediate velocities.
    shift = np.array(note["Shift"])
    proj = (
        np.exp(-2j * np.pi * h[:, None] * TIME[:4800])
        @ (early[:4800] * np.hanning(4800)[:, None])
    ) / 1200
    rot = np.exp(2j * np.pi * h[:, None] * shift)
    phase = np.angle(np.sum(proj * rot, axis=1))
    strength = 10 ** (levels[:, 1].T / 20)
    strength *= (
        np.clip(
            abs(proj) / np.maximum(10 ** (levels[:, 0].T / 20) * np.sqrt(2), 0.001),
            0.45,
            2,
        )
        ** 0.48
    )
    strength /= np.linalg.norm(strength, axis=0)
    # Avoid an exaggerated tail when the register has little sustained energy.
    strength *= np.sqrt(2) * 10 ** (np.minimum(-1, total[:, 1]) / 20)
    spread = (
        0.9 * np.minimum(1, (k - 20) / 18) * np.sin(ORDERS[:count] * 1.7 + k * 0.43)
    )
    split = h * (2 ** (spread / 1200) - 1)
    pairf = np.r_[h - 0.23 * split, h + 0.77 * split]
    pairr = np.r_[rate * 0.88, rate * 1.45]
    pairc = np.exp(1j * phase[:, None]) / rot * strength
    pairc = np.vstack([0.77 * pairc, 0.23 * pairc]) * np.exp(0.35 * pairr[:, None])
    # Limit the contribution at onset of fast, quiet treble modes.
    pairc *= np.minimum(1, 2.8 / np.linalg.norm(pairc, axis=0))
    sustain = (basis(pairf, pairr) @ pairc).real
    # Reserve two poles per ringing partial. Refit the remaining transient
    # basis against the complex attack with a smooth handover to the free tail.
    rank = np.linalg.norm(oldc, axis=1) / np.sqrt(oldr + 1)
    keep = np.sort(np.argsort(rank)[2 * count :])
    fast = np.maximum(20, oldr[keep])
    a = basis(f[keep], fast)
    a = np.column_stack([a.real, -a.imag])
    mix = np.clip((TIME - 0.055) / 0.10, 0, 1)
    mix = mix * mix * (3 - 2 * mix)
    b = (early - sustain) * (1 - mix[:, None])
    w = np.maximum(0.04, TAPER)
    a *= w[:, None]
    coeff = np.linalg.solve(a.T @ a + 0.15 * np.eye(a.shape[1]), a.T @ (b * w[:, None]))
    x, y = np.split(coeff, 2)
    c = np.vstack([x + 1j * y, pairc]) * np.array([0.26, 0.55, 1])
    ff, rr = np.r_[f[keep], pairf], np.r_[fast, pairr]
    poles = [
        {
            "Hz": float(freq),
            "Rate": float(rate),
            "X": z.real.tolist(),
            "Y": z.imag.tolist(),
        }
        for freq, rate, z in zip(ff, rr, c, strict=True)
    ]
    assert len(poles) == 144 and min(rr) > 0
    return {"Poles": poles, "Shift": note["Shift"], "Corr": note["Corr"]}


def build(folder):
    cache = folder / "scale.npz"
    if not cache.exists():
        np.savez(cache, **measure(folder, SOURCES))
    profiles = dict(np.load(cache))
    cents, logb = scale(profiles)
    target, ref, total = references(folder, profiles, cents, logb)
    previous = load(HERE / "modal.json.gz")
    bank = {}
    for i, k in enumerate(KEYS):
        source = MX if k in OBS else "meta-upright"
        bank[k] = fit_key(
            k,
            previous[k],
            profiles[source][i],
            cents[i],
            logb[i],
            target[i],
            ref[i],
            total[i],
        )
    return bank, previous, target


def balance_attack(folder, bank, audio, target):
    # A finite pole budget and the transient projection change brightness.
    # Measure that residual in the actual player and correct the upper bands.
    actual = np.stack(
        [describe(a, k)[:, HIGH] for a, k in zip(audio, KEYS, strict=True)]
    )
    brightness = target[:, :, HIGH].copy()
    for i in O:
        x = np.stack([wav(folder / "mx100a/middle", i + 21, j) for j in range(3)])
        brightness[i] = describe(x, i + 21)[:, HIGH]
    weights = np.ones(88)
    weights[O] = 3
    goal = smooth(brightness, 1.8, weights)
    goal[O] = 0.8 * brightness[O] + 0.2 * goal[O]
    gain = np.clip(goal - actual, -6, 9)
    for i, note in enumerate(bank.values()):
        for pole in note["Poles"]:
            transition = np.clip((pole["Hz"] - 1800) / 450, 0, 1)
            factor = 10 ** (0.9 * gain[i] * transition / 20)
            for part in ["X", "Y"]:
                pole[part] = (pole[part] * factor).tolist()


def finish(folder, bank, previous, target):
    exe = folder / "render"
    balance_attack(folder, bank, render(exe, bank), target)
    original = render(exe, previous, sweep=True)
    logs = np.log(original[:, :, 0].astype(float)) / 2
    # Positive smoothing weights keep all velocity curves strictly increasing.
    weight = np.ones(88)
    weight[O] = 3
    levels = smooth(logs, 1.5, weight)
    levels[O] = 0.65 * logs[O] + 0.35 * levels[O]
    assert np.min(np.diff(levels, axis=1)) > 0
    calibrate(exe, bank, np.exp(levels))
    (folder / "continuous.json.gz").write_bytes(
        gzip.compress(
            json.dumps(bank, separators=(",", ":"), allow_nan=False).encode(), mtime=0
        )
    )


if __name__ == "__main__":
    d = Path(sys.argv[1])
    finish(d, *build(d))
