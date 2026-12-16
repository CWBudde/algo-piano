#!/usr/bin/env python3
"""Fit two independently damped, beating components to sustained partials."""

import gzip
import json
import subprocess
import sys
import warnings
import wave
from pathlib import Path

import numpy as np
from continuous import HERE, SOURCES, TAPER, TIME, basis, modes, partials, scale, smooth
from fit import KEYS, NAMES, V, calibrate, load, render
from scale_study import measure

T = np.array(
    [0.15, 0.25, 0.35, 0.5, 0.75, 1, 1.25, 1.5, 1.75, 2, 2.4, 2.8, 3, 3.5, 4, 4.5, 4.9]
)
FS = 48000
CHECK = np.array([0.1, 0.35, 0.75, 1.5, 2, 3])
BASE = HERE / "continuous.json.gz"


def frames(x, times, half):
    idx = np.rint(times * FS).astype(int)[:, None] + np.arange(-half, half)
    return x[idx]


def power_db(x):
    return 10 * np.log10(np.maximum(x, 1e-14))


def analyze(path, h):
    with wave.open(str(path)) as f:
        assert (f.getframerate(), f.getsampwidth(), f.getnchannels()) == (FS, 2, 1)
        raw = np.frombuffer(f.readframes(5 * FS), "<i2").astype(float)
    last = np.flatnonzero(raw)
    end = (last[-1] + 1) / FS
    x = np.pad(raw, (0, 5 * FS - len(raw)))
    initial = np.mean(x[:4800] ** 2)
    assert initial > 0
    x /= np.sqrt(initial)
    # Integrate each stretched partial including its unisons. Subtract
    # local background estimated between adjacent harmonics.
    window = np.hanning(9600)
    spec = abs(np.fft.rfft(frames(x, T, 4800) * window)) ** 2 * (
        2 / (9600 * np.sum(window**2))
    )
    cumulative = np.pad(spec.cumsum(axis=1), ((0, 0), (1, 0)))
    width = np.minimum(0.29 * h[0], np.maximum(9, h * 0.009))

    def band(mid):
        a, b = (
            np.rint(np.stack([mid - width, mid + width]) / 5).astype(int).clip(0, 4801)
        )
        return cumulative[:, b] - cumulative[:, a]

    signal = band(h)
    noise = (band(h - 0.5 * h[0]) + band(h + 0.5 * h[0])) * 0.5
    clean = np.maximum(signal - noise, 0)
    valid = (
        (signal > noise * 5)
        & (clean > 1e-7)
        & (h[None, :] < 11500)
        & (T[:, None] + 0.1 <= end + 0.0001)
    )
    # Stop tracking a partial after two consecutive unreliable frames.
    missing = ~valid
    stop = np.maximum.accumulate(missing[1:] & missing[:-1], axis=0)
    valid[1:] &= ~stop
    tone = np.where(valid, clean, 0).sum(axis=1)
    ok = (tone > 1e-6) & (tone > 0.15 * np.mean(frames(x, T, 4800) ** 2, axis=1))
    values = np.where(valid & ok[:, None], power_db(clean), np.nan)
    rms = np.mean(frames(x, CHECK, 2400) ** 2, axis=1)
    reliable = np.r_[ok[0], ok[np.searchsorted(T, CHECK[1:])]]
    return (
        values,
        np.where(ok, power_db(tone), np.nan),
        np.where(reliable, power_db(rms), np.nan),
    )


def median(x, axis=0):
    with warnings.catch_warnings():
        warnings.filterwarnings("ignore", message="All-NaN slice encountered")
        return np.nanmedian(x, axis=axis)


def collect(folder):
    cache = folder / "scale.npz"
    if not cache.exists():
        np.savez(cache, **measure(folder, SOURCES))
    profiles = dict(np.load(cache))
    cents, logb = scale(profiles)
    bands, totals, levels = [], [], []
    for name in NAMES:
        rows = []
        for i, k in enumerate(KEYS):
            path = folder / SOURCES[name]["middle" if 48 <= k <= 83 else "outer"]
            tune, b = profiles[name][i]
            h = partials(k, tune, b if k <= 76 else logb[i])
            rows.append([analyze(path / f"I{k}-{j}.wav", h) for j in range(3)])
        for ix, store in enumerate((bands, totals, levels)):
            store.append(np.array([[a[ix] for a in row] for row in rows]))
        print(
            name, "usable tones", np.isfinite(totals[-1]).sum(axis=(0, 1)), flush=True
        )
    np.savez(
        folder / "observations.npz",
        bands=bands,
        totals=totals,
        levels=levels,
        cents=cents,
        logb=logb,
    )


