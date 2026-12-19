"""Audit the controls, then compare training and held-out G6 measurements."""
import csv
import math
import sys
from itertools import product
from pathlib import Path
from statistics import mean

strengths = (0, .25, 1, 2, 4, 6, 8, 12)
pitches = tuple(1574.5 + i / 8 for i in range(33))
solvers = ("modal", "dwg")
velocities = (32, 80, 127)


def read(path):
    rows = {}
    with open(path) as f:
        for r in csv.DictReader(f):
            stage, v, solver = r.pop("stage"), int(r.pop("velocity")), r.pop("solver")
            r = {k: float(x) for k, x in r.items()}
            assert all(map(math.isfinite, r.values()))
            point = r["low_hz"] if stage.startswith("pitch") else r["strength"]
            assert (stage, point, v, solver) not in rows
            rows[stage, point, v, solver] = r
            assert (r["max_correction"] > 0) == (r["strength"] > 0)
            if stage.startswith("pitch"):
                assert r["strength"] == 0
            else:
                assert r["low_hz"] == 1577.201618
    expected = {(kind + suffix, point, v, s)
                for kind, grid in (("bridge", strengths), ("pitch", pitches))
                for suffix, point, v, s in product(("", "_gap"), grid, velocities, solvers)}
    assert set(rows) == expected
    for stage, name, train in (("bridge", "g6-wires.csv", .495903592),
                               ("bridge_gap", "g6-gap-wires.csv", .493790490)):
        with Path(__file__).with_name(name).open() as f:
            old = {(int(r["velocity"]), r["solver"], int(r["frame"])): r
                   for r in csv.DictReader(f)}
        for v, s in product(velocities, solvers):
            r = rows[stage, 0, v, s]
            for new, prev in (("mean_swell_db", "mean_db"), ("board_swell_db", "board_db"),
                              ("ref_swell_db", "recording_db")):
                rise = float(old[v, s, 9][prev]) - float(old[v, s, 6][prev])
                assert abs(r[new] - rise) < 1e-5, (stage, v, s, new)
        assert abs(average(rows, stage, 0, "objective", (80, 127)) - train) < 1e-7
    return rows


def average(rows, stage, point, metric, vel, engines=solvers):
    return mean(rows[stage, point, v, s][metric] for v, s in product(vel, engines))


def summarize(rows):
    out = csv.writer(sys.stdout, lineterminator="\n")
    out.writerow(["stage", "point", "train_score", "train_env", "train_lr_floor",
                  "train_mono_floor", "pp_score", "pp_env", "pp_lr_floor",
                  "pp_mono_floor", "pp_swell", "mf_swell", "ff_swell"])
    for kind, grid in (("bridge", strengths), ("pitch", pitches)):
        for suffix, point in product(("", "_gap"), grid):
            stage = kind + suffix
            def avg(metric, vel):
                return average(rows, stage, point, metric, vel)
            values = []
            for vel in ((80, 127), (32,)):
                lr = mean(avg(m, vel) for m in ("left_floor", "right_floor"))
                values.extend((avg("objective", vel), avg("env_rmse_db", vel), lr,
                               avg("mono_floor", vel)))
            values.extend(avg("board_swell_db", (v,)) for v in velocities)
            out.writerow([stage, point, *(f"{x:.6f}" for x in values)])


if __name__ == "__main__":
    summarize(read(sys.argv[1]))
