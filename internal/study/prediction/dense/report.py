#!/usr/bin/env python3
"""Audit PianoNotesCollection Disk2 and check the dense calibration report."""

import argparse
import csv
import hashlib
import itertools
from pathlib import Path

import numpy as np

KEYS = {57: "A2", 60: "C3", 64: "E3", 69: "A3", 72: "C4", 76: "E4"}
HELD = (40, 80)
ARMS = (3, 6)
SOLVERS = ("modal", "dwg")
HEADER = [
    "midi",
    "held",
    "solver",
    "layers",
    "spectrum",
    "attack",
    "sustain",
    "decay_db",
    "bright_db",
    "wires",
    "cents",
    "strength",
    "stiffness",
    "position",
    "base",
    "weight",
    "lag",
]


def audit(directory):
    """Check all same-key pairs for scalar copies, permitting ±50 ms latency."""
    hashes, ranges, correlations = set(), [], []
    checksum = hashlib.sha256()
    for note in KEYS.values():
        with np.load(directory / (note + ".npz"), allow_pickle=False) as archive:
            np.testing.assert_array_equal(archive["v"], np.arange(30, 91, 10))
            x = archive["x"]
        if x.shape != (7, 96000) or not np.isfinite(x).all():
            raise ValueError(f"{note} needs seven finite 2 s takes at 48 kHz")
        hashes.update(hashlib.sha256(row.tobytes()).digest() for row in x)
        checksum.update(np.rint(1e5 * x).astype("<i4").tobytes())
        levels = 10 * np.log10(np.mean(x**2, axis=1))
        if not (np.diff(levels) > 0).all():
            raise ValueError(f"non-monotone source levels at {note}")
        ranges.append(levels[-1] - levels[0])
        # Normalize over overlapping samples, including partial end blocks.
        f = np.fft.rfft(x, 2**18)
        energy = np.pad(np.cumsum(x**2, axis=1), ((0, 0), (1, 0)))
        lag = np.arange(-2400, 2401)
        a, b = np.maximum(0, lag), np.maximum(0, -lag)
        for i, j in itertools.combinations(range(7), 2):
            dot = np.fft.irfft(f[i] * f[j].conj())[lag]
            ei = energy[i, 96000 - b] - energy[i, a]
            ej = energy[j, 96000 - a] - energy[j, b]
            correlations.append(np.max(np.abs(dot) / np.sqrt(ei * ej)))
    if len(hashes) != 42 or max(correlations) >= 0.99999:
        raise ValueError("possible duplicate source strike")
    expected = "0175049e29f21dd5f3d18bade40b1572521c9048ccdf302cf1ec021c5f9625e4"
    if checksum.hexdigest() != expected:
        raise ValueError(f"unrecognized Disk2 samples {checksum.hexdigest()}")
    print("Source digest", expected)
    print(
        f"{len(hashes)} unique takes, level range {min(ranges):.2f}–"
        f"{max(ranges):.2f} dB, max correlation {max(correlations):.6f}"
    )


def validated(records):
    rows = {}
    for fields in records:
        key, v, solver, n, *values = fields
        idx = int(key), int(v), solver, int(n)
        if idx in rows or len(values) != len(HEADER) - 4:
            raise ValueError(fields)
        numbers = np.array(values, dtype=float)
        if not np.isfinite(numbers).all() or min(numbers[:5]) < 0:
            raise ValueError(fields)
        rows[idx] = values
    if set(rows) != set(itertools.product(KEYS, HELD, SOLVERS, ARMS)):
        raise ValueError("incomplete or unexpected panel")
    for (key, v, solver, n), values in rows.items():
        # Both solvers share mechanics. The three-anchor folds have
        # identical training data and must produce the same settings.
        if values[5:] != rows[key, 40 if n == 3 else v, "modal", n][5:]:
            raise ValueError(f"inconsistent mechanics {key} {v} {solver} {n}")
    return [[*idx, *rows[idx]] for idx in itertools.product(KEYS, HELD, SOLVERS, ARMS)]


def parse(lines):
    boards, rows = {}, []
    for fields in csv.reader(lines):
        if not fields or fields[0] not in ("board", "held"):
            continue
        if fields[0] == "board":
            _, v, n, checks, board = fields
            pair = int(v), int(n)
            if int(checks) != 5184 or pair in boards:
                raise ValueError(fields)
            boards[pair] = board
        else:
            rows.append(fields[1:])
    if (
        set(boards) != set(itertools.product(HELD, ARMS))
        or boards[40, 3] != boards[80, 3]
    ):
        raise ValueError("inconsistent board fits")
    return validated(rows)


def report(rows):
    x = np.array([row[4:9] for row in rows], dtype=float).reshape(6, 2, 2, 2, 5)
    print("Window            spectrum attack sustain decay_dB brightness_dB")
    for label, selection in [
        ("All", x),
        ("40", x[:, 0]),
        ("80", x[:, 1]),
        ("Modal", x[:, :, 0]),
        ("DWG", x[:, :, 1]),
        *zip(KEYS, x),
    ]:
        avg = selection.reshape(-1, 2, 5).mean(axis=0)
        print(f"{label!s:6} three", *[f"{a:.5f}" for a in avg[0]])
        print(f"{label!s:6} six  ", *[f"{a:.5f}" for a in avg[1]])
    strikes = x[..., 0].mean(axis=2)
    print("Improved recordings", np.sum(strikes[..., 1] < strikes[..., 0]))
    for key in [None, *KEYS]:
        a, b = strikes[[k != key for k in KEYS]].mean(axis=(0, 1))
        print(f"Omit {key} {(b / a - 1) * 100:+.2f}%")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--disk2", type=Path)
    parser.add_argument("--log", type=Path, help="go test -v output")
    args = parser.parse_args()
    if args.disk2:
        audit(args.disk2)
    with Path(__file__).with_name("scores.csv").open() as source:
        header, *archive = csv.reader(source)
    if header != HEADER or len(archive) != 48:
        raise ValueError("wrong score archive")
    archive = validated(archive)
    if args.log:
        fresh = parse(args.log.read_text().splitlines())

        def numeric(rows):
            return np.array([row[4:] for row in rows], dtype=float)

        np.testing.assert_allclose(
            numeric(fresh), numeric(archive), atol=2e-6, rtol=1e-8
        )
    report(archive)
