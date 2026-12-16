#!/usr/bin/env python3
"""Measure isolated held notes at the actual velocities used in the listening test."""

import json
import subprocess
import sys
from pathlib import Path

import numpy as np
from fit import BANKS, MX, NAMES, OBS, load

HERE = Path(__file__).resolve().parent


def events():
    score = np.loadtxt(HERE / "../../kawai-dwg/listen/prelude.txt", dtype=int)
    strikes = []
    sustain = False
    # Duration until release without sustain, pedal lift after release or
    # next attack on that pitch, whichever first ends the original strike.
    active = {}
    down = set()
    for frame, key, velocity in score.tolist():
        if key < 0:
            sustain = velocity >= 64
        elif velocity:
            if key in active:
                active[key][3] = frame
            active[key] = [frame, key, velocity, None]
            strikes.append(active[key])
            down.add(key)
        else:
            down.discard(key)
        if not sustain:
            for n in active.keys() - down:
                active.pop(n)[3] = frame
    assert len(strikes) == 302 and not active
    return np.array(strikes)


def measure(exe, bank, strikes):
    # One isolated note at a time. No note-off, pedal, room or MP3 encoding.
    jobs = [
        {
            "Key": bank[k],
            "Model": "modal",
            "Note": k,
            "Vel": strikes[strikes[:, 1] == k, 2].tolist(),
            "Samples": 19200,
            "Rate": 48000,
        }
        for k in sorted(set(strikes[:, 1].tolist()))
    ]
    raw = subprocess.check_output([exe], input=json.dumps(jobs).encode())
    x = np.frombuffer(raw, "<f4").astype(float).reshape(len(strikes), 4, 4800)
    rms = np.sqrt(np.mean(x * x, axis=2))
    assert np.all(np.isfinite(rms)) and np.all(rms > 0)
    loss = 20 * np.log10(rms[:, 0] / rms[:, 3])
    return loss[np.argsort(np.argsort(strikes[:, 1], kind="stable"))]


def main(exe):
    strikes = events()
    duration = (strikes[:, 3] - strikes[:, 0]) / 48000
    measured = np.isin(strikes[:, 1], OBS)
    long = duration >= 0.4
    near = (strikes[:, 1] >= 56) & (strikes[:, 1] <= 77)
    print(
        "counts measured, predicted neighbors, all",
        measured.sum(),
        (near & ~measured).sum(),
        len(strikes),
    )
    print(
        ">=400ms", (measured & long).sum(), (near & ~measured & long).sum(), long.sum()
    )
    print("held losses at score velocities, median dB")
    for name in [MX, *NAMES]:
        suffix = "" if name == "steinway" else "-" + name
        bank = load(
            HERE / "modal.json.gz" if name == MX else BANKS / f"modal{suffix}.json.gz"
        )
        loss = measure(exe, bank, strikes)
        print(
            name,
            np.round(
                [
                    np.median(loss[subset])
                    for subset in (
                        measured,
                        near & ~measured,
                        measured & long,
                        near & ~measured & long,
                    )
                ],
                2,
            ),
        )
        if name in (MX, "meta-upright"):
            print("losses 1st chord", loss[:3].round(2))
            print(
                "by pitch",
                [
                    (k, round(float(np.median(loss[strikes[:, 1] == k])), 1))
                    for k in OBS
                ],
            )
            print(
                ">=20dB loss over long measured", (long & measured & (loss >= 20)).sum()
            )
            print(
                ">=20dB loss over long neighbors",
                (long & near & ~measured & (loss >= 20)).sum(),
            )


if __name__ == "__main__":
    main(Path(sys.argv[1]) / "render")
