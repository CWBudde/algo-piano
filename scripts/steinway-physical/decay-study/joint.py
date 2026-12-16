#!/usr/bin/env python3
"""Joint loss and excitation feasibility probe at velocity 80, no saved coefficients."""

import gzip
import json
import sys
from pathlib import Path

import numpy as np
from excitation import BANK, render, source
from loss import errors, features
from scipy.optimize import minimize
from survey import analyze, estimate, partials


def probe(d, name, n):
    with gzip.open(BANK / f"dwg-{name}.json.gz") as f:
        key = json.load(f)[str(n)]
    x = np.array(key["Force"][1])
    assert not key.get("ExtraHz")
    refs = np.array([source(d / name, n, j).ravel() for j in range(3)])
    t, b = estimate(refs[:, :48000], n)
    _, gate, _ = analyze(d / name / f"I{n}-1.wav", partials(n, t, b))
    assert np.isfinite(gate).all()
    ref = features(refs[1])
    target = ref[-1]
    exe = d / "render"
    stock = render(exe, key, n, 80, 50, [x]).astype(float).ravel()

    def metrics(y):
        _, attack, spec, err = errors(ref, y)
        return np.array(
            [
                np.linalg.norm(y[:9600] - stock[:9600]) / np.linalg.norm(stock[:9600]),
                attack,
                spec,
                *[abs(e).mean() for e in [err[4:8], err[8:14], err[14:]]],
            ]
        )

    base = metrics(stock)
    print(name, n, "stock", base.round(3), flush=True)
    loops = np.array(key["Loops"])
    # Probe one loop at a time. Leave any already slow string intact.
    for i in np.flatnonzero(loops[:, 1] > 0.3):
        q = loops.copy()
        q[i, 1] = 0.15
        trial = dict(key, Loops=q.tolist())
        waves = render(exe, trial, n, 80, 50, np.eye(len(x))).reshape(len(x), -1)

        def gram(y):
            z = y.astype(float)
            return z @ z.T / y.shape[1]

        g = np.array([gram(y) for y in np.split(waves, 20, axis=1)])
        early = waves[:, :9600].astype(float)
        a = gram(early)
        norm = np.mean(stock[:9600] ** 2)
        center = np.linalg.solve(a, early @ stock[:9600] / 9600)
        floor = np.mean((center @ early - stock[:9600]) ** 2) / norm
        if floor >= 0.05**2:
            print(i, "infeasible", round(np.sqrt(floor), 4), flush=True)
            continue
        w = np.linalg.inv(np.linalg.cholesky(a / norm).T)

        def objective(z, center=center, w=w, g=g, a=a):
            u = center + w @ z
            p = g[:14] @ u
            r = p @ u
            v = a @ u
            err = 10 * np.log10(r / (v @ u)) - target[:14]
            grad = 20 / np.log(10) * (p / r[:, None] - v / (v @ u)) @ w
            weight = np.where(np.arange(14) < 8, 6.0, 1.0)
            return (err * weight) @ err, 2 * (err * weight) @ grad

        res = minimize(
            objective,
            np.zeros_like(x),
            jac=True,
            method="SLSQP",
            constraints={
                "type": "ineq",
                "fun": lambda z, floor=floor: 0.05**2 - floor - z @ z,
                "jac": lambda z: -2 * z,
            },
            options={"maxiter": 600, "ftol": 1e-7},
        )
        y = (
            render(exe, trial, n, 80, 50, [x, center + w @ res.x])
            .astype(float)
            .reshape(2, -1)
        )
        print(
            i, res.success, metrics(y[0]).round(3), metrics(y[1]).round(3), flush=True
        )


if __name__ == "__main__":
    for n in (69, 65, 76):
        for name in ("yamaha-c3", "kawai-grand"):
            probe(Path(sys.argv[1]), name, n)
