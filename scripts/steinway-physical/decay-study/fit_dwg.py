#!/usr/bin/env python3
"""Constrained joint fit of three DWG loops and low-order complex strike forces."""

import gzip
import json
import subprocess
import sys
from pathlib import Path

import numpy as np
from loss import BANKS, VEL, features
from survey import FS, T, analyze, bands, estimate, level, partials, read

TEST = np.isin(T, [2.4, 3, 4, 4.9])
TRAIN = (T >= 2) & ~TEST
N = 12  # two complex orders on three strings, per velocity


def render(d, n, keys, vel=VEL, rate=FS, seconds=5, rms=False):
    jobs = [
        {
            "Key": key,
            "Note": n,
            "Rate": rate,
            "Samples": round(seconds * rate),
            "Vel": vel,
            "Model": "dwg",
            "RMS": rms,
        }
        for key in keys
    ]
    raw = subprocess.check_output(
        [d / "render"], input=json.dumps(jobs, allow_nan=False).encode()
    )
    y = np.frombuffer(raw, "<f4").reshape(len(keys), len(vel), -1)
    if not np.isfinite(y).all() or np.any(np.max(abs(y), axis=-1) == 0):
        raise ValueError(f"bad render {n}")
    return y


def bank(name):
    """Load the historical starting point, even after the joint fit ships."""
    if name == "yamaha-c3":
        root = Path(__file__).resolve().parents[3]
        path = (BANKS / "dwg-yamaha-c3.json.gz").relative_to(root)
        data = subprocess.check_output(["git", "show", f"dfc1900:{path}"], cwd=root)
        return json.loads(gzip.decompress(data))
    with gzip.open(BANKS / f"dwg-{name}.json.gz") as f:
        return json.load(f)


def update(key, x, orders=2):
    loops = np.array(key["Loops"])
    loops[:, 0] += x[:3] * 0.08
    loops[:, 1:3] *= np.exp(x[3:9].reshape(3, 2) * 0.5)
    forces = np.array(key["Force"]).reshape(3, 3, 12, 2)
    lo = forces[:, :, :orders]
    scale = np.sqrt(np.sum(lo**2, axis=(1, 3), keepdims=True))
    lo += 0.15 * scale * x[9:].reshape(lo.shape)
    z = forces[..., 0] + 1j * forces[..., 1]
    return dict(
        key,
        Loops=loops.tolist(),
        Force=forces.reshape(3, -1).tolist(),
        Rotate=np.angle((z[:-1].conj() * z[1:]).sum(axis=1)).tolist(),
    )


def avg(a, axis=-1):
    return np.nansum(a, axis=axis) / np.maximum(1, np.isfinite(a).sum(axis=axis))


class Target:
    def __init__(self, d, name, n):
        paths = [d / name / f"I{n}-{i}.wav" for i in range(3)]
        ref = np.stack([read(p) for p in paths])
        t, b = estimate(ref[:, :FS], n)
        self.h = partials(n, t if np.isfinite(t) else 0, b if np.isfinite(b) else -9)
        self.harm, self.gate, _ = map(
            np.array, zip(*(analyze(p, self.h) for p in paths))
        )
        self.rms = np.stack([level(y) for y in ref])
        _, self.spec, self.db = features(ref)
        self.norm = np.linalg.norm(self.spec, axis=-1, keepdims=True)
        # Keep bins near partials in the Jacobian. Guards use every bin.
        hz = np.arange(1024) * FS / 4096
        self.mask = np.min(abs(hz[:, None] - self.h[:10]), axis=1) < 32

    def score(self, wave):
        y = wave.astype(float)
        gain, spec, db = features(y)
        diff = (spec - self.spec) / self.norm
        distance = np.linalg.norm(diff, axis=-1)
        err = np.stack([level(v) for v in y]) - self.rms
        err[~np.isfinite(self.gate)] = np.nan
        part = (np.stack([bands(v, self.h) for v in y]) - self.harm)[:, :, :6]
        part[self.harm[:, :, :6] < -58] = np.nan
        mid = db[:, 4:8] - self.db[:, 4:8]
        metrics = np.stack(
            [
                gain,
                distance[:, :2].mean(1),
                distance.mean(1),
                abs(mid).mean(1),
                avg(abs(err[:, TRAIN])),
                avg(abs(part[:, TRAIN]), (1, 2)),
                avg(abs(err[:, TEST])),
                avg(abs(part[:, TEST]), (1, 2)),
                err[:, 12],
            ],
            axis=1,
        )
        # Soft saturation limits the influence of a near-zero harmonic at a beat null.
        vec = np.concatenate(
            [
                (diff[:, :, self.mask] * 5).reshape(3, -1),
                diff[:, :2, self.mask].reshape(3, -1) * 12,
                mid * 1.35,
                np.nan_to_num(err[:, TRAIN]) * 0.35,
                (np.tanh(np.nan_to_num(part[:, TRAIN]) / 24) * 2.8).reshape(3, -1),
            ],
            axis=1,
        )
        return metrics, vec


