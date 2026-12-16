#!/usr/bin/env python3
"""Compare descriptive decay corrections on withheld time slices, without refitting banks."""

import sys
from pathlib import Path

import numpy as np
from survey import T, measure

TEST = np.isin(T, [2.4, 3, 4, 4.9])
EARLY = (T <= 1.5) & np.isin(T, [0.35, 0.75, 1.5])


def mae(x):
    return round(float(np.nanmean(abs(x))), 2)


def correct(y, design, limit):
    # Time along the last axis. Fit one least squares problem per key.
    train = (T <= limit) & ~TEST & ~EARLY
    valid = np.isfinite(y) & train
    X = np.broadcast_to(design, (*y.shape, design.shape[-1]))
    a = (
        np.linalg.lstsq(X[valid], y[valid], rcond=1e-8)[0]
        if valid.any()
        else np.zeros(X.shape[-1])
    )
    return y - X @ a


def study(name, data):
    m = (data["key"] >= 60) & (data["key"] <= 83)
    e = data["error"][m]
    print(name)
    for sel in [
        data["key"][m] == data["root"][m],
        data["key"][m] != data["root"][m],
        *(data["vel"][m] == j for j in range(3)),
        data["rms"][m, 12] >= -40,
    ]:
        v = e[sel, 12]
        if not np.isfinite(v).any():
            print("no observations")
            continue
        print(np.isfinite(v).sum(), mae(v), round(float(np.nanmedian(v)), 2))
    print("3s low/high", sum(e[:, 12] < -3), sum(e[:, 12] > 3))
    for x in (data["rms"][m], data["rms"][m] + e):
        # Paired comparisons only, with the same four reliable frames.
        keep = np.isfinite(e[:, [3, 7, 10, 14]]).all(axis=1)
        early = x[keep, 3] - x[keep, 7]
        late = (x[keep, 10] - x[keep, 14]) / 1.6
        print(
            "dB/s",
            keep.sum(),
            np.round(np.median([early, late, early - late], axis=1), 2),
        )
    # A time hinge tests whether the slope needs to change after the first second.
    slope = np.maximum(T - 0.15, 0)[:, None]
    hinge = np.column_stack([slope, np.maximum(T - 1, 0)])
    for design, limit, group in [
        (slope * 0, 2, 3),
        (slope, 2, 3),
        (slope, 5, 3),
        (hinge, 5, 3),
        (hinge, 5, 1),
    ]:
        r = np.vstack([correct(y, design, limit) for y in e.reshape(-1, group, len(T))])
        print(
            "broad",
            design.shape[-1],
            limit,
            group,
            mae(r[:, EARLY]),
            mae(r[:, TEST]),
            mae(r[:, T == 3]),
        )
    # Evaluate strong partial shapes relative to their own 350 ms values.
    a = data["ref"][m, :, :6]
    b = data["sim"][m, :, :6]
    ok = (
        (a[:, 2, :] > -35)
        & (b[:, 2, :] > -45)
        & (np.isfinite(a[:, [9, 11, 13], :]).all(axis=1))
    )
    y = np.where(ok[:, None, :], (b - a) - (b - a)[:, 2:3, :], np.nan).transpose(
        0, 2, 1
    )
    s = np.maximum(T - 0.35, 0)[:, None]
    h = np.column_stack([s, np.maximum(T - 1, 0)])
    f = data["hz"][m, :6, None, None] / 1000
    eye = np.eye(6)[None, :, None, :]
    for X in [
        s * 0,
        s,
        np.concatenate(
            [np.broadcast_to(s, f.shape[:2] + s.shape), s * f**2 / (1 + f**2)], axis=-1
        ),
        s * eye,
        h,
        (eye[..., None] * h[:, None, :]).reshape(1, 6, len(T), 12),
    ]:
        X = np.broadcast_to(X, (*y.shape, X.shape[-1]))
        r = np.stack(
            [correct(y[i : i + 3], X[i : i + 3], 5) for i in range(0, len(y), 3)]
        )
        print(
            "partials",
            X.shape[-1],
            ok.sum(),
            np.isfinite(r[..., TEST]).sum(),
            mae(r[..., EARLY]),
            mae(r[..., TEST]),
        )


if __name__ == "__main__":
    for name in ["yamaha-c3", "kawai-grand", "kawai-grand-prior"]:
        study(name, dict(np.load(Path(sys.argv[1]) / (name + ".npz"))))
    for name in sys.argv[2:]:
        study(name, measure(Path(sys.argv[1]), name, middle=True))
