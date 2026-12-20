"""Verify direct felt predictions and simulated velocity sweeps. No audio or fitted parameters."""
import argparse
import csv
import json
import math
from collections import defaultdict
from pathlib import Path
from statistics import median, fmean

from mobility_report import DYNAMICS, PAIRS, check, encode, manifest
from launch_report import PROBE, collect, read

ROOT = Path(__file__).parent
TARGET = {p for p in PAIRS if p[0] >= 73}
ARMS = "base geometry material joint long repeat depth final guard refine".split()
CONTROLS = ("height000 height010 height050 height125 linear100 linear250 linear500 "
            "round250 round500 relax080 relax248 rate100 loss050 loss030 loss010 loss100").split()
SCORES = "Key Held Velocity Score Mono Power Attack Sustain Cents Decay Residual".split()
STRESS = "Key Held Gap Velocity PitchBand Wide".split()
REPLAY = "Arm Key Held Cost Peak Range Budget Scored".split()
STATS = "Arm MaxPitch MaxWide OverPitch OverWide DropsPitch DropsWide MedianRise MaxResidual".split()


def attacks(path, pairs, count):
    curves = defaultdict(list)
    for row in read(path, PROBE):
        pair = int(row["Key"]), int(row["Held"])
        seq = curves[pair]
        check(pair in pairs and int(row["Index"]) == len(seq)+1, "wrong attack index")
        x = {name:float(v) for name,v in row.items()}
        check(all(map(math.isfinite, x.values())) and x["Input"] > 0 and
              0 < x["LastMS"] <= 100 and 0 < x["Transfer"] <= 1 and
              0 <= x["Residual"] < 1e-10 and x["Speed"] > (seq[-1]["Speed"] if seq else 0),
              "invalid attack")
        seq.append(x)
    check(set(curves) == pairs and all(len(rs) == count for rs in curves.values()), "missing attack")
    return curves


def metrics(seq):
    steps = [[b[c]-a[c] for a,b in zip(seq,seq[1:])] for c in ("PitchBand","Wide")]
    return (*steps, seq[31]["Wide"]-seq[0]["Wide"])


def stats(name, curves):
    band, wide, ranges = zip(*(metrics(r) for r in curves.values()))
    steps = [[x for xs in groups for x in xs] for groups in (band,wide)]
    return [name, *(max(map(abs,g)) for g in steps),
            *(sum(abs(x)>3 for x in g) for g in steps), *(sum(x < -1 for x in g) for g in steps),
            median(ranges), max(x["Residual"] for r in curves.values() for x in r)]


def scores(path, pairs):
    rows = {}
    for row in read(path,SCORES):
        key = int(row["Key"]), int(row["Held"]), int(row["Velocity"])
        check(key[:2] in pairs and key[2] in DYNAMICS and key not in rows, "wrong recording")
        x = {c:float(row[c]) for c in SCORES[3:]}
        check(all(math.isfinite(v) and v >= 0 for v in x.values()) and x["Residual"] < 1e-10 and
              math.isclose(x["Score"], .5*(x["Mono"]+x["Power"]), rel_tol=1e-12), "bad score")
        rows[key] = x
    check(len(rows)==3*len(pairs), "missing scores")
    return rows


def performance(arm, data):
    held = [v for (k,h,s),v in data.items() if h==s]
    return [arm, fmean(v["Score"] for (_,h,s),v in data.items() if h!=s),
            fmean(v["Score"] for v in held),
            *(fmean(v["Score"] for (_,h,s),v in data.items() if h==s==d) for d in DYNAMICS),
            *(median(v[c] for v in held) for c in ("Cents","Decay")),max(v["Residual"] for v in data.values())]


def regulation(path, reference=None, replay_gap=4):
    rows = defaultdict(list)
    for r in read(path, STRESS):
        pair = int(r["Key"]),int(r["Held"])
        gap = int(r["Gap"])
        rs = rows[gap,pair]
        check(pair in PAIRS and 0<=gap<9 and float(r["Velocity"])==1+len(rs)/(4 if gap==4 else 1),
              "wrong regulation probe")
        x = float(r["PitchBand"]),float(r["Wide"])
        check(all(map(math.isfinite,x)), "invalid level")
        rs.append(x)
    check(len(rows)==9*len(PAIRS), "missing regulation case")
    for gap in range(9):
        div = 4 if gap==4 else 1
        for j,c in enumerate(("PitchBand","Wide")):
            spans, ranges = [], []
            for k,h in sorted(PAIRS):
                seq = [r[j] for r in rows[gap,(k,h)]]
                check(len(seq)==31*div+1, "wrong length")
                if reference and gap==replay_gap:
                    check(all(abs(a-b[c])<1e-6 for a,b in zip(seq[::div],reference[k,h][:32],strict=True)),
                          "feedback mismatch")
                ranges.append(seq[-1]-seq[0])
                for i in range(31):
                    xs = seq[i*div:(i+1)*div+1]
                    spans.append((max(xs)-min(xs),k,h,i+1))
            yield [path.stem,gap,c,*max(spans),sum(v[0]>3 for v in spans),median(ranges)]


