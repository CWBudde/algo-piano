#!/usr/bin/env python3
"""Measure the price of extending sustain with a single loss offset."""

import gzip
import json
import sys
from pathlib import Path

import numpy as np
from loss import BANKS, END, FIT, TRAIN, errors, features, reference, render


def grid(exe, folder, model, note):
    with gzip.open(BANKS / f"dwg-{model}.json.gz") as f:
        key = json.load(f)[str(note)]
    src = reference(folder, note)
    p = np.r_[np.array(key["Loops"])[:, 1:3].T.ravel(), key.get("Spread", [0] * 3)]
    shifts = np.arange(-12, 13) * 0.05
    params = np.tile(p, (len(shifts), 1))
    params[:, :3] = np.maximum(0.005, params[:, :3] + shifts[:, None])
    zero = 12
    a, b, c, d = errors(features(src), render(exe, note, key, params, range(3), END))
    train = abs(d[:, TRAIN, 8:FIT]).mean((1, 2))
    held = abs(d[:, 1, FIT:]).mean(1)
    early = abs(d[:, 1, 4:8]).mean(1)
    for label, i in [
        ("stock", zero),
        ("train", train.argmin()),
        ("oracle", held.argmin()),
    ]:
        print(
            model,
            note,
            label,
            *[
                round(float(x), 4)
                for x in (
                    shifts[i],
                    train[i],
                    held[i],
                    early[i],
                    a[i, 1] - a[zero, 1],
                    b[i, 1],
                    c[i, 1],
                )
            ],
            flush=True,
        )


if __name__ == "__main__":
    exe, yamaha, kawai = map(Path, sys.argv[1:])
    print("model note selection shift fit future early gain_delta attack spectrum")
    for model, folder in [("yamaha-c3", yamaha), ("kawai-grand", kawai)]:
        for note in (60, 69, 76):
            grid(exe, folder, model, note)
