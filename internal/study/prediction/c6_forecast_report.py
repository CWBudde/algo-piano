"""Audit C6 prefix forecasts and whole-strike projections from measured energies."""
import math
from itertools import product
from statistics import fmean

from launch_report import read
from mobility_report import DYNAMICS, check, encode
from unison_report import ROOT, TRACE, archive_cli

BASIS = ("recording", "control")
CHANNELS = ("mid", "left", "right")
VIEWS = ("mid", "stereo")
REGIONS = ("prefix", "crossing", "tail")
ENERGY = "Held Basis Channel Segment Target Forecast Whole Difference Floor Excess".split()
LEVELS = "Held Basis View Frame RecordedDB ForecastDB WholeDB".split()


def equal(x, y):
    return math.isclose(x, y, rel_tol=1e-10, abs_tol=1e-10)


def energies(src):
    rows = {}
    for r in read(src/"energy.csv", ENERGY):
        key = int(r["Held"]), r["Basis"], r["Channel"], r["Segment"]
        values = {k: float(r[k]) for k in ENERGY[4:]}
        check(key not in rows and all(math.isfinite(x) and x >= 0 for x in values.values())
              and values["Target"] > 0, "invalid energy")
        rows[key] = values
    check(set(rows) == set(product(DYNAMICS, BASIS, CHANNELS, REGIONS)), "missing energy segment")
    for h, basis, channel in product(DYNAMICS, BASIS, CHANNELS):
        parts = [rows[h,basis,channel,s] for s in REGIONS]
        for s, p in zip(REGIONS, parts):
            check(p["Target"] == rows[h,"recording",channel,s]["Target"], "target changed")
            if s != "tail":
                check(p["Floor"] == p["Excess"] == 0, "tail boundary")
        a, _, b = parts
        total = {k: sum(p[k] for p in parts) for k in ENERGY[4:]}
        # Orthogonality of the least-squares residual to every fitted
        # component gives a separate identity for each observation range.
        check(equal(total["Target"], 1) and equal(a["Whole"], a["Forecast"]+a["Difference"])
              and a["Forecast"] <= a["Target"], "prefix projection")
        check(equal(total["Forecast"], total["Whole"]+total["Difference"])
              and total["Whole"] <= 1, "full projection")
        check(equal(b["Forecast"], b["Floor"]+b["Excess"])
              and b["Floor"] <= min(b["Target"], b["Whole"]), "tail projection")
        yield [h, basis, channel, math.sqrt(a["Forecast"]/a["Target"]),
               math.sqrt(total["Whole"]), math.sqrt(b["Forecast"]/b["Target"]),
               math.sqrt(b["Whole"]/b["Target"]), math.sqrt(b["Floor"]/b["Target"]),
               100*b["Floor"]/b["Target"], 100*b["Excess"]/b["Forecast"]]


def levels(src):
    fixed = {int(r["Frame"]): r for r in read(ROOT/"spacing-study/time.csv", ["Case", *TRACE])
             if r["Case"] == "0"}
    rows = {}
    for r in read(src/"levels.csv", LEVELS):
        h, basis, view, j = int(r["Held"]), r["Basis"], r["View"], int(r["Frame"])
        key = h, basis, view, j
        vals = [float(r[k]) for k in LEVELS[4:]]
        check(key not in rows and all(math.isfinite(v) for v in vals), "invalid level")
        check(j in range(5, 22) and j*2048 >= 9600, "overlapping window")
        if h == 32:
            diff = fixed[j]["VsMono" if view == "mid" else "VsPower"]
            check(equal(vals[0], float(fixed[j]["LevelDB"])-float(diff)), "soft source changed")
        rows[key] = vals
    check(set(rows) == set(product(DYNAMICS, BASIS, VIEWS, range(5, 22))), "missing levels")
    for h, basis, view in product(DYNAMICS, BASIS, VIEWS):
        values = [rows[h,basis,view,j] for j in range(5, 22)]
        check(all(val[0] == rows[h,"recording",view,j][0] for j,val in enumerate(values, 5)),
              "different recorded levels")
        for label, column in (("forecast", 1), ("whole", 2)):
            errors = [v[column] for v in values]
            worst = max(range(len(errors)), key=lambda i: abs(errors[i]))
            yield [h, basis, view, label, math.sqrt(fmean(v*v for v in errors)),
                   errors[1], errors[4], errors[13], errors[worst], worst+5]


def report(src):
    files = {f: (src/f"{f}.csv").read_bytes() for f in ("energy", "levels")}
    files["projection"] = encode(
        "Held Basis Channel Prefix WholeAll ForecastTail WholeTail FloorTail OutsidePct ExcessPct".split(),
        energies(src))
    files["envelope"] = encode(
        "Held Basis View Fit RMSDB At299DB At427DB At811DB WorstDB WorstFrame".split(), levels(src))
    return files


if __name__ == "__main__":
    archive_cli(__doc__, report)

