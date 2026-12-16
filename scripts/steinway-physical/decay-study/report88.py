#!/usr/bin/env python3
"""Summarize paired validation frames, keeping missing tail measurements blank."""

import csv
import gzip
import json

import numpy as np
from select88 import choose, d, load, notes
from sweep88 import mean, screen, t, test, train

out = d / "report"
out.mkdir(exist_ok=True)


def name(n):
    return ["C", "C#", "D", "D#", "E", "F", "F#", "G", "G#", "A", "A#", "B"][
        n % 12
    ] + str(n // 12 - 1)


def avg(x, m):
    return np.mean(np.abs(x[m])) if m.any() else np.nan


def save(file, rows):
    with (out / file).open("w", newline="") as f:
        writer = csv.DictWriter(f, fieldnames=rows[0], lineterminator="\n")
        writer.writeheader()
        for row in rows:
            writer.writerow(
                {
                    k: ("" if not np.isfinite(v) else round(float(v), 5))
                    if isinstance(v, (float, np.floating))
                    else v
                    for k, v in row.items()
                }
            )


data = {n: load(n) for n in notes}
path = choose(data)
simple = choose(data, False)
rows = []
edges = []
strikes = []
checks = []
selected = {}
prev = None
for n, x in data.items():
    i = path[n]
    cfg = x["cfg"][i]
    ref = x["ref"]
    old = x["old"] - ref
    ok = x["ok"]
    assert min(x["corr"]) > 0.9999
    y = other = x["old"]
    if i:
        selected[n] = json.loads((d / f"choice{n}.json").read_text())
        assert all(cfg[k] == selected[n][k] for k in ("rate", "shift", "loss"))
        z = dict(np.load(d / f"check{n}.npz"))
        y = z["y"]
        other = z["other"]
        for sr, dev, step, peak, end, jump, interp in z["checks"]:
            assert dev < 0.01 and step > 0 and peak < 1 and end < -10, (
                n,
                sr,
                dev,
                step,
                peak,
                end,
            )
            checks.append(
                {
                    "midi": n,
                    "note": name(n),
                    "rate": int(sr),
                    "calibration_db": dev,
                    "min_step_db": step,
                    "peak": peak,
                    "last_second_db": end,
                    "max_step_near_80_db": jump,
                    "interpolation_mae_db": interp,
                }
            )
    new = y - ref
    m = ok & test
    a = ok & train
    late = ok & (t >= 8)
    bias = mean(old, a)
    flag = (
        "short"
        if screen(x)
        else "insufficient"
        if a.sum(1).min() < 3
        else "long"
        if sum(bias > 3) >= 2
        else "mixed or close"
    )
    row = {
        "midi": n,
        "note": name(n),
        "root": name(round(n / 3) * 3),
        "screen": flag,
        "selected": "axis" if cfg["rate"] else "loss" if i else "keep",
        "exchange": cfg["rate"],
        "loss_scale": cfg["loss"] if cfg["rate"] else "",
        "shift": cfg["shift"],
        "train_frames": a.sum(),
        "first_second_approved": avg(
            old, (t >= 0.2) & (t < 1) & (t + 0.1 <= x["lengths"][:, None])
        ),
        "first_second_study": avg(
            new, (t >= 0.2) & (t < 1) & (t + 0.1 <= x["lengths"][:, None])
        ),
        "bias_db": np.mean(old[a]) if a.any() else np.nan,
        "best_single_train": x["single"] if screen(x) else np.nan,
        "best_axis_train": x["axis"],
        "test_frames": m.sum(),
        "approved": avg(old, m),
        "single": avg(x["res"][simple[n]], m[:, :40]),
        "study": avg(new, m),
        "study44": avg(other - ref, m) if i else np.nan,
        "late_frames": late.sum(),
        "late_approved": avg(old, late),
        "late_study": avg(new, late),
    }
    vm = m[1:] & m[:-1]
    row.update(
        velocity_approved=avg(np.diff(old, axis=0), vm),
        velocity_study=avg(np.diff(new, axis=0), vm),
    )
    rows.append(row)
    for j, v in enumerate([32, 80, 127]):

        def late_level(signal, j=j, ok=ok):
            if not ok[j, 20:25].all():
                return np.nan
            return 10 * np.log10(np.mean(10 ** (signal[j, 20:25] / 10)))

        strikes.append(
            {
                "midi": n,
                "note": name(n),
                "velocity": v,
                "reference_4_5_db": late_level(ref),
                "approved_4_5_db": late_level(x["old"]),
                "study_4_5_db": late_level(y),
                "source_seconds": x["lengths"][j],
                "correlation": x["corr"][j],
                "test_frames": m[j].sum(),
                "approved": avg(old[j], m[j]),
                "study": avg(new[j], m[j]),
                "late_frames": late[j].sum(),
                "late_approved": avg(old[j], late[j]),
                "late_study": avg(new[j], late[j]),
            }
        )
    if prev is not None:
        both = prev[0] & m
        edges.append(
            {
                "lower": name(n - 1),
                "upper": name(n),
                "changed": int(bool(i or path[n - 1])),
                "frames": both.sum(),
                "approved": avg(old - prev[1], both),
                "study": avg(new - prev[2], both),
            }
        )
    prev = m, old, new
save("keys.csv", rows)
save("neighbors.csv", edges)
save("velocities.csv", strikes)
save("checks.csv", checks)
(out / "parameters.json.gz").write_bytes(
    gzip.compress(json.dumps(selected, allow_nan=False).encode(), mtime=0)
)
