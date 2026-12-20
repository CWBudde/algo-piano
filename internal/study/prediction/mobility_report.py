"""Export and check measured Steinway mobility controls, with no fitted parameters.

export DIR ARCHIVE takes a complete snapshot of the available experiments.
verify ARCHIVE recomputes all summaries and comparisons without private data.
The guard comparisons are single-solver diagnostics, never promotions.
Train is the mean distance for the two non-held dynamics. Score is held.
Cents and Decay in summary.csv are medians. Gap = Score - Train.
Delta columns subtract the reference. GainPct is positive for improvement.
runs.csv counts each set of motions once. Its MaxResidual covers the fit
search for solo, all three dynamics for panels, and held rows for field and
readout. Scores for repeated readouts reuse the same mechanical trajectory.
No coefficient, private filename, or calibration digest enters the archive.

"""
import argparse
import csv
import hashlib
import io
import json
import math
import re
import statistics
from collections import defaultdict
from pathlib import Path


KEYS = (25, 28, 31, 33, 39, 40, 43, 46, 50, 53, 57, 60,
        62, 64, 67, 70, 73, 76, 81, 84, 88, 93, 98, 101)
DYNAMICS = (32, 80, 127)
PAIRS = {(k, v) for k in KEYS for v in DYNAMICS}
FIELD = ("loop-07-strike", "field")
READOUTS = ("velocity", "acceleration", "direct", "extra")
PASSES = {"solo": ("solo",), "panel": ("before", "after"), "field": ("field",),
          "readout": READOUTS}
METRICS = "Score Mono Power Attack Sustain Cents Decay Excess".split()
AUDIT = "Input Rebound Work FeltLoss FeltStored Stored Lost MaxResidual".split()
RAW = {
    "runs": ["Trial", "Kind", "TrainingRenders", "HeldRenders", "MaxResidual"],
    "scores": ["Trial", "Pass", "Key", "Held", "Solver", "Train", *METRICS],
    "work": ["Trial", "Key", "Held", *AUDIT],
    "inverse": ["Held", "Generation", "Coarse", "Start", "Final"],
}
DERIVED = {
    "selection": ["Trial", "Held", "Source", "Train", "Score"],
    "summary": ("Trial Pass Train Score Gap Mono Power Attack Sustain Cents Decay "
                "MaxExcess Soft Medium Loud Goal").split(),
    "comparisons": ("Trial Pass Reference ReferencePass GainPct KeyWins DeltaTrain "
                    "DeltaScore DeltaCents DeltaDecay Guards").split(),
}
LIMIT = 1e-10
VARIANT = r"(?:[0-9]{2}|lower|upper|broader|narrower|plain|smooth|repair|retry|fine|valley|simplex)"
LABEL = re.compile(r"[a-z][a-z0-9]*(?:-[a-z0-9]+)*-" + VARIANT)


def check(test, why):
    if not test:
        raise ValueError(why)


def number(x):
    check(type(x) in (float, int) and math.isfinite(x) and x >= 0, "invalid measurement")
    return x


def distinct(pairs):
    result = dict(pairs)
    check(len(pairs) == len(result), "duplicate JSON property")
    return result


def read(path, tag=None):
    raw = path.read_bytes()
    item = json.loads(raw, object_pairs_hook=distinct)
    if not tag:
        return item
    # Go's campaignHash covers the JSON bytes of the nested value. Reusing
    # the original spelling avoids changing serialized floating point values.
    start = ('{"' + tag + '":').encode()
    end = (',"Digest":"' + item["Digest"] + '"}').encode()
    check(raw.startswith(start) and raw.endswith(end) and
          hashlib.sha256(raw[len(start):-len(end)]).hexdigest() == item["Digest"],
          f"checkpoint digest mismatch in {path.name}")
    return item[tag]


def pair(row):
    k, v = row["Key"], row["Held"]
    check(type(k) is int and type(v) is int and (k, v) in PAIRS, "wrong development pair")
    return k, v


def add_scores(rows, trial, phase, keys, train, observations):
    solvers = ("modal", "dwg") if phase == "field" else ("solo" if phase == "solo" else "panel",)
    check(len(train) == len(keys) == 72 and len(observations) == 72 * len(solvers),
          f"incomplete {trial} {phase}")
    for i, key in enumerate(keys):
        for j, solver in enumerate(solvers):
            obs = observations[i * len(solvers) + j]
            check(pair(key) == pair(obs) and obs["Solver"] == solver, f"mispaired {trial} {phase}")
            rows.append([trial, phase, *pair(obs), solver, number(train[i]),
                         *(number(obs[name]) for name in METRICS)])


