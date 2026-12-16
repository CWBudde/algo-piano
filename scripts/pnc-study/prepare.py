#!/usr/bin/env python3
"""Prepare the six verified isolated keys per acoustic instrument."""

import csv
import sys
from itertools import combinations
from pathlib import Path

import numpy as np
from scipy.io.wavfile import write
from scipy.signal import butter, sosfilt

ACOUSTIC = ("Disk2", "Schimmel", "YamahaMidi")
KEYS = {"F2": 53, "A2": 57, "C3": 60, "E3": 64, "A3": 69, "C4": 72, "E4": 76}


def clean(x):
    return sosfilt(butter(4, 70, fs=48000, btype="highpass", output="sos"), x)


def onset(x):
    power = np.mean(x.reshape(-1, 96) ** 2, axis=1)
    return (
        int(
            np.where(
                np.convolve(
                    (power > 0.23**2 * max(power)).astype(int), np.ones(3), "valid"
                )
                == 3
            )[0][0]
        )
        * 96
    )


def prepare(folder):
    src = folder / "I/src"
    src.mkdir(parents=True, exist_ok=True)
    with (folder / "targets.csv").open("w") as f:
        out = csv.writer(f)
        out.writerow(
            [
                "label",
                "midi",
                "layer",
                "index",
                "velocity",
                "trim_samples",
                "attack_rms",
            ]
        )
        for name, key in KEYS.items():
            path = folder / (name + ".npz")
            if not path.exists():
                continue
            data = np.load(path)
            v = data["v"]
            x = clean(data["x"])
            candidates = [
                list(i)
                for i in combinations(range(len(v)), 3)
                if len(set(v[list(i)])) == 3
            ]
            best = min(
                candidates,
                key=lambda i: sum((v[i] - np.linspace(v.min(), v.max(), 3)) ** 2),
            )
            for layer, i in enumerate(best):
                y = x[i]
                start = max(0, onset(y) - 384)
                assert start + 79200 <= len(y)
                out.writerow(
                    [
                        name,
                        key,
                        layer,
                        i,
                        v[i],
                        start,
                        np.mean(y[start : start + 9600] ** 2) ** 0.5,
                    ]
                )
                pcm = np.zeros(7 * 48000, dtype="<i2")
                pcm[: len(y) - start] = np.rint(
                    y[start:] * 30000 / np.max(abs(y[start:]))
                )
                write(src / f"I{key}-{layer}.wav", 48000, pcm)


if __name__ == "__main__":
    for folder in ACOUSTIC:
        prepare(Path(sys.argv[1]) / folder)
