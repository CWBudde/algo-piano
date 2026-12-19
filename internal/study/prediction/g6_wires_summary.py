"""Verify G6 controls and report changes within strikes in dB."""
import csv
import math
import sys
from itertools import product
from pathlib import Path
from statistics import pstdev


def summarize(path, gaps=False):
    vels = (32, 80, 127)
    solvers = ("modal", "dwg")
    with open(Path(__file__).with_name("beat-envelope.csv")) as f:
        control = {(r["solver"], int(r["velocity"])): float(r["h1_swell_db"])
                   for r in csv.DictReader(f) if r["midi"] == "91"
                   and r["stage"] in ("bounded", "mono")}
    if gaps:
        with Path(__file__).with_name("g6-wires.csv").open() as f:
            baseline = {(r["solver"], int(r["velocity"]), int(r["frame"])): r
                        for r in csv.DictReader(f)}
        with Path(__file__).with_name("g6-contact.csv").open() as f:
            for r in csv.DictReader(f):
                if r["stage"] == "contact":
                    control[r["solver"], 32] = float(r["h1_swell_db"])
    rows = {}
    with open(path) as f:
        for r in csv.DictReader(f):
            key = r.pop("solver"), int(r.pop("velocity")), int(r.pop("frame"))
            assert key not in rows
            rows[key] = {k: float(x) for k, x in r.items()}
            assert all(map(math.isfinite, rows[key].values()))
            if gaps:
                for name in ("hz1", "hz2", "hz3", "strength", "recording_db"):
                    assert r[name] == baseline[key][name], (key, name)
    assert set(rows) == set(product(solvers, vels, range(22)))

    signals = ("low_db", "mid_db", "high_db", "sum_power_db", "mean_db", "board_db",
               "recording_db", "train_mix_db", "pp_mix_db")
    errors = ("mean_db", "train_mix_db", "pp_mix_db")
    out = csv.writer(sys.stdout, lineterminator="\n")
    out.writerow(["solver", "velocity", *signals, "max_real_db", "max_complex_db",
                  "pp_minus_take_bound_db", *("rmse_" + x for x in errors)])
    for s, v in product(solvers, vels):
        take = [rows[s, v, i] for i in range(22)]
        def change(name):
            return take[9][name] - take[6][name]
        assert abs(change("recording_db") - control["recording", v]) < 1e-5
        if v == 32:
            assert abs(change("board_db") - control[s, v]) < 1e-5
        for r in take:
            assert r["strength"] == r["max_correction"] == 0
            assert 0 < r["last_contact_sample"] < 2048
            assert r["max_real_db"] <= r["max_complex_db"]
            assert change("mean_db") <= r["max_real_db"] + 1e-6
            assert all(r[k] == take[0][k] for k in ("max_real_db", "max_complex_db",
                       "pp_minus_take_bound_db", "hz1", "hz2", "hz3"))
        for k in ("train_mix_db", "pp_mix_db"):
            pp = rows[s, 32, 9][k] - rows[s, 32, 6][k]
            assert pp - change(k) <= take[0]["pp_minus_take_bound_db"] + 1e-6
            assert change(k) <= take[0]["max_complex_db"] + 1e-6
        values = [change(k) for k in signals]
        values.extend(take[0][k] for k in ("max_real_db", "max_complex_db",
                                          "pp_minus_take_bound_db"))
        values.extend(pstdev(r[k] - r["recording_db"] for r in take[2:]) for k in errors)
        out.writerow([s, v, *(f"{x:.5f}" for x in values)])

    if gaps:
        out.writerow([])
        out.writerow(["solver", "wire", "max_phase_spread_deg", "pp_at_299_deg",
                      "mf_at_299_deg", "ff_at_299_deg"])
        for s, wire in product(solvers, ("low_deg", "high_deg")):
            spread = max(abs(math.remainder(rows[s, a, i][wire] - rows[s, b, i][wire], 360))
                         for a, b, i in product(vels, vels, range(2, 22)))
            out.writerow([s, wire, f"{spread:.5f}", *(rows[s, v, 6][wire] for v in vels)])


if __name__ == "__main__":
    import argparse
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("path")
    parser.add_argument("--gaps", action="store_true", help="use fitted hammer gap controls")
    args = parser.parse_args()
    summarize(args.path, args.gaps)