def add_readouts(data, path):
    # Four acoustic observations of one connected plate-00 simulation.
    header = ["Path", "Key", "Held", *METRICS[:-1], "Residual", "Train"]
    with path.open(newline="") as src:
        reader = csv.reader(src, strict=True)
        check(next(reader, None) == header, "wrong readout columns")
        maximum = 0.
        for row in reader:
            r = dict(zip(header, row, strict=True))
            name = r["Path"]
            check(name in READOUTS, "unexpected readout")
            values = [number(float(r[k])) for k in header[3:]]
            maximum = max(maximum, values[-2])
            data["scores"].append(["plate-00", name, int(r["Key"]), int(r["Held"]),
                                   name, values[-1], *values[:-1]])
    data["runs"].append(["plate-00", "readout", 144, 72, maximum])


def collect(directory):
    data = {name: [] for name in RAW}
    names = {prefix: {p.stem[len(prefix) + 1:] for p in directory.glob(prefix + "-*.json")}
             for prefix in ("mobility", "solo", "panel", "inverse")}
    unmatched = names["mobility"] ^ names["solo"]
    check(not unmatched, f"unpaired mobility and solo files {sorted(unmatched)}")
    readouts = directory / "radiating.csv"
    if readouts.exists():
        add_readouts(data, readouts)
    for kind in ("solo", "panel"):
        for trial in sorted(names[kind]):
            check(LABEL.fullmatch(trial), "invalid experiment label")
            if kind == "solo":
                x = read(directory / f"mobility-{trial}.json", "Fit")
                keys = x["State"]["Keys"]
                runs = x["Runs"]
                check(type(runs) is int, "invalid render count")
                add_scores(data["scores"], trial, "solo", keys, x["Train"],
                           read(directory / f"solo-{trial}.json"))
            else:
                x = read(directory / f"panel-{trial}.json", "Panel")
                keys = x["State"]["Keys"]
                runs = 144  # two training strikes per key/fold, reused for both field scores
                add_scores(data["scores"], trial, "before", keys, x["Old"], x["Before"])
                add_scores(data["scores"], trial, "after", keys, x["Train"], x["After"])
                for key, audit in zip(keys, x["Work"], strict=True):
                    data["work"].append([trial, *pair(key), *(number(audit[a]) for a in AUDIT)])
            data["runs"].append([trial, kind, runs, 72, number(x["MaxWork"])])
    field = directory / "field-loop-07-strike.json"
    if field.exists():
        x = read(field, "State")
        check(x["Family"] == FIELD[0], "wrong starting field")
        add_scores(data["scores"], *FIELD, x["Keys"], x["Training"], x["Rows"])
        maximum = max(r["Excess"] for r in x["Rows"])
        data["runs"].append([*FIELD, x["TrainingRenders"], 144, maximum])
    if names["inverse"]:
        check(names["inverse"] == set(map(str, DYNAMICS)), "incomplete inverse folds")
        for v in DYNAMICS:
            x = read(directory / f"inverse-{v}.json")
            check(x["Held"] == v and len(x["Moves"]) == len(x["Scores"]) == 25,
                  "bad inverse checkpoint")
            for j, score in enumerate(x["Scores"]):
                data["inverse"].append([v, j, number(score), number(x["Start"]), number(x["Final"])])
    return data


def validate_inverse(rows):
    if not rows:
        return
    folds = defaultdict(dict)
    for row in rows:
        fold, j = row["Held"], row["Generation"]
        check(j not in folds[fold], "duplicate inverse generation")
        folds[fold][j] = row
    check(set(folds) == set(DYNAMICS), "missing inverse fold")
    for gen in folds.values():
        check(set(gen) == set(range(25)), "incomplete inverse history")
        baseline = gen[0]
        for j, row in gen.items():
            check(row["Start"] == baseline["Start"] and row["Final"] == baseline["Final"]
                  and row["Final"] < row["Start"], "inverse objective mismatch")
            check(j == 0 or row["Coarse"] <= gen[j - 1]["Coarse"], "increasing inverse score")


