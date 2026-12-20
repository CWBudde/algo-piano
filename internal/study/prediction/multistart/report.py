"""Reproduce the budget curves and paired comparisons without recordings."""
import csv
import json
import math
import sys
from pathlib import Path
from statistics import mean, median

HERE = Path(__file__).parent
STAGES = ["baseline", "steps-8", "steps-24", "steps-56", "steps-120", "steps-248"]
FIXED_STAGES = [*STAGES, "steps-504", "steps-1016"]
SCORES = ["Mono", "Power", "Attack", "Sustain"]


def read(path):
    with path.open() as f:
        return list(csv.DictReader(f))


def check(ok, label):
    if not ok:
        raise ValueError(f"inconsistent multistart data at {label}")


def ident(r):
    return r["Key"], r["Held"], r["Solver"]


def identity(r):
    return r["key"], r["velocity"], r["solver"], r["fold"]


def tuning_summary(path, stages):
    """Report only aggregate tuning changes from private checkpoints."""
    first = json.loads((path / "fit-00.json").read_text())["Best"]
    last = json.loads((path / f"fit-{len(stages)-1:02d}.json").read_text())["Best"]
    for reg, lo, hi in (("bass", 25, 46), ("middle", 50, 76), ("treble", 81, 101)):
        shifts = [abs(1200*math.log2(y["Key"]["Hz"]/x["Key"]["Hz"]))
                  for x, y in zip(first, last) if lo <= x["Key"]["Key"] <= hi]
        print(reg, "median absolute tuning shift", round(median(shifts), 5),
              "at limit", sum(v > 1.99999 for v in shifts), "/", len(shifts))


def worst_change(tests, runs, prior, prior_runs):
    """Explain a change in the mean with a paired key and fold comparison."""
    def delta(k, v):
        return mean(float(tests[t]["Score"])-float(prior[t]["Score"])
                    for t in tests if t[0] == k and v in (None, t[1]))

    key = max(sorted({t[0] for t in tests}), key=lambda k: delta(k, None))
    fold = max(("32", "80", "127"), key=lambda v: delta(key, v))
    print("Largest key increase vs incumbent", key, "held velocity", fold)
    for label, h, r in (("prior", prior, prior_runs), ("current", tests, runs)):
        cost = mean(float(x[m]) for x in r.values() if x["key"] == key and x["fold"] == fold
                    for m in ("mono", "power"))
        take = mean(float(x["Score"]) for t, x in h.items() if t[:2] == (key, fold))
        rest = mean(float(x["Score"]) for t, x in h.items() if t[0] != key)
        print(f"{label} train on other dynamics {cost:.6f}  held {take:.6f}  remaining keys {rest:.6f}")


def report(path, stages=STAGES):
    regularized = (path / "choices.csv").is_file()
    ledger = read(path / "campaign-ledger.csv")
    train = read(path / "training.csv")
    held = read(path / "campaign-scores.csv")
    base = {ident(r): r for r in read(HERE.parent / "campaign-scores.csv") if r["Round"] == "0"}
    known = {identity(r): r for r in read(HERE.parent / "fit-gap/scores.csv") if r["family"] == "baseline"}
    check([r["Family"] for r in ledger] == stages, "stages")
    check(len(base) == 144 and len(train) == 2*len(held) == 288*len(ledger), "row counts")
    renders, seconds = 0, 0
    prev = {}
    incumbent = None
    for step in ledger:
        name = step["Family"]
        renders += int(step["TrainingRenders"])
        seconds += float(step["Seconds"])
        runs = {identity(r): r for r in train if r["family"] == name}
        tests = {ident(r): r for r in held if r["Family"] == name}
        check(len(runs) == 288 and tests.keys() == base.keys(), name)
        if incumbent:
            check(step["ComparedWith"] == incumbent[0], name)
            worst_change(tests, runs, *incumbent[1:])
        if step["Decision"] in ("baseline", "accept"):
            incumbent = name, tests, runs
        pairs, paths = {}, {}
        for (k, v, solver), row in tests.items():
            samples = []
            for fold in ("32", "80", "127"):
                if fold == v:
                    continue
                tag = k, v, solver, fold
                x = runs[tag]
                winner = int(x["winning_path"])
                check(0 <= winner < (5 if regularized and name != "baseline" else 4) and paths.setdefault((k, fold), winner) == winner, tag)
                for m in SCORES:
                    val = float(x[m.lower()])
                    check(math.isfinite(val) and val >= 0, tag)
                    if name == "baseline":
                        check(abs(val-float(known[tag][m.lower()])) < 1e-10, tag)
                        check(float(row[m]) == float(base[ident(row)][m]), tag)
                samples.append((float(x["mono"])+float(x["power"]))/2)
            pairs[k, v, solver] = mean(samples), float(row["Score"]), float(base[ident(row)]["Score"])
        for fold in ("32", "80", "127"):
            loss = mean(float(x[m]) for x in runs.values() if x["fold"] == fold for m in ("mono", "power"))
            check(loss <= prev.get(fold, math.inf)+1e-10, fold)
            prev[fold] = loss
        print(name, "cumulative renders", renders, "seconds", round(seconds, 2),
              "restart wins", sum(0 < p < 4 for p in paths.values()),
              "kept prior", sum(p == 4 for p in paths.values()))
        groups = {"all": list(pairs.values())}
        keys = {}
        for (k, v, solver), pair in pairs.items():
            reg = "bass" if int(k) <= 46 else "middle" if int(k) <= 76 else "treble"
            for label in (v, reg, solver):
                groups.setdefault(label, []).append(pair)
            keys.setdefault(int(k), []).append(pair)
        wins = sum(mean(y-b for _, y, b in rows) < -1e-10 for rows in keys.values())
        print("Keys improved vs original", wins)
        for label, rows in groups.items():
            t, h, b = map(mean, zip(*rows))
            print(f"{label:8s} train {t:.6f}  held {h:.6f}  gap {h-t:+.6f}  gain {100*(1-h/b):+.3f}%")
        for label, lo, hi in (("bass",25,46), ("middle",50,76), ("treble",81,101), ("all",25,101)):
            part = [r for (k, _, _), r in tests.items() if lo <= int(k) <= hi]
            cents = [float(r["Cents"]) for r in part]
            decay = median(float(r["Decay"]) for r in part)
            print(label, "median pitch, decay", round(median(cents), 4), round(decay, 4),
                  "within 3 cents", sum(c <= 3 for c in cents), "/", len(cents))
        gains = [100*(1-mean(y for k, rows in keys.items() if k != omit for _, y, _ in rows)
                      / mean(b for k, rows in keys.items() if k != omit for _, _, b in rows)) for omit in keys]
        print("Omit one key, range of gains (%)", round(min(gains), 4), round(max(gains), 4))
        for k, rows in sorted(keys.items()):
            t, h, b = map(mean, zip(*rows))
            print(f"key {k:3d} training {t:.6f} held {h:.6f} change {h-b:+.6f}")


