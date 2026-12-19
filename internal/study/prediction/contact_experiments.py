"""Compare the two independent Steinway fits against the corrected calibration."""
import argparse
import csv
from itertools import product
from math import isfinite, log10
from pathlib import Path
from statistics import mean, median

import energy_summary
from restrike_summary import keys, models, vel

root = Path(__file__).parent
control, joint, stereo = "control", "contact-joint", "contact-stereo"
takes = tuple(product(keys, vel))
predictions = tuple(product(keys, vel, models))


def read(path, stages, panel=keys):
    scores, fits, bands, boards = {}, {}, {}, {}
    with open(path) as f:
        assert f.readline().strip() == (root / "contact-refit.log.txt").read_text().splitlines()[0]
        for tag, *r in csv.reader(f):
            if not r:
                v, board = tag.split(" ", 1)
                assert int(v) not in boards and board.startswith("[" + " ".join(map(str, panel)) + "] ")
                boards[int(v)] = board
            elif tag == "fit":
                stage, k, v, *params = r
                idx = stage, int(k), int(v)
                assert idx not in fits and len(params) == 9
                fits[idx] = tuple(map(float, params))
                assert all(map(isfinite, fits[idx]))
            elif tag == "bb4":
                stage, solver, *frames = r
                assert (stage, solver) not in bands and len(frames) == 22
                bands[stage, solver] = tuple(map(float, frames))
                assert all(0 < x < float("inf") for x in bands[stage, solver])
            else:
                k, v, solver, mono, attack, sustain, power = r
                idx = tag, int(k), int(v), solver
                assert idx not in scores
                y = tuple(map(float, (mono, power, attack, sustain)))
                assert all(0 <= x < float("inf") for x in y)
                scores[idx] = (mean(y[:2]), *y)
    assert boards.keys() == set(vel)
    assert scores.keys() == set(product(stages, panel, vel, models))
    assert fits.keys() == set(product(stages, panel, vel))
    assert bands.keys() == (set(product(stages, models)) if 70 in panel else set())
    return scores, fits, bands, boards


def compare(joint_log, stereo_log):
    scores, fits, bands, boards = read(joint_log, (control, joint))
    other, params, levels, _ = read(stereo_log, (stereo,))
    scores.update(other)
    fits.update(params)
    bands.update(levels)
    # The control must reproduce the archived fit at the logged precision.
    with (root / "contact-refit.log.txt").open() as f:
        next(f)
        baseline = {}
        for tag, *r in csv.reader(f):
            if not r:
                v, board = tag.split(" ", 1)
                assert boards[int(v)] == board
                continue
            k, v, solver, mono, attack, sustain, power = r
            assert tag == "refit"
            baseline[int(k), int(v), solver] = tuple(map(float, (mono, power, attack, sustain)))
    assert baseline.keys() == set(predictions)
    for idx, expected in baseline.items():
        assert scores[(control, *idx)][1:] == expected
    for k, v in takes:
        old, new = fits[control, k, v], fits[joint, k, v]
        # Filter lag, stiffness and strike position are fixed. Score on
        # training layers can only improve or stay unchanged.
        assert old[4] == new[4] and old[6:8] == new[6:8] and new[-1] <= old[-1]

    print("stage, solver, combined, mono, power, attack, sustain")
    for stage in (control, joint, stereo):
        for solver in (*models, "both"):
            group = [scores[(stage, *i)] for i in predictions if solver in ("both", i[2])]
            print(stage, solver, *(round(mean(x), 7) for x in zip(*group)))
        print("B-flat 4 ff wires, cents, bridge, loss, lag, shape, stiffness, position, train",
              *fits[stage, 70, 127])
        h1 = [mean(x) for x in zip(*(bands[stage, m] for m in models))]
        print("fundamental dB at 427, 768 and 939 ms from first frame",
              *(round(20*log10(h1[j]/h1[0]), 3) for j in (9, 17, 21)))
    print("mean balanced training error, control and joint",
          *(mean(fits[s, k, v][-1] for k, v in takes) for s in (control, joint)))
    print("joint strict training wins", sum(fits[joint, k, v][-1] < fits[control, k, v][-1] for k, v in takes))

    def pooled(s, k, v):
        return mean(scores[s, k, v, m][0] for m in models)

    print("recording, control, joint, stereo")
    for k, v in takes:
        print(k, v, *(round(pooled(s, k, v), 6) for s in (control, joint, stereo)))
    groups = {"all": takes,
              "without loud Bb4": [p for p in takes if p != (70, 127)],
              "without Bb4": [p for p in takes if p[0] != 70],
              "without Bb4 and E6": [p for p in takes if p[0] not in (70, 88)]}
    for axis, values in enumerate((keys, vel)):
        for value in values:
            groups[value] = [p for p in takes if p[axis] == value]
    for label, group in groups.items():
        ref = mean(pooled(control, *p) for p in group)
        print(label, "n", len(group), "baseline", round(ref, 7))
        for s in (joint, stereo):
            diffs = [(pooled(s, *p)-pooled(control, *p), p) for p in group]
            delta = [x for x, _ in diffs]
            print(s, round(ref+mean(delta), 7), f"{100*mean(delta)/ref:+.3f}%",
                  "wins", sum(x < 0 for x in delta), "median delta", round(median(delta), 6))
            if label == "all":
                print("extremes", min(diffs), max(diffs))
                for midi in (70, 88):
                    part = sum(d for d, (k, _) in diffs if k == midi)
                    print("fraction of net gain from MIDI", midi, part/sum(delta) if sum(delta) else "undefined")


def check_energy(path, ref=None):
    data = energy_summary.read(path, corrected=True, ref=ref)
    for rate, table in data.items():
        faster = [x for x in table.values() if x["gain"] > energy_summary.eps]
        assert all(x["work_j"] < 0 for x in faster)
        print(rate, "checked", len(table), "faster", len(faster),
              "max contact gain", max(x["contact"] for x in table.values()),
              "max closure residual", max(max(abs(x["split_err"]), abs(x["prop_err"])) for x in table.values()))


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--joint", default=root / "contact-joint.log.txt")
    parser.add_argument("--stereo", default=root / "contact-stereo.log.txt")
    parser.add_argument("--energy", nargs=2, metavar=("JOINT_CSV", "STEREO_CSV"))
    args = parser.parse_args()
    compare(args.joint, args.stereo)
    if args.energy:
        for name, file in zip((joint, stereo), args.energy):
            print(name, "energy")
            check_energy(file)
