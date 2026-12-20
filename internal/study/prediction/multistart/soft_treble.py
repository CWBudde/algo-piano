"""Verify and summarize the saved soft D7 and F7 diagnostic without audio."""
from itertools import product
from math import isclose, isfinite, log10
from pathlib import Path
from statistics import mean
import sys

from report import HERE, check, read

BANDS = ("low", "h1", "upper", "high", "other")
KEYS = (98, 101)
SOLVERS = ("modal", "dwg")
VIEWS = ("mono", "power", "left", "right")
RUNS = ("fixed", "regularized")
WINDOWS = {"attack": (0, 2), "early": (2, 5), "sustain": (5, 22),
           "mid": (5, 12), "late": (12, 22), "all": (0, 22)}


def numeric(row, fields):
    values = {k: float(row[k]) for k in fields}
    check(all(isfinite(v) and v >= 0 for v in values.values()), row)
    return values


def load(path):
    source, fits = {}, {}
    for r in read(path / "source.csv"):
        key = int(r["key"]), r["view"], r["window"], int(r["frame"])
        check(key not in source, key)
        x = numeric(r, BANDS + ("peak_bin",))
        x["total"] = sum(x[b] for b in BANDS)
        source[key] = x
    check(source.keys() == {(k, v, w, i) for k, v, w in product(KEYS, VIEWS, ("before", "strike", "after"))
                            for i in range(1 if w == "before" else 22)}, "source coverage")
    for r in read(path / "scores.csv"):
        k, v, i = int(r["key"]), r["view"], int(r["frame"])
        key = r["run"], int(r["steps"]), k, int(r["fold"]), r["solver"], v
        x = numeric(r, BANDS + ("h1_level", "model_low", "model_h1", "model_upper"))
        x["total"] = sum(x[b] for b in BANDS)
        x["shape"] = x["h1"] - x["h1_level"]
        x["ref"] = source[k, v, "strike", i]
        group = fits.setdefault(key, [])
        check(i == len(group) and x["shape"] >= -1e-10, key)
        group.append(x)
    return source, fits


def attacks(path):
    seen = set()
    print("MIDI signal, % first 10 ms / peak 10 ms, central 90% ms, % <155 / <1200 / >=12000 Hz")
    for r in read(path / "attack.csv"):
        key = int(r["key"]), r["signal"]
        first, peak, duration, sub, low, high = numeric(
            r, ("first_10ms", "peak_10ms", "span90_ms", "below_155", "below_1200", "above_12000")
        ).values()
        check(key not in seen and first <= peak <= 1 and duration <= 200 and sub <= low <= 1-high, key)
        seen.add(key)
        print(*key, *(round(x, 3) for x in (100*first, 100*peak, duration, 100*sub, 100*low, 100*high)))
    check(seen == set(product(KEYS, VIEWS[:2]+SOLVERS)), "attack coverage")


def verify(fits):
    expected = {}
    for run in RUNS:
        for r in read(HERE / run / "campaign-scores.csv"):
            k = int(r["Key"])
            if k in KEYS and r["Held"] == "32" and int(r["Round"]) >= 5:
                expected[run, int(r["Family"].split("-")[1]), k, 32, r["Solver"]] = r
    for r in read(HERE / "fixed/training.csv"):
        k = int(r["key"])
        if k in KEYS and r["velocity"] == "32" and r["family"] == "steps-248":
            expected["fixed", 248, k, int(r["fold"]), r["solver"]] = {a.title(): b for a, b in r.items()}
    keys = set()
    for tag, r in expected.items():
        for v in VIEWS:
            if v in VIEWS[2:] and (tag[:2] != ("fixed", 248) or tag[3] != 32):
                continue
            key = (*tag, v)
            keys.add(key)
            rows = fits[key]
            check(len(rows) == 22, key)
            if v in VIEWS[:2]:
                for field, part in [(v.title(), rows), ("Attack", rows[:2]), ("Sustain", rows[5:])]:
                    if field in ("Attack", "Sustain") and v != "mono":
                        continue
                    check(isclose(mean(x["total"] for x in part), float(r[field]), abs_tol=1e-10, rel_tol=0), key)
    check(len(expected) == 32 and fits.keys() == keys, "fit coverage")


def db(a, b):
    return 10 * log10(a / b)


def summary(source, fits, k):
    print("MIDI", k, "recording: % low/H1/upper, low dB vs before/after, H1 dB vs after")
    for v in VIEWS:
        pre = source[k, v, "before", 0]
        bg = [source[k, v, "after", i] for i in range(22)]
        for label in ("attack", "early", "mid", "late"):
            rows = [source[k, v, "strike", i] for i in range(*WINDOWS[label])]
            def power(b):
                return mean(x[b] for x in rows)
            print(v, label, *(round(100*power(b)/power("total"), 2) for b in BANDS[:3]),
                  round(db(power("low"), pre["low"]), 2),
                  *(round(db(power(b), mean(x[b] for x in bg)), 2) for b in BANDS[:2]))

    def group(window, run="fixed", steps=248, fold=32, solvers=SOLVERS, views=VIEWS[:2]):
        return [fits[run, steps, k, fold, s, v][i]
                for s, v, i in product(solvers, views, range(*WINDOWS[window]))]

    def show(label, rows):
        def avg(b):
            return mean(x[b] for x in rows)
        print(label, *(round(avg(b), 5) for b in ("total", *BANDS, "h1_level", "shape")),
              *(round(db(avg("model_"+b), mean(x["ref"][b] for x in rows)), 2) for b in BANDS[:3]))

    print("distance total/low/H1/upper/high/other/H1 level/H1 shape, dB model vs source low/H1/upper")
    for window in WINDOWS:
        show(window, group(window))
    for solver, v in product(SOLVERS, VIEWS):
        for window in ("attack", "sustain", "all"):
            show(f"{solver} {v} {window}", group(window, solvers=[solver], views=[v]))
    for fold in (80, 127):
        show(f"training omitted {fold}", group("all", fold=fold))
    for run, steps in product(RUNS, (248, 504, 1016)):
        show(f"{run} {steps}", group("all", run, steps))
    print("H1 mean energy dB relative to own H1 attack, early / mid / late")
    for signal in (*VIEWS, *SOLVERS):
        def energy(window):
            if signal in VIEWS:
                return mean(source[k, signal, "strike", i]["h1"] for i in range(*WINDOWS[window]))
            return mean(r["model_h1"] for r in group(window, solvers=[signal], views=["mono"]))
        print(signal, *(round(db(energy(w), energy("attack")), 2) for w in ("early", "mid", "late")))
    for run, steps in (("fixed", 248), ("regularized", 504)):
        for solver in SOLVERS:
            print(run, steps, solver, "H1 level contributions by window",
                  *(round(mean(x["h1_level"] for x in group(label, run, steps, solvers=[solver])), 5)
                    for label in ("attack", "early", "mid", "late")))


if __name__ == "__main__":
    folder = Path(sys.argv[1]) if sys.argv[1:] else HERE / "soft-treble"
    attacks(folder)
    src, predictions = load(folder)
    verify(predictions)
    for midi in KEYS:
        summary(src, predictions, midi)