def peak_rows(path, scores, stages):
    expected = {(r["Family"], *ident(r)): float(r["Cents"]) for r in read(scores)}
    rows = read(path)
    out = {}
    for r in rows:
        k = r["family"], r["key"], r["held"], r["solver"]
        check(k not in out and abs(abs(float(r["h1"]))-expected[k]) < 1e-8, k)
        for mask in ("source_ok", "model_ok"):
            check(len(r[mask]) == 8 and set(r[mask]) <= set("01"), k)
        for j in range(8):
            val = r[f"h{j+1}"]
            if val:
                check(math.isfinite(float(val)), k)
            else:
                check(r["source_ok"][j] == r["model_ok"][j] == "0", k)
        out[k] = r
    check(len(out) == 144*len(stages) and out.keys() == expected.keys(), path)
    return out


def compare_peaks(path):
    if (path / "choices.csv").is_file():
        other = peak_rows(HERE / "fixed/peaks.csv", HERE / "fixed/campaign-scores.csv", FIXED_STAGES)
        control = ("fixed", other, FIXED_STAGES)
        treatment = "regularized"
    else:
        other = peak_rows(HERE / "fixed/free-peaks.csv", HERE / "campaign-scores.csv", STAGES)
        control = ("free", other, STAGES)
        treatment = "fixed"
    fixed = peak_rows(path / "peaks.csv", path / "campaign-scores.csv", FIXED_STAGES)
    takes = [k[1:] for k in other if k[0] == "baseline"]
    for k in takes:
        check(other[("baseline", *k)] == fixed[("baseline", *k)], k)
    sets = {(mode, stage): {k: table[(stage, *k)] for k in takes}
            for mode, table, stages in (control, (treatment, fixed, FIXED_STAGES))
            for stage in stages}
    # Reproduce the original bass diagnostic without screening any peaks.
    def bass_offset(r):
        return median(float(r[f"h{n}"]) for n in range(2, 9))
    bass = [k for k in takes if int(k[0]) <= 46]
    old = read(HERE.parent / "identification/bass.csv")
    check(len(old) == len(bass) == 48, "bass size")
    for r in old:
        row = fixed["baseline", r["midi"], r["held"], r["solver"]]
        check(abs(bass_offset(row)-float(r["upper_signed_cents"])) < 1e-8, "bass control")
    print("Bass median absolute H2-H8 consensus offset and count within three cents")
    for label, rows in sets.items():
        errors = [abs(bass_offset(rows[k])) for k in bass]
        print(*label, round(median(errors), 4), sum(v <= 3 for v in errors))
    # A matched comparison keeps the same upper partials for every budget
    # and counts missing peaks separately so weak outputs cannot hide.
    for reg, lo, hi in (("bass", 25, 46), ("middle", 50, 76), ("treble", 81, 101)):
        source = [(k, j) for k in takes if lo <= int(k[0]) <= hi for j in range(1, 8)
                  if fixed[("baseline", *k)]["source_ok"][j] == "1"]
        usable = {}
        for label, rows in sets.items():
            check(all(r["source_ok"] == fixed[("baseline", *k)]["source_ok"] for k, r in rows.items()), label)
            usable[label] = {(k, j) for k, j in source if rows[k]["model_ok"][j] == "1"}
        common = set.intersection(*usable.values())
        print(reg, "matched upper peaks", len(common), "/", len(source))
        for label, rows in sets.items():
            errors = [abs(float(rows[k][f"h{j+1}"])) for k, j in common]
            print(*label, "available", len(usable[label]), "median absolute cents",
                  round(median(errors), 4) if errors else "n/a")


