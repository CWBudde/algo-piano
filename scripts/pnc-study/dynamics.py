#!/usr/bin/env python3
"""Build strike corrections strictly from the three calibration strikes per key."""

import csv
import gzip
import json
import sys
from pathlib import Path

import numpy as np
from scipy.interpolate import PchipInterpolator

from triads import clean, write

V = np.arange(1, 128)
ANCHORS = np.array([32, 80, 127])
LABEL = np.interp(V, ANCHORS, [30, 60, 90])
RATES = (48000, 44100)


def rms(x):
    return np.sqrt(np.mean(x * x, axis=-1))


def levels(folder, targets):
    # MIDI-controlled takes share exact anchors. Human velocities have
    # limited overlap, so estimate a shared slope and shrink key offsets.
    y = np.log([[float(r["attack_rms"]) for r in rows] for rows in targets.values()])
    v = np.array([[int(r["velocity"]) for r in rows] for rows in targets.values()])
    if folder.name == "Disk2":
        assert np.all(v == [30, 60, 90])
        curves = PchipInterpolator(ANCHORS, y, axis=1)(V.clip(32))
    else:
        span = v[:, -1] - v[:, 0]
        slope = np.median((y[:, -1] - y[:, 0]) / span)
        offset = y - slope * (v - 60)
        center = np.median(offset, axis=1)
        # A factor of two in amplitude deviation halves confidence.
        scatter = np.max(abs(offset - center[:, None]), axis=1)
        confidence = np.minimum(1.0, span / 60) / (1 + (scatter / np.log(2)) ** 2)
        curves = (confidence * (center - np.median(center)))[:, None] + slope * (
            LABEL - 60
        )
    values = np.exp(curves - np.max(curves)) * (3000 / 32768) * np.minimum(1, V / 32)
    assert np.all(np.diff(values) > 0)
    return dict(zip(targets, values))


def bands(x, key):
    # Combine energy over 200 ms, avoiding phase cancellation between
    # overlapping partials. Orders above 12 share the last correction.
    f0 = 440 * 2 ** ((key - 69) / 12)
    freq = np.fft.rfftfreq(2048, 1 / 48000)
    order = np.minimum(12, np.rint(freq / f0)).astype(int)
    a = np.lib.stride_tricks.sliding_window_view(x, 2048, axis=-1)[:, ::512]
    power = (abs(np.fft.rfft(a * np.hanning(2048))) ** 2).sum(1)
    result = np.stack(
        [power[:, (order == k) & (freq < 12000)].sum(1) for k in range(1, 13)], axis=1
    )
    return result / result.sum(1, keepdims=True)


def timbre(folder, rows, baseline):
    # Never use the chord or an intermediate-velocity strike as a target.
    samples = np.load(folder / (rows[0]["label"] + ".npz"))["x"]
    x = np.array(
        [clean(samples[int(r["index"])])[int(r["trim_samples"]) :][:9600] for r in rows]
    )
    key = int(rows[0]["midi"])
    expected = bands(x, key)
    measured = bands(baseline, key)
    # Interpolate log power by relative layer. A -35 dB power floor
    # suppresses unreliable ratios, and gain stays within a factor two.
    floor = 10**-3.5
    target = PchipInterpolator(ANCHORS, np.log(expected + floor), axis=0)(V.clip(32))
    correction = 0.5 * (target - np.log(measured + floor))
    return np.exp(0.8 * correction).clip(0.5, 2.0)


def read(folder, stage, model, key, rate):
    x = np.fromfile(folder / stage / f"{model}-{rate}-{key}.f32", dtype="<f4").astype(
        float
    )
    x = x.reshape(127, rate // 5)
    assert np.all(np.isfinite(x)) and np.all(rms(x) > 0)
    return x


def run(root, name, stage):
    source = root / name
    out = root / "dynamics" / name
    targets = {}
    with open(source / "targets.csv") as f:
        for r in csv.DictReader(f):
            targets.setdefault(r["midi"], []).append(r)
    goal = levels(source, targets)
    checks = []
    for model in ["modal", "dwg"]:
        path = out / "banks" / (model + ".json.gz")
        with gzip.open(path) as f:
            bank = json.load(f)
        assert set(bank) == set(targets) and len(bank) == 6
        for key, rows in targets.items():
            n = bank[key]
            if stage == "base":
                correction = timbre(source, rows, read(out, "base", model, key, 48000))
                n["Dynamics"] = {
                    "Band": [np.ones(12).tolist(), *correction.tolist()],
                    "Gain": [1.0] * 128,
                    "Gain44": [1.0] * 128,
                }
            elif stage == "tone":
                for rate, label in zip(RATES, ["Gain", "Gain44"]):
                    y = read(out, "tone", model, key, rate)
                    n["Dynamics"][label] = [1.0, *(goal[key] / rms(y)).tolist()]
            elif stage == "final":
                for rate in RATES:
                    x = read(out, "final", model, key, rate)
                    level = rms(x)
                    errors = 20 * np.log10(level / goal[key])
                    rise = 20 * np.log10(level[1:] / level[:-1])
                    checks.append(
                        {
                            "piano": name,
                            "model": model,
                            "key": key,
                            "rate": rate,
                            "min_step_db": min(rise),
                            "max_error_db": max(abs(errors)),
                            "peak": abs(x).max(),
                        }
                    )
            else:
                raise ValueError(stage)
        if stage != "final":
            path.write_bytes(
                gzip.compress(
                    json.dumps(bank, separators=(",", ":"), allow_nan=False).encode(),
                    mtime=0,
                )
            )
    if checks:
        write(out / "sweeps.csv", checks)
        assert all(
            r["min_step_db"] > 0 and r["max_error_db"] < 0.01 and r["peak"] < 1
            for r in checks
        ), checks


if __name__ == "__main__":
    run(Path(sys.argv[1]), *sys.argv[2:])
