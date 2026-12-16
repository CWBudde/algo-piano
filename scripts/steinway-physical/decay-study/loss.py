#!/usr/bin/env python3
"""Measure decay capacity of the shipped DWG loops. No output banks or audio."""

import argparse
import csv
import gzip
import json
import subprocess
import sys
import wave
from pathlib import Path

import numpy as np

FS = 48000
BANKS = Path(__file__).resolve().parents[1] / "full-range/banks"
VEL = [32, 80, 127]
TRAIN = [0, 2]
BLOCK = 12000
FIT = 14
END = 20


def reference(folder, note):
    items = []
    for i in range(3):
        with wave.open(str(folder / f"I{note}-{i}.wav")) as f:
            assert (f.getframerate(), f.getsampwidth(), f.getnchannels()) == (FS, 2, 1)
            x = np.frombuffer(f.readframes(BLOCK * END), "<i2").astype(float)
            if len(x) != BLOCK * END or not x[-BLOCK:].any():
                raise ValueError(f"short reference {note} layer {i}")
            items.append(x)
    return np.array(items)


def render(exe, note, key, params, idx, blocks):
    jobs = []
    for p in params:
        loops = np.array(key["Loops"])
        loops[:, 1:3] = p[:6].reshape(2, 3).T
        row = dict(key, Loops=loops.tolist(), Spread=p[6:].tolist())
        jobs.append(
            {
                "Model": "dwg",
                "Note": note,
                "Rate": FS,
                "Samples": blocks * BLOCK,
                "Key": row,
                "Vel": [VEL[i] for i in idx],
            }
        )
    data = subprocess.check_output(
        [exe], input=json.dumps(jobs, allow_nan=False).encode()
    )
    x = np.frombuffer(data, "<f4").reshape(len(jobs), len(idx), -1)
    if not np.isfinite(x).all() or (np.max(abs(x), axis=-1) == 0).any():
        raise ValueError("invalid render")
    return x


def level(x):
    return 10 * np.log10(np.maximum(np.mean(x * x, axis=-1), 1e-20))


def features(x):
    gain = level(x[..., :9600])
    x = x / 10 ** (gain[..., None] / 20)
    frames = np.lib.stride_tricks.sliding_window_view(x[..., : 2 * FS], 4096, axis=-1)[
        ..., ::2048, :
    ]
    spectrum = abs(np.fft.rfft(frames * np.hanning(4096)))[..., :1024]
    return gain, spectrum, level(x.reshape(*x.shape[:-1], -1, BLOCK))


def errors(ref, y):
    gain, spec, db = features(y)
    _, target, curve = ref
    spectral = np.linalg.norm(spec - target, axis=-1) / np.linalg.norm(target, axis=-1)
    return (
        gain,
        spectral[..., :2].mean(axis=-1),
        spectral.mean(axis=-1),
        db - curve[..., : db.shape[-1]],
    )


def variants(p, stage, step):
    yield p
    if stage == "common":
        for sign in [-1, 1]:
            q = p.copy()
            q[:3] *= np.exp(sign * step)
            yield q
            q = p.copy()
            q[:3] = np.maximum(0.005, q[:3] + sign * step * 0.45)
            yield q
        return
    size = {"rates": 3, "pole": 6, "shelf": 9}[stage]
    for i in range(size):
        for sign in [-1, 1]:
            q = p.copy()
            if i < 6:
                q[i] = max(0.005 if i < 3 else 0.00001, p[i] * np.exp(sign * step))
            else:
                q[i] = max(0, p[i] + 2 * sign * step)
                if q[i] == p[i]:
                    continue
            yield q


def study(exe, folder, model, note, writer):
    with gzip.open(BANKS / f"dwg-{model}.json.gz") as f:
        key = json.load(f)[str(note)]
    src = reference(folder, note)
    train = features(src[TRAIN, : FIT * BLOCK])
    p = np.r_[np.array(key["Loops"])[:, 1:3].T.ravel(), key.get("Spread", [0] * 3)]
    baseline = errors(train, render(exe, note, key, [p], TRAIN, FIT))
    probes = {"stock": p}
    for stage in ("common", "rates", "pole", "shelf"):
        for step in (1.0, 0.55, 0.32, 0.18, 0.1, 0.05):
            choices = np.array(list(variants(p, stage, step)))
            a, b, c, d = errors(train, render(exe, note, key, choices, TRAIN, FIT))
            # Each training strike must independently clear the guards.
            ok = (
                (abs(a - baseline[0]) <= 0.3)
                & (b <= baseline[1] + 0.01)
                & (c <= baseline[2] + 0.025)
                & (
                    abs(d[..., 4:8]).mean(-1)
                    <= abs(baseline[3][..., 4:8]).mean(-1) + 0.5
                )
            )
            cost = abs(d[..., 8:]).mean(axis=(1, 2))
            cost[~ok.all(axis=1)] = np.inf
            assert np.isfinite(cost[0])
            p = choices[cost.argmin()]
        probes[stage] = p
    output = render(exe, note, key, probes.values(), range(3), END)
    a, b, c, d = errors(features(src), output)
    for j, stage in enumerate(probes):
        for i, v in enumerate(VEL):
            x = d[j, i]
            writer.writerow(
                [
                    model,
                    note,
                    v,
                    stage,
                    *[
                        f"{u:.6f}"
                        for u in (
                            a[j, i] - a[0, i],
                            b[j, i],
                            c[j, i],
                            abs(x[4:8]).mean(),
                            abs(x[8:FIT]).mean(),
                            abs(x[FIT:]).mean(),
                            x[FIT:].mean(),
                        )
                    ],
                ]
            )
    sys.stdout.flush()


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("renderer", type=Path)
    parser.add_argument("yamaha", type=Path)
    parser.add_argument("kawai", type=Path)
    parser.add_argument("keys", type=int, nargs="+")
    args = parser.parse_args()
    writer = csv.writer(sys.stdout, lineterminator="\n")
    writer.writerow(
        [
            "model",
            "note",
            "vel",
            "stage",
            "gain_delta",
            "attack",
            "spectrum",
            "early",
            "fit",
            "future",
            "bias",
        ]
    )
    for n in args.keys:
        for model, folder in [("yamaha-c3", args.yamaha), ("kawai-grand", args.kawai)]:
            study(args.renderer, folder, model, n, writer)
