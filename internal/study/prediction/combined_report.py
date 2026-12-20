"""Audit the coupled hammer and low-band projection without recordings or fit parameters."""
import argparse
import math
from collections import defaultdict
from pathlib import Path
from statistics import fmean, median

from felt_report import scores
from launch_report import read
from mobility_report import DYNAMICS, KEYS, PAIRS, check, encode, manifest

ROOT = Path(__file__).parent
FULL = "base guard control geometry hammer combined contact joint".split()
OMIT = ["hammer-omit", "combined-omit"]
SWEEPS = ["hammer", "combined", "contact", "joint"]
METRICS = "Score Mono Power Attack Sustain Cents Decay Residual".split()
SEARCH = "Key Held Before After Peak StartRise Rise Scored Screened Accepted".split()
TOUCH = "Key Held Gap Velocity PitchBand Wide ReplayResidual".split()
SUMMARY = "Arm Train Held Soft Medium Loud Attack Sustain Cents Decay MaxResidual".split()


def read_predictions(path, arms):
    rows = {a:{} for a in arms}
    for r in read(path, ["Arm", "Key", "Held", "Velocity", "Fold", *METRICS]):
        key, h, v = (int(r[k]) for k in ("Key", "Held", "Velocity"))
        arm = r["Arm"]
        check(arm in rows and (key,h) in PAIRS and v in DYNAMICS, "unexpected strike")
        check((key,h,v) not in rows[arm] and int(r["Fold"]) == KEYS.index(key)%3, "bad fold or duplicate")
        t = {name:float(r[name]) for name in METRICS}
        check(all(math.isfinite(x) and x >= 0 for x in t.values()) and t["Residual"] < 1e-10,
              "energy or measurement")
        check(abs(t["Score"] - .5*(t["Mono"]+t["Power"])) < 1e-12, "distance")
        rows[arm][key,h,v] = t
    for arm, data in rows.items():
        check(set(data) == {(k,h,v) for k,h in PAIRS for v in DYNAMICS if h==v or arm not in OMIT},
              "incomplete predictions")
    return rows


def predictions(src):
    rows = read_predictions(src/"predictions.csv", FULL+OMIT)
    prior = scores(ROOT/"felt-study/score-base.csv", PAIRS)
    guard = prior | scores(ROOT/"felt-study/score-guard.csv", {q for q in PAIRS if q[0]>=73})
    for arm, data in rows.items():
        for idx,r in data.items():
            parent = "base" if arm in ("base","control","geometry") else (
                "contact" if arm in ("contact","joint") else "guard")
            check(r["Residual"] == rows[parent][idx]["Residual"], "changed motion")
            if arm in ("base","guard"):
                oracle = (prior if arm=="base" else guard)[idx]
                check(all(abs(r[f]-oracle[f]) < 1e-10 for f in METRICS), "control drift")
    return rows


def train(data,k,h):
    return fmean(data[k,h,v]["Score"] for v in DYNAMICS if v!=h)


def summary(arm, data):
    held = [r for (k,h,v),r in data.items() if h==v]
    return [arm, fmean(train(data,k,h) for k,h in sorted(PAIRS)) if arm not in OMIT else "",
            fmean(r["Score"] for r in held),
            *(fmean(data[k,v,v]["Score"] for k in KEYS) for v in DYNAMICS),
            *(fmean(r[c] for r in held) for c in ("Attack","Sustain")),
            *(median(r[c] for r in held) for c in ("Cents","Decay")),
            max(r["Residual"] for r in data.values())]


def check_search(src,rows,filename="search.csv",initial="combined",fitted="contact"):
    data = {}
    for r in read(src/filename,SEARCH):
        p = int(r["Key"]),int(r["Held"])
        check(p in PAIRS and p not in data, "wrong search key")
        before,after,peak,start,rise = [float(r[c]) for c in SEARCH[2:7]]
        scored,screened,accepted = [int(r[c]) for c in SEARCH[7:]]
        check(0<=accepted<=screened<=scored<=1536 and 0<=after<=before and
              abs(rise-start)<=1.5 and 0<=peak<100 and (accepted==0 or peak<=2.85),
              "invalid contact search")
        check(abs(train(rows[initial],*p)-before)<1e-7 and
              abs(train(rows[fitted],*p)-after)<1e-7, "direct replay")
        data[p] = start
    check(set(data)==PAIRS, "missing search")
    return data