def targets(z):
    # Pool layers within each instrument, then give each instrument one vote.
    # Work in dB relative to 350 ms to retain the previous key balance.
    total = z["totals"]
    band = z["bands"]

    def pool(x):
        per = median(x - x[:, :, :, 2:3], 2)
        usable = np.isfinite(per).sum(axis=0) >= 3
        return np.where(usable, median(per), np.nan)

    combined = pool(total)
    individual = pool(band)

    def local(x):
        # Penalize first differences, downweight missing observations.
        good = np.isfinite(x)
        delta = np.diff(np.eye(88), axis=0)
        data = np.nan_to_num(x).reshape(88, -1).T
        w = good.reshape(88, -1).T
        mat = 2 * delta.T @ delta + np.eye(88) * (0.0001 + w[:, :, None])
        return np.linalg.solve(mat, data[:, :, None])[:, :, 0].T.reshape(x.shape)

    overall = local(combined)
    series = local(individual)
    support = np.isfinite(individual)
    weight = np.isfinite(combined)
    # When a partial disappears, do not infer a shelf from background noise.
    confidence = np.where(support, 0.8, 0.0)
    return (
        (series * confidence + overall[:, :, None] * (1 - confidence)),
        weight,
        support,
    )


def solve(hz, split, goal, weight, support):
    # Fast and slow rates vary independently. Search the amplitude share
    # at 350 ms as a third parameter. Include the cross-term of the beating
    # pair in each 200 ms measurement, rather than treating powers as additive.
    fast, slow, share = np.meshgrid(
        np.geomspace(0.55, 16, 24),
        np.geomspace(0.16, 4.2, 21),
        [0.015, 0.035, 0.065, 0.10, 0.155, 0.235, 0.35, 0.5, 0.68, 0.85],
        indexing="ij",
    )
    ok = fast > 1.3 * slow
    fast, slow, share = fast[ok], slow[ok], share[ok]
    dt = T - 0.35
    a = (1 - share[:, None]) * np.exp(-fast[:, None] * dt)
    b = share[:, None] * np.exp(-slow[:, None] * dt)
    # Align around the first checkpoint. The denominator is unity there.
    base = a * a + b * b
    cross = 2 * a * b
    results = []
    for j, df in enumerate(split):
        beat = np.cos(2 * np.pi * df * dt) * np.sinc(0.2 * df)
        amp = base + cross * beat
        model = power_db(amp / amp[:, 2:3])
        w = (
            weight
            * (0.32 + 0.68 * support[:, j])
            * np.array(
                [0.5, 1, 1, 1, 2, 1.3, 1, 1.5, 1, 1.6, 1, 1, 1.6, 0.8, 0.8, 0.6, 0.6]
            )
        )
        # Use a robust loss for beat minima and discourage implausibly
        # slow decay of very high partials with weak evidence.
        residual = model - goal[:, j]
        err = np.sum(w * np.sqrt(1 + (residual / 2) ** 2), axis=1)
        err += 0.4 * np.maximum(0, (hz[j] / 4500) - slow) ** 2
        best = np.argmin(err)
        results.append([fast[best], slow[best], share[best]])
    return np.array(results).T


def refit(note, params, adjust=None):
    f, r, c = modes(note)
    fast, slow, share = params
    n = len(fast)
    start = 144 - 2 * n
    freq = f[start:].reshape(2, n)
    # Treat a resolved beat as a change of phase, not instantaneous damping.
    old_at = c[start:].reshape(2, n, 3) * np.exp(-0.35 * r[start:].reshape(2, n, 1))
    phasor = old_at[0] + old_at[1] * np.exp(
        2j * np.pi * (freq[1] - freq[0])[:, None] * 0.35
    )

    new_at = np.vstack(
        [
            (1 - share[:, None]) * phasor,
            share[:, None]
            * phasor
            * np.exp(-2j * np.pi * (freq[1] - freq[0])[:, None] * 0.35),
        ]
    )
    newr = np.r_[fast, slow]
    newc = new_at * np.exp(0.35 * newr[:, None])
    # Bound back-extrapolation of the highest, very fast modes.
    newc *= np.minimum(
        1, 2 * np.linalg.norm(c[start:], axis=0) / np.linalg.norm(newc, axis=0)
    )
    if adjust is not None:
        gain, onset = adjust
        newc *= 10 ** (gain / 20)
    # Reproject only the change in sustain onto the existing short-lived
    # modes. The frequency grid, attack onset, delays and mode count stay fixed.
    delta = (
        basis(f[start:], r[start:]) @ c[start:] - basis(f[start:], newr) @ newc
    ).real
    mix = np.clip((TIME - 0.055) / 0.10, 0, 1)
    w = np.maximum(0.04, TAPER)
    y = delta * (1 - mix * mix * (3 - 2 * mix))[:, None]
    if adjust is not None:
        attack = (basis(f, r) @ c).real
        y += (
            attack
            * ((10 ** (onset / 20) - 1) * np.exp(-0.5 * ((TIME - 0.103) / 0.031) ** 2))[
                :, None
            ]
        )
    y *= w[:, None]
    basis_fast = basis(f[:start], r[:start])
    a = np.column_stack([basis_fast.real, -basis_fast.imag]) * w[:, None]
    correction = np.linalg.solve(a.T @ a + 0.15 * np.eye(2 * start), a.T @ y)
    x, y = np.split(correction, 2)
    c[:start] += x + 1j * y
    c[start:] = newc
    r[start:] = newr
    poles = [
        {"Hz": p["Hz"], "Rate": float(rate), "X": v.real.tolist(), "Y": v.imag.tolist()}
        for p, rate, v in zip(note["Poles"], r, c, strict=True)
    ]
    return {"Poles": poles, "Shift": note["Shift"], "Corr": note["Corr"]}


