#!/usr/bin/env python3
"""Compare training and held velocity metrics at equal solver passes."""

import csv
import itertools
import os
import wave
from pathlib import Path

import numpy as np

root = Path(os.environ["D"])
keys = list(map(int, os.environ["NOTES"].split()))
modes = (48, 96, 144)
window = (1 - np.cos(2 * np.pi * np.arange(4096) / 4096)) / 4096


def rms(x):
    return np.sqrt(np.mean(x * x))


def measure(x):
    if x.shape != (96000,) or not np.isfinite(x).all():
        raise ValueError("invalid strike")
    x = x / rms(x[:9600])
    frames = np.lib.stride_tricks.sliding_window_view(x, 4096)[::2048]
    spec = abs(np.fft.rfft(window * frames)[:, :1024])
    late = 20 * np.log10(max(1e-10, rms(x[48000:])))
    return spec, late


def metrics(reference, render):
    a, t = reference
    b, r = render
    delta = np.sqrt(((a - b) ** 2).sum(axis=1) / np.maximum(0.003, (a * a).sum(axis=1)))
    return np.array([delta.mean(), delta[:2].mean(), abs(t - r)])


def modal():
    data = {}
    with (root / "errors.csv").open("w") as f:
        writer = csv.writer(f)
        writer.writerow(["modes", "note", "velocity", "spectrum", "attack", "late"])
        for n in keys:
            for layer, vel in enumerate([32, 80, 127, 56]):
                if vel == 56 and n >= 96:
                    continue
                with wave.open(str(root / f"meta/src/I{n}-{layer}.wav")) as sample:
                    assert (
                        sample.getframerate(),
                        sample.getnchannels(),
                        sample.getsampwidth(),
                    ) == (48000, 1, 2)
                    ref = measure(
                        np.frombuffer(sample.readframes(96000), dtype="<i2").astype(
                            float
                        )
                    )
                for m in modes:
                    y = np.fromfile(root / f"{m}/{n}/{vel}.f32", dtype="<f4").astype(
                        float
                    )
                    scores = metrics(ref, measure(y))
                    if not np.isfinite(scores).all():
                        raise ValueError("nonfinite metric")
                    writer.writerow([m, n, vel, *scores])
                    data[m, n, vel] = scores
    for name, lo, hi in [
        ("bass", 21, 47),
        ("middle", 48, 83),
        ("treble", 84, 108),
        ("all", 21, 108),
    ]:
        for held in [False, True]:
            values = []
            for m in modes:
                scores = np.array(
                    [
                        v
                        for (count, n, velocity), v in data.items()
                        if count == m and lo <= n <= hi and held == (velocity == 56)
                    ]
                )
                print(
                    name,
                    "hold" if held else "train",
                    m,
                    len(scores),
                    scores.mean(axis=0).round(5),
                )
                values.append(scores)
            print(
                "wins 48 to 96, 96 to 144",
                *(np.sum(b < a, axis=0) for a, b in itertools.pairwise(values)),
            )


def dwg():
    path = Path(__file__).resolve().parents[2] / "kawai-dwg/results/selection.csv"
    with path.open() as f:
        rows = [r for r in csv.DictReader(f) if 21 <= int(r["key"]) <= 47]
    values = []
    for stage in ("original", "test-24", "test-48"):
        results = {
            (int(r["key"]), int(r["velocity"])): [
                float(r[x]) for x in ("Spectrum", "Attack", "Late")
            ]
            for r in rows
            if r["stage"] == stage
        }
        assert set(results) == {(k, v) for k in range(21, 48) for v in (32, 80, 127)}
        values.append(
            np.array([results[k] for k in sorted(results)])
            .reshape(27, 3, 3)
            .mean(axis=1)
        )
        print(stage, "mean", values[-1].mean(axis=0).round(5))
    for a, b in itertools.pairwise(values):
        print(
            "wins",
            np.sum(b < a, axis=0),
            "median improvement",
            np.median(a - b, axis=0).round(5),
        )


if __name__ == "__main__":
    dwg()
    modal()
