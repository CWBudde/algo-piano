"""Audit optimal excitation of the C6 contact ports with fixed mechanics."""
import math
from itertools import product
from statistics import fmean

import c6_forecast_report as forecast
from launch_report import read
from mobility_report import DYNAMICS, check, encode
from unison_report import ROOT, TRACE, archive_cli

CHECKS = ("Held Keys Modes Samples Impulse Residual Direct Replay Input HammerWork FitWork "
          "WorkError StopImpulse Speed").split()
ERRORS = "Held Channel Region Input Whole Tail Lower Support Push Pull Norm Replay".split()
LEVELS = "Held View Frame RecordedDB HammerDB PushDB SignedDB".split()
CURVE = "Held Frame ErrorDB RMSDB Score AttackDB PeakShare Sum Replay".split()
INPUTS = ("hammer", "push", "signed")
REGIONS = ("whole", "tail")
BASIS = ROOT/"c6-forecast-study"


def numbers(row, fields):
    values = {k: float(row[k]) for k in fields}
    check(all(math.isfinite(x) for x in values.values()), "invalid measurement")
    return values


def bounds(src):
    data = {}
    for r in read(src/"errors.csv", ERRORS):
        key = int(r["Held"]), r["Channel"], r["Region"], r["Input"]
        p = numbers(r, ERRORS[4:])
        check(key not in data and min(p.values()) >= 0 and p["Replay"] < 1e-8, "response")
        check(p["Norm"] <= min(1, p["Push"]+p["Pull"])+1e-9, "norm")
        if key[3] != "signed":
            check(p["Pull"] == 0 and p["Push"] <= 1+1e-9, "push budget")
        if key[3] == "hammer":
            check(forecast.equal(p["Push"], 1), "reference impulse")
        else:
            score = p[r["Region"].title()]
            check(abs(score-p["Lower"]) < 1e-8 and score <= 1+1e-8, "projection certificate")
        data[key] = p
    check(set(data) == set(product(DYNAMICS, forecast.CHANNELS, REGIONS, INPUTS)), "missing fits")
    prior = {(r[0], r[1], r[2]): r[8] for r in forecast.energies(BASIS)}
    for h, ch in product(DYNAMICS, forecast.CHANNELS):
        for region in REGIONS:
            alt = "whole" if region == "tail" else "tail"
            field = region.title()
            scores = [data[h,ch,region,k][field] for k in INPUTS]
            check(scores[2] <= scores[1]+1e-8 and scores[1] <= scores[0]+1e-8, "nested fits")
            for k, score in zip(INPUTS, scores):
                check(score <= data[h,ch,alt,k][field]+1e-8, "wrong segment")
        fits = [data[h,ch,"tail",k] for k in INPUTS[1:]]
        yield [h, ch, prior[h,"recording",ch], prior[h,"control",ch],
               *(100*p["Tail"]**2 for p in fits),
               *(100*max(0, p["Lower"]-p["Support"])**2 for p in fits)]


def levels(src):
    ref = {(int(r["Held"]),r["View"],int(r["Frame"])): float(r["RecordedDB"])
           for r in read(BASIS/"levels.csv", forecast.LEVELS) if r["Basis"] == "recording"}
    soft = {int(r["Frame"]): r for r in read(ROOT/"spacing-study/time.csv", ["Case", *TRACE])
            if r["Case"] == "0"}
    rows = {}
    for r in read(src/"levels.csv", LEVELS):
        h, view, j = key = int(r["Held"]), r["View"], int(r["Frame"])
        p = numbers(r, LEVELS[3:])
        check(key not in rows and key in ref and forecast.equal(ref[key], p["RecordedDB"]), "source")
        if h == 32:
            field = "VsMono" if view == "mid" else "VsPower"
            check(forecast.equal(p["HammerDB"], float(soft[j][field])), "hammer drift")
        rows[key] = p
    check(rows.keys() == ref.keys(), "missing frame")
    curve = {}
    for r in read(src/"curve.csv", CURVE):
        key = int(r["Held"]), int(r["Frame"])
        p = numbers(r, CURVE[2:])
        check(key not in curve and p["Replay"] < 1e-8 and p["Replay"] >= 0 and
              forecast.equal(p["Sum"], 1) and 0 < p["PeakShare"] <= 1 and p["Score"] >= 0, "curve")
        curve[key] = p
    check(set(curve) == set(product(DYNAMICS, range(5,22))), "missing curve")
    summary = []
    for h, view in product(DYNAMICS, forecast.VIEWS):
        for k in INPUTS + (("level",) if view == "stereo" else ()):
            vals = [curve[h,j]["ErrorDB"] if k == "level" else rows[h,view,j][k.title()+"DB"]
                    for j in range(5,22)]
            rms = math.sqrt(fmean(v*v for v in vals))
            if k == "hammer":
                direct = rms
            if k == "level":
                check(rms <= direct+1e-8 and forecast.equal(rms,curve[h,5]["RMSDB"]), "level objective")
                check(all(curve[h,j][f] == curve[h,5][f] for f in CURVE[3:] for j in range(5,22)),
                      "inconsistent fit")
            summary.append([h, view, k, rms, vals[1], vals[4], vals[13], min(vals), vals.index(min(vals))+5])
    return curve, summary


def work(src, curve):
    found = set()
    for r in read(src/"checks.csv", CHECKS):
        h = int(r["Held"])
        p = numbers(r, CHECKS[1:])
        check(h not in found and h in DYNAMICS and p["Keys"] == 24 and p["Modes"] == 104
              and 1 <= int(r["Samples"]) <= 1152, "wrong panel")
        found.add(h)
        check(min(p.values()) >= 0 and p["Residual"] < 1e-10 and p["WorkError"] < 1e-10
              and max(p["Direct"],p["Replay"]) < 1e-8, "mechanical audit")
        v, impulse, energy = p["Speed"], p["Impulse"], p["FitWork"]
        check(min(v,impulse,energy,p["Input"]) > 0, "invalid strike")
        mass = 2*p["Input"]/v**2
        stop = mass*(v-9.81*p["Samples"]/48000)
        cap = v*impulse-impulse**2/(2*mass)
        check(0 < p["HammerWork"] <= cap and forecast.equal(stop,p["StopImpulse"])
              and 0 < stop < impulse, "hammer budget")
        attack = curve[h,5]["AttackDB"]
        yield [h, p["Samples"]/48, p["HammerWork"], energy, cap, energy/cap, attack,
               10**(-attack/20), stop/impulse, v*impulse/(energy+impulse**2/(2*mass)), curve[h,5]["Score"]]
    check(found == set(DYNAMICS), "missing strike")


def report(src):
    curve, summary = levels(src)
    files = {f: (src/f"{f}.csv").read_bytes() for f in ("errors", "checks", "levels", "curve")}
    files["envelope"] = encode("Held View Input RMSDB At299DB At427DB At811DB MinimumDB Frame".split(), summary)
    files["bounds"] = encode(
        "Held Channel RecordedPct SimulatedPct PushPct SignedPct DoublePushLowerPct DoubleSignedLowerPct".split(),
        bounds(src))
    files["work"] = encode(
        "Held DurationMS HammerJ FitJ LimitJ Ratio AttackDB MatchScale StopScale MaxScale Score".split(),
        work(src,curve))
    return files


if __name__ == "__main__":
    archive_cli(__doc__, report)