def optimize(folder):
    z = np.load(folder / "observations.npz")
    goal, weight, support = targets(z)
    bank = load(BASE)
    raw = np.full((88, 3, 24), np.nan)
    for i, k in enumerate(KEYS):
        h = partials(k, z["cents"][i], z["logb"][i])
        n = int((h < 11500).sum())
        f = modes(bank[k])[0][-2 * n :].reshape(2, n)
        assert np.allclose(0.77 * f[0] + 0.23 * f[1], h[:n])
        raw[i, :, :n] = solve(h[:n], f[1] - f[0], goal[i], weight[i], support[i])
    # Penalize differences across neighboring keys in log loss and log odds.
    for j in range(24):
        valid = np.isfinite(raw[:, 0, j])
        p = raw[valid, :, j].copy()
        p[:, 2] /= 1 - p[:, 2]
        p = np.exp(smooth(np.log(p), 2))
        p[:, 2] /= 1 + p[:, 2]
        raw[valid, :, j] = p
    np.save(folder / "params.npy", raw)
    return raw


def make(params, adjust=None):
    bank = load(BASE)
    result = {}
    for i, k in enumerate(KEYS):
        p = params[i][:, np.isfinite(params[i, 0])]
        result[k] = refit(bank[k], p, None if adjust is None else adjust[i])
    return result


def levels(folder, bank):
    # Batch by octave to bound memory when replaying the long tails.
    result = []
    samples = int(FS * (CHECK[-1] + 0.05))
    index = np.rint(CHECK * FS).astype(int)[:, None] + np.arange(-2400, 2400)
    for start in range(0, len(KEYS), 12):
        jobs = [
            {
                "Model": "modal",
                "Note": k,
                "Key": bank[k],
                "Vel": V,
                "Rate": FS,
                "Samples": samples,
            }
            for k in KEYS[start : start + 12]
        ]
        raw = subprocess.check_output(
            [folder / "render"], input=json.dumps(jobs).encode()
        )
        x = np.frombuffer(raw, "<f4").reshape(len(jobs), 3, samples)
        assert np.isfinite(x).all()
        initial = np.mean(x[:, :, :4800] ** 2, axis=2)
        result.append(
            power_db(np.mean(x[:, :, index] ** 2, axis=-1) / initial[:, :, None])
        )
    return np.concatenate(result)


def feedback(folder, measured):
    # Correct register-wide drift from the finite pole budget and phase
    # interference. Use only windows supported by at least three libraries.
    values = np.load(folder / "observations.npz")["levels"]
    ref = np.where(np.isfinite(values).sum(axis=0) >= 3, median(values), np.nan)
    residual = median(ref - measured, axis=1)
    gain = median(residual[:, 1:], axis=1)
    onset = np.nan_to_num(residual[:, 0])
    gain = smooth(np.nan_to_num(gain)[:, None], 2)[:, 0]
    return np.column_stack([np.clip(gain, -2, 9), np.clip(onset * 1.1, -1.5, 3.5)])


def finish(folder, params, measured):
    bank = make(params, feedback(folder, measured))
    exe = folder / "render"
    # Preserve the exact previous 200 ms strike-level target at each velocity.
    target = np.sqrt(render(exe, load(BASE), sweep=True)[:, :, 0].astype(float))
    calibrate(exe, bank, target)
    (folder / "long-decay.json.gz").write_bytes(
        gzip.compress(
            json.dumps(bank, separators=(",", ":"), allow_nan=False).encode(), mtime=0
        )
    )


if __name__ == "__main__":
    d = Path(sys.argv[1])
    collect(d)
    params = optimize(d)
    finish(d, params, levels(d, make(params)))
