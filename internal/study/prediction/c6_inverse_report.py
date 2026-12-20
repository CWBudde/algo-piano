"""Audit physically constrained C6 hammer fits and their untouched predictions."""
import math
from itertools import product
from statistics import fmean

import unison_report as unison
from c6_response_report import LEVELS, numbers
from launch_report import read
from mobility_report import DYNAMICS, check, encode
from unison_report import ROOT, TRACE, archive_cli

CASES = range(3)
KEY = "Case Held Velocity".split()
STRIKES = set(product(CASES, DYNAMICS, DYNAMICS))
SEARCH = "Case Held Start Tried Passed Improved Objective Peak Rise".split()
METRICS = "Level Score AttackBoth Upper Tail".split()
PHYSICAL = ("Samples Return Mass Speed Impulse Departure Coast Input Rebound Potential Felt Work Kernel "
            "Residual Momentum ForceError Peak FirstL FirstM FirstR ShareL ShareM ShareR").split()


def ledger(src, name, fields):
    data = {}
    for r in read(src/f"{name}.csv", KEY+fields):
        key = tuple(int(r[k]) for k in KEY)
        check(key in STRIKES and key not in data, "duplicate or unexpected strike")
        data[key] = numbers(r, fields)
    check(data.keys() == STRIKES, "missing strike")
    return data


def mechanics(src):
    rows = ledger(src, "mechanics", PHYSICAL)
    for (c,h,v), r in rows.items():
        n, end, m, speed, impulse = (r[k] for k in PHYSICAL[:5])
        base = rows[0,h,v]
        check(m == base["Mass"] > 0 and speed == base["Speed"] > 0 and
              0 < n < end <= 48000 and n.is_integer() and end.is_integer(), "fixed launch")
        check(0 < impulse < 2*m*speed and r["Coast"] < r["Departure"] < 0 and
              abs(speed-impulse/m-9.81*n/48000-r["Departure"]) < 1e-10 and
              abs(speed-impulse/m-9.81*end/48000-r["Coast"]) < 1e-10 and
              0 <= r["Momentum"] < 1e-11 and 0 <= r["ForceError"] < 1e-8, "momentum")
        check(abs(.5*m*speed**2-r["Input"]) < 1e-11 and abs(.5*m*r["Coast"]**2-r["Rebound"]) < 1e-11 and
              r["Potential"] <= -m*9.81*.0012 and r["Felt"] >= 0 and r["Work"] > 0 and
              abs(r["Kernel"]/r["Work"]-1) < 1e-9 and 0 <= r["Residual"] < 1e-10 and
              abs(r["Input"]-r["Rebound"]-r["Potential"]-r["Felt"]-r["Work"]) < 1e-10, "energy")
        first, shares = [[r[p+k] for k in "LMR"] for p in ("First", "Share")]
        check(min(first) == 0 and max(first) < n and min(shares) > 0 and
              abs(sum(shares)-1) < 1e-10 and r["Peak"] >= impulse*48000/n, "contact")
    return rows


def curves(src, rows):
    data = {}
    prior = {(int(r["Held"]),int(r["Frame"])):float(r["HammerDB"])
             for r in read(ROOT/"c6-response-study/levels.csv", LEVELS) if r["View"] == "stereo"}
    for r in read(src/"curve.csv", KEY+["Frame","ErrorDB"]):
        c,h,v,j = k = tuple(int(r[f]) for f in KEY+["Frame"])
        val = float(r["ErrorDB"])
        check(k not in data and math.isfinite(val), "invalid frame")
        if c == 0 and h == v and j >= 5:
            check(abs(val-prior[h,j]) < 1e-8, "control drift")
        data[k] = val
    check(set(data) == set(product(CASES,DYNAMICS,DYNAMICS,range(22))), "frame coverage")
    trace = {}
    for r in read(src/"time.csv", ["Case",*TRACE]):
        c,j = k = int(r["Case"]),int(r["Frame"])
        row = numbers(r, TRACE[1:])
        check(k not in trace and abs(row["VsPower"]-data[c,32,32,j]) < 1e-8 and
              row["Interference"] <= 10*math.log10(3)+1e-8, "wire trace")
        level = row["SeparateDB"]+row["Interference"]-rows[c,32,32]["Level"]
        check(abs(level-row["LevelDB"]) < 1e-8, "wire decomposition")
        trace[k] = row
    check(set(trace) == set(product(CASES,range(22))), "missing trace")
    return data


