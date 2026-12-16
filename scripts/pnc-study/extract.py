#!/usr/bin/env python3
import sys
from pathlib import Path

import numpy as np
from scipy.signal import resample_poly

from read_collection import Buffer, contents

root = Path(sys.argv[1])
for row in contents(root / "collection.zip"):
    piano, note = row["piano"], row["note"]
    if "Rep" in note:
        continue
    out = root / piano
    out.mkdir(exist_ok=True)
    sounds = []
    for a in row["time"]:
        x = np.ravel(a.array if isinstance(a, Buffer) else a)
        assert np.isfinite(x).all() and len(x) == 88200, (piano, note, x.shape)
        sounds.append(resample_poly(x, 160, 147))
    sounds = np.array(sounds)
    assert len(sounds) == len(row["vel"])
    np.savez(out / (note + ".npz"), v=row["vel"], x=sounds)
    spec = abs(np.fft.rfft(sounds * np.hanning(96000), axis=-1))
    print(
        piano,
        note,
        (np.argmax(spec, axis=1) / 2).tolist(),
        np.max(abs(sounds), axis=1).round(4),
    )
