#!/usr/bin/env python3
"""Recalibrate the candidate's velocity curve. Replay and check actual Go output."""

import csv
import gzip
import json
import sys
from pathlib import Path

import numpy as np
from fit_dwg import VEL, Target, bank, quality, render

NAME = "yamaha-c3"
HEAD = [
    "gain",
    "attack",
    "spectrum",
    "mid",
    "fit_level",
    "fit_partials",
    "test_level",
    "test_partials",
    "signed_3s",
]
V = list(range(1, 128))
GOAL = np.interp(V, [0, 32, 80, 127], [0, 0.26, 0.55, 1]) * 3000 / 32768


def verify(d, n):
    stock = bank(NAME)[str(n)]
    row = json.loads((d / f"{NAME}-{n}.json").read_text())
    key = row["key"]
    changed = key != stock
    checks = []
    for rate, field in [(48000, "Adjust"), (44100, "Adjust44")]:
        if changed:
            raw = render(d, n, [key], V, rate, 0.2, True)[0, :, 0]
            key[field] = [
                0.0,
                *(GOAL * np.array(key[field][1:]) / np.sqrt(raw)).tolist(),
            ]
        power, peak = render(d, n, [key], V, rate, 0.2, True)[0].T
        dev = abs(10 * np.log10(power / GOAL**2)).max()
        step = np.diff(10 * np.log10(power)).min()
        if not (dev < 0.01 and step > 0 and peak.max() < 1):
            raise ValueError((n, rate, dev, step, peak.max()))
        # Include the layer boundaries and two intermediate velocities.
        tails = render(d, n, [key], [1, 32, 56, 79, 80, 81, 103, 127], rate, 8)
        if (
            abs(tails).max() >= 1
            or (
                np.mean(tails[0, :, -rate:] ** 2, axis=-1)
                > GOAL[np.array([1, 32, 56, 79, 80, 81, 103, 127]) - 1] ** 2 * 0.1
            ).any()
        ):
            raise ValueError(f"peak or sustained ringing {rate} {n}")
        checks.append(
            [float(dev), float(step), float(peak.max()), float(abs(tails).max())]
        )
    target = Target(d, NAME, n)
    scores = [target.score(w)[0] for w in render(d, n, [stock, key])]
    base, fit = scores
    if not np.allclose(base, row["base"], atol=0.001) or not np.allclose(
        fit[:, 1:], np.array(row["fit"])[:, 1:], atol=0.02
    ):
        raise ValueError(f"replay mismatch {n}")
    if not quality(fit, base)[0]:
        raise ValueError(f"guard violation {n}")
    (d / f"check-{n}.json").write_text(
        json.dumps(
            {
                "key": key,
                "scores": np.array(scores).tolist(),
                "checks": checks,
                "changed": changed,
            },
            allow_nan=False,
        )
    )
    print(n, changed, flush=True)


def pack(d):
    keys = bank(NAME)
    all_scores = []
    checks = []
    with (d / "measures.csv").open("w", newline="") as f:
        out = csv.writer(f, lineterminator="\n")
        out.writerow(["note", "velocity", "changed", "version", *HEAD])
        for n in range(60, 84):
            row = json.loads((d / f"check-{n}.json").read_text())
            keys[str(n)] = row["key"]
            checks.extend(row["checks"])
            all_scores.append(row["scores"])
            for tag, scores in zip(("stock", "joint"), row["scores"]):
                for v, m in zip(VEL, scores):
                    out.writerow([n, v, int(row["changed"]), tag, *np.round(m, 6)])
    a = np.stack(all_scores, axis=1).reshape(2, -1, len(HEAD))
    print("mean absolute values", HEAD, abs(a).mean(1).round(4))
    print("improved", (abs(a[1]) < abs(a[0])).sum(0))
    print("worst change", (abs(a[1]) - abs(a[0])).max(0))
    print("checks", np.min(checks, 0), np.max(checks, 0))
    payload = json.dumps(keys, allow_nan=False, separators=(",", ":")).encode()
    (d / "dwg-study.json.gz").write_bytes(gzip.compress(payload, mtime=0))


if __name__ == "__main__":
    d = Path(sys.argv[1])
    if len(sys.argv) > 2:
        for n in sys.argv[2:]:
            verify(d, int(n))
    else:
        pack(d)
