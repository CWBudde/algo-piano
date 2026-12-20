"""Audit the C6 spacing study from measurements alone."""
import math
from statistics import fmean

import unison_report as base
from launch_report import read
from mobility_report import DYNAMICS, check, encode

CASES = range(3)
POLES = "Held Source Partial StartMS EndMS Hz1 Hz2 Hz3 Loss1 Loss2 Loss3 Relative".split()
TRIAL = "Id Held Round Center Cents Skew Train Peak Rise".split()


def poles(src, simulation=False):
    expected = set()
    for h in DYNAMICS:
        if simulation:
            expected.update((h, str(c), 1, 40, 980) for c in CASES)
        else:
            labels = ["left", "right", "mid", *(str(v) for v in DYNAMICS if v != h)]
            expected.update((h, s, 1, 40, 980) for s in labels)
            expected.update((h, "stereo", j, 40, 980) for j in (1, 2, 3))
            expected.update([(h, "mid", 1, 100, 980), (h, "mid", 1, 40, 800)])
    result = {}
    for r in read(src/("simulation.csv" if simulation else "source.csv"), POLES):
        tag = (int(r["Held"]), r["Source"], *(int(r[k]) for k in POLES[2:5]))
        a, b, c, u, v, w, err = (float(r[k]) for k in POLES[5:])
        check(tag in expected and 1040*tag[2] < a < b < c < 1070*tag[2]
              and all(.1 <= x <= 20 for x in (u, v, w)) and 0 <= err <= 1, "pole set")
        expected.remove(tag)
        result[tag] = a, b, c
    check(not expected, "missing pole estimates")
    return result


def feasible(p, ref):
    return p["Peak"] <= 2.85 and abs(p["Rise"]-ref["Rise"]) <= 1.5


def grid(n, best):
    if n == 0:
        return [(i/10, j/25) for i in range(1, 41) for j in range(-8, 9)]
    c, r = best["Cents"], best["Skew"]/best["Cents"]
    values = [(c+.1*4**-n*i, r+.04*4**-n*j)
              for i in range(-3, 4) for j in range(-3, 4) if i or j]
    return [(x, y) for x, y in values if .1 <= x <= 4 and abs(y) <= .32]


def selection(src):
    source = poles(src)
    points, chosen = {}, {}
    for r in read(src/"selection.csv", TRIAL):
        i, h, n = (int(r[k]) for k in TRIAL[:3])
        p = {k: float(r[k]) for k in TRIAL[3:]}
        check(i == len(points) and h in DYNAMICS and n in range(-2, 4)
              and 0 <= p["Train"] < 100 and 0 <= p["Peak"] < 100 and math.isfinite(p["Rise"])
              and .1 <= p["Cents"] <= 4 and abs(p["Skew"]) <= .32*p["Cents"]
              and 1040 < p["Center"] < 1060, "spacing trial")
        points[i] = dict(p, Held=h, Round=n)
    for h in DYNAMICS:
        group = [i for i, p in points.items() if p["Held"] == h]
        check([points[i]["Round"] for i in group if points[i]["Round"] < 0] == [-2, -1],
              "missing or duplicate reference")
        control, measured = group[:2]
        ref, m = points[control], points[measured]
        check([points[i]["Round"] for i in group[:2]] == [-2, -1] and feasible(ref, ref)
              and all(points[i]["Center"] == ref["Center"] for i in group), "reference")
        a, b, c = source[h, "mid", 1, 40, 980]
        check(abs(600*math.log2(c/a)-m["Cents"]) < 1e-9 and
              abs(200*math.log2(c*a/b**2)-m["Skew"]) < 1e-9, "wrong measured spacing")
        best = control
        for n in range(-1, 4):
            ids = [i for i in group if points[i]["Round"] == n]
            if n >= 0:
                for i, (x, y) in zip(ids, grid(n, points[best]), strict=True):
                    check(abs(points[i]["Cents"]-x) < 1e-12 and
                          abs(points[i]["Skew"]-x*y) < 1e-12, "grid mismatch")
            best = min([best]+[i for i in ids if feasible(points[i], ref)], key=lambda i: points[i]["Train"])
        chosen[0,h], chosen[1,h], chosen[2,h] = control, measured, best
    return points, chosen


def curve(history, i):
    levels = [history[i,j]["VsPower"] for j in range(22)]
    return [levels[9], history[i,9]["Interference"], min(levels), levels.index(min(levels)),
            math.sqrt(fmean(x*x for x in levels))]


def report(src):
    points, chosen = selection(src)
    data = base.scores(src, points, chosen)
    history, replay = base.traces(src, points, chosen, data, CASES)
    steps = list(base.touch(src, points, chosen, CASES))
    simulation = poles(src, True)
    rows, spans = [], []
    for c in CASES:
        held = [data[c,h,h]["Score"] for h in DYNAMICS]
        train = fmean(data[c,h,v]["Score"] for h in DYNAMICS for v in DYNAMICS if v != h)
        probes = [s for s in steps if s[0] == c]
        rows.append([c, train, fmean(held), *held, *curve(history, c),
                     *(max(s[6] for s in probes if s[4] == region) for region in ("quiet", "full")),
                     sum(s[8] for s in probes)])
        for h in DYNAMICS:
            i = chosen[c,h]
            p = points[i]
            w, s = p["Cents"], p["Skew"]
            lo, mid, hi = [p["Center"]*2**(x/1200) for x in (s-w, -2*s, s+w)]
            a, b, d = simulation[h,str(c),1,40,980]
            spans.append([c,h,i,int(feasible(p,points[chosen[0,h]])),lo,mid,hi,hi-lo,d-a,b-a,d-b])
    scan = [[i, int(feasible(p, points[chosen[0,32]])), p["Train"], replay[i,0]["Soft"], *curve(replay, i)]
            for i,p in points.items() if p["Held"] == 32]
    files = {f: (src/f"{f}.csv").read_bytes() for f in [*base.RAW, "source", "simulation"]}
    fields = "H1DB Interference Minimum Frame RMSDB"
    files["summary"] = encode(f"Case Train Held Soft Medium Loud {fields} Quiet Full Over3".split(), rows)
    files["scan"] = encode(f"Id Pass Train Soft {fields}".split(), scan)
    files["spans"] = encode("Case Held Id Pass Low Middle High WiresHz OutputHz Gap1 Gap2".split(), spans)
    files["steps"] = encode("Case Held Gap Channel Region Count Peak From Over3 Rise".split(), steps)
    return files


if __name__ == "__main__":
    base.archive_cli(__doc__, report)
