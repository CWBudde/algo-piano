"""Recompute the launch measurements without access to the private piano."""
import argparse
import csv
import math
from collections import defaultdict
from pathlib import Path
from statistics import median, fmean

from launch_bound import bounds, curve, regulation, screen
from mobility_report import KEYS, DYNAMICS, PAIRS, check, encode, manifest

SWEEPS = dict(original=32, contact=32, grid=203, gravity=203,
              release180=32, release250=32, release400=32, log25=32, log71=32, wide=32, both=32, upper=95,
              near=127, far=127, quarter=125)
GAPS = {f"gap{i}": .0012 if i == 4 else .0254/32*(1+i/8) for i in range(9)}
SWEEPS.update(dict.fromkeys(GAPS, 32))
PROBE = "Index Key Held Pulses Speed Input Transfer LastMS ForceDB Normalized PitchBand Wide Residual".split()
SCORE = "Trial Key Held Score Mono Power Attack Sustain Cents Decay Residual".split()
SUMMARY = "Trial Region Channel MaxStep Key Held From MaxDip Over3 Drops1 MedianRange MaxResidual".split()
ROOT = Path(__file__).parent


def read(path, header):
    with path.open(newline="") as src:
        reader = csv.reader(src, strict=True)
        check(next(reader) == header, f"invalid header {path}")
        for values in reader:
            yield dict(zip(header, values, strict=True))


def collect(path, names=SWEEPS):
    raw = {}
    for trial in names:
        rows = raw[trial] = defaultdict(list)
        count = 32 if trial == "omitted" else SWEEPS[trial]
        expected = {(k,v) for k,v in PAIRS if k in (67,76,101)} if trial == "omitted" else PAIRS
        for r in read(path/f"launch-{trial}.csv", PROBE):
            pair = int(r["Key"]), int(r["Held"])
            i = int(r["Index"])
            check(pair in PAIRS and i == len(rows[pair])+1, "wrong or unordered sweep")
            row = {k:float(v) for k,v in r.items()}
            check(all(math.isfinite(x) for x in row.values()), "invalid probe")
            check(0 < row["Input"] and 0 < row["Transfer"] <= 1 and
                  0 < row["LastMS"] <= 100 and int(r["Pulses"]) >= 1 and
                  row["ForceDB"] <= 1e-8 and 0 <= row["Residual"] < 1e-10, "bad contact")
            check(row["Speed"] > 0 and (i == 1 or row["Speed"] > rows[pair][-1]["Speed"]),
                  "nonmonotone speed")
            if count == 203:
                check(row["Speed"] == (i+1)/200, "wrong physical grid")
            rows[pair].append(row)
        check(set(rows) == expected and all(len(rs) == count for rs in rows.values()), "missing sweep")
    return raw


def baseline(raw):
    """Match the previous connected run and reuse its upper register of velocities."""
    cols = "Trial Key Held Speed Input Reaction Fundamental Wide Residual".split()
    upper = defaultdict(list)
    seen = set()
    for r in read(ROOT/"mobility-diagnostics/keyboard-level.csv", cols):
        pair = int(r["Key"]), int(r["Held"])
        v = int(r["Speed"])
        check(pair in PAIRS and 1 <= v <= 127 and (pair,v) not in seen, "wrong Level row")
        seen.add((pair,v))
        values = dict(Normalized=float(r["Reaction"]), PitchBand=float(r["Fundamental"]),
                      Wide=float(r["Wide"]), Input=float(r["Input"]), Residual=float(r["Residual"]))
        if v <= 32:
            row = raw["original"][pair][v-1]
            check(all(values[c] == row[c] for c in values if c != "Residual"), "Level replay")
        else:
            check(v == 33+len(upper[pair]), "wrong upper range")
            upper[pair].append(values)
    check(len(seen) == 127*len(PAIRS), "missing Level")
    return upper


