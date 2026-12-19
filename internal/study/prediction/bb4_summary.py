"""Audit the archived B-flat 4 fits and isolate their mechanical differences."""
import csv
import math
import sys
from itertools import permutations, product
from pathlib import Path
from statistics import mean

models = ("modal", "dwg")
frames = range(22)
training = (32, 80)
bits = {1: "unison", 2: "bridge", 4: "loss", 8: "stiffness"}


def read(path):
    data = {}
    with open(path) as f:
        for r in csv.DictReader(f):
            idx = (r.pop("stage"), int(r.pop("mask")), int(r.pop("velocity")),
                   r.pop("solver"), int(r.pop("frame")))
            assert idx not in data
            x = {name: float(value) for name, value in r.items()}
            assert all(map(math.isfinite, x.values()))
            x["score"] = (x["mono"] + x["power"]) / 2
            x["error"] = (x["mono_error"] + x["power_error"]) / 2
            data[idx] = x
    expected = set(product(["final"], range(16), (*training, 127), models, frames))
    expected.update(product(["selection"], (0, 3), training, models, frames))
    assert data.keys() == expected
    for stage, mask, v, solver in {k[:4] for k in data}:
        take = [data[stage, mask, v, solver, j] for j in frames]
        assert abs(mean(r["error"] for r in take) - take[0]["score"]) < 1e-8
    for mask, label in [(0, "frozen"), (15, "refit")]:
        with Path(__file__).with_name(f"contact-{label}.log.txt").open() as f:
            archived = {r[3]: list(map(float, r[4:8])) for r in csv.reader(f) if r[1:3] == ["70", "127"]}
        for solver in models:
            x = data["final", mask, 127, solver, 0]
            assert [x[k] for k in ("mono", "attack", "sustain", "power")] == archived[solver]
    return data


def report(rows):
    def score(mask, field="score", vel=(127,), stage="final"):
        return mean(rows[stage, mask, v, m, 0][field] for v, m in product(vel, models))

    print("unison selection, training mono", *(score(i, "mono", training, "selection") for i in (0, 3)))
    print("mask train_balanced train_mono train_combined ff_combined ff_mono ff_power ff_attack ff_sustain")
    for mask in range(16):
        print(mask, *(round(score(mask, f, training), 6) for f in ("balanced", "mono", "score")),
              *(round(score(mask, f), 6) for f in ("score", "mono", "power", "attack", "sustain")))

    print("change when switched first, last, min, max and average across all 24 orders")
    total = 0
    for bit, name in bits.items():
        changes = {i: score(i | bit) - score(i) for i in range(16) if not i & bit}
        effect = mean(changes[sum(p[:p.index(bit)])] for p in permutations(bits))
        total += effect
        print(name, *(round(d, 6) for d in (changes[0], changes[15-bit], min(changes.values()),
                                           max(changes.values()), effect)))
    assert abs(total - (score(15) - score(0))) < 1e-12

    # Split the difference of norms by frequency using
    # (b²-a²)/(b+a) = b-a. Each residual is already reference-normalized.
    for window in (range(15), range(15, 22), frames):
        before, after, band = [], [], []
        for m, j, view in product(models, window, ("mono", "power")):
            a, b = [rows["final", i, 127, m, j] for i in (0, 15)]
            ea, eb = a[view+"_error"], b[view+"_error"]
            before.append(ea)
            after.append(eb)
            band.append((b[view+"_h1_error"]**2-a[view+"_h1_error"]**2)/(ea+eb) if ea+eb else 0)
        print(window, "frozen, refit, change, fundamental contribution", mean(before), mean(after),
              mean(after)-mean(before), mean(band))

    def level(mask, view, j):
        def magnitude(frame):
            return mean(rows["final", mask, 127, m, frame][view+"_h1"] for m in models)
        return 20 * math.log10(magnitude(j)/magnitude(0))

    print("fundamental dB relative to first frame, time_ms mono power frozen refit")
    for j in frames:
        print(round(2048*(j+1)/48), *(round(level(i, view, j), 2)
              for i, view in ((0, "mono"), (0, "power"), (0, "model"), (15, "model"))))


if __name__ == "__main__":
    report(read(sys.argv[1]))
