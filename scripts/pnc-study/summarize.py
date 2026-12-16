#!/usr/bin/env python3
"""Descriptive medians, one vote per take, with no independence assumption."""

import csv
import sys
from pathlib import Path
from statistics import median


def report(table, fields, by=(), absolute=(), test=lambda r: True):
    with open(Path(sys.argv[1]) / (table + ".csv")) as f:
        groups = {}
        for r in csv.DictReader(f):
            if not test(r):
                continue
            r["group"] = (
                r["piano"].rstrip("123")
                if r["piano"].startswith(("Kont", "Teq"))
                else r["piano"]
            )
            r["reg"] = r.get("id", "")[:2]
            groups.setdefault(tuple(r[k] for k in by), []).append(r)
    print(table, *by, "n", *fields.split())
    for k, rows in sorted(groups.items()):

        def value(field, rows=rows):
            return median(
                (abs if field in absolute else float)(float(r[field])) for r in rows
            )

        print(*k, len(rows), *(f"{value(field):.5g}" for field in fields.split()))


if __name__ == "__main__":
    report(
        "triads",
        "raw_test_db timing_test_db fit_train_db fit_test_db fit_spec power_spec band_5000_delta_db",
        ["group"],
    )
    report(
        "windows",
        "chord_drop_ms train80 residual_150 level_400 late80",
        ["group", "reg"],
    )
    report(
        "triads",
        "fit_train_db fit_test_db",
        ["group"],
        test=lambda r: int(r["mismatch"]) <= 5,
    )
    report(
        "repeats",
        "fit_train_db fit_test_db",
        ["piano", "delta"],
        test=lambda r: int(r["delta"]) in [0, 10],
    )
    report(
        "predictions",
        "spectral attack tail_db brightness_db sum_spec level_sum_spec",
        ["piano", "model"],
        ["tail_db", "brightness_db"],
    )
    report("singles", "spectral attack tail_db", ["model", "training"], ["tail_db"])
    report(
        "interaction",
        "sum_early sum_late held_late dampers_late spectral",
        ["model", "condition"],
    )
