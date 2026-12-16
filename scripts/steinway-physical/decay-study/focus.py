#!/usr/bin/env python3
"""Compare equal optimization budgets, all starting at the listening-approved fit."""

import gzip
import json
import sys
from pathlib import Path

import axis
from fit_dwg import fit

NAME = "yamaha-c3"
APPROVED = Path(__file__).resolve().parent / "results/dwg-yamaha-c3.json.gz"
RATES = (0, 0.2, 0.45, 0.9)


def setup(d):
    for rate in RATES[1:]:
        axis.build(d, rate, folder=str(rate))


def run(d, n, rate):
    root = d / str(rate) if rate else d
    key = json.loads(gzip.decompress(APPROVED.read_bytes()))[str(n)]
    print("exchange", rate, "note", n, flush=True)
    fit(root, NAME, n, 10, baseline=d, initial=key)


if __name__ == "__main__":
    d = Path(sys.argv[1])
    if len(sys.argv) == 2:
        setup(d)
    else:
        run(d, int(sys.argv[2]), float(sys.argv[3]))
