"""Cross-check repeat energy balances and compare matched strike times."""
import argparse
import csv
import math
from pathlib import Path
from statistics import mean, median

import restrike_summary

rates = (48000, 96000, 192000)
eps = 1e-10  # J, larger than rounding in the archived columns


def read(path, *, corrected=False, ref=None):
    if ref is None:
        ref = restrike_summary.read(Path(__file__).with_name("restrike.csv"))
    rows = {fs: {} for fs in rates}
    with open(path) as f:
        for r in csv.DictReader(f):
            model = r.pop("model")
            key = (int(r["midi"]), int(r["first"]), int(r["second"]), model,
                   int(r["base_ms"]), int(r["phase"]))
            fs = int(r["rate"])
            x = {name: float(v) for name, v in r.items()}
            assert all(map(math.isfinite, x.values()))
            assert key not in rows[fs] and x["delay_samples"] == ref[key]["delay_samples"]
            assert min(x["start_j"], x["end_j"], x["in_j"], x["out_j"]) > 0
            assert min(x["bridge_loss_j"], x["wire_loss_j"]) >= -eps
            if fs == rates[0] and not corrected:
                assert x["impulse_ns"] == ref[key]["impulse_ns"]
                assert abs(math.sqrt(x["out_j"]/x["in_j"])-ref[key]["rebound_ratio"]) < 1e-7
            if model == "modal" or x["width"] == 0:
                assert x["smooth_j"] == 0
            if not (x["loss"] or x["memory"]):
                assert x["felt_j"] == 0
            x["gain"] = x["out_j"]-x["in_j"]
            x["contact"] = x["gain"]+x["work_j"]
            x["total"] = x["gain"]+x["end_j"]-x["start_j"]
            x["prop_err"] = x["end_j"]-x["start_j"]-x["work_j"]+x["wire_loss_j"]+x["bridge_loss_j"]-x["mismatch_j"]
            x["split_err"] = x["contact"]-x["elastic_j"]+x["felt_j"]-x["smooth_j"]
            assert max(abs(x["prop_err"]), abs(x["split_err"])) < eps
            if corrected:
                assert x["smooth_j"] == 0 and abs(x["elastic_j"]) < eps, (key, fs, x)
                assert max(x["contact"], x["total"], -x["felt_j"]) < eps, (key, fs, x)
            rows[fs][key] = x
    for table in rows.values():
        assert table.keys() == ref.keys()
    return rows


def summary(label, cases):
    cases = list(cases)
    rebound = [x for x in cases if x["gain"] > eps]
    full = sum(x["contact"] <= eps for x in rebound)
    partial = sum(x["contact"] > eps and x["work_j"] < -eps for x in rebound)
    def count(k, threshold=0):
        return sum(x[k] > eps+threshold*x["in_j"] for x in cases)
    print(label, len(cases), len(rebound), full, partial, len(rebound)-full-partial,
          count("contact"), count("contact", .01), count("total"), count("total", .01))


def details(table):
    # Credit at most the observed gain per strike, so excess return
    # in one simulation cannot cancel a deficit in another.
    credit = sum(max(0, min(x["gain"], -x["work_j"])) for x in table.values())
    print("share of hammer gains covered by return", credit/sum(max(0, x["gain"]) for x in table.values()))
    print("faster without net return", [k for k, x in table.items() if x["gain"] > eps and x["work_j"] >= -eps])
    negative = [k for k, x in table.items() if x["felt_j"] < -eps]
    print("negative effective felt loss", len(negative), sorted({(k[0], k[2], k[3], table[k]["width"]) for k in negative}))
    for model in restrike_summary.models:
        cases = {k: x for k, x in table.items() if k[3] == model}
        peak = max(cases, key=lambda k: cases[k]["contact"]/cases[k]["in_j"])
        x = cases[peak]
        print("peak contact %", peak, 100*x["contact"]/x["in_j"],
              "elastic, smoothing, felt, contact (mJ)", *(1000*x[k] for k in ("elastic_j", "smooth_j", "felt_j", "contact")))


def report(rows):
    print("group n faster fully_funded partially_funded unfunded contact_gain >1% net_gain >1%")
    original = {k for k, x in rows[48000].items() if x["gain"] > eps}
    for fs, table in rows.items():
        summary(fs, table.values())
        for model in restrike_summary.models:
            summary(model, (x for k, x in table.items() if k[3] == model))
        summary("original faster", (table[k] for k in original))
        details(table)
        print("largest absolute closure residual (J)", max(max(abs(x["prop_err"]), abs(x["split_err"])) for x in table.values()))
        print("median |elastic work| and |smoothing work| as % of launch by solver")
        for model in restrike_summary.models:
            values = [x for k, x in table.items() if k[3] == model]
            print(model, *(round(median(abs(x[f])/x["in_j"]*100 for x in values), 5)
                           for f in ("elastic_j", "smooth_j")))
    peak = max(original, key=lambda k: rows[48000][k]["out_j"]/rows[48000][k]["in_j"])
    print("strongest original rebound", peak, "speed ratio, launch, exit, work, contact, total (mJ)")
    for fs, table in rows.items():
        x = table[peak]
        print(fs, math.sqrt(x["out_j"]/x["in_j"]), *(1000*x[k] for k in ("in_j", "out_j", "work_j", "contact", "total")))


