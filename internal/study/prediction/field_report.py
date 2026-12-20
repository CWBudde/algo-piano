"""Export and check measured Steinway field results against bridge round 43.

    python3 field_report.py export WORK OUTPUT
    python3 field_report.py verify OUTPUT

Verification reads the exported tables and the public bridge scores. A running
experiment can have a partial loop and no body or transfer measurements yet.
"""
import argparse
import csv
import json
import math
from itertools import groupby
from pathlib import Path
from statistics import median


REFERENCE = Path(__file__).resolve().parent / "bridge-loop" / "campaign-scores.csv"
KEYS = (25, 28, 31, 33, 39, 40, 43, 46, 50, 53, 57, 60,
        62, 64, 67, 70, 73, 76, 81, 84, 88, 93, 98, 101)
VELOCITIES = (32, 80, 127)
SOLVERS = ("modal", "dwg")
GRID = {(k, v, s) for k in KEYS for v in VELOCITIES for s in SOLVERS}
MEANS = ("Score", "Mono", "Power", "Attack", "Sustain")
MEASURES = (*MEANS, "Cents", "Decay", "Excess")
SCORES = ("Name", "Key", "Held", "Solver", "TrainingPair", *MEASURES)
LEDGER = ("Name", "ImprovedKeys", "Reasons", "Training", *MEANS, "Cents", "Decay",
          "MaxExcess", "Bass", "Middle", "Treble", "Soft", "Medium", "Loud",
          "SoftD7F7", "Modal", "DWG", "TrainingRenders", "Seconds")
ENERGY = ("Input", "Work", "Stored", "Lost", "Rebound", "FeltLoss", "Residual",
          "MaxTrainingResidual")
BODY = ("Body", "Readout", "Key", "Held", *MEASURES[:-1], *ENERGY)
TRANSFER = ("Shape", "Key", "Held", "Solver", "Fold", "Full", "Omitted")


def check(condition, message):
    if not condition:
        raise ValueError(message)


def number(value):
    x = float(value)
    check(math.isfinite(x) and x >= 0, f"invalid measurement {value}")
    return x


def total(values):
    # Match the order of Go's additions, including on Python 3.12 and later.
    result = 0.0
    for x in values:
        result += x
    return result


def measurements(r, fields):
    values = {k: number(r[k]) for k in fields}
    check(values["Score"] == (values["Mono"] + values["Power"]) / 2,
          f"incorrect score for {r['Key']} at {r['Held']}")
    return values


def observations(rows):
    result = {}
    for r in rows:
        key = int(r["Key"]), int(r["Held"]), r["Solver"]
        check(key in GRID and key not in result, f"unexpected or duplicate {key}")
        result[key] = measurements(r, MEASURES)
    check(result.keys() == GRID, f"missing observations {GRID - result.keys()}")
    return result


def reference():
    with REFERENCE.open(newline="") as src:
        return observations(r for r in csv.DictReader(src) if r["Round"] == "43")


def summary(rows):
    result = {k: total(r[k] for r in rows.values()) / len(rows) for k in MEANS}
    for k in ("Cents", "Decay"):
        result[k] = median(r[k] for r in rows.values())
    result["MaxExcess"] = max(r["Excess"] for r in rows.values())
    return result


def decision(base, rows):
    """Reproduce campaign_metrics_test.go, including repeated guard reasons."""
    a, b = summary(base), summary(rows)
    reasons = []
    if b["Score"] > .99 * a["Score"]:
        reasons.append("gain below 1%")
    if b["MaxExcess"] > 1e-10:
        reasons.append("energy")
    if any(b[k] > 1.02 * a[k] for k in ("Attack", "Sustain", "Mono", "Power")):
        reasons.append("view or window")
    if any(b[k] > a[k] + .25 for k in ("Cents", "Decay")):
        reasons.append("pitch or decay")
    wins = 0
    for index, group in enumerate((KEYS, VELOCITIES, SOLVERS)):
        for value in group:
            ids = [key for key in base if key[index] == value]
            old, new = (total(data[key]["Score"] for key in ids) for data in (base, rows))
            if old == 0:
                continue
            if index == 0:
                wins += new < old - 1e-10
                if new - old > max(.15 * old, .3):
                    reasons.append(f"key {value}")
            elif new > 1.03 * old:
                reasons.append("dynamic or solver")
    if wins < 13:
        reasons.append("fewer than 13 keys")
    return wins, reasons


