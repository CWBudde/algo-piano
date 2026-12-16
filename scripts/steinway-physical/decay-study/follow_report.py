#!/usr/bin/env python3
"""Compare model errors on the same valid frames and export the follow-up measurements."""

import csv
import gzip
import json

import numpy as np
from balance88 import load
from refine88 import edges, long, rows
from sweep88 import d, t, test

out = d / "follow"
out.mkdir(exist_ok=True)
path = json.loads((d / "choice.json").read_text())


def save(file, header, items):
    with (out / file).open("w", newline="") as f:
        writer = csv.writer(f, lineterminator="\n")
        writer.writerow(header.split())
        for row in items:
            writer.writerow(
                [
                    round(float(v), 5)
                    if isinstance(v, (float, np.floating)) and np.isfinite(v)
                    else ""
                    if isinstance(v, (float, np.floating))
                    else v
                    for v in row
                ]
            )


def avg(r, m):
    return abs(r[:, m]).mean(1) if m.any() else [np.nan] * 3


def errors():
    prev = None
    keys = []
    pairs = []
    checks = []
    strikes = []
    for row in rows:
        n = int(row["midi"])
        name = row["note"]
        x = load(n)
        i = path[str(n)]
        b = x["b"]
        cfg = x["cfg"][i]
        m = (x["ok"] & test)[:, :50]
        r = x["res"][[0, b, i]]
        late = [np.nan] * 2
        if i != b:
            z = np.load(d / f"checked{n}.npz")
            assert abs(z["y"][:, :50] - x["lev"][i]).max() < 0.1
            r[2] = z["y"][:, :50] - x["ref"][:, :50]
            for a in z["stats"]:
                checks.append([n, name, int(a[0]), *a[1:]])
            lm = x["ok"] & (t >= 10)
            if lm.any():
                late = [abs((y - x["ref"])[lm]).mean() for y in (x["old"], z["y"])]
        keys.append(
            [
                n,
                name,
                int(n in long),
                int(i != b),
                cfg["rate"],
                cfg["loss"],
                cfg["shift"],
                m.sum(),
                *avg(r, m),
                *abs(r[:, :, 1:5]).mean((1, 2)),
                *late,
            ]
        )
        for j, v in enumerate([32, 80, 127]):
            strikes.append([n, name, v, int(i != b), m[j].sum(), *avg(r[:, j], m[j])])
        if prev is not None:
            both = prev[0] & m
            pairs.append(
                [
                    prev[2],
                    name,
                    int(n - 1 in edges),
                    int(prev[3] or i != b),
                    both.sum(),
                    *avg(r - prev[1], both),
                ]
            )
        prev = m, r, name, i != b
    save(
        "keys.csv",
        "midi note long changed rate loss shift frames approved prior revised early_approved early_prior early_revised after10_approved after10_revised",
        keys,
    )
    save(
        "pairs.csv", "lower upper flagged touched frames approved prior revised", pairs
    )
    save(
        "strikes.csv",
        "midi note velocity changed frames approved prior revised",
        strikes,
    )
    save("checks.csv", "midi note rate gain_error min_step peak last_second", checks)
    (out / "parameters.json.gz").write_bytes(
        gzip.compress((d / "refined.json").read_bytes(), mtime=0)
    )


def performance():
    ped = []
    cpu = []
    for mode in ("approved", "prior", "refined"):
        log = (d / f"{mode}.log").read_text()
        assert "PASS" in log and "FAIL" not in log
        ped.extend(
            line.split("measure,")[1].split(",")
            for line in log.splitlines()
            if "measure," in line
        )
    assert len(ped) == 54
    save(
        "pedal.csv",
        "mode rate lowest_midi pedal held_db released_db repeated_db peak",
        ped,
    )
    for state in ("up", "down"):
        for line in (d / f"{state}.log").read_text().splitlines():
            if line.startswith("BenchmarkKeyboard/"):
                desc, it, ns, _, groups, _, size, _, alloc, _ = line.split()
                _, voices, mode = desc.split("/")
                cpu.append(
                    [
                        state,
                        int(voices),
                        mode.split("-")[0],
                        int(it),
                        int(ns),
                        int(float(groups)),
                        int(size),
                        int(alloc),
                    ]
                )
    assert len(cpu) == 72
    save(
        "cpu.csv",
        "pedal notes mode iterations ns_per_block active_groups bytes_per_block allocs_per_block",
        cpu,
    )


if __name__ == "__main__":
    errors()
    performance()