def compare_audit(rows, log):
    previous = read(Path(__file__).with_name("restrike-energy.csv"))
    for fs, table in rows.items():
        for key, x in table.items():
            for field in ("width", "loss", "memory", "steps", "delay_samples", "in_j"):
                assert x[field] == previous[fs][key][field], (field, key)
        print("max absolute elastic work (J)", fs, max(abs(x["elastic_j"]) for x in table.values()))
        print("previous faster rebounds retained", fs,
              sum(x["gain"] > eps and previous[48000][k]["gain"] > eps for k, x in table.items()))
    compare_scores(log)


def scores(log, tag):
    current = {}
    boards = set()
    with open(log) as f:
        assert f.readline().strip() == Path(__file__).with_name("restrike-energy.log.txt").read_text().splitlines()[0]
        for row in csv.reader(f):
            if tag == "refit" and len(row) == 1:
                v, board = row[0].split(" ", 1)
                assert board.startswith("[" + " ".join(map(str, restrike_summary.keys)) + "] ")
                assert int(v) not in boards
                boards.add(int(v))
                continue
            kind, key, v, model, mono, attack, sustain, power, *extra = row
            idx = int(key), int(v), model
            assert kind == tag and idx not in current
            if tag == "strike":
                assert len(extra) == 1 and 0 < float(extra[0]) < math.inf
            else:
                assert not extra
            assert all(0 <= float(x) < math.inf for x in (mono, attack, sustain, power))
            current[idx] = (.5*(float(mono)+float(power)), float(attack), float(sustain))
    if tag == "refit":
        assert boards == set(restrike_summary.vel)
    return current


def compare_scores(frozen_log, refit_log=None):
    with Path(__file__).with_name("hammer-feedback.csv").open() as f:
        baseline = {(int(r["midi"]), int(r["velocity"]), r["model"]):
                    (.5*(float(r["spectrum"])+float(r["stereo_error"])), float(r["attack"]), float(r["sustain"]))
                    for r in csv.DictReader(f) if r["stage"] == "native" and int(r["midi"]) in restrike_summary.keys}
    frozen = scores(frozen_log, "strike")
    assert len(baseline) == 36 and baseline.keys() == frozen.keys()
    tables = {"previous": baseline, "frozen": frozen}
    if refit_log:
        tables["refit"] = scores(refit_log, "refit")
        assert tables["refit"].keys() == baseline.keys()
    current = tables.get("refit", frozen)
    for model in (*restrike_summary.models, "all"):
        keys = [k for k in baseline if model in ("all", k[2])]
        print(model, "spectrum, attack, sustain")
        for label, table in tables.items():
            print(label, *(round(mean(table[k][i] for k in keys), 7) for i in range(3)))
            if table is current:
                continue
            changes = [(current[k][0]-table[k][0], k) for k in keys]
            print("spectrum improved vs", label, sum(d < 0 for d, _ in changes), "of", len(keys))
            print("largest decrease and increase", min(changes), max(changes))
        if refit_log:
            print("spectrum by velocity, previous / frozen / refit")
            for v in restrike_summary.vel:
                print(v, *(round(mean(t[k][0] for k in keys if k[1] == v), 7) for t in tables.values()))


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("rows")
    parser.add_argument("--audit", help="compare corrected -contact-audit rows and stderr LOG to the archived panel", metavar="LOG")
    parser.add_argument("--refit", help="check recalibrated -restrike-energy rows and compare held scores to both controls", metavar="LOG")
    parser.add_argument("--repeats", help="matched -restrike CSV for a fresh fit")
    parser.add_argument("--feedback", help="matched -hammer-feedback CSV for a fresh fit")
    args = parser.parse_args()
    if bool(args.repeats) != bool(args.feedback) or sum(map(bool, (args.audit, args.refit, args.repeats))) > 1:
        parser.error("choose --audit, --refit, or the pair --repeats and --feedback")
    ref = restrike_summary.read(args.repeats, args.feedback) if args.repeats else None
    data = read(args.rows, corrected=bool(args.audit or args.refit), ref=ref)
    report(data)
    if args.audit:
        compare_audit(data, args.audit)
    if args.refit:
        compare_scores(Path(__file__).with_name("contact-frozen.log.txt"), args.refit)
