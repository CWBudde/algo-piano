#!/usr/bin/env python3
"""Fixed-loop DWG excitation capacity. See excitation.md for invocation."""

import gzip
import json
import subprocess
import sys
import wave
from pathlib import Path

import numpy as np
from scipy.optimize import minimize

RATE = 48000
FRAME = RATE // 10
BANK = Path(__file__).resolve().parents[1] / "full-range/banks"


def render(binary, key, n, v, frames, forces):
    jobs = [
        {
            "Note": n,
            "Rate": RATE,
            "Samples": frames * FRAME,
            "Model": "dwg",
            "Vel": [v],
            "Key": dict(key, Force=[x.tolist()] * 3),
        }
        for x in forces
    ]
    raw = subprocess.check_output([binary], input=json.dumps(jobs).encode())
    return np.frombuffer(raw, "<f4").reshape(len(jobs), frames, FRAME)


def source(directory, n, layer):
    with wave.open(str(directory / f"I{n}-{layer}.wav")) as f:
        assert (f.getframerate(), f.getnchannels(), f.getsampwidth()) == (RATE, 1, 2)
        frames = min(50, f.getnframes() // FRAME)
        return (
            np.frombuffer(f.readframes(frames * FRAME), "<i2")
            .astype(float)
            .reshape(frames, FRAME)
        )


def measure(binary, key, n, v, frames, x):
    # Include the shipped vector as a separate render to check linearity.
    y = render(binary, key, n, v, frames, np.vstack((np.eye(len(x)), x)))
    gram = []
    for i in range(frames):
        b = y[:, i].astype(float)
        gram.append(b @ b.T / FRAME)
    return np.array(gram)


def cases(args):
    binary, yamaha, kawai, *notes = args
    for n in map(int, notes):
        for sound, directory in zip(("yamaha-c3", "kawai-grand"), (yamaha, kawai)):
            with gzip.open(BANK / f"dwg-{sound}.json.gz") as f:
                key = json.load(f)[str(n)]
            assert not key.get("ExtraHz")
            for layer, v in enumerate([32, 80, 127]):
                ref = source(directory, n, layer)
                x = np.array(key["Force"][layer])
                path = binary.parent / f"excitation-{sound}-{n}-{v}.npy"
                yield sound, n, v, key, ref, x, path


def fit(binary, key, n, v, ref, x, path):
    tri = np.load(path)
    gram = np.zeros((len(ref), 73, 73))
    i, j = np.tril_indices(73)
    gram[:, i, j] = gram[:, j, i] = tri
    base = gram[:, -1, -1]
    g = gram[:, :-1, :-1]
    attack = g[:2].sum(axis=0) / base[:2].sum()
    a = np.linalg.inv(np.linalg.cholesky(attack).T)
    refpow = np.mean(ref**2, axis=1)
    target = 10 * np.log10(np.maximum(refpow / refpow[0], 1e-14))
    valid = np.logical_and.accumulate(target > -48)
    times = np.arange(len(ref))
    train = valid & (times >= 2) & (times < 35)
    early = valid & (times >= 2) & (times < 20)
    late = valid & (times >= 20) & (times < 35)
    test = valid & (times >= 35)

    def loss(z):
        u = x + a @ z
        gu = g @ u
        power = gu @ u
        err = 10 * np.log10(power / power[0]) - target
        deriv = (20 / np.log(10)) * (gu / power[:, None] - gu[0] / power[0]) @ a
        return np.mean(err[train] ** 2), 2 * err[train] @ deriv[train] / train.sum()

    def solve(radius):
        c = {
            "type": "ineq",
            "fun": lambda z: radius**2 - z @ z,
            "jac": lambda z: -2 * z,
        }
        r = minimize(
            loss,
            np.zeros_like(x),
            method="SLSQP",
            jac=True,
            constraints=[c],
            options={"maxiter": 500, "ftol": 1e-8},
        )
        if not r.success:
            print(n, v, r.message, file=sys.stderr)
        assert np.linalg.norm(r.x) < radius + 1e-4
        return x + a @ r.x

    forces = [x, solve(0.05), solve(0.5)]
    ys = render(binary, key, n, v, len(ref), forces).astype(float)
    for radius, y, u in zip([0, 0.05, 0.5], ys, forces):
        py = np.mean(y * y, axis=1)
        err = abs(10 * np.log10(py / py[0]) - target)
        dev = np.linalg.norm(y[:2] - ys[0, :2]) / np.linalg.norm(ys[0, :2])
        disagreement = np.max(abs(10 * np.log10(py / (g @ u @ u)))[valid])
        yield [
            radius,
            dev,
            disagreement,
            *[np.mean(err[m]) if m.any() else np.nan for m in (early, late, test)],
            test.sum(),
        ]


if __name__ == "__main__":
    args = list(map(Path, sys.argv[2:5])) + sys.argv[5:]
    for sound, n, v, key, ref, x, path in cases(args):
        if sys.argv[1] == "measure":
            print(sound, n, v, len(ref), flush=True)
            g = measure(args[0], key, n, v, len(ref), x)
            np.save(path, g[:, *np.tril_indices(73)])
        elif sys.argv[1] == "fit":
            for row in fit(args[0], key, n, v, ref, x, path):
                print(sound, n, v, *row, flush=True)
        else:
            raise ValueError("use measure or fit")
