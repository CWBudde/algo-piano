#!/usr/bin/env python3
"""Compare the experimental proxy to the previously measured gated SIMD build."""

import csv
import os
from pathlib import Path

from live_report import d, write

assert os.environ["BATCH"] == "1"
prior = Path(__file__).resolve().parent / "results/cpu"


def records(file, prefix):
    lines = (d / file).read_text().splitlines()
    assert lines[-1] == "PASS"
    return [s.split(prefix, 1)[1].split(",") for s in lines if prefix in s]


holds = records("check.log", "held,")
reference = list(csv.reader((prior / "holds.csv").read_text().splitlines()))[1:]
assert len(holds) == 270 and sorted(holds) == sorted(reference)
diff = records("check.log", "compare,")
assert len(diff) == 12 and all(float(v[4]) == 0 for v in diff if v[2] == "batch")
write(
    "differences.csv",
    [
        dict(zip(("rate", "pedal", "mode", "relative_db", "max_abs"), v, strict=True))
        for v in sorted(diff)
    ],
)
with (prior / "release.csv").open() as f:
    rows = [r for r in csv.DictReader(f) if r["mode"] == "both"]
keys = list(rows[0])[1:4]
metrics = list(rows[0])[4:]
by_key = {tuple(r[k] for k in keys): r for r in rows}
release = []
for _, sr, n, ped, *data in sorted(records("release.log", "measure,")):
    ref = by_key.pop((sr, n, ped))
    result = dict(zip(keys, (sr, n, ped), strict=True))
    for k, value in zip(metrics, data, strict=True):
        result[k] = value
        result["delta_" + k] = round(float(value) - float(ref[k]), 4)
    release.append(result)
assert len(release) == 18 and not by_key
write("release.csv", release)
for k in metrics:
    print(k, max(abs(r["delta_" + k]) for r in release))
