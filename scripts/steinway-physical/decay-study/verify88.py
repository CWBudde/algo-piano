#!/usr/bin/env python3
"""Verify the selected isolated notes including layers between the fitted strikes."""

import json
from concurrent.futures import ThreadPoolExecutor

import numpy as np
from focus_score import levels
from select88 import d, load
from sweep88 import job, play, t
from verify_dwg import GOAL, V

vel = [1, 32, 56, 79, 80, 81, 103, 127]


def verify(pair):
    k, i = pair
    if not i:
        return
    n = int(k)
    x = load(n)
    cfg = x["cfg"][i]
    checks = []
    for sr, field in [(48000, "Adjust"), (44100, "Adjust44")]:

        def response(sr=sr):
            return play([job(n, cfg, V, sr, 0.2, True)])[0].T

        power, _ = response()
        key = cfg["key"]
        key[field] = [0.0, *(GOAL * np.array(key[field][1:]) / np.sqrt(power)).tolist()]
        power, peaks = response()
        db = 10 * np.log10(power)
        dev = float(abs(10 * np.log10(power / GOAL**2)).max())
        step = float(np.diff(db).min())
        w = play([job(n, cfg, vel, sr, 12)])[0].astype(float)
        peak = float(max(abs(w).max(), peaks.max()))
        end = float(
            10
            * np.log10(
                (np.mean(w[:, -sr:] ** 2, axis=1) / GOAL[np.array(vel) - 1] ** 2).max()
            )
        )
        m = levels(w, sr, t, None)
        # Compare left and right of the middle anchor and deviation from
        # linear interpolation in dB. Only assess audible portions.
        center = (m[4] > -55) & (t < 8)
        jump = float(np.max(abs(m[[3, 5]] - m[4])[:, center]))
        mid = np.stack([(m[1] + m[4]) / 2, (24 * m[4] + 23 * m[7]) / 47])
        interp = float(np.mean(abs(m[[2, 6]] - mid)[(mid > -55) & (t < 8)]))
        checks.append([sr, dev, step, peak, end, jump, interp])
        if sr == 48000:
            y = m[[1, 4, 7]]
            assert np.max(abs(y[:, :40] - x["lev"][i])) < 0.1
            base = play([job(n, x["cfg"][0], vel, sr, 12)])[0].astype(float)
            before = levels(base, sr, t, None)
            assert np.max(abs(before[[1, 4, 7]] - x["old"])) < 0.01
        else:
            other = m[[1, 4, 7]]
    np.savez(d / f"check{n}.npz", checks=checks, y=y, other=other, before=before)
    (d / f"choice{n}.json").write_text(json.dumps(cfg, allow_nan=False))
    print(n, np.round(np.array(checks)[:, 3:], 3).tolist(), flush=True)


if __name__ == "__main__":
    with ThreadPoolExecutor(4) as pool:
        list(pool.map(verify, json.loads((d / "path.json").read_text()).items()))
