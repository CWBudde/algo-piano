#!/usr/bin/env python3
"""Match whole passages with one constant gain each. Never normalize individual notes."""

import sys
import wave
from pathlib import Path

import numpy as np


def write(root, output):
    output.mkdir(exist_ok=True, parents=True)
    signals = {}
    for model in ("modal", "dwg"):
        for variant in ("original", "study"):
            name = f"{model}-{variant}"
            x = np.fromfile(root / f"{name}.f32", dtype="<f4").astype(float)
            assert len(x) == round(38.2 * 48000) and np.isfinite(x).all()
            signals[name] = x / np.sqrt(np.mean(x * x))
    gain = min(0.08, 0.94 / max(abs(x).max() for x in signals.values()))
    for name, x in signals.items():
        path = output / f"{name}.wav"
        with wave.open(str(path), "wb") as f:
            f.setparams((1, 2, 48000, 0, "NONE", "NONE"))
            f.writeframes(np.rint(x * gain * 32767).astype("<i2").tobytes())
        with wave.open(str(path)) as f:
            y = np.frombuffer(f.readframes(f.getnframes()), "<i2") / 32767.0
            assert len(y) == len(x) and abs(y).max() < 0.95
            assert abs(np.sqrt(np.mean(y * y)) - gain) < 1e-6
            print(name, len(y) / 48000, 20 * np.log10(gain), abs(y).max())


if __name__ == "__main__":
    write(*map(Path, sys.argv[1:]))