def report(base, scores, renders, seconds):
    name = scores[0]["Name"]
    rows = observations(scores)
    check(list(rows) == list(base), f"{name} unpaired observations")
    training = {}
    for r in scores:
        key = int(r["Key"]), int(r["Held"])
        cost = number(r["TrainingPair"])
        check(training.setdefault(key, cost) == cost, f"{name} split training cost {key}")
    wins, reasons = decision(base, rows)

    def mean(keys=KEYS, velocities=VELOCITIES, solvers=SOLVERS):
        values = [r["Score"] for (k, v, s), r in rows.items()
                  if k in keys and v in velocities and s in solvers]
        return total(values) / len(values)

    check(int(renders) == number(renders) > 0, f"{name} invalid render count")
    return dict(Name=name, ImprovedKeys=wins, Reasons=" / ".join(reasons),
                Training=total(training.values()) / len(training), **summary(rows),
                Bass=mean(KEYS[:8]), Middle=mean(KEYS[8:18]), Treble=mean(KEYS[18:]),
                Soft=mean(velocities=(32,)), Medium=mean(velocities=(80,)),
                Loud=mean(velocities=(127,)), SoftD7F7=mean((98, 101), (32,)),
                Modal=mean(solvers=("modal",)), DWG=mean(solvers=("dwg",)),
                TrainingRenders=int(renders), Seconds=number(seconds))


