#!/usr/bin/env python3
"""Calibrate selected trial and compare beat trajectories at two sample rates."""

import csv
import json
import sys
from pathlib import Path

import numpy as np
from beat_fit import SECONDS, Beat, approved, extract
from fit_dwg import VEL, quality, render
from focus import NAME
from focus_long import original
from focus_score import useful
from verify_dwg import GOAL, V


def calibrate(root, n, key):
    for rate, field in [(44100, "Adjust44"), (48000, "Adjust")]:
        raw = render(root, n, [key], V, rate, 0.2, True)[0, :, 0]
        key[field] = [0.0, *(GOAL * np.array(key[field][1:]) / np.sqrt(raw)).tolist()]
        power, peak = render(root, n, [key], V, rate, 0.2, True)[0].T
        dev = abs(10 * np.log10(power / GOAL**2)).max()
        step = np.diff(10 * np.log10(power)).min()
        if not (dev < 0.01 and step > 0 and peak.max() < 1):
            raise ValueError((n, rate, dev, step, peak.max()))
        v = [1, 32, 56, 79, 80, 81, 103, 127]
        y = render(root, n, [key], v, rate, 11)[0]
        final = np.mean(y[:, -rate:] ** 2, axis=1) / GOAL[np.array(v) - 1] ** 2
        if abs(y).max() >= 1 or final.max() > 0.1:
            raise ValueError(f"peak or ringing {rate} {n}")
        print(
            n,
            rate,
            "gain error, min step, peak, end",
            dev,
            step,
            abs(y).max(),
            10 * np.log10(final.max()),
            flush=True,
        )


def choose(d, n):
    root = d / "0.45"
    obj = Beat(d, n, 1.4)
    name = f"{NAME}-{n}.json"
    trials = [d / "seed" / name, d / f"fit-{n}.json", d / f"phase-{n}.json"]
    keys = [json.loads(path.read_text())["key"] for path in trials]
    costs = []
    for y in render(root, n, keys, seconds=SECONDS):
        (m, cost), _ = obj.score(y)
        costs.append(cost if quality(m, obj.base)[0] else np.inf)
    print(n, "seed, shape, phase costs", costs, flush=True)
    best = int(np.argmin(costs))
    assert np.isfinite(costs[best])
    key = keys[best]
    calibrate(root, n, key)
    (root / name).write_text(
        json.dumps({"key": key, "method": trials[best].stem}, allow_nan=False)
    )
    return obj, keys[0], key


def measure(d, n, writer):
    obj, seed, key = choose(d, n)
    t = np.arange(16, 101) / 10
    x = original(d, n)
    h = obj.target.h
    ok = useful(x, h, t)
    db, p, good, _ = extract(x, t, h)
    j = 1 if n == 65 else 0
    for tag, root, row in [
        ("approved", d, approved(n)),
        ("seed", d / "0.45", seed),
        ("experiment", d / "0.45", key),
    ]:
        wave = render(root, n, [row], seconds=11)[0]
        (m, _), _ = obj.score(wave)
        assert quality(m, obj.base)[0]
        level, part, _, _ = extract(wave, t, h)
        delta = abs(level - db)
        # Compare changes across 300 ms, rather than counting a constant
        # gain offset as a timing error. Ignore unreliable reference bands.
        err = part - p
        mask = good[:, :, j] & (p[:, :, j] > -58)
        diff = abs(err[:, 3:, j] - err[:, :-3, j])
        ratio = abs(err[:, :, 1] - err[:, :, 2])
        valid = good[:, :, 1:].all(-1) & (p[:, :, 1:] > -52).all(-1) & (t < 5)
        for i, v in enumerate(VEL):

            def avg(values, eligible):
                return np.mean(values[eligible]) if eligible.any() else np.nan

            writer.writerow(
                [
                    n,
                    v,
                    tag,
                    *np.round(
                        [
                            *m[i, 1:8],
                            avg(delta[i], ok[i] & (t > 8.5)),
                            avg(diff[i], mask[i, 3:] & mask[i, :-3]),
                            avg(ratio[i], valid[i]) if n == 65 else np.nan,
                        ],
                        5,
                    ),
                ]
            )
        print(
            n,
            tag,
            "first five sec",
            m[:, 1:8].mean(0).round(3),
            "later",
            np.sum(ok & (t > 8.5)),
            "shape",
            np.mean(diff[mask[:, 3:] & mask[:, :-3]]),
            flush=True,
        )


if __name__ == "__main__":
    d = Path(sys.argv[1])
    with (d / "metrics.csv").open("w", newline="") as f:
        writer = csv.writer(f, lineterminator="\n")
        writer.writerow(
            [
                "midi",
                "velocity",
                "version",
                "attack",
                "spectrum",
                "mid",
                "train_level",
                "train_partial",
                "test_level",
                "test_partial",
                "beyond_8_5",
                "beat_change",
                "ratio_2_3",
            ]
        )
        for note in [65, 76]:
            measure(d, note, writer)
