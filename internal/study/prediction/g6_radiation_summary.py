"""Check the G6 polarization/radiation comparison against the clearance fit."""
import csv
import math
import re
import sys
from itertools import product
from pathlib import Path
from statistics import mean

from g6_joint_summary import average, solvers, velocities

stages = ("gaps", "axis", "rock", "flat", "combined", "swap_flat")


def read(path):
    data = {}
    with open(path) as f:
        for r in csv.DictReader(f):
            k = int(r.pop("held")), r.pop("stage"), int(r.pop("velocity")), r.pop("solver")
            assert k not in data
            x = {name: float(value) for name, value in r.items()}
            assert all(map(math.isfinite, x.values()))
            assert abs(x["objective"] - .5*(x["mono"]+x["power"])) < 2e-9
            x["swell_error"] = abs(x["board_swell_db"]-x["ref_swell_db"])
            x["target_error"] = abs(x["target_relative_db"]-x["ref_target_relative_db"])
            for name in ("peak_hz", "ref_peak_hz"):
                assert x[name] == 0 or abs(x[name]-1575.5) < .75
            data[k] = x
    assert set(data) == set(product(velocities, stages, velocities, solvers))
    return data


def verify(data, log):
    text = Path(log).read_text()
    controls = {}
    with Path(__file__).with_name("g6-joint.csv").open() as f:
        for r in csv.DictReader(f):
            if r["stage"] == "gaps":
                controls[int(r["held"]), int(r["velocity"]), r["solver"]] = r
    pattern = (r"^(\d+) (\w+) exchange=(\S+) cents=(\S+) loss=(\S+) "
               r"side=(\S+) rock=(\S+) resonant=(\w+) train=([\d.]+)")
    fits = {}
    for h, stage, *fields, res, train in re.findall(pattern, text, re.M):
        held = int(h)
        assert (held, stage) not in fits
        fits[held, stage] = tuple(map(float, fields))
        exchange, cents, loss, side, rock = fits[held, stage]
        assert res == ("true" if stage in ("rock", "combined") else "false")
        if exchange == 0:
            assert cents == loss == side == 0
        else:
            assert exchange in (.45, 2, 6) and cents in (-4, -2, 0, 2, 4) and loss in (.35, 1)
        assert {side, rock} <= {-1, -.5, 0, .5, 1}
        if stage in ("rock", "gaps"):
            assert exchange == 0
        if stage in ("axis", "gaps"):
            assert rock == 0
        assert abs(average(data, held, stage, "objective", True)-float(train)) < 2e-8
    assert set(fits) == set(product(velocities, stages))
    for h in velocities:
        assert fits[h, "combined"] == fits[h, "swap_flat"]
        scores = {stage: average(data, h, stage, "objective", True) for stage in stages}
        for a, b in (("axis", "gaps"), ("rock", "gaps"), ("flat", "axis"),
                     ("flat", "swap_flat"), ("combined", "rock")):
            assert scores[a] <= scores[b] + 1e-8
        for v, s in product(velocities, solvers):
            ctrl = controls[h, v, s]
            baseline = data[h, "gaps", v, s]
            for k in baseline.keys() & ctrl.keys():
                assert abs(baseline[k]-float(ctrl[k])) < 1e-6, (h, v, s, k)
            for stage in stages:
                r = data[h, stage, v, s]
                assert r["strength"] == baseline["strength"]
                for k in ("ref_swell_db", "ref_target_relative_db", "ref_peak_hz"):
                    assert r[k] == baseline[k]
                if stage == "combined" and fits[h, stage][-2:] == (0, 0):
                    assert r == data[h, "swap_flat", v, s]

    bounds = {}
    pattern = r"^(\d+) audit resonant=(\w+) count=(\d+) min_worst_db=\[([^\]]+)\]"
    for h, res, count, values in re.findall(pattern, text, re.M):
        held = int(h)
        assert count == "755" and res in ("true", "false")
        modal, dwg, shared = map(float, values.split())
        assert 0 <= modal <= shared and 0 <= dwg <= shared
        # Fitted outputs are members of the grid, so cannot beat its minimum.
        for stage in (("combined", "rock") if res == "true" else ("gaps", "axis", "flat", "swap_flat")):
            worst = [max(data[held, stage, v, s]["swell_error"] for v in velocities) for s in solvers]
            assert all(a <= b+1e-6 for a, b in zip((modal, dwg, shared), (*worst, max(worst))))
        bounds[held, res] = (modal, dwg, shared)
    assert set(bounds) == set(product(velocities, ("true", "false")))


def summarize(data):
    fields = ("objective", "mono", "power", "env_rmse_db", "swell_error",
              "board_swell_db", "ref_swell_db", "target_relative_db", "ref_target_relative_db", "target_error")
    out = csv.writer(sys.stdout, lineterminator="\n")
    out.writerow(["held", "stage", "train", *fields])
    for h, stage in product((*velocities, "all"), stages):
        folds = velocities if h == "all" else (h,)
        values = [mean(average(data, v, stage, field, i == 0) for v in folds)
                  for i, field in enumerate(("objective", *fields))]
        out.writerow([h, stage, *(f"{x:.6f}" for x in values)])


if __name__ == "__main__":
    rows = read(sys.argv[1])
    verify(rows, sys.argv[2])
    summarize(rows)
