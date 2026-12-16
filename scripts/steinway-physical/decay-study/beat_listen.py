#!/usr/bin/env python3
"""Make a level-matched DWG pair for the two-key listening comparison."""

import json
import sys
from pathlib import Path

import numpy as np
from compare import export

# isort: split
# beat_fit adds a directory with a different compare.py to sys.path.
from beat_fit import approved
from fit_dwg import FS, render
from focus import NAME

TAGS = ("approved", "experiment")


def notes(d, out):
    out.mkdir(parents=True, exist_ok=False)
    clips = []
    for n in (65, 76):
        root = d / "0.45"
        key = json.loads((root / f"{NAME}-{n}.json").read_text())["key"]
        pair = np.stack(
            [
                render(path, n, [row], [80, 32, 127], seconds=10)[0]
                for path, row in [(d, approved(n)), (root, key)]
            ]
        )
        pair[:, :, -4800:] *= np.linspace(1, 0, 4800)
        clips.append(np.pad(pair, ((0, 0), (0, 0), (0, FS // 2))).reshape(2, -1))
    export(out, "notes", np.concatenate(clips, axis=1), TAGS)


def passage(d, out):
    pair = np.stack([np.fromfile(d / f"{name}.f32", "<f4") for name in TAGS])
    assert pair.shape == (2, 1833600)
    export(out, "prelude", pair, TAGS)
    (out / "listen.html").write_bytes(
        Path(__file__).with_name("beat_listen.html.in").read_bytes()
    )


if __name__ == "__main__":
    {"notes": notes, "passage": passage}[sys.argv[1]](*map(Path, sys.argv[2:]))
