#!/usr/bin/env python3
"""Measure archive triads without using their audio to train a bank."""

import csv
import itertools
import sys
from pathlib import Path

import numpy as np

from alignment import _shift, analyze
from prepare import ACOUSTIC, KEYS, clean, onset

RATE = 48000
TRAIN = slice(0, 14400)
TEST = slice(19200, 72000)
BANDS = (70, 150, 750, 2200, 5000, 12000)


def write(path, rows):
    with open(path, "w") as f:
        writer = csv.DictWriter(f, fieldnames=rows[0])
        writer.writeheader()
        writer.writerows(rows)


def crop(x):
    start = max(0, onset(x) - 384)
    if start + 72000 + 2880 > len(x):
        raise ValueError(f"not enough audio {start}")
    return np.pad(x[start:], (0, start)), start


def db(x):
    return 10 * np.log10(np.maximum(1e-24, x))


def residual(x, y, window=TEST):
    return db(np.sum((x[window] - y[window]) ** 2) / np.sum(x[window] ** 2))


def spectra(x, window=TEST):
    frames = np.lib.stride_tricks.sliding_window_view(x[window], 4096)[::1024]
    return np.abs(np.fft.rfft(frames * np.hanning(4096)))[:, 6:1024]


def distance(ref, est):
    return np.linalg.norm(ref - est) / np.linalg.norm(ref)


def levels(s):
    freq = np.arange(6, 1024) * RATE / 4096
    return np.array(
        [
            np.sum(s[:, (freq >= a) & (freq < b)] ** 2)
            for a, b in itertools.pairwise(BANDS)
        ]
    )


def tail(x):
    return db(np.mean(x[48000:72000] ** 2) / np.mean(x[:9600] ** 2))


def notes(name, reg):
    if reg == "A3":
        return ("A3", "C4", "E4")
    return ("F2", "A2", "C3") if name == "YamahaMidi" else ("A2", "C3", "E3")


def model_velocity(velocity):
    return round(np.interp(velocity, [30, 60, 90], [32, 80, 127]))


def data(folder, reg):
    chord = np.load(folder / (reg + "Chord.npz"))
    labels = notes(folder.name, reg)
    records = [np.load(folder / (n + ".npz")) for n in labels]
    for i, (v, x) in enumerate(zip(chord["v"], chord["x"])):
        refs = [np.argmin(abs(s["v"] - v)) for s in records]
        velocities = [int(s["v"][j]) for s, j in zip(records, refs)]
        source = [crop(clean(s["x"][j])) for s, j in zip(records, refs)]
        y, t = crop(clean(x))
        yield (
            {
                "piano": folder.name,
                "id": f"{reg}_{i}",
                "keys": " ".join(str(KEYS[k]) for k in labels),
                "velocity": int(v),
                "model_velocity": model_velocity(v),
                "solo_velocities": " ".join(map(str, velocities)),
                "mismatch": max(abs(int(v) - u) for u in velocities),
                "chord_trim": t,
                "solo_trim": " ".join(str(k) for _, k in source),
            },
            y,
            np.array([a for a, _ in source]),
        )


def aligned(row, solos):
    return np.array(
        [
            row[f"gain_{i}"] * _shift(x, 48 * row[f"lag_ms_{i}"])
            for i, x in enumerate(solos, 1)
        ]
    )


def compare(row, y, solos):
    row.update(analyze(y, solos))
    fit = aligned(row, solos)
    combined = fit.sum(axis=0)
    ref = spectra(y)
    phase = spectra(combined)
    power = np.sqrt(sum(spectra(x) ** 2 for x in fit))
    row.update(
        raw_spec=distance(ref, spectra(solos.sum(axis=0))),
        fit_spec=distance(ref, phase),
        power_spec=distance(ref, power),
        tail_delta_db=tail(y) - tail(combined),
    )
    for f, delta in zip(BANDS, db(levels(ref) / levels(power))):
        row[f"band_{f}_delta_db"] = delta
    return row


if __name__ == "__main__":
    root = Path(sys.argv[1])
    rows = []
    for folder in sorted(root.glob("*/A2Chord.npz")):
        folder = folder.parent
        lines = []
        for reg in ("A2", "A3"):
            for r, y, x in data(folder, reg):
                rows.append(compare(r, y, x))
                lines.append(f"{r['id']} {r['keys']} {r['model_velocity']}\n")
        if folder.name in ACOUSTIC:
            (folder / "chords.txt").write_text("".join(lines))
        print(folder.name, len(lines), flush=True)
    write(root / "triads.csv", rows)
