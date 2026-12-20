"""Reproduce the two-instrument comparison from scores alone."""
import csv
import sys
from pathlib import Path
from statistics import mean, median


def read(path):
    with path.open() as stream:
        return list(csv.DictReader(stream))


def index(rows, columns):
    out = {tuple(r[k] for k in columns): r for r in rows}
    if len(out) != len(rows):
        raise ValueError("duplicate observation")
    return out


def check(condition):
    if not condition:
        raise ValueError("inconsistent experiment archive")


def report(path):
    first = Path(__file__).parent.parent
    identity = ("midi", "held", "solver")
    rounds = read(path / "campaign-ledger.csv")
    scores = read(path / "campaign-scores.csv")
    early = index(read(path / "early.csv"), ("family", *identity))
    check(len(early) == len(scores) == len(rounds)*144)
    controls = [r for r in read(first / "campaign-scores.csv") if r["Round"] == "0"]
    check(len(controls) == 144)
    fields = ("Key", "Held", "Solver", "Score", "Attack", "Mono", "Power",
              "Sustain", "Cents", "Decay", "Excess")
    for x, y in zip(scores, controls):
        check(all(x[k] == y[k] for k in fields))
    for stage in rounds:
        family = stage["Family"]
        rows = [r for r in scores if r["Family"] == family]
        probes = [early[(family, r["Key"], r["Held"], r["Solver"])] for r in rows]
        print(family, "shape, brightness", *(round(mean(float(r[k]) for r in probes), 5)
                                           for k in ("shape", "brightness_db")))
        check(all(int(r["usable_tracks_min"]) > 0 for r in probes))
        if family == "joint-register":
            pairs = [(r["Key"], float(x["Score"]), float(r["Score"]))
                     for x, r in zip(controls, rows)]
            for omit in ("none", "101"):
                keep = [(x, y) for k, x, y in pairs if k != omit]
                print("omit", omit, "gain %", 100*(1-sum(y for x, y in keep)/sum(x for x, y in keep)))
    bass = index(read(path / "bass.csv"), identity)
    check(len(bass) == 48)
    for r in controls:
        if int(r["Key"]) <= 46:
            h1 = bass[(r["Key"], r["Held"], r["Solver"])]["h1_signed_cents"]
            check(abs(abs(float(h1))-float(r["Cents"])) < 1e-8)
    for k in ("h1_signed_cents", "upper_signed_cents", "upper_mad_cents"):
        values = [abs(float(r[k])) for r in bass.values()]
        print(k, "median", median(values), "within 3", sum(v <= 3 for v in values))
    dense = index(read(path / "dense.csv"), ("family", *identity))
    source = index([r for r in read(first / "dense/scores.csv") if r["layers"] == "6"], identity)
    check(len(dense) == 48 and len(source) == 24)
    for key, x in source.items():
        y = dense[("baseline", *key)]
        check(abs(float(y["spectrum"])-float(x["spectrum"])) < 1e-8)
        check(abs(float(y["brightness_db"])-float(x["bright_db"])) < 1e-6)
    for family in ("baseline", "early"):
        rows = [dense[(family, *key)] for key in source]
        check(all(0 <= float(r["excess_j"]) <= 1e-10 for r in rows))
        for held in ("both", "40", "80"):
            take = [r for r in rows if held in ("both", r["held"])]
            print("Disk2", family, held, "shape, brightness, attack, spectrum",
                  *(round(mean(float(r[k]) for r in take), 5)
                    for k in ("shape", "brightness_db", "attack", "spectrum")))


if __name__ == "__main__":
    report(Path(sys.argv[1]) if sys.argv[1:] else Path(__file__).parent)
