#!/usr/bin/env python3
"""Audit the chosen coefficients, gates, render counts and control nulls."""

import csv
import gzip
import json
import math
import sys
from pathlib import Path
from statistics import mean

from prepare import ACOUSTIC
from triads import write


def rows(path):
    with open(path) as f:
        return list(csv.DictReader(f))


def banks(root):
    selected = []
    for piano in ACOUSTIC:
        folder = root / piano
        records = rows(folder / "targets.csv")
        assert (
            len(records) == 18
            and max(int(r["trim_samples"]) for r in records) + 79200 <= 96000
        )
        for model in ("modal", "dwg"):
            with gzip.open(folder / "banks" / (model + ".json.gz")) as f:
                data = json.load(f)
            choices = [
                r
                for r in rows(folder / "selection.csv")
                if r["model"] == model and r["selected"] == "1"
            ]
            assert len(choices) == 6 and set(data) == {r["key"] for r in choices} == {
                r["midi"] for r in records
            }
            for r in choices:
                n = r["key"]
                run = folder / "I" / r["run"]
                params = json.loads(
                    (
                        run / ("aligned.json" if model == "modal" else "final.json")
                    ).read_bytes()
                )[n]
                assert data[n] == {k: params[k] for k in data[n]}
                sweep = [
                    s.split()
                    for s in (run / "sweep.log").read_text().splitlines()
                    if s.split()[1] == n
                ]
                assert {s[2] for s in sweep} == {"44100", "48000"}
                rise = min(float(s[3]) for s in sweep)
                assert rise > 0
                scores = [
                    s.split()
                    for s in (run / "metrics.csv").read_text().splitlines()
                    if s.split()[0] == n
                ]
                assert len(scores) == 3 and {s[1] for s in scores} == {"0", "1", "2"}
                err = max(abs(float(s[-1])) for s in scores)
                assert err <= 0.25
                selected.append(
                    dict(r, bank=piano, min_step_db=rise, max_abs_level_db=err)
                )
            print(
                piano,
                model,
                *[
                    round(mean(float(r[k]) for r in choices), 4)
                    for k in ("spectrum", "attack", "late_db")
                ],
            )
    write(root / "selected.csv", selected)


def results(root):
    expected = {
        "triads": 124,
        "windows": 124,
        "repeats": 139,
        "predictions": 80,
        "interaction": 320,
        "singles": 84,
    }
    for table, n in expected.items():
        records = rows(root / (table + ".csv"))
        assert len(records) == n
        for r in records:
            for v in r.values():
                try:
                    number = float(v)
                except ValueError:
                    continue
                assert math.isfinite(number)
            if table == "interaction" and r["condition"] == "off":
                assert all(
                    float(r[a + b]) < -90
                    for a in ("sum", "held")
                    for b in ("_early", "_late")
                ), r
            if table == "triads":
                assert float(r["fit_train_db"]) <= float(r["timing_train_db"]) + 0.0001


if __name__ == "__main__":
    root = Path(sys.argv[1])
    banks(root)
    results(root)