def validate(raw):
    for pair in PAIRS:
        contact = raw["contact"][pair]
        check([r["Speed"] for r in contact] == [r["Speed"] for r in raw["original"][pair]],
              "gravity changed impact")
        for trial, count in SWEEPS.items():
            if trial in GAPS:
                v = pair[1]
                points = curve(contact[-1]["Speed"], 1.25 if v == 127 else 1, .445, .3)
                for x,u in zip(raw[trial][pair],points,strict=True):
                    check(math.isclose(x["Speed"]**2 + 19.62*GAPS[trial], u*u + 19.62*.0012,
                                       rel_tol=1e-12), "wrong regulation curve")
            elif count == 32 and trial != "original":
                check(raw[trial][pair][-1] == contact[-1], "anchor changed")
        combined = raw["both"][pair]+raw["upper"][pair]
        for a,b in zip(raw["quarter"][pair][::4], combined[:32], strict=True):
            check(all(a[c] == b[c] for c in PROBE[1:]), "fractional replay")
        for r,n,f in zip(combined, raw["near"][pair], raw["far"][pair], strict=True):
            for x,d in ((n, .0254/32), (f, .0254/16)):
                check(math.isclose(x["Speed"]**2 + 19.62*d, r["Speed"]**2 + 19.62*.0012,
                                   rel_tol=1e-12), "changed release speed")
        mass = 2*contact[0]["Input"]/contact[0]["Speed"]**2
        for rows in raw.values():
            check(all(math.isclose(.5*mass*x["Speed"]**2, x["Input"], rel_tol=2e-11)
                      for x in rows[pair]), "launch energy")


def summary(raw):
    old = baseline(raw)
    for trial, rows in raw.items():
        if SWEEPS[trial] not in (32, 127):
            continue
        top = old if trial == "original" else raw["upper"]
        for start,end in ((1,16), (16,32), (1,32), (16,127), (1,127)):
            if end == 127 and trial in GAPS:
                continue
            for channel in ("PitchBand", "Wide", "Normalized"):
                delta, spans = [], []
                worst = 0.
                for (key, held), seq in rows.items():
                    r = (seq + (top[key,held] if len(seq)==32 else []))[start-1:end]
                    x = [v[channel] for v in r]
                    delta += [(b-a,key,held,i) for i,(a,b) in enumerate(zip(x,x[1:]),start)]
                    spans.append(x[-1]-x[0])
                    worst = max(worst, max(v["Residual"] for v in r))
                peak,k,h,i = max(delta, key=lambda a:abs(a[0]))
                yield [trial, f"{start}-{end}", channel, abs(peak), k,h,i, max(0.,-min(delta)[0]),
                       sum(abs(a[0])>3 for a in delta),sum(a[0]<-1 for a in delta),median(spans),worst]


def scores(path):
    with (ROOT/"mobility-study/scores.csv").open() as src:
        ref = {(int(r["Key"]),int(r["Held"])):r for r in csv.DictReader(src)
               if r["Trial"]=="balance-03" and r["Pass"]=="after"}
    trials = ("original","contact","release")
    data = {}
    for r in read(path/"launch-scores.csv", SCORE):
        pair = int(r["Key"]), int(r["Held"])
        trial = r["Trial"]
        x = {c:float(r[c]) for c in SCORE[3:]}
        check(trial in trials and pair in PAIRS and (trial,pair) not in data, "wrong scores")
        check(all(math.isfinite(a) and a >= 0 for a in x.values()) and x["Residual"] < 1e-10
              and math.isclose(x["Score"], .5*(x["Mono"]+x["Power"]), rel_tol=1e-13), "bad score")
        if trial == "original":
            check(all(math.isclose(float(ref[pair][c]), x[c], abs_tol=1e-12)
                      for c in SCORE[3:-1]), "Level scores changed")
        data[trial,pair] = x
    for trial in trials:
        for held in (0,*DYNAMICS):
            rows = [data[trial,pair] for pair in sorted(PAIRS) if not held or pair[1]==held]
            yield [trial, held, *(fmean(r[c] for r in rows) for c in SCORE[3:8]),
                   *(median(r[c] for r in rows) for c in SCORE[8:10]),max(r["Residual"] for r in rows)]


