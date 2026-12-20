"""Summarize synthetic velocity sweeps and the independently loaded bridge."""
import argparse
import csv
import math
from itertools import product
from pathlib import Path
from statistics import median

from mobility_report import DYNAMICS, KEYS, check, encode, manifest

TREBLE = KEYS[-6:]
SPEEDS = range(1, 128)
CONDITIONS = ["fixed", "plate"] + [
    b + suffix for b, suffix in product(("wire-fixed", "wire-plate", "inferred"), ("", "-plain", "-smooth", "-repair", "-retry", "-fine", "-valley"))
    if b != "wire-plate" or suffix not in ("-fine", "-valley")
] + ["inferred-simplex"]
LOADS = ("none", "free", "muted")
BANDS = (0, 100, 200, 400, 800, 1000, 1200, 1600, 2000, 3000, 4000)
TOUCH = "Body Key Held Speed LastMS ForceH1DB ReactionH1DB Transferred Residual".split()
STEPS = ("Body Key Held Below16Max MaxStep AtSpeed Over1DB Over3DB MaxDown "
         "Drops1DB MedianStep H1Range SoftH1DB MediumH1DB LoudH1DB MaxResidual").split()
PORTS = "Body Held Band Load Magnitude Conductance Geometric".split()


def read(path, header):
    with path.open(newline="") as src:
        reader = csv.reader(src, strict=True)
        check(next(reader) == header, f"invalid columns {path.name}")
        for row in reader:
            check(len(row) == len(header), f"invalid width {path.name}")
            yield row


def measured(values):
    out = list(map(float, values))
    check(all(math.isfinite(x) for x in out), "nonfinite")
    return out


def ports(path):
    expected = set(product(("pilot", "plate", "absolute", "inferred"), DYNAMICS, BANDS, LOADS))
    for b, v, h, load, *values in read(path, PORTS):
        identity = b, int(v), int(h), load
        check(identity in expected, "unknown or duplicate port")
        expected.remove(identity)
        mag, real, geo = measured(values)
        check(0 < real <= mag and 0 < geo <= mag, "invalid passive mean")
    check(not expected, "missing port")
    return path.read_bytes()


def collect(root):
    levels = {}
    raw = []
    for name in CONDITIONS:
        expected = set(product(TREBLE, DYNAMICS, SPEEDS))
        for row in read(root / f"touch-{name}.csv", TOUCH):
            b, k, v, speed, *values = row
            identity = int(k), int(v), int(speed)
            check(b == name and identity in expected, "bad touch pairing")
            expected.remove(identity)
            ms, db, level, work, residual = measured(values)
            check(0 < ms <= 1000 and db <= 1e-8 and 0 < work <= 1 and
                  0 <= residual < 1e-10, "invalid contact")
            levels[b, *identity] = level, residual
            raw.append(row)
        check(not expected, "incomplete sweep")
    return raw, levels


def steps(levels):
    for b, k, v in product(CONDITIONS, TREBLE, DYNAMICS):
        x = [levels[b, k, v, speed][0] for speed in SPEEDS]
        delta = [y-z for y, z in zip(x[16:], x[15:])]
        mag = list(map(abs, delta))
        soft = max(abs(y-z) for y, z in zip(x[1:16], x[:15]))
        yield [b, k, v, soft, max(mag), 16+mag.index(max(mag)), sum(d > 1 for d in mag),
               sum(d > 3 for d in mag), max(0, -min(delta)), sum(d < -1 for d in delta),
               median(mag), max(x[15:])-min(x[15:]), x[31], x[79], x[126],
               max(levels[b, k, v, speed][1] for speed in SPEEDS)]


KEYBOARD = ("start", "transfer", "long", "balance", "level")
ATTACK = "Trial Key Held Speed Input Reaction Fundamental Wide Residual".split()
OUTPUT = ("Trial Key Held Channel Below16Max MaxStep AtSpeed Over1DB Over3DB "
          "MaxDown Drops1DB MedianStep MaxResidual").split()


def connected(root):
    """What remains of the isolated jump after sharing the board?"""
    for trial in KEYBOARD:
        curves = {}
        for name, k, v, s, *values in read(root/f"keyboard-{trial}.csv", ATTACK):
            ident = int(k), int(v), int(s)
            check(name == trial and ident not in curves, "duplicate or mismatched trial")
            row = measured(values)
            check(0 <= row[-1] < 1e-10 and row[0] > 0, "bad energy audit")
            curves[ident] = row
        check(curves.keys() == set(product(KEYS, DYNAMICS, SPEEDS)), "bad keyboard grid")
        for key, held in product(KEYS, DYNAMICS):
            y = [curves[key, held, s] for s in SPEEDS]
            check(all(a[0] < b[0] for a, b in zip(y, y[1:])), "nonmonotone launch")
            y = [[a, r, f, w, r+10*math.log10(a), e] for a, r, f, w, e in y]
            for c, channel in enumerate([*ATTACK[5:8], "RawReaction"], 1):
                delta = [b[c]-a[c] for a, b in zip(y, y[1:])]
                mag = list(map(abs, delta[15:]))
                yield [trial, key, held, channel, max(map(abs, delta[:15])),
                       max(mag), 16 + mag.index(max(mag)), sum(x > 1 for x in mag),
                       sum(x > 3 for x in mag), max(0, -min(delta[15:])),
                       sum(x < -1 for x in delta[15:]), median(mag), max(r[-1] for r in y)]


def export(root, directory):
    raw, levels = collect(root)
    files = {"admittance": ports(root/"admittance.csv"), "steps": encode(STEPS, steps(levels))}
    files["output"] = encode(OUTPUT, connected(root))
    for b in KEYBOARD:
        files["keyboard-"+b] = (root/f"keyboard-{b}.csv").read_bytes()
    # All rows are simulated measurements. Keep the curves so extrema and
    # low-speed exclusions can be checked without private calibration data.
    for b in CONDITIONS:
        files["touch-"+b] = encode(TOUCH, (r for r in raw if r[0] == b))
    directory.mkdir(exist_ok=True, parents=True)
    check(not any(directory.iterdir()), "use an empty directory")
    for name, data in files.items():
        (directory/f"{name}.csv").write_bytes(data)
    (directory/"SHA256SUMS").write_bytes(manifest(files))
    verify(directory)


def verify(directory):
    raw, levels = collect(directory)
    ports(directory/"admittance.csv")
    files = {path.stem: path.read_bytes() for path in directory.glob("*.csv")}
    check(manifest(files) == (directory/"SHA256SUMS").read_bytes(), "archive hash mismatch")
    rows = list(steps(levels))
    check(encode(STEPS, rows) == files["steps"], "step measurements changed")
    check(encode(OUTPUT, connected(directory)) == files["output"], "output measurements changed")
    print(len(KEYBOARD)*len(KEYS)*len(DYNAMICS)*127, "connected attacks")
    print(len(raw), "isolated strikes,", len(rows), "curves")
    for b in CONDITIONS:
        group = [r for r in rows if r[0] == b]
        print(b, "median max", round(median(r[4] for r in group), 3),
              "max", round(max(r[4] for r in group), 3), "over 1/3 dB",
              sum(r[6] for r in group), sum(r[7] for r in group))


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("archive", type=Path)
    parser.add_argument("--export-from", type=Path)
    args = parser.parse_args()
    if args.export_from:
        export(args.export_from, args.archive)
    else:
        verify(args.archive)
