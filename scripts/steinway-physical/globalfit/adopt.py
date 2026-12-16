#!/usr/bin/env python3
"""Pack and replay the approved 24-order bass and Meta dynamics fits in scratch."""

import csv
import gzip
import json
import sys
from pathlib import Path

import numpy as np
from evaluate import reference
from levels import V, law, rates
from study import bank, notes, refresh, render


def sweep(d, m, rows, keys):
    return np.stack(
        [
            render(
                d / "rendering", m, rows, keys=keys, rate=sr, vs=V.tolist(), rms=True
            )
            for sr in rates
        ]
    )


def score(rows):
    return [
        np.mean([layer[k] for layer in rows])
        for k in ("Score", "Spectrum", "Attack", "Late")
    ]


def pack(d, name, m, meta, csvout):
    suffix = "" if name == "steinway" else "-" + name
    rows = bank(m, suffix)
    keys = notes if name == "meta-upright" else notes[:27]
    if m == "dwg":
        for i, n in enumerate(notes[:27]):
            if rows[i].get("ExtraHz"):
                raise ValueError("use original 12-order input")
            log = json.loads((d / name / f"{n}.json").read_bytes())
            trial = log["trial"]
            a = score(log["original"])
            b = score(trial["Measures"])
            if not (b[0] < a[0] and b[1] < a[1]):
                raise ValueError((name, n, a, b))
            csvout.writerow([name, n, *a, *b])
            for tag in ("ExtraHz", "ExtraForce"):
                rows[i][tag] = trial["Note"][tag]
            if len(rows[i]["ExtraHz"]) != 12:
                raise ValueError(n)
        if name == "meta-upright":
            for key in rows:
                refresh(key)
    target = (
        meta
        if name == "meta-upright"
        else np.broadcast_to(
            np.interp(V, [0, 32, 80, 127], [0, 0.26, 0.55, 1]) * 3000 / 32768, (27, 127)
        )
    )
    for k in rows[: len(keys)]:
        k.pop("Adjust", None)
        k.pop("Adjust44", None)
    samples = sweep(d, m, rows[: len(keys)], keys)
    for i, k in enumerate(rows[: len(keys)]):
        for j, adj in enumerate(["Adjust", "Adjust44"]):
            k[adj] = [0.0, *(target[i] / np.sqrt(samples[j, i, :, 0])).tolist()]
    data = json.dumps(
        dict(zip(map(str, notes), rows)), allow_nan=False, separators=(",", ":")
    ).encode()
    file = d / "banks" / f"{m}{suffix}.json.gz"
    file.write_bytes(gzip.compress(data, mtime=0))
    restored = json.loads(gzip.decompress(file.read_bytes()))
    y = sweep(d, m, [restored[str(n)] for n in keys], keys)
    db = 10 * np.log10(y[..., 0])
    step = np.diff(db, axis=-1).min()
    deviation = abs(db - 20 * np.log10(target)).max()
    peak = y[..., 1].max()
    print(name, m, "min step, max deviation, peak", step, deviation, peak, flush=True)
    if not (step > 0 and deviation < 0.01 and peak < 1):
        raise ValueError(name)
    np.save(d / f"{m}{suffix}-sweep", y)


def main(d, source):
    (d / "banks").mkdir(exist_ok=True)
    goal = law(reference(source))["local"]
    with (d / "bass.csv").open("w", newline="") as f:
        out = csv.writer(f, lineterminator="\n")
        out.writerow(
            [
                "sound",
                "midi",
                *[
                    f"{metric}{order}"
                    for order in (12, 24)
                    for metric in ("score", "spectrum", "attack", "late_db")
                ],
            ]
        )
        for name in [
            "meta-upright",
            "kawai-grand",
            "steinway",
            "salamander",
            "yamaha-c3",
        ]:
            pack(d, name, "dwg", goal, out)
        pack(d, "meta-upright", "modal", goal, out)


if __name__ == "__main__":
    main(*map(Path, sys.argv[1:]))