def spans(values):
    # Every nominal quiet bin includes both endpoints and three internal probes.
    return [max(values[i:i+5])-min(values[i:i+5]) for i in range(0,124,4)]


def intervals(arm,src,starts):
    series = defaultdict(list)
    for r in read(src/f"touch-{arm}.csv", TOUCH):
        k,h,g = (int(r[f]) for f in TOUCH[:3])
        v,p,w,e = (float(r[f]) for f in TOUCH[3:])
        check((k,h) in PAIRS and g in range(9), "wrong probe")
        seq = series[k,h,g]
        j = len(seq)
        expect = 1+j if g!=4 else (1+j/4 if j<=124 else 32+j-124)
        replay = (g in (0,8) and v==1) or (g==4 and v in (1,32,80,127))
        check(v==expect and math.isfinite(p+w) and 0<=e<1e-10 and (e>0)==replay, "invalid attack")
        seq.append((p,w,e))
    check(len(series)==9*len(PAIRS), "incomplete sweep")
    for g in range(9):
        for j,c in enumerate(["PitchBand","Wide"]):
            quiet,full,ranges,energy = [],[],[],[]
            for k,h in sorted(PAIRS):
                seq = series[k,h,g]
                check(len(seq)==(220 if g==4 else 32), "missing probe")
                values = [row[j] for row in seq]
                energy.extend(row[2] for row in seq)
                if g==4:
                    quiet.extend((x,k,h,i+1) for i,x in enumerate(spans(values)))
                    values = values[:124:4]+values[124:]
                    full.extend((abs(a-b),k,h,i+1) for i,(a,b) in enumerate(zip(values,values[1:])))
                else:
                    quiet.extend((abs(a-b),k,h,i+1) for i,(a,b) in enumerate(zip(values,values[1:])))
                ranges.append(values[31]-values[0])
                if arm=="combined" and g==4 and c=="Wide":
                    check(abs(ranges[-1]-starts[k,h])<1e-6, "nominal range mismatch")
            for region,items in [("quiet",quiet),("full",full)]:
                if items:
                    yield [arm,region,g,c,len(items),*max(items),sum(x[0]>3 for x in items),
                           median(ranges),max(energy)]


def check_bands(src, rows):
    seen = set()
    for r in read(src/"bands.csv", "Region Key Held Low High".split()):
        region, k, h = r["Region"], int(r["Key"]), int(r["Held"])
        check(region in ("full","omitted") and (k,h) in PAIRS and
              (region,k,h) not in seen, "wrong band pair")
        seen.add((region,k,h))
        suffix = "-omit" if region=="omitted" else ""
        change = rows["combined"+suffix][k,h,h]["Score"] - rows["hammer"+suffix][k,h,h]["Score"]
        check(abs(float(r["Low"])+float(r["High"])-change)<1e-10, "band attribution")
    check(len(seen)==2*len(PAIRS), "missing band pair")


def report(src):
    rows = predictions(src)
    starts = check_search(src,rows)
    check_bands(src,rows)
    raw = ["predictions","search","bands",*(f"touch-{a}" for a in SWEEPS)]
    files = {f:(src/f"{f}.csv").read_bytes() for f in raw}
    files["summary"] = encode(SUMMARY,[summary(arm,data) for arm,data in rows.items()])
    files["keys"] = encode(["Key","Fold",*rows], (
        [k,KEYS.index(k)%3,*(fmean(data[k,h,h]["Score"] for h in DYNAMICS) for data in rows.values())]
        for k in KEYS))
    files["steps"] = encode("Arm Region Gap Channel Count Max Key Held From Over3 MedianRise MaxReplayResidual".split(),
                             (x for a in SWEEPS for x in intervals(a,src,starts)))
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
        files = report(args.export_from)
        args.archive.mkdir()
        for n,v in files.items():
            (args.archive/f"{n}.csv").write_bytes(v)
        (args.archive/"SHA256SUMS").write_bytes(manifest(files))
    verify(args.archive)
    print("Verified coupled calibration")

