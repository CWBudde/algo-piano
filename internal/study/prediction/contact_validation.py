"""Compare the two-by-two contact study on the original and fresh Steinway panels."""
import argparse
import csv
from itertools import product
from math import log10
from pathlib import Path
from statistics import mean, median

from contact_experiments import check_energy, control, joint, read, root, stereo
from restrike_summary import delays, keys, models, vel

fresh = (28, 43, 57, 67, 81, 98)
both = "contact-both"
stages = (control, joint, stereo, both)


def compare(panel, joint_log, stereo_log, both_log):
    scores, fits, bands, _ = read(joint_log, (control, joint), panel)
    # The pre-refinement stage must match a separate stereo calibration.
    paired = read(both_log, (stereo, both), panel)
    independent = read(stereo_log, (stereo,), panel)
    for combined, single in zip(paired, independent):
        assert single.items() <= combined.items(), "stereo calibration changed"
    scores.update(paired[0])
    fits.update(paired[1])
    bands.update(paired[2])
    takes = list(product(panel, vel))
    for before, after in ((control, joint), (stereo, both)):
        for k, v in takes:
            old, new = fits[before, k, v], fits[after, k, v]
            assert old[4] == new[4] and old[6:8] == new[6:8] and new[-1] <= old[-1]
        print("training", before, "to", after,
              *(round(mean(fits[s, k, v][-1] for k, v in takes), 7) for s in (before, after)),
              "improved", sum(fits[after, k, v][-1] < fits[before, k, v][-1] for k, v in takes))

    def error(stage, group, solvers=models, metric=0):
        return mean(scores[stage, k, v, m][metric] for k, v in group for m in solvers)

    print("group", *stages)
    for i, metric in enumerate(("overall", "mono", "power", "attack", "sustain")):
        print(metric, *(round(error(s, takes, metric=i), 7) for s in stages))
    for m in models:
        print(m, *(round(error(s, takes, (m,)), 7) for s in stages))
    for axis, values in enumerate((panel, vel)):
        for val in values:
            group = [p for p in takes if p[axis] == val]
            print(("key", "velocity")[axis], val, *(round(error(s, group), 7) for s in stages))
    for p in takes:
        print(*p, *(round(error(s, [p]), 7) for s in stages))
    for a, b in ((control, joint), (control, stereo), (control, both), (joint, both), (stereo, both)):
        diffs = [(error(b, [p]) - error(a, [p]), p) for p in takes]
        delta = [x for x, _ in diffs]
        def change(group):
            return 100 * (error(b, group)/error(a, group) - 1)
        leave_one_out = [(change([p for p in takes if p[0] != k]), k) for k in panel]
        print(a, "to", b, f"{change(takes):+.3f}%", "wins/ties/losses",
              sum(x < 0 for x in delta), delta.count(0), sum(x > 0 for x in delta),
              "median", round(median(delta), 7), "extremes", min(diffs), max(diffs))
        print("omit one key from scoring (%)", min(leave_one_out), max(leave_one_out))
        if 70 in panel:
            print("excluding Bb4 and E6 (%)", change([p for p in takes if p[0] not in (70, 88)]))
    if 70 in panel:
        h1 = [mean(x) for x in zip(*(bands[both, m] for m in models))]
        print("combined Bb4 ff", *fits[both, 70, 127], "H1 dB at 427, 768, 939 ms",
              *(round(20*log10(h1[j]/h1[0]), 3) for j in (9, 17, 21)))


def fresh_timings(path):
    # No archived timing file for these keys. Anchor the schedules to
    # one solver's first-velocity sweep and check every other row against it.
    offsets = {}
    with open(path) as f:
        for r in csv.DictReader(f):
            if (r["model"], int(r["rate"]), int(r["first"]), int(r["base_ms"])) == ("modal", 48000, vel[0], delays[0]):
                idx = int(r["midi"]), int(r["second"]), int(r["phase"])
                offsets[idx] = int(r["delay_samples"]) - 48*delays[0]
    assert set(offsets) == set(product(fresh, vel, range(16)))
    for k, v in product(fresh, vel):
        times = [offsets[k, v, p] for p in range(16)]
        assert times[0] == 0 and all(x < y for x, y in zip(times, times[1:]))
        # The pitch estimator searches within 55 cents of nominal.
        hz = 440 * 2**((k-69)/12)
        for phase, offset in enumerate(times):
            nominal = phase*3000/hz
            assert nominal/2**(55/1200)-.5 <= offset <= nominal*2**(55/1200)+.5
    return {(k, a, b, m, d, p): {"delay_samples": 48*d + offsets[k, b, p]}
            for k, a, b, m, d, p in product(fresh, vel, vel, models, delays, range(16))}


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--work", type=Path, help="read four new logs and energy CSVs from this directory")
    args = parser.parse_args()

    def log(name):
        return args.work / (name + ".log") if args.work else root / ("contact-" + name + ".log.txt")

    print("original")
    compare(keys, root / "contact-joint.log.txt", root / "contact-stereo.log.txt", log("both"))
    print("fresh")
    compare(fresh, log("fresh-joint"), log("fresh-stereo"), log("fresh-both"))
    if args.work:
        print("original combined energy")
        check_energy(args.work / "both.csv")
        ref = fresh_timings(args.work / "fresh-joint.csv")
        for arm in ("joint", "stereo", "both"):
            print("fresh", arm, "energy")
            check_energy(args.work / ("fresh-" + arm + ".csv"), ref)