def export_replay(src):
    # Only numbers describing the cost and sweep, never the hammer settings.
    for arm in ARMS:
        for x in json.loads((src/f"felt-{arm}.json").read_bytes()):
            k = x["X"]["K"]
            yield [arm,k["Key"],k["Held"],x["Cost"],x["Step"]["Peak"],x["Step"]["Range"],
                   x["Tries"],x["Scored"]]


def report(src, export=False):
    names = [*(f"launch-{a}" for a in CONTROLS),*(f"{t}-{a}" for t in ("direct","score") for a in ARMS),
             "stress","regulation","untuned","retuned","refined","travel"]
    files = {n:(src/f"{n}.csv").read_bytes() for n in names}
    rows = list(export_replay(src) if export else ([r[n] for n in REPLAY] for r in read(src/"replay.csv",REPLAY)))
    files["replay"] = encode(REPLAY,rows)
    replay = {(a,int(k),int(h)):(float(t),float(p),float(z)) for a,k,h,t,p,z,_,_ in rows}
    check(len(rows)==len(replay)==len(ARMS)*len(TARGET), "missing replay")
    old = collect(ROOT/"launch-study",["wide","upper"])
    controls = [stats("wide",old["wide"])]
    for name in CONTROLS:
        curves = attacks(src/f"launch-{name}.csv", PAIRS,32)
        check(all(x["Speed"]==y["Speed"] and x["Input"]==y["Input"]
                  for pair,xs in curves.items() for x,y in zip(xs,old["wide"][pair],strict=True)),
              "controller changed")
        controls.append(stats(name,curves))
    check(files["launch-rate100"]==files["launch-loss100"], "loss replay")
    files["controls"] = encode(STATS,controls)
    raw = {p:old["wide"][p]+old["upper"][p] for p in PAIRS}
    original = scores(src/"score-base.csv", PAIRS)
    with (ROOT/"launch-study/launch-scores.csv").open() as f:
        for r in csv.DictReader(f):
            if r["Trial"]=="contact":
                h = int(r["Held"])
                check(abs(original[int(r["Key"]),h,h]["Score"]-float(r["Score"]))<1e-12, "control changed")
    summary, stress = [], []
    for arm in ARMS:
        curves = raw | attacks(src/f"direct-{arm}.csv",TARGET,127)
        data = original if arm=="base" else original | scores(src/f"score-{arm}.csv",TARGET)
        for k,h in TARGET:
            t,p,z = replay[arm,k,h]
            a,b,rise = metrics(curves[k,h])
            cost = fmean(data[k,h,d]["Score"] for d in DYNAMICS if d!=h)
            check(abs(cost-t)<1e-7 and abs(max(map(abs,a+b))-p)<1e-6 and abs(z-rise)<1e-6,
                  f"training or sweep drift {arm} {k} {h}")
            t0,_,z0 = replay["base",k,h]
            check(t<=t0+.01000001 and z>=z0-3.000001, "budget exceeded")
            for x,y in zip(curves[k,h],raw[k,h],strict=True):
                check(x["Speed"]==y["Speed"] and x["Input"]==y["Input"], "launch change")
                if arm=="base":
                    check(x["PitchBand"]==y["PitchBand"] and x["Wide"]==y["Wide"],"base replay")
        if arm=="final":
            stress.extend(regulation(src/"stress.csv",curves))
        summary.append(performance(arm,data)+stats(arm,curves)[1:])
    for trial in ("untuned","retuned","refined"):
        stress.extend(regulation(src/f"{trial}.csv"))
    travel = attacks(src/"travel.csv",PAIRS,32)
    stress.extend(regulation(src/"regulation.csv",travel,8))
    files["gaps"] = encode("Run Gap Channel Span Key Held From Over3 MedianRise".split(),stress)
    files["summary"] = encode("Arm Train Held Soft Medium Loud Cents Decay ScoreResidual".split()+STATS[1:],summary)
    return files


def verify(archive):
    files = report(archive)
    check({p.name for p in archive.iterdir()}=={"SHA256SUMS",*(n+".csv" for n in files)}, "contents")
    check(all((archive/f"{n}.csv").read_bytes()==v for n,v in files.items()), "summary")
    check((archive/"SHA256SUMS").read_bytes()==manifest(files), "checksum")


if __name__=="__main__":
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("archive",type=Path)
    p.add_argument("--export-from",type=Path)
    args = p.parse_args()
    if args.export_from:
        files = report(args.export_from,True)
        args.archive.mkdir()
        for n,v in files.items():
            (args.archive/f"{n}.csv").write_bytes(v)
        (args.archive/"SHA256SUMS").write_bytes(manifest(files))
    else:
        verify(args.archive)
    print("Verified felt study")