def rms(values):
    return math.sqrt(fmean(v*v for v in values))


def objective(rows, mode, c, h):
    return rms(rows[c,h,v]["Tail"] for v in DYNAMICS if (v == h) == (mode == 2))


def selection(src, rows):
    prior, ids = unison.selection(ROOT/"unison-study")
    chosen = {(0,h):ids[0,h] for h in DYNAMICS}
    points = {i:prior[i] for i in chosen.values()}
    for i,r in enumerate(read(src/"search.csv",SEARCH),3):
        c,h,j,tried,passed,improved = (int(r[k]) for k in SEARCH[:6])
        check(c in (1,2) and h in DYNAMICS and j in range(10) and
              i == 3+30*(c-1)+3*j+DYNAMICS.index(h) and 0 <= improved <= passed <= tried <= 4096,
              "search order or count")
        p = points[i] = numbers(r,SEARCH[6:])
        check(0 <= p["Peak"] <= 2.85 and abs(p["Rise"]-points[chosen[0,h]]["Rise"]) <= 1.5 and
              0 <= p["Objective"] <= objective(rows,c,0,h)+1e-7, "feasibility")
        if (c,h) not in chosen or p["Objective"] < points[chosen[c,h]]["Objective"]:
            chosen[c,h] = i
    check(len(points) == 63, "incomplete search")
    for (c,h),i in chosen.items():
        if c:
            check(abs(points[i]["Objective"]-objective(rows,c,c,h)) < 1e-7, "selection objective")
            points[i]["Train"] = fmean(rows[c,h,v]["Score"] for v in DYNAMICS if h != v)
    return points, chosen


def report(src):
    mechanics(src)
    rows = ledger(src,"measure",METRICS)
    frames = curves(src,rows)
    points, chosen = selection(src,rows)
    scores = unison.scores(src,points,chosen)
    steps = list(unison.touch(src,points,chosen,CASES))
    summary = []
    for (c,h,v), r in sorted(rows.items()):
        base = rows[0,h,v]
        delta = r["Level"]-base["Level"]
        curve = [frames[c,h,v,j] for j in range(5,22)]
        check(abs(r["Score"]-scores[c,h,v]["Score"]) < 1e-8 and abs(r["Tail"]-rms(curve)) < 1e-8
              and min(r["AttackBoth"],r["Upper"]) >= 0 and r["Upper"] <= r["Score"]+1e-8,
              "score or tail")
        if c == 1 or h == v:
            check(abs(delta) <= 1+1e-8, "level guard")
        if c and (h == v) == (c == 2):
            check(all(r[f] <= base[f]+.00500001 for f in METRICS[1:4]), "spectral guard")
        if h == v:
            summary.append([c,h,chosen[c,h],r["Tail"],curve[4],min(curve),curve.index(min(curve))+5,
                            delta,r["AttackBoth"],r["Upper"],r["Score"]])
    files = {f:(src/f"{f}.csv").read_bytes() for f in "mechanics measure scores curve time search touch".split()}
    files["summary"] = encode("Case Held Id TailDB At427DB MinDB Frame LevelChangeDB AttackBoth Upper Score".split(),
                              summary)
    files["steps"] = encode("Case Held Gap Channel Region Count Peak From Over3 Rise".split(),steps)
    return files


if __name__ == "__main__":
    archive_cli(__doc__,report)
