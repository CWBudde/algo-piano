#!/usr/bin/env python3
"""Measure prediction errors on held-out chords and the engine's own nulls."""

import csv
import gzip
import json
import sys
from pathlib import Path

import numpy as np

from triads import (
    ACOUSTIC,
    TEST,
    TRAIN,
    clean,
    data,
    db,
    distance,
    levels,
    notes,
    residual,
    spectra,
    write,
)
from windows import decay_time


def rms(x):
    return np.sqrt(np.mean(x * x))


def shape(x, y):
    # Entire response until 1.5 s, normalized just once on the attack.
    w = slice(0, 72000)
    x = x / rms(x[:9600])
    y = y / rms(y[:9600])
    ref, est = spectra(x, w), spectra(y, w)
    a, b = spectra(x, TRAIN), spectra(y, TRAIN)
    c, d = spectra(x, TEST), spectra(y, TEST)
    return {
        "spectral": distance(ref, est),
        "attack": distance(a, b),
        "tail_shape": distance(c / np.linalg.norm(c), d / np.linalg.norm(d)),
        "tail_db": db(np.mean(y[TEST] ** 2) / np.mean(x[TEST] ** 2)),
        "brightness_db": db(levels(b)[3:].sum() / levels(a)[3:].sum()),
        "drop_ms": decay_time(y) - decay_time(x),
    }


def compare(folder, model, row, y, solos, targets):
    def load(arm, cond="default"):
        x = np.fromfile(
            folder / "renders" / f"{model}-{row['id']}-{cond}-{arm}.f32", "<f4"
        ).astype(float)
        assert x.size == 96000 and np.all(np.isfinite(x)) and 0 < abs(x).max() < 1
        return x

    def engine(x):
        return clean(x)

    meta = {
        "piano": folder.name,
        "model": model,
        "id": row["id"],
        "velocity": row["velocity"],
        "mismatch": row["mismatch"],
    }
    checks = []
    for cond in ("off", "coupling", "resonance", "default"):
        chord, solo, held = [load(a, cond) for a in ("chord", "solo", "held")]
        line = dict(meta, condition=cond)
        for label, s in [("sum", solo), ("held", held)]:
            line[label + "_early"] = residual(chord, s, TRAIN)
            line[label + "_late"] = residual(chord, s, TEST)
        line["dampers_late"] = residual(held, solo)
        line["peak"] = np.max(abs(chord))
        line["spectral"] = shape(y, engine(chord))["spectral"]
        checks.append(line)
    x = np.array([load(f"solo{i}") for i in [1, 2, 3]])
    assert np.allclose(x.sum(0), solo, atol=2e-7)
    line = dict(meta, **shape(y, engine(chord)))
    line["sum_spec"] = shape(y, engine(solo))["spectral"]
    # Level estimates from the three training singles only. Compare the
    # prediction to the equalized engine sum without retraining anything.
    labels = notes(folder.name, row["id"][:2])
    est = np.array([np.interp(row["velocity"], *targets[n]) for n in labels])
    predicted = sum(a * level / rms(a[:9600]) for a, level in zip(x, est))
    line["level_sum_spec"] = shape(y, engine(predicted))["spectral"]
    singles = []
    if folder.name == "Disk2":
        for name, real, synth in zip(labels, solos, x):
            singles.append(
                dict(
                    meta,
                    label=name,
                    training=int(row["velocity"] in targets[name][0]),
                    **shape(real, engine(synth)),
                )
            )
    return line, checks, singles


def run(root):
    results, checks, singles = [], [], []
    for name in ACOUSTIC:
        folder = root / name
        with open(folder / "targets.csv") as f:
            samples = list(csv.DictReader(f))
        targets = {
            k: np.array(
                [
                    [float(r["velocity"]), float(r["attack_rms"])]
                    for r in samples
                    if r["label"] == k
                ]
            ).T
            for k in {r["label"] for r in samples}
        }
        for model in ["modal", "dwg"]:
            with gzip.open(folder / "banks" / (model + ".json.gz")) as f:
                bank = json.load(f)
            assert set(bank) == {r["midi"] for r in samples} and len(bank) == 6
            for reg in ["A2", "A3"]:
                for row, y, solos in data(folder, reg):
                    result, ablation, individual = compare(
                        folder, model, row, y, solos, targets
                    )
                    results.append(result)
                    checks.extend(ablation)
                    singles.extend(individual)
    assert (len(results), len(checks), len(singles)) == (80, 320, 84)
    write(root / "predictions.csv", results)
    write(root / "interaction.csv", checks)
    write(root / "singles.csv", singles)


if __name__ == "__main__":
    run(Path(sys.argv[1]))
