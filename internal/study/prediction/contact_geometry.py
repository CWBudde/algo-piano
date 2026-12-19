"""Audit the joint Steinway reference and one-factor geometry sensitivities."""
import argparse
import csv
from itertools import product
import json
from math import isfinite
from pathlib import Path
from statistics import mean

from contact_experiments import control, joint, read, root
from contact_validation import fresh
from restrike_summary import keys, models, vel

panel = tuple(sorted(keys + fresh))
changes = ("joint",) + tuple(x+s for x in ("hammer", "string", "felt", "position", "width", "stretch")
                              for s in ("-", "+"))


def reduce_stream(work, extra=None):
    import numpy as np
    # Match the archived normalized magnitude metric and also pool energy
    # across time to check how much near-silent frames affect the result.
    frequency = np.arange(1024)*48000/4096
    for name, selected, log in (("original", keys, "contact-joint"), ("fresh", fresh, "contact-fresh-joint")):
        scores, fits, _, boards = read(root / (log + ".log.txt"), (control, joint), selected)
        lines = (work / (name + ".log")).read_text().splitlines()
        assert lines[0] == (root / "contact-refit.log.txt").read_text().splitlines()[0]
        assert sorted(lines[1:]) == sorted(f"{v} {b}" for v, b in boards.items())
        sources = {}
        with (work / (name + ".jsonl")).open() as f:
            for line in f:
                p = json.loads(line)
                k, v, stage, solver = (p[x] for x in ("Key", "Velocity", "Stage", "Solver"))
                assert k in selected and p.pop("Signal") is None
                mono, power, y = (p.pop(x) for x in ("Mono", "Power", "Prediction"))
                if mono is not None:
                    assert (k, v) not in sources
                    sources[k, v] = np.array([mono, power])
                ref = sources[k, v]
                y = np.array(y)
                assert ref.shape == (2, 22, 1024) and y.shape == (22, 1024)
                # Dimensions are microphone view, frame and frequency.
                square = (ref-y)**2
                energy = (ref**2).sum(axis=2)
                err = np.sqrt(square.sum(axis=2)/np.maximum(1, energy))
                p.update(mono=err[0].mean(), power=err[1].mean(), attack=err[0, :2].mean(),
                         sustain=err[0, 5:].mean(), score=err.mean(), early=err[:, :5].mean(),
                         middle=err[:, 5:10].mean(), late=err[:, 10:].mean(), tail=err[:, 14:].mean(),
                         pooled=np.sqrt(square.sum(axis=(1, 2))/energy.sum(axis=1)).mean())
                if stage == "joint":
                    expected = scores[joint, k, v, solver]
                    for i, field in enumerate(("score", "mono", "power", "attack", "sustain")):
                        assert abs(p[field]-expected[i]) < 5.01e-10, (k, v, solver, field, p[field], expected[i])
                    assert abs(p["Train"]-fits[joint, k, v][-1]) < 5.01e-11
                # Fractions of early power, each view normalized separately.
                # A guard around H1 keeps these diagnostics for treble only.
                if k >= 81:
                    low = frequency < .8*p["Hz"]
                    band = abs(frequency-p["Hz"]) <= 60
                    for label, x in (("src", ref[1]), ("pred", y)):
                        e = x**2
                        p[label+"Low"] = e[:2, low].sum()/e[:2].sum()
                        p[label+"H1"] = e[:2, band].sum()/e[:2].sum()
                        fundamental = e[:, band].sum(axis=1)
                        p[label+"Rise"] = 10*np.log10(fundamental[7]/fundamental[4])
                        p[label+"Drop"] = 10*np.log10(fundamental[5:10].mean()/fundamental[:2].mean())
                    # Independent H1 normalization removes the share lost to
                    # the low transient. It preserves decay and beating.
                    a, b = ref[1, :10][:, band], y[:10, band]
                    a, b = (x/np.linalg.norm(x[:2]) for x in (a, b))
                    p["bandError"] = np.linalg.norm(a-b)/np.linalg.norm(a)
                    p["lowResidual"] = square[1, :2, low].sum()/square[1, :2].sum()
                    p["h1Residual"] = square[1, :2, band].sum()/square[1, :2].sum()
                if extra is not None:
                    extra(p, ref[1], y, frequency, err[1])
                yield p


def check(rows):
    data = {}
    for p in rows:
        k, v = int(p["Key"]), int(p["Velocity"])
        idx = (k, v, p["Stage"], p["Solver"])
        assert idx not in data
        x = {name: float(value) for name, value in p.items() if name not in ("Stage", "Solver") and value != ""}
        assert all(map(isfinite, x.values()))
        assert x["Impulse"] > 0 and abs(x["Impulse"]-x["Mass"]*(x["Launch"]-x["Exit"])) < 1e-10
        data[idx] = x
    assert set(data) == set(product(panel, vel, changes, models))
    return data