def replay_loop(base, fields, renders, checkpoints=None):
    """Reconstruct TestFieldLoop from scores. Coherence is checked in Go."""
    seeds = [f"{prefix}{mode}-{n:02}" for n in (8, 12) for mode in ("arc", "split", "line")
             for prefix in ("combined-", "")]
    rounds = sorted(name for name in fields if name.startswith("loop-"))
    if not rounds and not set(seeds).issubset(fields):
        return "Loop pending"
    check(set(seeds).issubset(fields), "missing loop candidates")

    def safe(reasons):
        return set(reasons) <= {"gain below 1%", "fewer than 13 keys"}

    stats = {k: summary(fields[k]) for k in seeds + rounds}
    guards = {k: decision(base, fields[k])[1] for k in stats}
    best = min((k for k in seeds if safe(guards[k])), key=lambda k: stats[k]["Score"])
    ref = best if not guards[best] else None
    promotions = [ref] if ref else []
    stale = 0

    def status(steps):
        m = stats[ref] if ref else summary(base)
        if m["Score"] <= .25 and m["Cents"] <= 3 and m["Decay"] <= 3 and m["MaxExcess"] <= 1e-10:
            return "goal"
        if stale >= 6:
            return "six rejections"
        if steps >= 24:
            return "budget"
        return "partial"

    for n, name in enumerate(rounds, 1):
        check(status(n - 1) == "partial", f"{name} past stop")
        arm = ("locked", "locked", "board", "ring")[n % 4]
        if n % 4 == 3:
            m = stats[best]
            strike = m["Attack"] > m["Sustain"] and m["Decay"] < 2
            if strike != bool((n // 4) % 2):
                arm = "strike"
        check(name == f"loop-{n:02}-{arm}", f"{name} expected step {n} {arm}")
        steps = (80, 48, 0, 56)[n % 4]
        # Four renders per training pair, two paths including the seed,
        # one extra round for the radiation fit, and direct rescoring.
        cost = 288 * (1 + (n % 2 == 0) + (2 * (steps + 1) if steps else 0))
        check(renders[name] == cost, f"{name} wrong search budget")
        if checkpoints is not None:
            check(checkpoints[name][0] == checkpoints[best][1], f"{name} wrong parent {best}")
        reasons = decision(fields[ref] if ref else base, fields[name])[1]
        stale += 1
        if safe(guards[name]) and safe(reasons) and stats[name]["Score"] < stats[best]["Score"]:
            best = name
        if not reasons and not guards[name]:
            ref = best = name
            promotions.append(name)
            stale = 0
    return (f"Loop {status(len(rounds))}, {len(rounds)} rounds, stale {stale}, branch {best}, "
            f"promotions from 43: {', '.join(promotions) or 'none'}")


def verify_body(name, rows):
    rigid = name in ("rigid", "port-rigid", "refit-rigid") or name.startswith("matched-rigid-")
    paths = ("support",) if rigid else ("support", "velocity")
    expected = {(k, v, p) for k in KEYS for v in VELOCITIES for p in paths}
    audits, train = {}, {}
    for r in rows:
        k, v = int(r["Key"]), int(r["Held"])
        key = k, v, r["Readout"]
        check(key in expected, f"{name} duplicate or unexpected body strike {key}")
        expected.remove(key)
        measurements(r, MEASURES[:-1])
        a = {x: number(r[x]) for x in ENERGY}
        check(audits.setdefault((k, v), a) == a, f"{name} differing readout audits {key}")
        peak = a["MaxTrainingResidual"]
        check(train.setdefault(v, peak) == peak and (not rigid or name == "refit-rigid" or peak == 0),
              f"{name} inconsistent training residual at {v}")
        # At one second no energy remains in compressed felt.
        hammer = a["Rebound"] + a["FeltLoss"] + a["Work"] - a["Input"]
        mechanical = a["Stored"] + a["Lost"] - a["Work"]
        closure = max(abs(hammer), abs(mechanical), abs(hammer + mechanical))
        check(a["Input"] > 0 and a["Work"] > 0 and closure <= a["Residual"] <= 1e-10
              and peak <= 1e-10, f"{name} energy imbalance {key}")
    check(not expected, f"{name} missing {len(expected)} body observations")


def verify_transfer(name, rows, fields):
    check(name in fields, f"missing full field {name}")
    expected = set(GRID)
    for r in rows:
        key = int(r["Key"]), int(r["Held"]), r["Solver"]
        check(key in expected, f"{name} duplicate or unexpected transfer {key}")
        expected.remove(key)
        # Within each dynamic, every third development key is omitted.
        check(int(r["Fold"]) == KEYS.index(key[0]) % 3, f"{name} wrong split {key}")
        check(number(r["Full"]) == fields[name][key]["Score"], f"{name} changed full score {key}")
        number(r["Omitted"])
    check(not expected, f"{name} missing {len(expected)} transfer observations")


def read(path, columns):
    with path.open(newline="") as src:
        reader = csv.DictReader(src, strict=True)
        check(reader.fieldnames == list(columns), f"unexpected {path.name} columns")
        for row in reader:
            check(None not in row and None not in row.values() and row[columns[0]],
                  f"invalid {path.name} row {reader.line_num}")
            yield row


def write(path, columns, rows):
    with path.open("w", newline="") as dst:
        writer = csv.DictWriter(dst, fieldnames=columns, lineterminator="\n")
        writer.writeheader()
        writer.writerows(rows)


def treble(out, fields, work):
    columns = ("Name", "Key", "Held", "Solver", "Peak10", "Power", "Low", "H1",
               "AttackLowDB", "MiddleLowDB", "LateLowDB")
    source = (out if work is None else work) / "treble.csv"
    if not source.exists():
        return
    rows = list(read(source, columns))
    seen = set()
    for r in rows:
        key = int(r["Key"]), int(r["Held"]), r["Solver"]
        name = "inherited-000" if r["Name"] == "start" else r["Name"]
        check(key in GRID and key[0] >= 93 and (name, key) not in seen,
              f"incorrect treble row {name} {key}")
        seen.add((name, key))
        check(name in fields and number(r["Power"]) == fields[name][key]["Power"]
              and 0 < number(r["Peak10"]) <= 1
              and number(r["Low"]) + number(r["H1"]) <= number(r["Power"]) + 1e-10
              and all(math.isfinite(float(r[c])) for c in columns[-3:]),
              f"invalid treble values {name} {key}")
    check(seen and len(seen) == 18 * len({n for n, _ in seen}), "incomplete treble grid")
    if work is not None:
        write(out / "treble.csv", columns, rows)
    else:
        print(f"Verified {len(rows)} treble measurements")


def diagnostics(out, fields, work=None):
    treble(out, fields, work)
    for table, columns in (("body", BODY), ("transfer", TRANSFER)):
        path = out / f"{table}.csv"
        if work is not None:
            rows = []
            for file in sorted(work.glob(f"{table}-*.csv"), key=lambda p: p.stem):
                batch = list(read(file, columns))
                check(batch and all(file.stem == f"{table}-{r[columns[0]]}" for r in batch),
                      f"empty or mixed group {file.name}")
                rows.extend(batch)
            if not rows:
                continue
        elif path.exists():
            rows = read(path, columns)
        else:
            continue
        groups = []
        for name, group in groupby(rows, key=lambda r: r[columns[0]]):
            if table == "body":
                verify_body(name, group)
            else:
                verify_transfer(name, group, fields)
            groups.append(name)
        check(groups and groups == sorted(set(groups)), f"empty or repeated group in {table}")
        if work is not None:
            write(path, columns, rows)
        else:
            print(f"Verified {len(groups)} {table} groups")


def export(work, out):
    seed = json.loads((work / "round-43.json").read_text())["Round"]
    base = observations(seed["Rows"])
    check(list(base.items()) == list(reference().items()) and seed["Summary"] == summary(base),
          "wrong bridge seed")
    pairs = [(k, v) for k, v, solver in base if solver == "modal"]
    ledger, scores, fields, checkpoints = [], [], {}, {}
    for file in sorted(work.glob("field-*.json"), key=lambda p: p.stem):
        snapshot = json.loads(file.read_text())
        state = snapshot["State"]
        name = state["Family"]
        check(name and file.stem == f"field-{name}" and state["Input"] == seed["Input"],
              f"unexpected field checkpoint {file.name}")
        costs = state["Training"]
        check(len(costs) == len(pairs) and
              [(k["Key"], k["Held"]) for k in state["Keys"]] == pairs,
              f"{name} incomplete or misaligned training")
        # Explicit allowlist keeps private calibration and timing per strike out.
        batch = [dict(Name=name, Key=r["Key"], Held=r["Held"], Solver=r["Solver"],
                      TrainingPair=costs[i // 2], **{k: r[k] for k in MEASURES})
                 for i, r in enumerate(state["Rows"])]
        row = report(base, batch, state["TrainingRenders"], state["Seconds"])
        fields[name] = observations(batch)
        checkpoints[name] = state["Parent"], snapshot["Digest"]
        check(state["Summary"] == summary(fields[name]), f"{name} summary drift")
        check(row["ImprovedKeys"] == state["ImprovedKeys"] and
              row["Reasons"] == " / ".join(state["GuardFailures"] or []),
              f"{name} decision drift")
        ledger.append(row)
        scores.extend(batch)
    check(ledger, "no field measurements")
    replay_loop(base, fields, {r["Name"]: r["TrainingRenders"] for r in ledger}, checkpoints)
    out.mkdir(parents=True, exist_ok=True)
    write(out / "field-ledger.csv", LEDGER, ledger)
    write(out / "field-scores.csv", SCORES, scores)
    diagnostics(out, fields, work)


def verify(out):
    base = reference()
    ledger = list(read(out / "field-ledger.csv", LEDGER))
    names = [r["Name"] for r in ledger]
    check(names and names == sorted(set(names)), "missing, duplicate or unsorted ledger")
    scores = list(read(out / "field-scores.csv", SCORES))
    check(len(scores) == len(names) * len(base), "wrong field score count")
    fields = {}
    for i, r in enumerate(ledger):
        name = r["Name"]
        batch = scores[i * len(base):(i + 1) * len(base)]
        check(all(s["Name"] == name for s in batch), f"{name} score order")
        fields[name] = observations(batch)
        expected = report(base, batch, r["TrainingRenders"], r["Seconds"])
        for key, value in expected.items():
            saved = r[key] if isinstance(value, str) else number(r[key])
            check(saved == value, f"{name} {key} has {saved}, expected {value}")
    print(replay_loop(base, fields, {r["Name"]: int(r["TrainingRenders"]) for r in ledger}))
    diagnostics(out, fields)
    print(f"Verified {len(ledger)} field results and {len(scores)} predictions against round 43")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    commands = parser.add_subparsers(dest="command", required=True)
    generate = commands.add_parser("export")
    generate.add_argument("work", type=Path)
    generate.add_argument("out", type=Path)
    commands.add_parser("verify").add_argument("out", type=Path)
    args = parser.parse_args()
    if args.command == "export":
        export(args.work, args.out)
    verify(args.out)
