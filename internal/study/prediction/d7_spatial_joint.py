"""Check whether jointly fitting bridge mode shapes, frequencies and masses improves held strikes."""
import csv
from functools import partial
from itertools import product
from statistics import mean

import numpy as np

from d7_bridge import KEYS, OTHERS, ROOT, VEL, check
from d7_complexity import audit, check_tail, score
from d7_pair import FROZEN, PARAMS
from d7_reactive import whole
from d7_refit import check_strike, held_rows, run_analysis
from d7_spatial import (IDS as CONTROL_IDS, SHAPES, STAGES as BASE, check_spatial_cost,
                        summarize as spatial_summary)

STAGES = (*BASE, "joint-spatial")
IDS = range(len(STAGES))
COMPARE = (3, 4, 5)


def check_joint_fit(data, idx, r):
    h, k, v, solver, stage = idx
    base = data[h, k, v, solver, 4]
    for field in (*FROZEN, "Q", "Q2"):
        assert r[field] == base[field], (idx, field)
    for field in (*SHAPES, *PARAMS, "Trial"):
        assert r[field] == data[h, 98, h, "modal", stage][field], (idx, field)
    for field in SHAPES:
        assert abs(r[field]) <= 1.875 and (16*r[field]).is_integer()
    for suffix in ("", "2"):
        hz, mass = "Frequency"+suffix, "Mass"+suffix
        assert 1800 <= r[hz] <= 3000 and ((r[hz]-base[hz])/12.5).is_integer()
        assert .04 <= r[mass] <= 2.56
        steps = 8*np.log2(r[mass]/base[mass])
        assert abs(steps-round(steps)) < 1e-12
    if r["Trial"] != 61:
        assert all(r[f] == base[f] for f in ("Trial", "Mass", "Frequency"))
    check_spatial_cost(idx, r)


def validate(rows):
    data = check(rows, IDS, "Stage", full=True)
    with (ROOT/"d7-spatial.csv").open() as f:
        previous = check(csv.DictReader(f), CONTROL_IDS, "Stage", full=True)
    for idx, r in data.items():
        stage = idx[-1]
        check_strike(data, idx, r)
        check_tail(data, idx, r)
        if stage in CONTROL_IDS:
            for field, val in previous[idx].items():
                assert abs(r[field]-val) <= 1e-12*max(1, abs(val)), (idx, field)
            continue
        check_joint_fit(data, idx, r)
    for h in VEL:
        assert score(data, h, 5) <= score(data, h, 4)+1e-12
    return data


def summarize(data, modes):
    print("held, stage, M1 f1 Q1 M2 f2 Q2")
    for h, stage in product(VEL, (4, 5)):
        r = data[h, 98, h, "modal", stage]
        print(h, STAGES[stage], *np.round([r[f] for f in PARAMS], 6))
    print("held, keys, stage, main peak change vs isolation, D7 peak relative to isolated main, net work vs hammer (dB)")
    for h, stage in product((80, 127), COMPARE):
        for keys in (OTHERS, *((k,) for k in OTHERS)):
            rows = held_rows(data, stage, [h], keys)
            print(h, "neighbors" if keys == OTHERS else KEYS[keys[0]], STAGES[stage],
                  *np.round([mean(r["MainChange"] for r in rows),
                             mean(r["Level"]+r["MainChange"] for r in rows),
                             mean(10*np.log10(r["BandWork"]/r["Work"]) for r in rows)], 6))
    print("baseline, soft F7 and loud C7 shares of net change in whole-note error (%)")
    for base in (3, 4):
        changes = {(h, k): mean(map(whole, held_rows(data, 5, [h], [k]))) -
                   mean(map(whole, held_rows(data, base, [h], [k]))) for h, k in product(VEL, KEYS)}
        total = sum(changes.values())
        if total:
            print(STAGES[base], *np.round([100*changes[i]/total for i in ((32, 101), (127, 96))], 4))
    print("held, whole vs uniform %, improvements vs uniform, improvements vs spatial")
    for dyn in ([32], [80], [127], [80, 127], VEL):
        a, b, joint = (held_rows(data, stage, dyn, KEYS) for stage in COMPARE)
        print(tuple(dyn), round(100*(mean(map(whole, joint))/mean(map(whole, a))-1), 6),
              *(sum(whole(r) < whole(t) for r, t in zip(joint, ref)) for ref in (a, b)))
    spatial_summary(data, modes, STAGES, COMPARE, baseline=4)


if __name__ == "__main__":
    run_analysis(__doc__, "d7-spatial-joint", IDS, validate, summarize, partial(audit, stages=STAGES))
