"""Audit independent Steinway force radiation, treble spacing and bass inertia trials."""
import argparse
import csv
from itertools import product
from math import isclose, isfinite
from pathlib import Path
from statistics import mean

from contact_geometry import models, panel, reduce_stream, root, strikes_d7, vel

bass = (28, 33, 39, 40, 43)
treble = (81, 88, 98)
attacks = ["joint"] + [f"attack{i}" for i in range(-12, 1)]
ratios = ["joint"] + [f"ratio{i:+}" for i in range(-12, 13, 2) if i]


def extra(p, src, pred, f, err):
    import numpy as np
    if p["Key"] not in treble:
        return
    band = abs(f-p["Hz"]) <= 60
    low = f < .8*p["Hz"]
    p["attackPowerError"] = err[:2].mean()
    a, b = (np.linalg.norm(x[:10, band], axis=1) for x in (src, pred))
    a, b = (x/np.linalg.norm(x[:2]) for x in (a, b))
    p["beatError"] = np.linalg.norm(a-b)/np.linalg.norm(a)
    for name, x in (("src", src), ("pred", pred)):
        energy = (x[:2, low]**2).sum(axis=0)
        p[name+"PeakLow"] = f[low][energy.argmax()]
    p["lowError"] = np.linalg.norm(src[:2, low]-pred[:2, low])/np.linalg.norm(src[:2, low])


def spacings(ref):
    return ["joint"] + [f"spacing{i:03}" for i in range(0, 301, 5) if i/100 != ref["Cents"]]


def check(rows):
    d = {}
    for p in rows:
        key = int(p["Key"]), int(p["Velocity"]), p["Stage"], p["Solver"]
        assert key not in d
        r = {k: float(x) for k, x in p.items() if k not in ("Stage", "Solver") and x != ""}
        assert all(map(isfinite, r.values()))
        assert r["Impulse"] > 0 and abs(r["Impulse"]-r["Mass"]*(r["Launch"]-r["Exit"])) < 1e-10
        d[key] = r
    with (root / "contact-geometry.csv").open() as f:
        archived = {(int(p["Key"]), int(p["Velocity"]), p["Solver"]): p
                    for p in csv.DictReader(f) if p["Stage"] == "joint"}
    expected = set()
    for k, v, solver in product(panel, vel, models):
        ref = d[k, v, "joint", solver]
        for field, value in archived[k, v, solver].items():
            if field not in ("Stage", "Solver") and value:
                assert isclose(ref[field], float(value), rel_tol=1e-12, abs_tol=1e-14), (k, v, solver, field)
        stages = ["joint"]
        if k in treble:
            assert ref["Wires"] >= 2
            stages = attacks + spacings(ref)[1:]
        if k in bass:
            stages = ratios
        for s in stages:
            expected.add((k, v, s, solver))
            x = d[k, v, s, solver]
            for field in ("Train", "TrainBeat", "TrainAttack", "Cents", "Mass", "Mobility", "MassExponentDelta"):
                assert x[field] == d[k, v, s, "modal"][field]
            for field in ("Hz", "Wires", "StringMass", "Strength", "Base", "Slope", "Stiffness",
                          "Stretch", "Loss", "Memory", "Position", "Launch", "Width", "Steps"):
                assert x[field] == ref[field]
            delta = int(s[5:])/100 if s.startswith("ratio") else 0
            assert x["MassExponentDelta"] == delta
            assert isclose(x["Mass"]/ref["Mass"], (260/x["Hz"])**delta, rel_tol=1e-12)
            assert x["Cents"] == (int(s[7:])/100 if s.startswith("spacing") else ref["Cents"])
            assert x["Mobility"] == (2**int(s[6:]) if s.startswith("attack") else 0)
            if s.startswith("attack"):
                for field in ("Impulse", "Exit", "ActiveMS", "Peak", "MaxMotion", "MaxVelocity"):
                    assert x[field] == ref[field]
    assert set(d) == expected
    return d


def select(d):
    # Only training costs and reference pitch spacing enter the choices.
    picks = {}
    for v in vel:
        for keys, stages, field, trial in ((treble, attacks, "TrainAttack", "attack"),
                                            (bass, ratios, "Train", "ratio")):
            best = min(stages, key=lambda s: mean(d[k, v, s, "modal"][field] for k in keys))
            for k in keys:
                picks[trial, k, v] = best
        for k in treble:
            stages = spacings(d[k, v, "joint", "modal"])
            picks["spacing", k, v] = min(stages, key=lambda s: d[k, v, s, "modal"]["TrainBeat"])
    return picks


