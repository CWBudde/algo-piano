"""Audit and summarize the fixed-calibration Steinway contact comparison."""
import csv
import math
import sys
from itertools import product
from pathlib import Path
from statistics import mean

panel = (33, 39, 40, 60, 70, 88)
keys = (*panel, 91)
velocities = (32, 80, 127)
solvers = ("modal", "dwg")
stages = ("native", "fixed", "position", "difference", "relative",
          "position4", "difference4", "relative4")


def read(path):
    rows = {}
    with open(path) as f:
        for r in csv.DictReader(f):
            k = int(r.pop("midi")), int(r.pop("velocity")), r.pop("model"), r.pop("stage")
            assert k not in rows
            x = {name: float(value) for name, value in r.items()}
            assert all(map(math.isfinite, x.values()))
            assert x["peak_n"] > 0 and x["wire_mps"] > 0 and x["motion_m"] > 0
            assert 0 < x["active_ms"] <= x["last_ms"] + 1e-6 and x["episodes"] >= 1
            assert abs(x["impulse_ns"] - x["mass_kg"]*(x["launch_mps"]-x["exit_mps"])) < 1e-9
            x["objective"] = .5*(x["spectrum"]+x["stereo_error"])
            x["brightness_error"] = abs(x["brightness_db"])
            x["rebound"] = -x["exit_mps"]/x["launch_mps"]
            rows[k] = x
    assert set(rows) == set(product(keys, velocities, solvers, stages))
    return rows


def verify(rows, archived=True):
    with Path(__file__).with_name("steinway.csv").open() as f:
        controls = {(int(r["midi"]), int(r["velocity"]), r["model"]): r
                    for r in csv.DictReader(f) if r["stage"] == "combined"}
    with Path(__file__).with_name("g6-joint.csv").open() as f:
        for r in csv.DictReader(f):
            if r["stage"] == "gaps" and r["velocity"] == r["held"]:
                controls[91, int(r["held"]), r["solver"]] = dict(
                    spectrum=r["mono"], stereo_error=r["power"], g6_swell_db=r["board_swell_db"],
                    g6_ref_db=r["ref_swell_db"])
    assert set(controls) == set(product(keys, velocities, solvers))
    for (key, v, solver), control in controls.items():
        def get(stage):
            return rows[key, v, solver, stage]
        for metric in ("spectrum", "attack", "sustain", "stereo_error", "g6_swell_db", "g6_ref_db"):
            if archived and metric in control:
                assert abs(get("native")[metric]-float(control[metric])) < 1e-6, (key, v, solver, metric)
        for stage in stages:
            row = get(stage)
            for name in ("wires", "width", "loss", "memory", "mass_kg", "launch_mps", "g6_ref_db"):
                assert row[name] == rows[key, v, "modal", "native"][name]
        for name in ("impulse_ns", "peak_n", "active_ms", "exit_mps"):
            assert get("fixed")[name] == rows[key, v, "modal", "fixed"][name]
        if archived and get("native")["steps"] == 1:
            for field in ("spectrum", "stereo_error", "peak_n", "impulse_ns"):
                assert abs(get("difference")[field]-get("native")[field]) < 1e-7
        if get("native")["loss"] == 0:
            for suffix in ("", "4"):
                assert get("relative"+suffix) == get("position"+suffix) == get("difference"+suffix)


def summarize(rows):
    out = csv.writer(sys.stdout, lineterminator="\n")
    metrics = ("objective", "spectrum", "stereo_error", "attack", "sustain", "brightness_error",
               "impulse_ns", "peak_n", "active_ms", "rebound", "motion_m", "wire_mps")
    out.writerow(["group", "stage", *metrics])
    for name, kk, vv, ss in [
            ("panel", panel, velocities, solvers),
            *((s, panel, velocities, (s,)) for s in solvers),
            *((str(v), panel, (v,), solvers) for v in velocities),
            *((str(k), (k,), velocities, solvers) for k in keys)]:
        for stage in stages:
            subset = [rows[k, v, s, stage] for k, v, s in product(kk, vv, ss)]
            out.writerow([name, stage, *(f"{mean(x[m] for x in subset):.7f}" for m in metrics)])
    # Keep the second calibration separate and expose opposite signs in
    # the two solvers. A zero mean change can conceal large discrepancies.
    for v, s in product(velocities, solvers):
        x = rows[91, v, s, "native"]
        changes = " ".join(f"{t}={rows[91, v, s, t]['g6_swell_db']:+.3f}" for t in stages)
        print(f"G6 {v} {s} recorded={x['g6_ref_db']:+.3f} {changes}", file=sys.stderr)
    for a, b in (("fixed", "position"), ("difference", "relative"), ("difference4", "relative4")):
        pairs = [(k, v) for k, v in product(panel, velocities)
                 if a == "fixed" or rows[k, v, "modal", "native"]["loss"] > 0]
        for metric in ("objective", "attack"):
            scores = [[mean(rows[k, v, s, stage][metric] for s in solvers)
                       for k, v in pairs] for stage in (a, b)]
            change = mean(scores[1])/mean(scores[0]) - 1
            wins = sum(y < x for x, y in zip(*scores))
            print(f"{a} to {b} {metric} {change:+.4%} wins={wins}/{len(pairs)}", file=sys.stderr)


if __name__ == "__main__":
    data = read(sys.argv[1])
    verify(data, archived="--current" not in sys.argv[2:])
    summarize(data)