def compare_regularized(path, stages=FIXED_STAGES):
    choices = read(path / "choices.csv")
    train = read(path / "training.csv")
    winners = {(x["family"], x["key"], x["fold"]): int(x["winning_path"]) for x in train}
    scores = read(path / "campaign-scores.csv")
    control = read(HERE / "fixed/campaign-scores.csv")
    seen = set()
    changed = []
    for r in choices:
        tag = r["family"], r["key"], r["fold"]
        check(tag not in seen and winners.get(tag) == int(r["chosen_path"])
              and 0 <= int(r["minimum_path"]) < 4, tag)
        seen.add(tag)
        p, a, b = [float(r[k]) for k in ("previous_train", "minimum_train", "chosen_train")]
        d, e = float(r["minimum_move"]), float(r["chosen_move"])
        check(0 < a <= b <= min(p, 1.0025*a)+1e-12 and 0 <= e <= d
              and all(math.isfinite(float(r[k])) and float(r[k]) >= 0
                      for k in ("previous_train", "minimum_move", "minimum_held", "chosen_held")), tag)
        if int(r["chosen_path"]) == 4:
            check(b == p and e == 0, tag)
        if e < d:
            check(r["chosen_path"] != r["minimum_path"], tag)
            changed.append(r)
        else:
            check(a == b and r["minimum_held"] == r["chosen_held"], tag)
    check(seen == {k for k in winners if k[0] != "baseline"}, "choice coverage")

    print("Paired held scores, positive gain favors regularization")
    reference = {ident(r): float(r["Score"]) for r in control if r["Family"] == "steps-248"}
    for name in stages:
        def stage(rows):
            return {ident(r): float(r["Score"]) for r in rows if r["Family"] == name}
        base, test = stage(control), stage(scores)
        check(base.keys() == test.keys() == reference.keys() and len(test) == 144, name)
        gains = []
        for v in ("all", "32", "80", "127"):
            ids = [k for k in test if v in ("all", k[1])]
            gains.append(100*(1-sum(test[k] for k in ids)/sum(base[k] for k in ids)))
        print(name, "gain % overall/pp/mf/ff", *(round(x, 3) for x in gains))
        keys = sorted({k[0] for k in test})
        omitted = [100*(1-sum(test[k] for k in test if k[0] != key)
                        / sum(reference[k] for k in test if k[0] != key)) for key in keys]
        print("vs fixed 248 gain %", round(100*(1-mean(test.values())/mean(reference.values())), 4),
              "omit one key", round(min(omitted), 4), round(max(omitted), 4))
        for key in ("88", "98", "101"):
            def soft(values):
                return mean(x for k, x in values.items() if k[:2] == (key, "32"))
            print(key, "soft", round(soft(base), 6), round(soft(test), 6))

    print("Local choices before shared updates, smaller held distance is better")
    for label in ["all", "32", "80", "127", *stages[1:]]:
        rows = [r for r in changed if label in ("all", r["fold"], r["family"])]
        if not rows:
            print(label, "no changes")
            continue
        def values(field):
            return [float(r[field]) for r in rows]
        raw, pick = values("minimum_held"), values("chosen_held")
        delta = [y-x for x, y in zip(raw, pick)]
        print(label, "changed", len(rows), "kept prior", sum(r["chosen_path"] == "4" for r in rows),
              "wins", sum(x < 0 for x in delta), "means", round(mean(raw), 6), round(mean(pick), 6),
              "median change", round(median(delta), 6))
        if label == "all":
            by_key = {k: sum(x for row, x in zip(rows, delta) if row["key"] == k)
                      for k in {row["key"] for row in rows}}
            print("Immediate change per decision", round(sum(delta)/len(choices), 6),
                  "improved keys", sum(x < 0 for x in by_key.values()), "of", len(by_key))
            ordered = sorted(by_key.items(), key=lambda p: (p[1], p[0]))
            print("Largest net reductions by key", ordered[:3], "increases", ordered[-3:])
            omitted = [(sum(delta)-x)/(len(choices)-len(stages[1:])*3) for x in by_key.values()]
            print("Immediate change per decision omitting one affected key",
                  round(min(omitted), 6), round(max(omitted), 6))


if __name__ == "__main__":
    work = Path(sys.argv[1]) if sys.argv[1:] else HERE
    fixed = (work / "peaks.csv").is_file()
    stages = FIXED_STAGES if fixed else STAGES
    report(work, stages)
    if (work / f"fit-{len(stages)-1:02d}.json").exists():
        tuning_summary(work, stages)
    if fixed:
        compare_peaks(work)
    if (work / "choices.csv").is_file():
        compare_regularized(work)
