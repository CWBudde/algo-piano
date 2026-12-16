#!/usr/bin/env python3
"""Measure dry held notes against extracted native WAVs. Only cache numerical features."""

import gzip
import json
import subprocess
import sys
import wave
from pathlib import Path

import numpy as np

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE.parents[1] / "pnc-study/mx100a"))
from continuous import SOURCES, partials
from long_decay import FS, T, analyze, frames, power_db
from scale_study import estimate


def read(path):
    with wave.open(str(path)) as f:
        x = np.frombuffer(f.readframes(5 * FS), "<i2").astype(float)
    return np.pad(x, (0, 5 * FS - len(x)))


def level(x):
    return power_db(np.mean(frames(x, T, 2400) ** 2, axis=1) / np.mean(x[:4800] ** 2))


def bands(x, h):
    w = np.hanning(9600)
    s = (
        abs(np.fft.rfft(frames(x, T, 4800) * w)) ** 2
        * 2
        / (9600 * np.sum(w * w) * np.mean(x[:4800] ** 2))
    )
    c = np.pad(s.cumsum(axis=1), ((0, 0), (1, 0)))
    width = np.minimum(0.29 * h[0], np.maximum(9, h * 0.009))
    a, b = np.rint(np.stack([h - width, h + width]) / 5).astype(int).clip(0, 4801)
    return power_db(c[:, b] - c[:, a])


def measure(d, name, prior=False, middle=False):
    bank = (
        HERE.parent
        / "full-range/banks"
        / ("dwg.json.gz" if name == "steinway" else f"dwg-{name}.json.gz")
    )
    data = (
        subprocess.check_output(
            ["git", "show", f"8f7b69f:{bank.relative_to(HERE.parents[2])}"],
            cwd=HERE.parents[2],
        )
        if prior
        else bank.read_bytes()
    )
    keys = json.loads(gzip.decompress(data))
    result = []
    for start in range(60, 84, 8) if middle else range(21, 109, 8):
        jobs = [
            {
                "Key": keys[str(k)],
                "Model": "dwg",
                "Note": k,
                "Rate": FS,
                "Vel": [32, 80, 127],
                "Samples": 5 * FS,
            }
            for k in range(start, start + 8)
        ]
        raw = subprocess.check_output([d / "render"], input=json.dumps(jobs).encode())
        for k, outputs in enumerate(np.frombuffer(raw, "<f4").reshape(8, 3, -1), start):
            paths = [d / name / f"I{k}-{j}.wav" for j in range(3)]
            refs = np.stack(list(map(read, paths)))
            t, b = estimate(refs[:, :FS], k)
            h = partials(k, t if np.isfinite(t) else 0, b if np.isfinite(b) else -9)
            for j, (path, x, y) in enumerate(zip(paths, refs, outputs.astype(float))):
                target, gate, _ = analyze(path, h)
                e = np.where(np.isfinite(gate), level(y) - level(x), np.nan)
                result.append(
                    (
                        k,
                        j,
                        SOURCES[name]["roots"][str(k)][j],
                        e,
                        target,
                        bands(y, h),
                        h,
                        level(x),
                    )
                )
    tag = name + ("-prior" if prior else "")
    out = dict(
        zip(
            ["key", "vel", "root", "error", "ref", "sim", "hz", "rms"],
            map(np.array, zip(*result)),
        )
    )
    if not middle:
        np.savez(d / f"{tag}.npz", **out)
    print(tag, flush=True)
    for lo, hi in [(21, 47), (48, 59), (60, 83), (84, 108)]:
        m = (out["key"] >= lo) & (out["key"] <= hi)
        for t in [2, 3, 4, 4.9]:
            e = out["error"][m][:, T == t].ravel()
            e = e[np.isfinite(e)]
            if e.size:
                print(
                    lo,
                    t,
                    len(e),
                    np.round(
                        [
                            np.mean(abs(e)),
                            np.median(e),
                            np.mean(e < -3),
                            np.mean(e > 3),
                        ],
                        2,
                    ),
                    flush=True,
                )

    return out


if __name__ == "__main__":
    d = Path(sys.argv[1])
    measure(d, "yamaha-c3")
    measure(d, "kawai-grand")
    measure(d, "kawai-grand", True)