def validate_work(rows, groups):
    expected = {(trial, k, v) for trial, phase in groups if phase == "after" for k, v in PAIRS}
    for r in rows:
        trial = r["Trial"]
        k, v = pair(r)
        check((trial, k, v) in expected, "duplicate or unexpected panel energy")
        expected.remove((trial, k, v))
        # Residual covers both the contact ledger and the stored-work ledger.
        error = max(abs(r["Work"] - r["Stored"] - r["Lost"]),
                    abs(r["Input"] - r["Rebound"] - r["FeltLoss"] - r["Work"]))
        check(r["Input"] > 0 and r["Work"] > 0 and r["FeltStored"] == 0 and
              error <= r["MaxResidual"] + 1e-14 and r["MaxResidual"] < LIMIT,
              f"energy imbalance {trial} {k} {v}")
        for phase in ("before", "after"):
            check(groups[trial, phase][k, v, "panel"]["Excess"] == r["MaxResidual"],
                  f"motion changed between panel passes {trial}")
    check(not expected, "missing panel energy")


def validate(data):
    validate_inverse(data["inverse"])
    expected = {}
    for run in data["runs"]:
        trial, kind = run["Trial"], run["Kind"]
        check(kind in PASSES and (LABEL.fullmatch(trial) if kind != "field"
                                  else (trial, kind) == FIELD), "invalid run")
        n = run["TrainingRenders"]
        check(run["HeldRenders"] == (144 if kind == "field" else 72) and
              (kind == "field" or (n >= 144 and n % 2 == 0)) and
              (kind not in ("panel", "readout") or n == 144) and run["MaxResidual"] < LIMIT,
              f"invalid run counts or residual {trial}")
        for phase in PASSES[kind]:
            check((trial, phase) not in expected, "duplicate run")
            expected[trial, phase] = run
    check(any(phase != "field" for _, phase in expected), "empty mobility archive")
    groups = defaultdict(dict)
    for r in data["scores"]:
        name = r["Trial"], r["Pass"]
        idx = *pair(r), r["Solver"]
        check(name in expected and idx not in groups[name], "unexpected or duplicate score")
        check(r["Excess"] < LIMIT and abs(r["Score"] - (r["Mono"] + r["Power"]) / 2) < 1e-12,
              f"invalid score or residual {name} {idx}")
        groups[name][idx] = r
    for name, run in expected.items():
        kind = run["Kind"]
        solvers = ("modal", "dwg") if kind == "field" else (kind,)
        if kind == "readout":
            check(name[0] == "plate-00", "unexpected readout trial")
            solvers = (name[1],)
        rows = groups[name]
        check(set(rows) == {(k, v, s) for k, v in PAIRS for s in solvers},
              f"incomplete or mislabeled group {name}")
        # MaxWork for a solo fit is training-only. A panel includes all
        # three velocities and must dominate every held residual.
        if kind != "solo":
            check(max(r["Excess"] for r in rows.values()) <= run["MaxResidual"],
                  f"understated work bound {name}")
        if kind == "field":
            check(all(rows[k, v, "modal"]["Train"] == rows[k, v, "dwg"]["Train"]
                      for k, v in PAIRS), "inconsistent field training")
    if ("plate-00", "velocity") in groups:
        for k, v in PAIRS:
            residuals = {groups["plate-00", phase][k, v, phase]["Excess"] for phase in READOUTS}
            check(len(residuals) == 1, "readout changed mechanics")
    for (name, phase), rows in groups.items():
        if phase == "solo":
            suffix = name.split("-")[-1]
            if suffix in ("repair", "retry", "fine", "valley", "simplex") or name in ("balance-01", "balance-02", "balance-03"):
                parent = "balance-00" if name.startswith("balance-") else name.rsplit("-", 1)[0]+"-02"
                original = groups[parent, "solo"]
                check(all(i in original and r["Train"] <= original[i]["Train"]+.020000001
                          for i, r in rows.items()), f"repair budget exceeded at {name}")
        if phase == "after" and name in ("balance-02", "balance-03", "transferred-00"):
            before = groups[name, "before"]
            check(all(all(r[m] == before[i][m] for m in ["Train", *METRICS])
                      for i, r in rows.items()), "frozen radiation changed")
    validate_work(data["work"], groups)
    return groups


