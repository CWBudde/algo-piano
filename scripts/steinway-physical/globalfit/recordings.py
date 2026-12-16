#!/usr/bin/env python3
"""Read the four original Meta layers, preserving their common gain."""

import subprocess
import sys
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

import numpy as np


def take(job):
    root, n, v = job
    name = ["C", "Cs", "D", "Ds", "E", "F", "Fs", "G", "Gs", "A", "As", "B"][
        n % 12
    ] + str(n // 12 - 1)
    path = root / f"INSPiano_Vel0{v}_{name}_01.wav"
    cutoff = min(155, 155 * 2 ** (n // 12 - 5))
    raw = subprocess.check_output(
        [
            "ffmpeg",
            "-v",
            "error",
            "-threads",
            "1",
            "-filter_threads",
            "1",
            "-i",
            str(path),
            "-t",
            "4",
            "-af",
            f"highpass=f={cutoff},highpass=f={cutoff}",
            "-ar",
            "48000",
            "-ac",
            "1",
            "-f",
            "f32le",
            "-",
        ]
    )
    x = np.frombuffer(raw, "<f4")
    p = (x[: min(96000, len(x) // 96 * 96)].reshape(-1, 96) ** 2).mean(axis=1)
    on = np.flatnonzero(
        np.convolve((p >= 0.23**2 * p.max()).astype(int), [1, 1, 1], "valid") == 3
    )[0]
    start = max(0, on - 4) * 96
    return np.pad(x[start : start + 96000], (0, max(0, 96000 + start - len(x))))


if __name__ == "__main__":
    with ThreadPoolExecutor(3) as pool:
        a = list(
            pool.map(
                take,
                [
                    (Path(sys.argv[1]), n, v)
                    for n in range(21, 109)
                    for v in range(1, 5)
                ],
            )
        )
    np.save(sys.argv[2], np.stack(a).reshape(88, 4, 96000))