def report(d):
    picks = select(d)
    print(len(d), "predictions. Values are reference, selected, relative change in percent.")
    for trial, keys, fields in [
            ("attack", treble, ("TrainAttack", "attackPowerError", "attack", "lowError")),
            ("spacing", treble, ("TrainBeat", "beatError", "bandError", "early", "middle", "late")),
            ("ratio", bass, ("Train", "attack", "sustain"))]:
        def avg(group, field, selected, solvers=models):
            return mean(d[k, v, picks[trial, k, v] if selected else "joint", m][field]
                        for k, v in group for m in solvers)

        def pair(group, field, solvers=models):
            a, b = (avg(group, field, selected, solvers) for selected in (False, True))
            return f"{a:.6f} {b:.6f} {100*(b/a-1):+.3f}%"

        print(trial, "choices", [(v, [picks[trial, k, v] for k in keys]) for v in vel])
        for vs in (vel, *((v,) for v in vel)):
            group = list(product(keys, vs))
            print(trial, vs, "score", pair(group, "score"), "improved",
                  sum(avg([t], "score", True) < avg([t], "score", False) for t in group), "/", len(group))
            for field in (*fields, "pooled"):
                print(field, pair(group, field))
            if vs == vel:
                for m in models:
                    print(m, pair(group, "score", [m]))
                for k in keys:
                    print(k, pair(list(product([k], vel)), "score"))
        if keys == treble:
            print("D7 pp changes")
            for field in ("score", "early", "middle", "late", "pooled", "lowError", "beatError"):
                print(field, pair([(98, 32)], field))
            fields = ("Cents", "Mobility", "srcLow", "predLow", "srcPeakLow", "predPeakLow",
                      "srcRise", "predRise", "beatError", "attackPowerError", "score")
            print("key dynamic trial solver", *fields)
            for k, v in product(keys, vel):
                for s in dict.fromkeys(("joint", picks[trial, k, v])):
                    for m in models:
                        print(k, v, s, m, *(round(d[k, v, s, m][field], 6) for field in fields))
        else:
            for s in ratios:
                print(s, "training, held changes by dynamic (%)", *(
                    round(100*(mean(d[k, v, s, m][field] for k in keys for m in models) /
                               avg(list(product(keys, [v])), field, False)-1), 3)
                    for field in ("Train", "score") for v in vel))


def d7_peaks(directory):
    """Check whether nearby recorded peaks support the fitted spacing."""
    import numpy as np
    for layer, x, start in strikes_d7(directory):
        for milliseconds in (400, 600, 800):
            n = milliseconds*48
            buf = x[start:start+n]*np.hanning(n)[:, None]
            p = abs(np.fft.rfft(buf, n=480000, axis=0))**2
            f = np.arange(len(p))/10
            for name, power in (("L", p[:, 0]), ("R", p[:, 1]), ("both", p.sum(axis=1))):
                pk = np.flatnonzero((power[1:-1] > power[:-2]) & (power[1:-1] >= power[2:]))+1
                pk = pk[abs(f[pk]-2370) <= 35]
                pk = pk[np.argsort(-power[pk])][:3]
                print(layer, milliseconds, name, np.round(f[pk], 2),
                      np.round(10*np.log10(power[pk]/power[pk[0]]), 2))


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--work", type=Path, help="directory with two runs, writes mechanisms.csv")
    parser.add_argument("--iowa", type=Path, help="check the D7 peak frequencies in both microphones")
    args = parser.parse_args()
    if args.iowa:
        d7_peaks(args.iowa)
    path = args.work / "mechanisms.csv" if args.work else root / "contact-mechanisms.csv"
    if args.work:
        rows = list(reduce_stream(args.work, extra))
        check(rows)
        with path.open("x") as f:
            writer = csv.DictWriter(f, fieldnames=list(dict.fromkeys(k for p in rows for k in p)), lineterminator="\n")
            writer.writeheader()
            writer.writerows(sorted(rows, key=lambda p: (p["Key"], p["Velocity"], p["Stage"], p["Solver"])))
    with path.open() as f:
        report(check(csv.DictReader(f)))
