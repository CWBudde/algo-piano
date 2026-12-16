#!/usr/bin/env python3
"""Compare the calibrated runtime, unchanged engine and isolated level contribution."""

import csv
import json
import sys
from pathlib import Path
from statistics import median

import numpy as np

from evaluate import rms, shape
from listen import audio
from triads import ACOUSTIC, clean, data, notes, write


def load(file):
    x = np.fromfile(file, dtype="<f4").astype(float)
    assert x.shape == (96000,) and np.all(np.isfinite(x)) and 0 < abs(x).max() < 1
    return x


def report(root):
    out = root / "dynamics"
    clips, results, singles = [], [], []
    for name in ACOUSTIC:
        folder = root / name
        with open(out / name / "sweeps.csv") as f:
            checks = list(csv.DictReader(f))
            assert len(checks) == 24 and all(
                float(r["min_step_db"]) > 0 and float(r["max_error_db"]) < 0.01
                for r in checks
            )
        for reg in ("A2", "A3"):
            for row, ref, solos in data(folder, reg):
                signals = [ref]
                for model in ("modal", "dwg"):
                    old = folder / "renders" / f"{model}-{row['id']}-default"
                    new = out / name / "final" / f"{model}-{row['id']}"
                    baseline = load(str(old) + "-chord.f32")
                    calibrated = load(str(new) + "-chord.f32")
                    signals.extend([clean(baseline), clean(calibrated)])
                    level = np.zeros_like(baseline)
                    meta = {
                        "piano": name,
                        "model": model,
                        "id": row["id"],
                        "velocity": row["velocity"],
                    }
                    for i, (label, real) in enumerate(
                        zip(notes(name, reg), solos), start=1
                    ):
                        before = load(str(old) + f"-solo{i}.f32")
                        after = load(str(new) + f"-solo{i}.f32")
                        level += before * rms(after[:9600]) / rms(before[:9600])
                        if name == "Disk2":
                            s = dict(
                                meta,
                                label=label,
                                training=int(row["velocity"] in (30, 60, 90)),
                            )
                            for kind, sig in [("before", before), ("after", after)]:
                                s.update(
                                    {
                                        kind + "_" + k: v
                                        for k, v in shape(real, clean(sig)).items()
                                    }
                                )
                            singles.append(s)
                    for kind, sig in [
                        ("before", baseline),
                        ("levels_only_sum", level),
                        ("after", calibrated),
                    ]:
                        meta.update(
                            {
                                kind + "_" + k: v
                                for k, v in shape(ref, clean(sig)).items()
                            }
                        )
                    results.append(meta)
                signals = np.array([a / rms(a[:9600]) for a in signals])
                scale = min(0.12, 0.9 / np.max(abs(signals)))
                clips.append(dict(**row, tracks=[audio(a, scale) for a in signals]))
    assert len(clips) == 40 and len(results) == 80 and len(singles) == 84
    write(out / "chords.csv", results)
    write(out / "singles.csv", singles)
    for name in ACOUSTIC:
        for model in ("modal", "dwg"):
            group = [r for r in results if r["piano"] == name and r["model"] == model]
            print(
                name,
                model,
                *(
                    round(median(r[k + "_spectral"] for r in group), 4)
                    for k in ("before", "levels_only_sum", "after")
                ),
                sum(r["after_spectral"] < r["before_spectral"] for r in group),
                len(group),
            )
    page = Path("listen.html").read_text()
    (out / "listen.html").write_text(
        page.replace(
            "/*DATA*/", json.dumps(clips, allow_nan=False, separators=(",", ":"))
        )
    )


if __name__ == "__main__":
    report(Path(sys.argv[1]))
