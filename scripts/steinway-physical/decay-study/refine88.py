#!/usr/bin/env python3
"""Explore constrained loss corrections and the previous study's rough boundaries."""

import csv
import gzip
import json
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

import numpy as np
from focus_score import levels
from sweep88 import FS, Target, approved, d, job, mean, play, quality, t, train

study = Path(__file__).parent / "results/keyboard"
prior = json.loads(gzip.decompress((study / "parameters.json.gz").read_bytes()))
with (study / "keys.csv").open() as f:
    rows = list(csv.DictReader(f))
long = {int(x["midi"]) for x in rows if x["screen"] == "long"}
index = {x["note"]: int(x["midi"]) for x in rows}
with (study / "neighbors.csv").open() as f:
    edges = {
        index[x["lower"]]
        for x in csv.DictReader(f)
        if x["changed"] == "1" and float(x["study"]) > float(x["approved"])
    }
targets = long | edges | {n + 1 for n in edges} | {54, 85}


def baseline(n):
    return {"key": approved(n), "rate": 0, "loss": 1, "shift": 0}


def options(n):
    b = baseline(n)
    yield b
    if str(n) in prior:
        yield prior[str(n)]
    if n not in targets:
        return
    if n in long:
        # Prefer damping the longest-lived loop when a uniform change harms the attack.
        for j in np.argsort(np.array(b["key"]["Loops"])[:, 1])[:2]:
            for delta in (0.045, 0.09, 0.16, 0.25, 0.36):
                z = np.array(b["key"]["Loops"], float)
                z[j, 1] += delta
                yield {
                    "key": dict(b["key"], Loops=z.tolist()),
                    "rate": 0,
                    "loss": 1,
                    "shift": f"loop{j}+{delta}",
                }
        grid = [(0, 1, s) for s in [0.025, 0.05, 0.075, 0.1, 0.15, 0.2, 0.26, 0.33]]
        grid += [
            (r, l, s - r)
            for r in [0.12, 0.24, 0.42]
            for l in [0.1, 0.35]
            for s in [0.15, 0.28]
        ]
    else:
        grid = [
            (r, l, s - r)
            for r in [0.09, 0.17, 0.27, 0.39, 0.52, 0.76]
            for l in [0.045, 0.22]
            for s in [0.035, 0.115]
        ]
        grid += [(0, 1, s) for s in [-0.025, -0.065, 0.035, 0.075]]
    for r, l, s in grid:
        z = np.array(b["key"]["Loops"], float)
        z[:, 1] = np.maximum(z[:, 1] * 0.25, z[:, 1] + s)
        yield {
            "key": dict(b["key"], Loops=z.tolist()),
            "rate": r,
            "loss": l,
            "shift": s,
        }


def sweep(n):
    x = dict(np.load(d / f"{n}.npz"))
    target = Target(d, "yamaha-c3", n)
    cfg = list(options(n))
    keep = []
    levs = []
    mask = x["ok"][:, :50]
    fit = mask[:, :40] & train[:40]
    for i in range(0, len(cfg), 4):
        opts = cfg[i : i + 4]
        for c, y in zip(opts, play([job(n, k, seconds=10) for k in opts])):
            lev = levels(y.astype(float), FS, t[:50], None)
            m, _ = target.score(y[:, : 5 * FS])
            err = mean(abs(lev[:, :40] - x["ref"][:, :40]), fit)
            if not keep:
                base = m
                original = err
                assert abs(lev - x["old"][:, :50]).max() < 0.01
            if len(keep) >= (1 + int(str(n) in prior)) and (
                not quality(m, base)[0] or np.any(err > original + 0.4)
            ):
                continue
            keep.append(c)
            levs.append(lev)
    np.savez(d / f"grid{n}.npz", lev=levs)
    (d / f"grid{n}.json").write_text(json.dumps(keep))
    print(n, len(keep), flush=True)


if __name__ == "__main__":
    with ThreadPoolExecutor(2) as pool:
        list(pool.map(sweep, sorted(targets) + sorted(set(map(int, prior)) - targets)))
