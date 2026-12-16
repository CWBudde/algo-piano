#!/usr/bin/env python3
"""Measure untouched chords and controlled intermediate velocities."""

import csv
import sys
from pathlib import Path
from statistics import median

import numpy as np

from dynamics import rms
from dynamics_report import load
from evaluate import shape
from triads import ACOUSTIC, clean, data, notes, write

ARMS = ("base", "independent", "shared", "local")


def balance(solos):
    # Remove one common dB offset per chord, preserving all three level ratios.
    values = 20 * np.log10(rms(np.array(solos)[:, :9600]))
    return values - values.mean()


def compare(root, out, name, model, reg):
    folder = root / name
    chords, singles = [], []
    for row, y, ref in data(folder, reg):
        ident = row["id"]
        velocity = row["velocity"]
        held = name == "Disk2" and velocity not in (30, 60, 90)
        meta = {
            "piano": name,
            "model": model,
            "id": ident,
            "velocity": velocity,
            "held": int(held),
        }
        s = [dict(meta, label=label) for label in notes(name, reg)]
        prefixes = [
            folder / "renders" / f"{model}-{ident}-default",
            root / "dynamics" / name / "final" / f"{model}-{ident}",
            *(out / arm / name / "final" / f"{model}-{ident}" for arm in ARMS[2:]),
        ]
        for arm, prefix in zip(ARMS, prefixes):
            chord = clean(load(str(prefix) + "-chord.f32"))
            for metric, value in shape(y, chord).items():
                meta[f"{arm}_{metric}"] = value
            if not held:
                continue
            solos = np.array(
                [clean(load(str(prefix) + f"-solo{i}.f32")) for i in [1, 2, 3]]
            )
            for info, real, synth, error in zip(
                s, ref, solos, balance(solos) - balance(ref)
            ):
                info[f"{arm}_balance_db"] = error
                for metric, value in shape(real, synth).items():
                    info[f"{arm}_{metric}"] = value
        chords.append(meta)
        if held:
            singles.extend(s)
    return chords, singles


def summarize(rows, label, metric):
    def score(row, arm):
        return abs(row[f"{arm}_{metric}"])

    print(
        label,
        metric,
        len(rows),
        *(round(median(score(row, arm) for row in rows), 4) for arm in ARMS),
        "local wins vs base, independent, shared",
        *(
            sum(score(row, "local") < score(row, other) for row in rows)
            for other in ARMS[:-1]
        ),
    )


def report(root, out):
    checks, chords, singles = [], [], []
    print("Median absolute errors by column", *ARMS)
    for name in ACOUSTIC:
        for arm in ARMS[2:]:
            with open(out / arm / name / "sweeps.csv") as f:
                rows = list(csv.DictReader(f))
                assert len(rows) == 24
                checks.extend(rows)
        for model in ["modal", "dwg"]:
            group = []
            for reg in ["A2", "A3"]:
                c, s = compare(root, out, name, model, reg)
                group.extend(c)
                singles.extend(s)
            chords.extend(group)
            summarize(group, f"{name} {model}", "spectral")
            if name == "Disk2":
                summarize(
                    [r for r in group if r["held"]],
                    f"intermediate {model} chords",
                    "spectral",
                )
                for metric in ("spectral", "brightness_db", "balance_db"):
                    summarize(
                        [r for r in singles if r["model"] == model],
                        f"{model} singles",
                        metric,
                    )
    assert len(chords) == 80 and len(singles) == 48
    write(out / "chords.csv", chords)
    write(out / "singles.csv", singles)
    print(
        "strikes",
        127 * len(checks),
        "min step, max err, peak",
        min(float(c["min_step_db"]) for c in checks),
        max(float(c["max_error_db"]) for c in checks),
        max(float(c["peak"]) for c in checks),
    )


if __name__ == "__main__":
    report(Path(sys.argv[1]), Path(sys.argv[2]))
