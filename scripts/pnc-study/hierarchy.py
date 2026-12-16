#!/usr/bin/env python3
"""Share strike corrections across the six measured keys of each instrument."""

import csv
import gzip
import json
import sys
from pathlib import Path

import numpy as np
from scipy.interpolate import PchipInterpolator

from dynamics import ANCHORS, RATES, V, bands, levels, read, rms
from triads import clean, write

FLOOR = 10**-3.5


def pool(keys, values, local):
    """Fit robust affine pitch trends per layer and feature, then shrink residuals."""
    k = np.asarray(keys, float)
    if len(set(k)) < 2:
        raise ValueError("need distinct keys")
    design = np.stack([np.ones(len(k)), (k - k.mean()) / 12], axis=1)
    y = np.asarray(values).reshape(len(k), -1)
    weights = np.ones_like(y)
    for _ in range(6):
        gram = np.einsum("ni,nj,nd->dij", design, design, weights)
        rhs = (design.T @ (weights * y)).T
        coef = np.linalg.solve(gram, rhs[:, :, None])[:, :, 0]
        shared = design @ coef.T
        residual = y - shared
        # Huber threshold in natural log amplitude (about 3 dB).
        weights = 0.35 / np.maximum(0.35, abs(residual))
    # A ridge penalty of 1/4 on the local correction retains 80%.
    return (shared + (0.8 if local else 0) * residual).reshape(values.shape)


def volume(targets, folder, local):
    observed = np.log(np.array(list(levels(folder, targets).values()))[:, ANCHORS - 1])
    y = pool(list(targets), observed, local)
    # Strictly increasing anchors even if the free trend would cross.
    min_gap = 0.02 * np.arange(3)
    y = np.maximum.accumulate(y - min_gap, axis=1) + min_gap
    curves = PchipInterpolator(ANCHORS, y, axis=1)(V.clip(32))
    gain = np.exp(curves - curves.max()) * (3000 / 32768) * np.minimum(1, V / 32)
    return dict(zip(targets, gain))


def recorded(folder, rows):
    with np.load(folder / (rows[0]["label"] + ".npz")) as f:
        samples = f["x"]
    x = np.array(
        [clean(samples[int(r["index"])])[int(r["trim_samples"]) :][:9600] for r in rows]
    )
    return bands(x, int(rows[0]["midi"]))


def tone(targets, source, base, model, local):
    expected = np.array([recorded(source, rows) for rows in targets.values()])
    actual = np.array(
        [bands(read(base, "base", model, key, 48000), int(key)) for key in targets]
    )
    log_amplitude = 0.5 * np.log(actual + FLOOR)
    anchors = log_amplitude[:, ANCHORS - 1]
    delta = 0.5 * np.log(expected + FLOOR) - anchors
    pooled = pool(list(targets), delta, local)
    # Keep the instrument's key-specific colour and share its correction.
    goal = PchipInterpolator(ANCHORS, anchors + pooled, axis=1)(V.clip(32))
    bands_gain = np.exp(0.8 * (goal - log_amplitude)).clip(0.5, 2.0)
    return dict(zip(targets, bands_gain))


def run(root, out, name, arm, stage):
    source = root / name
    dest = out / arm / name
    with open(source / "targets.csv") as f:
        targets = {}
        for r in csv.DictReader(f):
            targets.setdefault(r["midi"], []).append(r)
    assert arm in ("shared", "local")
    goal = volume(targets, source, arm == "local")
    checks = []
    for model in ("modal", "dwg"):
        filename = model + ".json.gz"
        path = dest / "banks" / filename
        if stage == "base":
            correction = tone(
                targets, source, root / "dynamics" / name, model, arm == "local"
            )
            src = source / "banks" / filename
        else:
            src = path
        with gzip.open(src) as f:
            bank = json.load(f)
        assert set(targets) == set(bank) and len(targets) == 6
        for key in targets:
            if stage == "base":
                bank[key]["Dynamics"] = {
                    "Band": [np.ones(12).tolist(), *correction[key].tolist()],
                    "Gain": [1.0] * 128,
                    "Gain44": [1.0] * 128,
                }
            elif stage == "tone":
                for rate, field in zip(RATES, ("Gain", "Gain44")):
                    measured = rms(read(dest, stage, model, key, rate))
                    bank[key]["Dynamics"][field] = [
                        1.0,
                        *(goal[key] / measured).tolist(),
                    ]
            elif stage == "final":
                for rate in RATES:
                    x = read(dest, stage, model, key, rate)
                    level = rms(x)
                    step = min(20 * np.diff(np.log10(level)))
                    err = max(abs(20 * np.log10(level / goal[key])))
                    peak = abs(x).max()
                    if not (step > 0 and err < 0.01 and peak < 1):
                        raise ValueError((name, model, key, rate, step, err, peak))
                    checks.append(
                        {
                            "piano": name,
                            "model": model,
                            "key": key,
                            "rate": rate,
                            "min_step_db": step,
                            "max_error_db": err,
                            "peak": peak,
                        }
                    )
            else:
                raise ValueError(stage)
        if stage != "final":
            path.write_bytes(
                gzip.compress(json.dumps(bank, allow_nan=False).encode(), mtime=0)
            )
    if checks:
        write(dest / "sweeps.csv", checks)


if __name__ == "__main__":
    run(Path(sys.argv[1]), Path(sys.argv[2]), *sys.argv[3:])
