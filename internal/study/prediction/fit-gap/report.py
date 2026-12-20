"""Audit the two stopped campaigns and summarize same-strike comparisons."""
import csv
import math
import sys
from itertools import product
from pathlib import Path
from statistics import mean, median

HERE = Path(__file__).parent
WINDOWS = {"0": 2, "2": 3, "5": 7, "12": 10}
BANDS = ["other", *(f"H{i}" for i in range(1, 9)), "H9+"]
SCORES = ("mono", "power", "attack", "sustain", "balanced")
PARTS = ("train", "held", "shared", "above", "energy")


def check(ok, where):
    if not ok:
        raise ValueError(f"inconsistent replay at {where}")


def read(path):
    with path.open() as f:
        return list(csv.DictReader(f))


def register(key):
    return "bass" if int(key) <= 46 else "middle" if int(key) <= 76 else "treble"


def index(path, labels, fields):
    rows = {}
    for r in read(path):
        k = tuple(r[label] for label in labels)
        values = {field: float(r[field]) for field in fields}
        check(k not in rows and all(math.isfinite(x) and x >= 0 for x in values.values()), k)
        rows[k] = values
    return rows


def pair_scores(path):
    data = index(path / "scores.csv", ("family", "key", "velocity", "solver", "fold"), SCORES)
    pairs = {}
    for source in (HERE.parent, HERE.parent / "identification"):
        for r in read(source / "campaign-scores.csv"):
            k = (r["Family"], r["Key"], r["Held"], r["Solver"])
            held = data[k + (r["Held"],)]
            for field in SCORES[:-1]:
                check(abs(held[field] - float(r[field.title()])) < 1e-10, k)
            train = [data[k + (v,)] for v in ("32", "80", "127") if v != r["Held"]]
            pairs[k] = {m: (mean(x[m] for x in train), held[m]) for m in SCORES}
            pairs[k]["score"] = tuple((x+y)/2 for x, y in zip(pairs[k]["mono"], pairs[k]["power"]))
    check(len(data) == 3*len(pairs) == 11*432, "fold count")
    return pairs


def average(rows, field="score"):
    return tuple(map(mean, zip(*(r[field] for r in rows))))


def show(label, pair):
    t, h = pair
    print(f"{label:20s} {t:.6f}  {h:.6f}  {h-t:+.6f}")


def totals(grid, group, starts=WINDOWS, bands=BANDS):
    n = sum(WINDOWS[w] for w in starts)
    return {f: sum(grid[group + (w, b)][f]*WINDOWS[w] for w, b in product(starts, bands))/n
            for f in PARTS}


def audit_grid(grid, group, pair):
    for w in WINDOWS:
        s = totals(grid, group, [w])
        check(abs(s["energy"]-1) < 1e-9, group)
        for b in BANDS:
            c = grid[group + (w, b)]
            check(c["shared"] <= min(c["train"], c["held"]) and c["above"] <= c["held"], group)
    s = totals(grid, group)
    check(abs(pair[0]-s["train"]) < 1e-9 and abs(pair[1]-s["held"]) < 1e-9, group)
    return s


def report(path):
    pairs = pair_scores(path)
    grid = index(path / "bands.csv", ("family", "register", "start", "band"), PARTS)
    keys = index(path / "keys.csv", ("family", "key", "start", "band"), PARTS)
    check(len(grid) == 11*3*40 and len(keys) == 24*40, "cell count")
    regs = ("bass", "middle", "treble")
    print("Family                training  withheld   gap       same-sign overlap / held")
    for family in dict.fromkeys(k[0] for k in pairs):
        rows = {k: v for k, v in pairs.items() if k[0] == family}
        t, h = average(rows.values())
        shared = 0
        for reg in regs:
            subset = [v for k, v in rows.items() if register(k[1]) == reg]
            s = audit_grid(grid, (family, reg), average(subset))
            shared += s["shared"]*len(subset)/len(rows)
        print(f"{family:20s} {t:.6f}  {h:.6f}  {h-t:+.6f}  {shared/h:.2%}")

    base = {k: v for k, v in pairs.items() if k[0] == "baseline"}
    for m in SCORES:
        show(m, average(base.values(), m))
    for j in (2, 3, 1):
        for label in sorted({k[j] for k in base}, key=lambda s: int(s) if s.isdigit() else s):
            show(label, average([v for k, v in base.items() if k[j] == label]))
    for reg in regs:
        group = ("baseline", reg)
        print(reg)
        for name, starts in [("all", WINDOWS), *((w, [w]) for w in WINDOWS)]:
            s = totals(grid, group, starts)
            show(name, (s["train"], s["held"]))
        for band in BANDS:
            s = totals(grid, group, bands=[band])
            print(band, " ".join(f"{f}={s[f]:.6f}" for f in PARTS))

    by_key = {}
    for key in {k[1] for k in base}:
        pair = average([v for k, v in base.items() if k[1] == key])
        by_key[key] = pair
        audit_grid(keys, ("baseline", key), pair)
    gaps = [h-t for t, h in by_key.values()]
    print("Key gaps > 0", sum(d > 0 for d in gaps), "median", median(gaps))
    print("Omit one key", (sum(gaps)-max(gaps))/23, (sum(gaps)-min(gaps))/23)
    for reg in regs:
        members = [("baseline", k) for k in by_key if register(k) == reg]
        for w, b, field in product(WINDOWS, BANDS, PARTS):
            x = mean(keys[k + (w, b)][field] for k in members)
            check(abs(x-grid["baseline", reg, w, b][field]) < 1e-9, (reg, w, b, field))
        for k in sorted(members, key=lambda x: int(x[1])):
            cells = {b: totals(keys, k, bands=[b]) for b in BANDS}
            print(k[1], "leading train/held", *(max(BANDS, key=lambda b: cells[b][f])
                  for f in ("train", "held")), "other held", round(cells["other"]["held"], 5))


if __name__ == "__main__":
    report(Path(sys.argv[1]) if sys.argv[1:] else HERE)
