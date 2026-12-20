"""Audit C6 mechanical selection and held replay without the private piano."""
import argparse
import math
from collections import defaultdict
from pathlib import Path
from statistics import fmean, median

from combined_report import METRICS, TOUCH, spans, predictions
from launch_report import read
from mobility_report import DYNAMICS, check, encode, manifest

ROOT = Path(__file__).parent
PARENT = ROOT / "combined-study"
TRACE = "Frame VsMono VsPower Interference SeparateDB LevelDB".split()
CASES = range(12)
RAW = "selection scores time touch sensitivity".split()


def selection(src):
    points, chosen, rise = {}, {}, {}
    for r in read(src/"selection.csv", "Id Held Mask Round Index Train Peak Rise".split()):
        i, h, m, rnd, j = (int(r[k]) for k in ("Id", "Held", "Mask", "Round", "Index"))
        t, peak, z = (float(r[k]) for k in ("Train", "Peak", "Rise"))
        check(i == len(points) and h in DYNAMICS and m in range(8) and rnd in range(-1, 8)
              and j >= 0 and 0 <= t < 100 and 0 <= peak <= 2.85, "trial")
        if m == 0:
            check(h not in rise and rnd == -1, "duplicate control")
            rise[h] = z
        check(h in rise and abs(z-rise[h]) <= 1.5, "range")
        points[i] = dict(Held=h, Mask=m, Train=t, Peak=peak, Rise=z)
    check(set(rise) == set(DYNAMICS), "control")
    for h in DYNAMICS:
        for c in CASES:
            valid = (i for i, p in points.items() if p["Held"] == h and not p["Mask"] & ~min(c, 7))
            chosen[c,h] = min(valid, key=lambda i: points[i]["Train"])
    return points, chosen


def scores(src, points, chosen):
    prior = predictions(PARENT)["contact"]
    data = {}
    for r in read(src/"scores.csv", ["Case", "Id", "Held", "Velocity", *METRICS, "Error"]):
        c, i, h, v = (int(r[k]) for k in ("Case", "Id", "Held", "Velocity"))
        check(chosen.get((c,h)) == i and v in DYNAMICS and (c,h,v) not in data, "selection mismatch")
        t = {k: float(r[k]) for k in METRICS + ["Error"]}
        check(all(math.isfinite(x) and x >= 0 for x in t.values()) and t["Error"] < 1e-8
              and t["Residual"] < 1e-10 and abs(t["Score"]-.5*(t["Mono"]+t["Power"])) < 1e-12,
              "score or energy")
        if c == 0:
            check(all(abs(t[k]-prior[84,h,v][k]) < 1e-10 for k in METRICS), "control drift")
        data[c,h,v] = t
    check(len(data) == len(chosen)*len(DYNAMICS), "missing replay")
    for (c,h), i in chosen.items():
        train = fmean(data[c,h,v]["Score"] for v in DYNAMICS if v != h)
        if c < 8:
            check(abs(train-points[i]["Train"]) < 1e-7, "training replay")
    return data


def traces(src, points, chosen, data, cases=CASES):
    fixed = {int(r["Frame"]): r for r in read(ROOT/"matched-study/c6-time.csv", ["Stage", *TRACE])
             if r["Stage"] == "contact"}
    soft = {i for i, p in points.items() if p["Held"] == 32}
    results = {}
    for name, ids, fields in [("time", set(cases), ["Case"]), ("sensitivity", soft, ["Id", "Soft"])]:
        out = results[name] = {}
        for r in read(src/(name+".csv"), fields+TRACE):
            i, j = int(r[fields[0]]), int(r["Frame"])
            check(i in ids and j in range(22) and (i,j) not in out, "bad frame")
            row = {k: float(r[k]) for k in fields[1:]+TRACE[1:]}
            check(all(math.isfinite(x) for x in row.values()) and row["Interference"] <= 10*math.log10(3)+1e-9,
                  "wire powers")
            for k in ("VsPower", "VsMono"):
                check(abs(row[k]-row["LevelDB"]-float(fixed[j][k])+float(fixed[j]["LevelDB"])) < 1e-8,
                      "reference changed")
            if name == "time" and i == 0:
                check(all(abs(row[k]-float(fixed[j][k])) < 1e-8 for k in row), "control trace")
            if name == "sensitivity":
                check(row["Soft"] >= 0 and (j == 0 or row["Soft"] == out[i,0]["Soft"]), "soft replay")
            out[i,j] = row
        check(len(out) == 22*len(ids), "missing frames")
    history, replay = results["time"], results["sensitivity"]
    for c in cases:
        if c >= 8:
            continue
        i = chosen[c,32]
        check(abs(replay[i,0]["Soft"]-data[c,32,32]["Score"]) < 1e-8, "soft score")
        for j in range(22):
            check(all(abs(v-replay[i,j][k]) < 1e-8 for k,v in history[c,j].items()), "accelerated trace")
    return history, replay


