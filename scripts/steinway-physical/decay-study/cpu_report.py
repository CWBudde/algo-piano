#!/usr/bin/env python3
"""Compare matched native CPU runs and validate the waveform hashes."""

import csv
import os
import statistics
from pathlib import Path

d = Path(os.environ["D"])
out = d / "metrics"
out.mkdir(exist_ok=True)


def write(name, header, rows):
    with (out / name).open("w", newline="") as f:
        writer = csv.writer(f, lineterminator="\n")
        writer.writerow(header.split())
        writer.writerows(rows)


def cpu():
    runs = []
    for file in ("up", "down", "bench"):
        for line in (d / f"{file}.log").read_text().splitlines():
            if not line.startswith("Benchmark"):
                continue
            label, it, ns, _, count, unit, size, _, alloc, _ = line.split()
            assert int(it) == 240 and int(size) == int(alloc) == 0
            if file == "bench":
                _, state, n, mode = label.split("/")
                mode = mode.split("-")[0]
                pedal = "down" if state == "true" else "up"
            else:
                _, n, _ = label.split("/")
                mode = "original"
                pedal = file
            runs.append([pedal, int(n), mode, int(ns), unit, int(float(count))])
    assert len(runs) == 108
    write("timings.csv", "pedal notes mode ns_per_block counter value", runs)
    for pedal in ("up", "down"):
        for n in (2, 16, 24):
            times = []
            for mode in ("original", "indexed", "fused", "simd", "gate", "both"):
                vals = [r[3] for r in runs if r[:3] == [pedal, n, mode]]
                assert len(vals) == 3
                times.append(round(statistics.median(vals) / 1e6, 3))
            print(pedal, n, times)


def collect(file, tag):
    lines = (d / file).read_text().splitlines()
    assert lines[-1] == "PASS"
    return sorted(line.split(tag)[1].split(",") for line in lines if tag in line)


def verify():
    hashes = collect("keyboard-held.log", "held,")
    assert len(hashes) == 270 and hashes == collect("cpu-held.log", "held,")
    assert len({tuple(r[:3]) for r in hashes}) == 270
    write("holds.csv", "midi rate velocity sha256", hashes)
    diffs = collect("compare.log", "compare,")
    assert len(diffs) == 24
    write("differences.csv", "rate pedal mode relative_rms_db peak_difference", diffs)
    rows = []
    for mode in ("original", "simd", "both"):
        cases = collect(mode + ".pedal", "measure,")
        assert len(cases) == 18
        if mode == "original":
            base = cases
        for a, b in zip(base, cases):
            assert b[:4] == a[:4]
            rows.append([mode, *b[1:]])
        print(
            mode,
            "max absolute changes",
            [
                max(abs(float(a[j]) - float(b[j])) for a, b in zip(base, cases))
                for j in range(4, 8)
            ],
        )
    write(
        "release.csv",
        "mode rate lowest_midi pedal held_db release_db repeat_db peak",
        rows,
    )


if __name__ == "__main__":
    cpu()
    verify()
