#!/usr/bin/env python3
"""Compare the packed continuous fit with the archived six-key extrapolation."""

import sys
from pathlib import Path

import numpy as np
from attack_study import describe, errors, heldout
from continuous import HERE
from fit import KEYS, OBS, load, render, wav
from playback_study import strikes
from score_study import events, measure


def compare(folder, disk2, revised):
    exe = folder / "render"
    score = events()
    measured = np.isin(score[:, 1], OBS)
    adjacent = (score[:, 1] >= 56) & (score[:, 1] <= 77) & ~measured
    ref = np.stack(
        [
            describe(np.stack([wav(disk2 / "I/src", k, j) for j in range(3)]), k)
            for k in OBS
        ]
    )
    np.set_printoptions(precision=3, suppress=True)
    for path in [HERE / "modal.json.gz", revised]:
        bank = load(path)
        assert sorted(bank) == KEYS
        for note in bank.values():
            assert len(note["Poles"]) == 144
            assert all(p["Rate"] > 0 and p["Hz"] > 0 for p in note["Poles"])
        print(path.name)
        loss = measure(exe, bank, score)
        print("Opening loss", loss[:3])
        print("Medians", np.median(loss[measured]), np.median(loss[adjacent]))
        print("Measured strikes losing >=20 dB", sum(loss[measured] >= 20))
        if path == revised:
            assert abs(np.median(loss[measured]) - np.median(loss[adjacent])) < 3
            assert max(loss[measured]) < 20
        strikes(exe, bank, score[:, :3])
        x = render(exe, {k: bank[k] for k in OBS})
        attack = np.stack([describe(a, k) for k, a in zip(OBS, x, strict=True)])
        print("18 anchor attacks", errors(attack, ref).mean(axis=0))
        heldout(exe, bank, disk2)


if __name__ == "__main__":
    compare(Path(sys.argv[1]), Path(sys.argv[2]), Path(sys.argv[3]))
