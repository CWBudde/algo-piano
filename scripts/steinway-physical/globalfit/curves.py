#!/usr/bin/env python3
"""Robust second-difference fit with optional register breaks and local residuals."""

from copy import deepcopy

import numpy as np
from study import bank, et, refresh


def curve(y, scale, penalty=32, keep=None, breaks=()):
    # Huber IRLS. Missing rows have identically zero influence, including initialization.
    y = np.asarray(y, dtype=float)
    mask = np.ones(len(y), bool) if keep is None else np.asarray(keep, bool)
    d = np.diff(np.eye(len(y)), 2, axis=0)
    for k in breaks:
        d[k - 2 : k] = 0
    penalty = penalty * d.T @ d
    y = np.where(mask, y, 0.0)
    w = mask.astype(float)
    for _ in range(10):
        f = np.linalg.solve(np.diag(w) + penalty, w * y)
        w = mask / np.maximum(1, abs((y - f) / scale))
    return f


def seed(b):
    h = np.array([k["Hz"] for k in b])
    return np.column_stack(
        (
            1200 * np.log2(h[:, 0] / et),
            np.log2(((h[:, 1] / (2 * h[:, 0])) ** 2 - 1) / 3),
        )
    )


def smooth(y, keep=None):
    return np.column_stack(
        [curve(x, scale, keep=keep) for x, scale in zip(y.T, [2, 0.25], strict=True)]
    )


def crosscheck():
    for suffix in ("", "-salamander", "-yamaha-c3", "-kawai-grand", "-meta-upright"):
        y = seed(bank("dwg", suffix))
        step = 3 if suffix in ("-salamander", "-yamaha-c3") else 1
        z = y[::step]
        err = []
        for i in range(1, len(z) - 1):
            keep = np.arange(len(z)) != i
            err.append(
                np.abs(
                    [
                        np.median(z[keep], axis=0) - z[i],
                        (z[i - 1] + z[i + 1]) / 2 - z[i],
                        smooth(z, keep)[i] - z[i],
                    ]
                )
            )
        print(
            suffix or "steinway",
            "flat, neighbors, global",
            np.median(err, axis=0).round(4).tolist(),
        )


def warp(model, rows, origin, target):
    # Change shared pitch/stretch, leaving unison offsets and non-harmonic modal poles local.
    out = deepcopy(rows)
    for row, hz, (a, b), (c, d) in zip(out, et, origin, target, strict=True):
        pitch = 2 ** ((c - a) / 1200)
        f0 = hz * 2 ** (a / 1200)
        if model == "dwg":
            for loop in row["Loops"]:
                loop[0] *= pitch
                loop[3] *= 2 ** (d - b)
            k = np.arange(1, 13)
            row["Hz"] = (f0 * pitch * k * np.sqrt(1 + 2**d * (k * k - 1))).tolist()
            refresh(row)
        else:
            for p in row["Poles"]:
                r = p["Hz"] / f0
                # Solve r^2 = k^2(1 + B(k^2 - 1)) for the nearest partial.
                u = 2**b
                order = np.rint(
                    np.sqrt(2 * r * r / (1 - u + np.sqrt((1 - u) ** 2 + 4 * u * r * r)))
                )
                if order < 1:
                    continue
                q = order**2 - 1
                dist = abs(r / np.sqrt(1 + u * q) - order)
                if dist < min(0.20, 0.025 * order):
                    p["Hz"] *= pitch * np.sqrt((1 + 2**d * q) / (1 + u * q))
    return out


if __name__ == "__main__":
    crosscheck()
