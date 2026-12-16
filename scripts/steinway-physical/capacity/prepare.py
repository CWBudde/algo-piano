#!/usr/bin/env python3
"""Read only local Meta Upright v1.0.0 files. Keep layer two out below C7."""

import os
import sys
from pathlib import Path

import full_input

# The parent script copies full_input.py into scratch and enables its
# octave-dependent filter for this library. Fetch must stay local.
full_input.fetch = lambda *args: None

raw = Path(sys.argv[1]).resolve()
source = Path("meta/src")
source.mkdir(exist_ok=True, parents=True)
if not source.parent.joinpath("raw").exists():
    source.parent.joinpath("raw").symlink_to(raw)
elif source.parent.joinpath("raw").resolve() != raw:
    raise ValueError("Meta input directory changed")

for n in map(int, os.environ["NOTES"].split()):
    pitch = ["C", "Cs", "D", "Ds", "E", "F", "Fs", "G", "Gs", "A", "As", "B"][
        n % 12
    ] + str(n // 12 - 1)
    layers = (1, 3, 4, 2) if n < 96 else (2, 3, 4)
    for i, velocity in enumerate(layers):
        filename = f"INSPiano_Vel{velocity:02d}_{pitch}_01.wav"
        full_input.prepare(("meta", n, i, "raw/" + filename, None), [n])
