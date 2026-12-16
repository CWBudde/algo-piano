#!/usr/bin/env python3
"""Measure calibrated attack levels, then verify every note and velocity."""

import gzip
import json
import sys
from pathlib import Path

import numpy as np
from curves import curve
from evaluate import reference, rms
from scipy.interpolate import PchipInterpolator
from study import bank, models, notes, refresh, render

V = np.arange(1, 128)
rates = [48000, 44100]


def law(samples):
    # The source changes its quiet layer at C7. Do not mix the two groups.
    anchor = 20 * np.log10(rms(samples[:, [0, 2, 3]]))
    trend = np.stack([curve(y, 2, breaks=[75]) for y in anchor.T], axis=1)
    laws = {}
    for name, w in [("shared", 0.0), ("local", 0.75), ("independent", 1.0)]:
        db = trend + w * (anchor - trend)
        db[:, 1] = np.minimum(db[:, 1], db[:, 2] - 0.5)
        db[:, 0] = np.minimum(db[:, 0], db[:, 1] - 0.5)
        interpolated = PchipInterpolator([32, 80, 127], db, axis=1)(V.clip(32))
        laws[name] = (
            10 ** ((interpolated - interpolated.max()) / 20)
            * 3000
            / 32768
            * np.minimum(V / 32, 1)
        )
    return laws


def sweep(d, m, rows):
    return np.stack(
        [render(d, m, rows, rate=r, vs=V.tolist(), rms=True) for r in rates]
    )


def fit(d):
    ref = reference(d)
    laws = law(ref)
    goal = laws["local"]
    true = 20 * np.log10(rms(ref[:75, 1]))
    for tag, a in laws.items():
        err = 20 * np.log10(a[:75, 55]) - true
        print(
            tag,
            "median dB centered at held median",
            np.median(abs(err - np.median(err))),
            flush=True,
        )
    for m in models:
        b = bank(m)
        if m == "dwg":
            for key in b:
                refresh(key)
        data = sweep(d, m, b)
        np.save(d / f"{m}-before", data)
        scales = goal / np.sqrt(data[:, :, :, 0])
        for i, k in enumerate(b):
            k["StudyGain"] = np.pad(scales[:, i, :], ((0, 0), (1, 0))).tolist()
        final = sweep(d, m, b)
        np.save(d / f"{m}-after", final)
        db = 10 * np.log10(final[..., 0])
        deviation = abs(db - 20 * np.log10(goal))
        step = np.diff(db, axis=-1).min()
        peak = final[..., 1].max()
        print(
            m,
            "max dB error / min dB step / peak",
            deviation.max(),
            step,
            peak,
            flush=True,
        )
        if not (deviation.max() < 0.01 and step > 0 and peak < 1):
            raise ValueError(m)
        with gzip.GzipFile(d / f"{m}-study.json.gz", "wb", mtime=0) as f:
            f.write(json.dumps(dict(zip(map(str, notes), b)), allow_nan=False).encode())


if __name__ == "__main__":
    fit(Path(sys.argv[1]))
