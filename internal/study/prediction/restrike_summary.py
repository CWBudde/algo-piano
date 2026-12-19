"""Audit continuous Steinway restrikes against isolated contact controls."""
import csv
import math
import sys
from itertools import product
from pathlib import Path
from statistics import median, quantiles

keys = (33, 39, 40, 60, 70, 88)
vel = (32, 80, 127)
models = ("modal", "dwg")
delays = (125, 250, 500)


def read(path, feedback=None):
    with open(feedback or Path(__file__).with_name("hammer-feedback.csv")) as f:
        controls = {(int(r["midi"]), int(r["velocity"]), r["model"]): r
                    for r in csv.DictReader(f) if r["stage"] == "native"}
    rows = {}
    with open(path) as f:
        for r in csv.DictReader(f):
            model = r.pop("model")
            key, a, b, delay, phase = (int(r[k]) for k in ("midi", "first", "second", "base_ms", "phase"))
            idx = key, a, b, model, delay, phase
            assert idx not in rows
            x = {name: float(v) for name, v in r.items()}
            assert all(map(math.isfinite, x.values()))
            ref = controls[key, b, model]
            assert x["solo_ns"] == float(ref["impulse_ns"]) > 0
            assert x["solo_n"] == float(ref["peak_n"]) > 0
            assert x["solo_episodes"] == int(ref["episodes"])
            assert x["episodes"] >= 1 and x["impulse_ns"] > 0 and x["peak_n"] > 0
            assert abs(x["delay_samples"] - delay*48 - phase*3000/x["hz"]) < .50001
            x["shift_ms"] = x["shift_samples"]/48
            x["impulse_pct"] = 100*(x["impulse_ns"]/x["solo_ns"]-1)
            x["peak_pct"] = 100*(x["peak_n"]/x["solo_n"]-1)
            # J = mass * (launch speed + rebound speed) after separation.
            x["rebound_ratio"] = x["impulse_ns"]/(float(ref["mass_kg"])*float(ref["launch_mps"])) - 1
            assert x["rebound_ratio"] > 0
            rows[idx] = x
    assert set(rows) == set(product(keys, vel, vel, models, delays, range(16)))
    for k, a, b, d, p in product(keys, vel, vel, delays, range(16)):
        left, right = (rows[k, a, b, m, d, p] for m in models)
        for field in ("hz", "delay_samples"):
            assert left[field] == right[field]
    return rows


def summarize(label, rows):
    values = list(rows)
    def span(field):
        x = [abs(r[field]) for r in values]
        return f"{median(x):.4f}/{quantiles(x, n=10, method='inclusive')[8]:.4f}"
    changed = sum(r["episodes"] != r["solo_episodes"] for r in values)
    faster = sum(r["rebound_ratio"] > 1 for r in values)
    print(label, len(values), *(span(k) for k in fields), changed, faster)


fields = ("shift_ms", "impulse_pct", "peak_pct", "mix_db", "added_db", "relative_rms", "aligned_rms")
if __name__ == "__main__":
    data = read(*sys.argv[1:])
    print("absolute median/p90", *fields, "changed_episodes", "faster_rebound")
    summarize("all", data.values())
    for i, groups in ((0, keys), (3, models), (4, delays)):
        for group in groups:
            summarize(group, (r for idx, r in data.items() if idx[i] == group))
    for pair in product(vel, repeat=2):
        summarize(pair, (r for idx, r in data.items() if idx[1:3] == pair))
    for model in models:
        summarize((model, 127, 32), (r for idx, r in data.items() if idx[1:4] == (127, 32, model)))
        sweep = [data[60, 127, 32, model, 125, p] for p in range(16)]
        print(model, "C4 loud-soft, impulse range at 125 ms")
        for r in (min(sweep, key=lambda x: x["impulse_pct"]), max(sweep, key=lambda x: x["impulse_pct"])):
            print(r["delay_samples"]/48, r["impulse_pct"], r["episodes"])
    pairs = [(r, data[k, a, b, "dwg", d, p]) for (k, a, b, m, d, p), r in data.items() if m == "modal"]
    print("same impulse direction", sum(a["impulse_pct"]*b["impulse_pct"] > 0 for a, b in pairs), "of", len(pairs))
    print("largest rebound/launch", max(r["rebound_ratio"] for r in data.values()))
