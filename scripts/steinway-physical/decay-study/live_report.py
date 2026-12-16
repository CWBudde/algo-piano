#!/usr/bin/env python3
"""Aggregate 48 kHz native and Chromium runs without storing audio."""

import csv
import json
import os
from pathlib import Path

import numpy as np

d = Path(os.environ["D"])
batch = os.getenv("BATCH") == "1"
out = d / ("batch" if batch else "live")
out.mkdir(exist_ok=True)


def write(file, rows):
    with (out / file).open("w", newline="") as stream:
        writer = csv.DictWriter(stream, fieldnames=rows[0], lineterminator="\n")
        writer.writeheader()
        writer.writerows(rows)


def native():
    rows = []
    summary = []
    for mode in ("before", "batch", "cheap") if batch else ("keyboard", "cpu"):
        log = (
            (d / (f"{mode}.log" if batch else f"{mode}-live.log"))
            .read_text()
            .splitlines()
        )
        assert log[-1] == "PASS"
        raw = list(csv.DictReader(log[1 : 121 + 1]))
        assert len(raw) == 120
        for item in raw:
            rows.append({"mode": mode, **item})
        for a, b in [(0, 120), (0, 60), (60, 120), (60, 99), (99, 117), (117, 120)]:
            group = raw[a:b]

            def values(k, group=group):
                return np.array([float(r[k]) for r in group])

            summary.append(
                {
                    "mode": mode,
                    "start": a,
                    "end": b,
                    "blocks": 375 * (b - a),
                    "mean_ms": round(values("mean_ms").mean(), 4),
                    "max_ms": values("max_ms").max(),
                    "over_budget": int(values("over_budget").sum()),
                    "late_finish": int(values("late_finish").sum()),
                    "peak": values("peak").max(),
                }
            )
    write("native-seconds.csv", rows)
    write("native.csv", summary)


def browser():
    rows = []
    seconds = []
    hashes = {}
    for mode in (
        ("vector", "batch", "cheap") if batch else ("original", "vector", "scalar")
    ):
        run = json.loads((d / f"{mode}.browser").read_text())
        x = np.array(run["rows"])
        assert x.shape == (11250, 3) and np.isfinite(x).all()
        hashes[mode] = run["hash"]
        for a, b in [(0, 60), (0, 39), (39, 57), (57, 60)]:
            group = x[
                (np.arange(len(x)) * 256 >= 48000 * a)
                & (np.arange(len(x)) * 256 < 48000 * b)
            ]
            cost, interval, clock = group.T
            rows.append(
                {
                    "mode": mode,
                    "start": a,
                    "end": b,
                    "callbacks": len(cost),
                    "span_s": round((clock[-1] + cost[-1] - clock[0]) / 1000, 4),
                    "mean_ms": round(cost.mean(), 4),
                    "p95_ms": round(np.percentile(cost, 95), 3),
                    "p99_ms": round(np.percentile(cost, 99), 3),
                    "max_ms": round(cost.max(), 3),
                    "over_budget": int((cost > 256 / 48).sum()),
                    "gaps_over_two_periods": int((interval > 512 / 48).sum()),
                    "peak_full_run": round(run["peak"], 7),
                    "simd_calls_full_run": run["calls"],
                }
            )
        for i in range(60):
            group = x[np.arange(len(x)) * 256 // 48000 == i]
            seconds.append(
                {
                    "mode": mode,
                    "second": i,
                    "callbacks": len(group),
                    "mean_ms": round(group[:, 0].mean(), 4),
                    "over_budget": int((group[:, 0] > 256 / 48).sum()),
                    "max_interval_ms": round(group[:, 1].max(), 4),
                }
            )
    if batch:
        residual = json.loads((d / "cheap.browser").read_text())["residual"]
        assert len(residual) == 4 and all(
            np.isfinite(r["relative_db"]) for r in residual
        )
        write("browser-residual.csv", residual)
    write("browser.csv", rows)
    write("browser-seconds.csv", seconds)
    (out / "left-sha256.json").write_text(json.dumps(hashes, indent=2) + "\n")
    assert hashes["vector"] == hashes["batch" if batch else "scalar"], hashes


def matched(name="matched"):
    log = (d / f"{name}.log").read_text().splitlines()
    assert log[-1] == "PASS"
    modes = (
        ("both", "batch", "cheap")
        if batch
        else ("indexed", "fused", "simd", "gate", "both")
    )
    count = 12 * len(modes)
    data = list(csv.DictReader(log[1 : 2 + count]))
    assert len(data) == count
    write(f"{name}-seconds.csv", data)
    summary = []
    for mode in modes:
        cases = [v for v in data if v["mode"] == mode]
        assert len(cases) == 12
        summary.append(
            {
                "mode": mode,
                "blocks": 4500,
                "mean_ms": round(np.mean([float(r["mean_ms"]) for r in cases]), 5),
                "over_budget": sum(int(r["over_budget"]) for r in cases),
                "awake_at_1s": cases[0]["awake"],
                "awake_at_12s": cases[-1]["awake"],
            }
        )
    write(f"{name}.csv", summary)


if __name__ == "__main__":
    matched()
    if batch and (d / "avx.log").exists():
        matched("avx")
    native()
    browser()