def summarize(rows):
    result = {k: statistics.fmean(r[k] for r in rows.values())
              for k in ("Train", *METRICS[:5])}
    result["Gap"] = result["Score"] - result["Train"]
    for k in ("Cents", "Decay"):
        result[k] = statistics.median(r[k] for r in rows.values())
    result["MaxExcess"] = max(r["Excess"] for r in rows.values())
    for name, v in zip(("Soft", "Medium", "Loud"), DYNAMICS):
        result[name] = statistics.fmean(r["Score"] for r in rows.values() if r["Held"] == v)
    result["Goal"] = "yes" if (result["Score"] <= .25 and result["Cents"] <= 3 and
                               result["Decay"] <= 3 and result["MaxExcess"] <= LIMIT) else "no"
    result["keys"] = {k: statistics.fmean(r["Score"] for r in rows.values() if r["Key"] == k)
                      for k in KEYS}
    return result


def compare(a, b):
    # Apply campaign_metrics_test.go's view, dynamic, and key checks.
    # The field uses both solvers. Its paired means are the comparison
    # targets. No single-solver row can establish the two-solver guard.
    check(a["Score"] > 0, "zero reference score")
    reasons = []
    if b["Score"] > .99 * a["Score"]:
        reasons.append("gain below 1%")
    if any(b[k] > 1.02 * a[k] for k in ("Attack", "Sustain", "Mono", "Power")):
        reasons.append("view or window")
    if any(b[k] > a[k] + .25 for k in ("Cents", "Decay")):
        reasons.append("pitch or decay")
    wins = 0
    for key in KEYS:
        score = a["keys"][key]
        delta = b["keys"][key] - score
        wins += delta * 3 < -1e-10
        if delta > max(.15 * score, .05):
            reasons.append(f"key {key}")
    if any(b[k] > 1.03 * a[k] for k in ("Soft", "Medium", "Loud")):
        reasons.append("dynamic")
    if wins < 13:
        reasons.append("fewer than 13 keys")
    return [100 * (1 - b["Score"] / a["Score"]), wins,
            *(b[k] - a[k] for k in ("Train", "Score", "Cents", "Decay")),
            " / ".join(reasons) or "clear"]


def references(name, available):
    trial, phase = name
    refs = {FIELD}
    if phase == "after":
        refs.add((trial, "before"))
    if phase in READOUTS:
        phase = "after"
        refs.add((trial, phase))
    if trial.startswith("port-"):
        refs.add((trial[5:], phase))
    suffix = re.search(r"-(?:(?:initial|loop|bare)-)*(?:" + VARIANT + r"|best|extended)$", trial).group()
    if suffix in ("-lower", "-upper", "-broader", "-narrower", "-plain", "-smooth", "-repair", "-retry", "-fine", "-valley", "-simplex"):
        parent = trial[:-len(suffix)]
        refs.add((parent + "-02", phase))
        if suffix == "-smooth":
            refs.add((parent + "-plain", phase))
    if trial == "transferred-00":
        refs.add(("wire-plate-00", phase))
    if trial in ("balance-02","balance-03"):
        refs.add(("wire-plate-best", phase))
        refs.add(("fixed-best", phase))
        refs.add(("wire-fixed-best", phase))
        refs.add(("balance-00", phase))
        refs.add(("balance-02",phase))
    if suffix == "-extended":
        refs.add((trial[:-9]+"-best", phase))
    if suffix == "-best":
        refs.add((trial[:-5] + "-00", phase))
    # Prefer the same intervention and stage. A connected -00 starts
    # from the long solo fit, so fall back to -00 for connected controls.
    fallbacks = ("-02", "-00") if phase == "solo" else ("-00", "-02")
    for base in ("fixed", "wire-fixed"):
        for ending in (suffix, *fallbacks):
            ref = base + ending, phase
            if ref in available:
                refs.add(ref)
                break
    return sorted((refs & available.keys()) - {name})


