#!/usr/bin/env python3
"""Read the ten original native banks and measure isolated renders in memory."""

import gzip
import json
import subprocess
import sys
from pathlib import Path

import numpy as np

sounds = ["steinway", "salamander", "kawai-grand", "meta-upright", "yamaha-c3"]
keys = np.arange(21, 109)
et = 440 * 2 ** ((keys - 69) / 12)
banks = Path("scripts/steinway-physical/full-range/banks")


def read(model, name):
    suffix = "" if name == "steinway" else "-" + name
    with gzip.open(banks / (model + suffix + ".json.gz")) as f:
        bank = json.load(f)
    return [bank[str(n)] for n in keys]


def predict(label, x, step):
    # For libraries sampled in minor thirds, exclude all shifted derivatives.
    x = x[::step]
    middle = x[1:-1]
    near = abs(middle - (x[2:] + x[:-2]) / 2)
    flat = abs(middle - [np.median(np.delete(x, i)) for i in range(1, len(x) - 1)])
    print(
        label,
        "flat, local, wins, n",
        round(np.median(flat), 4),
        round(np.median(near), 4),
        sum(near < flat),
        len(near),
    )


def conditioning(poles):
    # Unit-normalized damped exponentials with both frequency signs.
    z = np.array([complex(-p["Rate"], 2 * np.pi * p["Hz"]) for p in poles])
    assert len(set(z)) == 144
    assert all(any(p["X"] + p["Y"]) for p in poles)
    z = np.r_[z, z.conj()]
    s = (z.conj()[:, None] + z) / 48000
    gram = np.expm1(95232 * s) / np.expm1(s)
    norm = np.sqrt(gram.diagonal().real)
    eig = np.linalg.eigvalsh(gram / np.outer(norm, norm))
    return np.sqrt(np.maximum(0, eig) / eig[-1])


def spatial(d):
    hz = np.array(d["Hz"])
    m = int(44100 / hz[0] + 0.5)
    active = (hz < 19404) & (2 * np.arange(1, 13) + 1 <= m)
    force = np.array(d["Force"]).reshape(3, 3, 12, 2)
    z = force[..., 0] + 1j * force[..., 1]
    assert not np.any(z[:, :, ~active])
    assert all(min(d[k][1:]) > 0 for k in ("Adjust", "Adjust44"))
    inner = (z[:-1].conj() * z[1:]).sum(axis=1)
    delta = np.angle(inner * np.exp(-1j * np.array(d["Rotate"])))
    return active.sum(), abs(delta[:, active]).ravel()


def audio(x, model, step):
    power = (x.reshape(88, 5, 2, -1) ** 2).mean(axis=-1)
    assert np.isfinite(power).all() and power.min() > 0
    rms = np.sqrt(power[:, :, 0])
    assert (np.diff(rms, axis=1) > 0).all()
    target = np.array([0.26, 0.55, 1]) * 3000 / 32768
    print(model, "max anchor dB", abs(20 * np.log10(rms[:, ::2] / target)).max())
    spec = abs(np.fft.rfft(x[:, :, :9600] * np.hanning(9600))) ** 2
    centroid = (spec @ (5 * np.arange(4801))) / spec.sum(axis=-1)
    b = np.log2(centroid / et[:, None])
    print(
        model,
        "brighter hard, ordered anchors, ordered five, median steps",
        sum(b[:, 4] > b[:, 0]),
        sum((np.diff(b[:, ::2]) > 0).all(axis=1)),
        sum((np.diff(b) > 0).all(axis=1)),
        np.median(np.diff(b[:, ::2]), axis=0),
    )
    predict(model + " brightness", b[:, 2], step)
    predict(model + " hard-soft", b[:, 4] - b[:, 0], step)
    predict(model + " decay dB", 10 * np.log10(power[:, 2, 1] / power[:, 2, 0]), step)
    return b


def main():
    raw = subprocess.check_output([sys.argv[1], *sounds])
    strikes = np.frombuffer(raw, dtype="<f4").reshape(5, 2, 88, 5, 19200)
    sv, orders, angles, rates = [], [], [], []
    for name, pair in zip(sounds, strikes):
        print(name)
        step = 3 if name in ("salamander", "yamaha-c3") else 1
        dwg, modal = [read(m, name) for m in ("dwg", "modal")]
        loops = np.array([d["Loops"] for d in dwg])
        freq, loss, treble, stiffness = np.median(loops, axis=1).T
        predict("pitch cents", 1200 * np.log2(freq / et), step)
        for label, x in [("B", stiffness), ("loss", loss), ("treble", treble)]:
            predict(label, np.log2(x), step)
        predict("shift cycles", np.array([d["Shift"][0] for d in modal]) * et, step)
        if name == "meta-upright":
            print("B 95-97", stiffness[74:77])
        for d in modal:
            sv.append(conditioning(d["Poles"]))
            rates.extend(p["Rate"] for p in d["Poles"])
        for d in dwg:
            k, err = spatial(d)
            orders.append(k)
            angles.append(err)
        print("rotation mismatches", sum(a.max() > 1e-5 for a in angles[-88:]))
        for x, m in zip(pair, ("dwg", "modal")):
            audio(x.astype(float), m, step)
    print("rates", len(rates), rates.count(0.19), rates.count(145))
    for cutoff in (0.01, 0.001, 0.0001):
        weak = np.array(sv) < cutoff
        print(cutoff, weak.sum(), weak.any(axis=1).sum())
    print("orders", sum(k < 12 for k in orders), 5280 - sum(orders), orders[87::88])
    diff = np.concatenate(angles)
    print("rotate", len(diff), sum(diff > 1e-5), sum(diff > 0.1), diff.max())


if __name__ == "__main__":
    main()
