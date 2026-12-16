#!/usr/bin/env python3
import json
import os
import subprocess
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

import numpy as np
from beat_fit import approved
from fit_dwg import FS, VEL, Target, quality
from focus_score import levels

d = Path(os.environ["D"])
t = np.arange(1, 120, 2) / 10
train = (t >= 2) & (t < 8) & (np.arange(len(t)) % 2 == 0)
test = (t >= 2) & (t < 8) & ~train


def mean(x, m):
    return (x * m).sum(-1) / np.maximum(1, m.sum(-1))


def screen(data):
    mask = data["ok"] & train
    return (
        mask.sum(1).min() >= 3
        and np.sum(mean(data["old"] - data["ref"], mask) < -3) >= 2
    )


def job(n, cfg, v=VEL, rate=FS, seconds=8, rms=False):
    return {
        "Key": cfg["key"],
        "Note": n,
        "Exchange": cfg["rate"],
        "Loss": cfg["loss"],
        "Rate": rate,
        "Samples": round(rate * seconds),
        "Vel": v,
        "Model": "dwg",
        "RMS": rms,
    }


def play(jobs):
    raw = subprocess.check_output(
        [d / "axis/render"], input=json.dumps(jobs, allow_nan=False).encode()
    )
    x = np.frombuffer(raw, "<f4").reshape(len(jobs), len(jobs[0]["Vel"]), -1)
    assert np.isfinite(x).all()
    return x


def configs(n):
    k = approved(n)
    yield {"key": k, "rate": 0, "loss": 1, "shift": 0}
    if n in [65, 76]:
        prior = json.loads(
            (Path(os.environ["S"]) / f"results/beats/yamaha-c3-{n}.json").read_text()
        )
        yield {"key": prior["key"], "rate": 0.45, "loss": 0.1, "shift": "beats"}
    for r in (0, 0.025, 0.06, 0.12, 0.22, 0.35, 0.45, 0.65):
        for loss in [1] if not r else [0.1, 0.35]:
            for shift in [-0.04, -0.09, -0.16] if not r else [-r, -max(0, r - 0.09)]:
                z = np.array(k["Loops"], float)
                z[:, 1] = np.maximum(z[:, 1] * 0.25, z[:, 1] + shift)
                yield {
                    "key": dict(k, Loops=z.tolist()),
                    "rate": r,
                    "loss": loss,
                    "shift": shift,
                }


def fit(n):
    data = dict(np.load(d / f"{n}.npz"))
    if not screen(data):
        return
    target = Target(d, "yamaha-c3", n)
    mask = data["ok"] & train
    opts = list(configs(n))
    keep = []
    for i in range(0, len(opts), 4):
        rows = opts[i : i + 4]
        for cfg, y in zip(rows, play([job(n, c) for c in rows])):
            m, _ = target.score(y[:, : 5 * FS])
            lev = levels(y.astype(float), FS, t[:40], None)
            if not keep:
                base = m
                assert np.max(abs(lev - data["old"][:, :40])) < 0.01
            if not quality(m, base)[0]:
                continue
            err = mean(abs(lev - data["ref"][:, :40]), mask[:, :40])
            if keep and (err > keep[0]["err"] + 0.4).any():
                continue
            keep.append({"cfg": cfg, "err": err, "m": m[:, :6], "lev": lev})
    np.savez(
        d / f"fit{n}.npz",
        **{k: np.stack([v[k] for v in keep]) for k in ["err", "m", "lev"]},
    )
    (d / f"fit{n}.json").write_text(json.dumps([v["cfg"] for v in keep]))
    best = min(keep, key=lambda v: v["err"].mean())
    print(
        n,
        len(keep),
        round(keep[0]["err"].mean(), 2),
        round(best["err"].mean(), 2),
        best["cfg"]["rate"],
        best["cfg"]["shift"],
        flush=True,
    )


if __name__ == "__main__":
    with ThreadPoolExecutor(2) as pool:
        list(pool.map(fit, range(21, 109)))
