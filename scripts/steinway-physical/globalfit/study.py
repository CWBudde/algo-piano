#!/usr/bin/env python3
"""Offline fits only. All audio and intermediate data live in scratch."""

import gzip
import json
import subprocess
import sys
from pathlib import Path

import numpy as np

banks = Path(__file__).resolve().parents[1] / "full-range/banks"
notes = np.arange(21, 109)
et = 440 * 2 ** ((notes - 69) / 12)
vel = [32, 56, 80, 127]
models = ["dwg", "modal"]


def bank(model, suffix="-meta-upright"):
    with gzip.open(banks / f"{model}{suffix}.json.gz") as f:
        data = json.load(f)
    return [data[str(n)] for n in notes]


def render(root, m, rows, keys=notes, rate=48000, vs=vel, rms=False):
    size = rate // 5 if rms else rate
    jobs = [
        {
            "Note": int(n),
            "Rate": rate,
            "Samples": size,
            "Vel": vs,
            "Model": m,
            "Key": r,
            "RMS": rms,
        }
        for n, r in zip(keys, rows, strict=True)
    ]
    raw = subprocess.check_output(
        [root / "render"], input=json.dumps(jobs, allow_nan=False).encode()
    )
    x = np.frombuffer(raw, "<f4").reshape(len(rows), len(vs), 2 if rms else size)
    if not np.isfinite(x).all() or (np.abs(x).max(axis=-1) == 0).any():
        raise ValueError("invalid render")
    return x


def refresh(row):
    force = np.array(row["Force"]).reshape(3, 3, 12, 2)
    z = force[..., 0] + 1j * force[..., 1]
    row["Rotate"] = np.angle((z[:-1].conj() * z[1:]).sum(axis=1)).tolist()


def baseline(d):
    for m in models:
        b = bank(m)
        np.save(d / f"{m}-original", render(d, m, b))
        if m == "dwg":
            for key in b:
                refresh(key)
            np.save(d / "rotated", render(d, m, b))
            for key in b:
                key["Dispersive"] = True
            np.save(d / "fallback", render(d, m, b))


if __name__ == "__main__":
    baseline(Path(sys.argv[1]))