def derive(data):
    groups = validate(data)
    out = {k: [] for k in DERIVED}
    sequences = defaultdict(list)
    for name, phase in sorted(groups):
        if "-loop-" in name and phase == "after":
            sequences[name.rsplit("-loop-", 1)[0]].append(name)
    for base, stages in sequences.items():
        check(stages == [f"{base}-loop-{n:02}" for n in range(1, len(stages)+1)]
              and (base+"-00", "after") in groups, "missing refinement stage")
        windows = [("-best", 4)]
        if len(stages) > 4:
            windows.append(("-extended", len(stages)))
        for label, end in windows:
            pool = [base+"-00", *stages[:end]]
            name = base+label
            selected = {}
            for v in DYNAMICS:
                # Match the order of addition in betterFold. Ties keep the earlier parent.
                def total(stage):
                    value = 0.
                    for row in groups[stage, "after"].values():
                        if row["Held"] == v:
                            value += row["Train"]
                    return value
                winner = min(pool, key=total)
                rows = {k: r for k, r in groups[winner, "after"].items() if r["Held"] == v}
                selected.update(rows)
                out["selection"].append([name, v, winner, total(winner)/24,
                                         statistics.fmean(r["Score"] for r in rows.values())])
            groups[name, "after"] = selected
    stats = {k: summarize(rows) for k, rows in groups.items()}
    for name, b in sorted(stats.items()):
        out["summary"].append([*name, *(b[k] for k in DERIVED["summary"][2:])])
        if name != FIELD:
            for ref in references(name, stats):
                out["comparisons"].append([*name, *ref, *compare(stats[ref], b)])
    return out


def encode(header, rows):
    buf = io.StringIO()
    writer = csv.writer(buf, lineterminator="\n")
    writer.writerow(header)
    writer.writerows(rows)
    return buf.getvalue().encode("ascii")


def decode(header, content):
    rows = csv.reader(io.StringIO(content.decode("ascii")), strict=True)
    check(next(rows, None) == header, "invalid columns")
    items = []
    for row in rows:
        rec = dict(zip(header, row, strict=True))
        for k, x in rec.items():
            if k in {"Trial", "Pass", "Kind", "Solver"}:
                continue
            numeric = int if k in {"Key", "Held", "Generation", "TrainingRenders", "HeldRenders"} else float
            rec[k] = number(numeric(x))
        items.append(rec)
    return items


def report(files):
    data = {n: decode(header, files[n]) for n, header in RAW.items()}
    derived = derive(data)
    for n, header in DERIVED.items():
        content = encode(header, derived[n])
        if n in files:
            check(files[n] == content, f"inconsistent {n}.csv")
        files[n] = content
    return (f"{len(data['runs'])} runs, {len(data['scores'])} score rows, "
            f"{len(data['work'])} held energy ledgers, {len(data['inverse'])} inverse steps, "
            f"{len(derived['comparisons'])} diagnostic comparisons")


def manifest(files):
    return "".join(f"{hashlib.sha256(files[n]).hexdigest()}  {n}.csv\n"
                   for n in sorted(files)).encode("ascii")


def verify(archive):
    names = RAW.keys() | DERIVED.keys()
    check({p.name for p in archive.iterdir()} == {"SHA256SUMS", *(n + ".csv" for n in names)},
          "missing or unexpected archive files")
    files = {n: (archive / f"{n}.csv").read_bytes() for n in names}
    summary = report(files)
    check((archive / "SHA256SUMS").read_bytes() == manifest(files), "checksum mismatch")
    print("verified", summary)


def export(directory, archive):
    if archive.exists():
        check(archive.is_dir() and not any(archive.iterdir()), "use an empty archive directory")
    raw = collect(directory)
    files = {n: encode(RAW[n], rows) for n, rows in raw.items()}
    report(files)  # fail before creating output if a worker snapshot is incomplete
    archive.mkdir(parents=True, exist_ok=True)
    for name, content in files.items():
        with (archive / f"{name}.csv").open("xb") as f:
            f.write(content)
    with (archive / "SHA256SUMS").open("xb") as f:
        f.write(manifest(files))
    verify(archive)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    commands = parser.add_subparsers(dest="action", required=True)
    create = commands.add_parser("export", help="extract measurements to a new or empty directory")
    create.add_argument("directory", type=Path)
    create.add_argument("archive", type=Path)
    commands.add_parser("verify", help="recheck all measurements").add_argument("archive", type=Path)
    args = parser.parse_args()
    try:
        if args.action == "export":
            export(args.directory, args.archive)
        else:
            verify(args.archive)
    except (OSError, KeyError, TypeError, ValueError, OverflowError, csv.Error) as exc:
        parser.error(str(exc))


if __name__ == "__main__":
    main()