def report(d):
    def avg(stage, group, field="score"):
        return mean(d[k, v, stage, m][field] for k, v in group for m in models)

    groups = [list(product(panel, (v,))) for v in vel] + [[(98, 32)], [(k, 32) for k in panel if k != 98]]
    print("stage pp mf ff D7pp pp-without-D7 | relative changes (%) | pp training delta (%)")
    for s in changes:
        vals = [avg(s, g) for g in groups]
        print(s, *(round(x, 6) for x in vals), "|",
              *(round(100*(x/avg("joint", g)-1), 3) for x, g in zip(vals, groups)), "|",
              round(100*(avg(s, groups[0], "Train")/avg("joint", groups[0], "Train")-1), 3))
    fields = ("Hz", "Mass", "StringMass", "Position", "Stiffness", "Width", "ActiveMS", "Episodes",
              "score", "attack", "sustain", "early", "late", "pooled")
    print("key velocity", *fields)
    for k in panel:
        for v in vel if k == 98 else [32]:
            print(k, v, *(round(avg("joint", [(k, v)], f), 6) for f in fields))
    fields = ("srcLow", "predLow", "srcH1", "predH1", "srcDrop", "predDrop",
              "lowResidual", "h1Residual", "bandError")
    print("treble key velocity", *fields)
    for k, v in product((81, 88, 98), vel):
        print(k, v, *(round(avg("joint", [(k, v)], f), 5) for f in fields))
    for v, group in zip(vel, groups):
        best = {t: min(changes, key=lambda s: avg(s, [t], "Train")) for t in group}
        for field in ("Train", "score"):
            error = mean(avg(s, [t], field) for t, s in best.items())
            print("training selection", v, field, f"{100*(error/avg('joint', group, field)-1):+.2f}%")
        bass = [t for t in group if t[0] <= 43]
        for s in ("hammer-", "hammer+", "string-", "string+"):
            print("bass", v, s, f"{100*(avg(s, bass)/avg('joint', bass)-1):+.2f}%",
                  "improved", sum(avg(s, [t]) < avg("joint", [t]) for t in bass))
    print("soft D7 stage, train, early, middle, late, tail, pooled, source rise, predicted rise, H1 error")
    for s in changes:
        print(s, *(round(avg(s, [(98, 32)], f), 6) for f in
                   ("Train", "early", "middle", "late", "tail", "pooled", "srcRise", "predRise", "bandError")))
    a = d[98, 32, "joint", "modal"]
    assert a["Wires"] == 2 and a["Strength"] == 0
    delta = a["Hz"]*(2**(a["Cents"]/1200)-2**(-a["Cents"]/1200))
    print("D7 wire separation Hz", delta, "first cancellation ms", 500/delta)


def strikes_d7(directory):
    for layer in ("pp", "mf", "ff"):
        path = directory / f"Piano.{layer}.D7.aiff"
        x = treble_audio(path, filtered=True)
        yield layer, x, treble_start(x)


def treble_audio(path, *, filtered):
    import subprocess
    import numpy as np
    filters = ["-af", "highpass=f=155,highpass=f=155"] if filtered else []
    buf = subprocess.check_output([
        "ffmpeg", "-v", "error", "-threads", "1", "-filter_threads", "1", "-i", path, *filters,
        "-ar", "48000", "-ac", "2", "-f", "f32le", "-"])
    return np.frombuffer(buf, "<f4").astype(float).reshape(-1, 2)


def treble_start(x):
    import numpy as np
    # Reproduce the 2 ms mono onset detector and 8 ms pre-roll.
    blocks = x[:96000].mean(axis=1).reshape(-1, 96)
    e = np.mean(blocks**2, axis=1)
    active = e >= .23**2*e.max()
    onset = np.flatnonzero(active[2:] & active[1:-1] & active[:-2])[0]
    start = 96*max(0, onset-4)
    return start


def recording_d7(directory):
    """Check each microphone and the late floor independently of any fit."""
    import numpy as np

    for layer, x, start in strikes_d7(directory):
        def frames(offset):
            window = np.hanning(4096)[:, None]
            return np.array([abs(np.fft.rfft(x[i:i+4096]*window, axis=0))[:1024]**2
                             for i in range(offset, offset+2048*22, 2048)])

        f = np.arange(1024)*48000/4096
        power = frames(start)
        floor = frames(120000).sum(axis=(1, 2)).mean()
        above = 10*np.log10(power.sum(axis=(1, 2))/floor)
        attack = power[:2].sum(axis=0)
        low = attack[f < 1880].sum(axis=0)
        print(layer, "crop ms", start/48, "peak bin Hz", f[attack.sum(axis=1).argmax()],
              "below 1880 Hz L/R/pooled", *np.round(low/attack.sum(axis=0), 5),
              round(float(low.sum()/attack.sum()), 5))
        print("frame dB above 2.5 s tail", np.round(above, 1))
        print("H1 fraction", np.round(power[:, abs(f-2370) <= 60].sum(axis=(1, 2))/power.sum(axis=(1, 2)), 3))


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--work", type=Path, help="reduce two JSONL runs and write geometry.csv in this directory")
    parser.add_argument("--iowa", type=Path, help="check the original D7 AIFF files")
    args = parser.parse_args()
    if args.iowa:
        recording_d7(args.iowa)
    if args.work:
        rows = list(reduce_stream(args.work))
        check(rows)
        with (args.work / "geometry.csv").open("x") as f:
            out = csv.DictWriter(f, fieldnames=list(dict.fromkeys(k for p in rows for k in p)), lineterminator="\n")
            out.writeheader()
            out.writerows(sorted(rows, key=lambda p: (p["Key"], p["Velocity"], p["Stage"], p["Solver"])))
    path = args.work / "geometry.csv" if args.work else root / "contact-geometry.csv"
    with path.open() as f:
        report(check(csv.DictReader(f)))