def fractional(raw):
    for channel in ("Wide", "PitchBand", "Normalized"):
        for (k,h),rows in raw["quarter"].items():
            x = [v[channel] for v in rows]
            spans = [max(x[i:i+5])-min(x[i:i+5]) for i in range(0,124,4)]
            yield [k,h,channel,max(spans),spans.index(max(spans))+1,
                   max(abs(a-b) for a,b in zip(x,x[1:]))]


def omissions(fits, raw, extra):
    """Refit the two controller parameters without one key's response at a time."""
    for test,target in [("wide",(220,.6)), ("both",(435,.2))]:
        for omit in (0,*KEYS):
            options = []
            for m,f,levels in fits:
                def score(key):
                    w,p = levels[key]
                    return max(w,p) if test == "both" else w
                top = max(score(k) for k in levels if k != omit)
                if top <= 2.75:
                    options.append((m,top,f,score(omit) if omit else None))
            m,top,f,miss = min(options)
            if not omit:
                check((m,f)==target, "screen selection")
            direct = ""
            if omit:
                replay = raw[test] if (m,f) == target else extra
                channels = ("Wide", "PitchBand") if test == "both" else ("Wide",)
                direct = 0.
                for v in DYNAMICS:
                    seq = replay[omit,v]
                    expected = curve(raw["original"][omit,v][-1]["Speed"], 1.25 if v==127 else 1, m/1000, f)
                    check(all(math.isclose(a["Speed"], b, rel_tol=1e-12)
                              for a,b in zip(seq,expected,strict=True)), "wrong controller replay")
                    for c in channels:
                        direct = max(direct, max(abs(b[c]-a[c]) for a,b in zip(seq,seq[1:])))
            yield test,omit,m,f,round(top,8),round(miss,8) if omit else "",direct


def report(src):
    raw = collect(src)
    validate(raw)
    files = {f"launch-{s}":(src/f"launch-{s}.csv").read_bytes() for s in (*SWEEPS, "scores", "omitted")}
    files["summary"] = encode(SUMMARY, summary(raw))
    files["prediction"] = encode(["Trial","Held",*SCORE[3:]], scores(src))
    files["fractional"] = encode("Key Held Channel MaxSpan From MaxQuarter".split(), fractional(raw))
    files["bounds"] = encode("Trial Held Channel Start Stop MinSteps".split(), bounds(raw))
    fits = list(screen(raw))
    results = list(regulation(raw, fits))
    worst = defaultdict(float)
    for m,f,gap,step in results:
        worst[m,f] = max(worst[m,f],step)
    best = min((m,w,f) for (m,f),w in worst.items() if w <= 2.75)
    check((best[0],best[2]) == (445,.3), "regulation selection")
    files["regulation"] = encode("ReleaseMM Initial GapMM Predicted".split(), results)
    files["screen"] = encode("ReleaseMM Initial Wide PitchBand".split(),
                             ((m,f,*(round(max(col),8) for col in zip(*levels.values())))
                              for m,f,levels in fits))
    files["omissions"] = encode("Test Key ReleaseMM Initial Training MaxOmitted DirectStep".split(),
                                omissions(fits, raw, collect(src, ["omitted"])["omitted"]))
    return files


def verify(archive):
    files = report(archive)
    check({p.name for p in archive.iterdir()} == {"SHA256SUMS", *(n+".csv" for n in files)},
          "missing or unexpected archive files")
    check(all((archive/f"{n}.csv").read_bytes()==v for n,v in files.items()), "summary changed")
    check((archive/"SHA256SUMS").read_bytes()==manifest(files), "checksum mismatch")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("archive", type=Path)
    parser.add_argument("--export-from", type=Path)
    args = parser.parse_args()
    if args.export_from:
        files = report(args.export_from)
        args.archive.mkdir()
        for name,content in files.items():
            (args.archive/f"{name}.csv").write_bytes(content)
        (args.archive/"SHA256SUMS").write_bytes(manifest(files))
    else:
        verify(args.archive)
    print("verified", sum(SWEEPS.values())*len(PAIRS) + 3*32*len(DYNAMICS), "attacks and 216 held predictions")
