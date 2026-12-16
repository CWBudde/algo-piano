#!/usr/bin/env python3
"""Generate one self-contained diagnostic listening report."""

import base64
import csv
import io
import json
import sys
from pathlib import Path

import numpy as np
from scipy.io.wavfile import write

from triads import ACOUSTIC, aligned, clean, data, db


def audio(x, scale):
    y = x[:72000] * scale
    y[-960:] *= np.linspace(1.0, 0.0, 960)
    f = io.BytesIO()
    write(f, 48000, np.rint(32767 * y).astype("<i2"))
    return {
        "sound": base64.b64encode(f.getvalue()).decode(),
        "env": np.round(db((y.reshape(-1, 480) ** 2).mean(axis=1)), 2).tolist(),
    }


def rows(path):
    with open(path) as f:
        return [
            {
                k: float(v) if k.startswith(("gain_", "lag_ms_")) else v
                for k, v in row.items()
            }
            for row in csv.DictReader(f)
        ]


def report(root):
    triads = {(r["piano"], r["id"]): r for r in rows(root / "triads.csv")}
    results = []
    for piano in ACOUSTIC:
        folder = root / piano
        for reg in ("A2", "A3"):
            for r, y, x in data(folder, reg):
                est = aligned(triads[piano, r["id"]], x).sum(0)
                all_audio = [y, est]
                for model in ("modal", "dwg"):
                    path = folder / "renders" / f"{model}-{r['id']}-default-chord.f32"
                    all_audio.append(clean(np.fromfile(path, dtype="<f4")))
                # Match attack RMS. Preserve each signal's subsequent decay.
                signals = np.array(
                    [a / np.sqrt(np.mean(a[:9600] ** 2)) for a in all_audio]
                )
                scale = min(0.12, 0.9 / np.max(abs(signals)))
                results.append(dict(**r, tracks=[audio(a, scale) for a in signals]))
    page = Path(__file__).with_name("listen.html").read_text()
    (root / "listen.html").write_text(
        page.replace("/*DATA*/", json.dumps(results, separators=(",", ":")))
    )


if __name__ == "__main__":
    report(Path(sys.argv[1]))
