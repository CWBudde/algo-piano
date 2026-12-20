"""Resample whole keys to measure sensitivity of matched comparisons.

Use the calibration selected by training for each held dynamic. The intervals
describe this single instrument with these shared fits. No re-fitting is done.
"""
import argparse
import csv
import random
from pathlib import Path
from statistics import fmean, median

from mobility_report import DYNAMICS, KEYS, verify


def read(archive, file):
    with (archive / (file + ".csv")).open(newline="") as src:
        return list(csv.DictReader(src))


def key_scores(archive):
    sources = {(r["Trial"], int(r["Held"])): r["Source"] for r in read(archive, "selection")}
    rows = {(r["Trial"], int(r["Key"]), int(r["Held"])): r
            for r in read(archive, "scores") if r["Pass"] == "after"}

    def get(trial, metric, k):
        return fmean(float(rows[sources.get((trial, v), trial), k, v][metric]) for v in DYNAMICS)

    return get


def estimate(values):
    rng = random.Random(20261220)
    n = len(values)
    sample = sorted(fmean(rng.choices(values, k=n)) for _ in range(50000))
    return f"{fmean(values):+.6f} [{sample[1250]:+.6f}, {sample[-1251]:+.6f}]"


def compare(archive):
    verify(archive)
    get = key_scores(archive)
    for first, second in (
        ("wire-fixed-best", "wire-plate-best"),
        ("fixed-best", "plate-best"),
        ("fixed-best", "wire-plate-best"),
        ("wire-plate-00", "wire-plate-best"),
        ("wire-plate-00", "transferred-00"),
        ("wire-plate-best", "balance-02"),
        ("wire-plate-best", "balance-03"),
        ("wire-plate-best", "wire-plate-extended"),
        ("fixed-extended", "wire-plate-extended"),
        ("fixed-best", "balance-02"),
        ("fixed-best", "balance-03"),
    ):
        print(second, "minus", first)
        for metric in ("Score", "Train"):
            delta = [get(second, metric, k)-get(first, metric, k) for k in KEYS]
            print(metric, estimate(delta), sum(3*x < -1e-10 for x in delta), "key wins",
                  f"median {median(delta):+.6f}")
            if metric == "Score":
                print("Consecutive sets of six", *(f"{fmean(delta[i:i+6]):+.6f}"
                                                   for i in range(0, 24, 6)))
                # Post hoc sensitivity checks, retaining all keys in primary scores.
                print("Without 88 and 93", f"{fmean(x for x,k in zip(delta,KEYS) if k not in (88,93)):+.6f}",
                      "without top four", f"{fmean(delta[:-4]):+.6f}")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("archive", type=Path)
    compare(parser.parse_args().archive)