def sensitivity(points, chosen, replay):
    control, best = chosen[0,32], chosen[7,32]
    base = replay[control,9]
    for name, limit in [("retained", 100), ("control", points[control]["Train"]),
                        ("within1pct", 1.01*points[best]["Train"]), ("within0.1pct", 1.001*points[best]["Train"])]:
        rows = [replay[i,9] for i,p in points.items() if p["Held"] == 32 and p["Train"] <= limit]
        dips = [r["VsPower"] for r in rows]
        both = sum(r["VsPower"] > base["VsPower"] and r["Soft"] < base["Soft"] for r in rows)
        yield [name, len(rows), both, min(dips), median(dips), max(dips), min(r["Soft"] for r in rows)]


def touch(src, points, chosen, cases=CASES):
    prior = {(int(r["Held"]), int(r["Gap"]), float(r["Velocity"])): r
             for r in read(PARENT/"touch-contact.csv", TOUCH) if r["Key"] == "84"}
    series = defaultdict(list)
    for r in read(src/"touch.csv", ["Case", *TOUCH]):
        c, h, g = (int(r[k]) for k in ("Case", "Held", "Gap"))
        v, pitch, wide, e = (float(r[k]) for k in TOUCH[3:])
        check(c in cases and r["Key"] == "84" and (h,g,v) in prior, "wrong command")
        seq = series[c,h,g]
        j = len(seq)
        expect = j+1 if g != 4 else (1+j/4 if j <= 124 else j-92)
        direct = (g in (0,8) and v == 1) or (g == 4 and v in (1,32,80,127))
        check(v == expect and math.isfinite(pitch+wide) and 0 <= e < 1e-10 and (e > 0) == direct,
              "attack replay")
        if c == 0:
            check(all(abs(float(prior[h,g,v][k])-float(r[k])) < 1e-8 for k in TOUCH[4:]), "touch drift")
        seq.append((pitch,wide))
    for c in cases:
        for h in DYNAMICS:
            peak, rise = 0., None
            for g in range(9):
                seq = series[c,h,g]
                check(len(seq) == (220 if g == 4 else 32), "missing command")
                for channel, values in zip(TOUCH[4:6], zip(*seq)):
                    ints = values[:124:4]+values[124:] if g == 4 else values
                    step = [abs(a-b) for a,b in zip(ints, ints[1:])]
                    if g in (0,4,8):
                        peak = max(peak, max(step))
                    if g == 4 and channel == "Wide":
                        rise = ints[31]-ints[0]
                    for region, changes in [("quiet", spans(values) if g == 4 else step),
                                            ("full", step if g == 4 else [])]:
                        if changes:
                            yield [c,h,g,channel,region,len(changes),max(changes),
                                   changes.index(max(changes))+1,sum(x > 3 for x in changes),ints[31]-ints[0]]
            if c < 8:
                p = points[chosen[c,h]]
                check(abs(peak-p["Peak"]) < 1e-7 and abs(rise-p["Rise"]) < 1e-7, "screen replay")


def report(src):
    points, chosen = selection(src)
    data = scores(src, points, chosen)
    history, replay = traces(src, points, chosen, data)
    steps = list(touch(src, points, chosen))
    rows = []
    for c in CASES:
        held = [data[c,v,v]["Score"] for v in DYNAMICS]
        train = fmean(r["Score"] for (k,h,v),r in data.items() if k == c and h != v)
        trace = history[c,9]
        probes = [s for s in steps if s[0] == c]
        rows.append([c,train,fmean(held),*held,trace["VsPower"],trace["Interference"],
                     *(max(s[6] for s in probes if s[4] == region) for region in ("quiet","full")),
                     sum(s[8] for s in probes)])
    files = {f:(src/f"{f}.csv").read_bytes() for f in RAW}
    files["summary"] = encode("Case Train Held Soft Medium Loud H1DB Interference Quiet Full Over3".split(), rows)
    files["steps"] = encode("Case Held Gap Channel Region Count Peak From Over3 Rise".split(), steps)
    files["bounds"] = encode("Group Count Both MinDB MedianDB MaxDB MinSoft".split(),
                             sensitivity(points, chosen, replay))
    return files


def verify(archive, build=report):
    files = build(archive)
    check({p.name for p in archive.iterdir()} == {"SHA256SUMS", *(n+".csv" for n in files)}, "contents")
    check(all((archive/f"{n}.csv").read_bytes() == v for n,v in files.items()), "summary")
    check((archive/"SHA256SUMS").read_bytes() == manifest(files), "checksum")


def archive_cli(description, build):
    parser = argparse.ArgumentParser(description=description)
    parser.add_argument("archive", type=Path)
    parser.add_argument("--export-from", type=Path)
    args = parser.parse_args()
    if args.export_from:
        files = build(args.export_from)
        args.archive.mkdir()
        for n,v in files.items():
            (args.archive/f"{n}.csv").write_bytes(v)
        (args.archive/"SHA256SUMS").write_bytes(manifest(files))
    verify(args.archive, build)
    print("Verified", args.archive)


if __name__ == "__main__":
    archive_cli(__doc__, report)