def quality(m, base):
    excess = np.maximum(0, abs(m[:, 0] - base[:, 0]) - 0.28)
    guard = np.column_stack(
        [
            excess,
            (m[:, 1:4] - base[:, 1:4] - [0.010, 0.025, 0.5]) * [25, 15, 1],
            m[:, 4] - base[:, 4] - 0.35,
            m[:, 5] - base[:, 5] - 0.7,
        ]
    )
    cost = np.mean(m[:, 4] + 0.3 * m[:, 5] + 0.5 * m[:, 3] + 8 * m[:, 2])
    return np.max(guard) <= 0, cost


def search(x, width, evaluate, steps):
    """Yield render-verified trial metrics from a damped Gauss–Newton search."""
    damping = 0.3
    for step in range(steps):
        _, _, r = next(evaluate([x]))
        eps = 0.012
        # The velocity anchors are independent. Perturb all three together.
        directions = np.concatenate(
            [np.eye(9 + width)[:, :9], np.tile(np.eye(9 + width)[:, 9:], (1, 3))],
            axis=1,
        )
        deriv = np.array([(v - r) / eps for _, _, v in evaluate(x + eps * directions)])
        jac = np.zeros((len(x), *r.shape))
        jac[:9] = deriv[:9]
        for j in range(3):
            jac[9 + j * width : 9 + (j + 1) * width, j] = deriv[9:, j]
        a = jac.reshape(len(x), -1)
        lhs = a @ a.T
        rhs = a @ r.ravel()
        trials = []
        for lam in (damping, 10 * damping):
            dx = np.linalg.solve(
                lhs + np.diag(lam * (1 + 0.015 * lhs.diagonal())), -rhs
            )
            for factor in (1, 0.45, 0.16):
                trials.append(np.clip(x + factor * dx, -2.5, 2.5))
        low = np.sum(r * r)
        improved = False
        for z, (row, m, v) in zip(trials, evaluate(trials)):
            yield step, row, m
            if np.sum(v * v) < low:
                x, low, improved = z, np.sum(v * v), True
        damping = max(0.025, damping * 0.6) if improved else damping * 8
        if damping > 100:
            break


def fit(d, name, n, steps, baseline=None, initial=None):
    key = bank(name)[str(n)] if initial is None else initial
    target = Target(d, name, n)
    base, _ = target.score(render(baseline or d, n, [key])[0])
    x = np.zeros(9 + 3 * N)
    best = quality(base, base)[1]
    choice = key
    result = base

    def evaluate(points):
        for i in range(0, len(points), 6):
            keys = [update(key, z) for z in points[i : i + 6]]
            for row, y in zip(keys, render(d, n, keys)):
                m, r = target.score(y)
                # Penalize deterioration before the hard selection boundary.
                penalty = np.maximum(
                    0, m[:, 1:4] - base[:, 1:4] - [0.004, 0.012, 0.22]
                ) * [220, 165, 5]
                yield row, m, np.column_stack([r, penalty, 3 * (m[:, 0] - base[:, 0])])

    for step, row, m in search(x, N, evaluate, steps):
        valid, cost = quality(m, base)
        if valid and cost < best:
            choice, result, best = row, m, cost
    # Missing bands carry zero weight during optimization. Keep them out
    # of the published averages, particularly the quiet Kawai E5 layer.
    coverage = []
    for mask in (TRAIN, TEST):
        coverage.extend(
            [
                np.isfinite(target.gate[:, mask]).sum(1),
                (target.harm[:, mask, :6] >= -58).sum((1, 2)),
            ]
        )
    counts = np.stack(coverage, axis=1)

    def summary(m):
        return avg(np.where(counts > 0, m[:, 4:8], np.nan), axis=0).round(2)

    def report(m):
        values = m.tolist()
        for j, row in enumerate(values):
            for i, count in enumerate(counts[j]):
                if not count:
                    row[4 + i] = None
            if not np.isfinite(row[-1]):
                row[-1] = None
        return values

    out = {
        "observations": counts.tolist(),
        "key": choice,
        "base": report(base),
        "fit": report(result),
        "steps": step + 1,
    }
    (d / f"{name}-{n}.json").write_text(json.dumps(out, allow_nan=False))
    print(
        name,
        n,
        step + 1,
        summary(base),
        summary(result),
        flush=True,
    )


if __name__ == "__main__":
    fit(Path(sys.argv[1]), sys.argv[2], int(sys.argv[3]), int(sys.argv[4]))
