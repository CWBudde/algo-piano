"""Use the isolated strike as a fixed reference for D7 sympathetic level."""
import csv
from functools import partial
from itertools import product
from statistics import mean

import numpy as np

from d7_bridge import KEYS, OTHERS, ROOT, VEL, check
from d7_complexity import audit, check_tail, score
from d7_joint import training
from d7_pair import PARAMS
from d7_reactive import whole
from d7_refit import check_strike, held_rows, run_analysis
from d7_spatial import summarize as spatial_summary
from d7_spatial_joint import STAGES as BASE, IDS as CONTROLS, check_joint_fit

STAGES = (*BASE, "fixed")
IDS = range(len(STAGES))
COMPARE = (3, 4, 5, 6)
TIMES = (100, 400, 800)


def fixed_score(data, h, stage):
    return (score(data, h, stage) - training(data, h, stage, "RemoteLevel")
            + training(data, h, stage, "FixedLevelCost"))


def check_terms(idx, r):
    h, k, v, _, stage = idx
    peak, err = r["TrainingPeakDB"], r["TrainingRatioErrorDB"]
    if v == h:
        assert peak == 0
    assert abs(r["PeakChange"]-.005*abs(peak)) < 1e-12
    if v == h or v == 32 or k == 98:
        assert err == r["FixedLevelCost"] == r["RemoteLevel"] == 0
    else:
        weight = .012*2*len(KEYS)/(len(OTHERS)*(2 if h == 32 else 1))
        assert abs(r["RemoteLevel"]-weight*abs(err)) < 1e-12
        assert abs(r["FixedLevelCost"]-weight*abs(err+peak)) < 1e-12
    lost = [r[f"CommonLost{ms}"] for ms in TIMES]
    stored = [r[f"C7Stored{ms}"] for ms in TIMES]
    if h == v == 127 and k == 96 and stage >= 3:
        assert 0 < lost[0] <= lost[1] <= lost[2] <= r["Dissipated"]
        assert all(0 < x <= r["Work"]-y+1e-12 for x, y in zip(stored, lost))
    else:
        assert not any(lost+stored)


def validate(rows):
    data = check(rows, IDS, "Stage", full=True)
    with (ROOT/"d7-spatial-joint.csv").open() as f:
        previous = check(csv.DictReader(f), CONTROLS, "Stage", full=True)
    for idx, r in data.items():
        check_strike(data, idx, r)
        check_tail(data, idx, r)
        check_terms(idx, r)
        if idx[-1] in CONTROLS:
            for field, val in previous[idx].items():
                assert abs(r[field]-val) <= 1e-12*max(1, abs(val)), (idx, field)
        else:
            check_joint_fit(data, idx, r)
    for h in VEL:
        assert fixed_score(data, h, 6) <= fixed_score(data, h, 4)+1e-12
    return data


def summarize(data, modes):
    print("held, stage, old and fixed objective, masses frequencies Q")
    for h, stage in product(VEL, COMPARE):
        r = data[h, 98, h, "modal", stage]
        print(h, STAGES[stage], *np.round([score(data, h, stage), fixed_score(data, h, stage)] +
                                          [r[f] for f in PARAMS], 6))
    print("held, keys, stage, main change, D7 over isolated main, absolute error vs target, net work vs hammer (dB)")
    for h, stage in product((80, 127), COMPARE):
        for keys in (OTHERS, *((k,) for k in OTHERS)):
            rows = held_rows(data, stage, [h], keys)
            print(h, "neighbors" if keys == OTHERS else KEYS[keys[0]], STAGES[stage],
                  *np.round([mean(r["MainChange"] for r in rows),
                             mean(r["Level"]+r["MainChange"] for r in rows),
                             mean(abs(r["Level"]+r["MainChange"]-r["SrcLevel"]) for r in rows),
                             mean(10*np.log10(r["BandWork"]/r["Work"]) for r in rows)], 6))
    print("C7 ff, mean whole, main decay, stored energy and bridge loss at 100/400/800 ms and total loss (% work)")
    for stage in COMPARE:
        rows = held_rows(data, stage, [127], [96])
        fields = [f"{f}{ms}" for f in ("C7Stored", "CommonLost") for ms in TIMES] + ["Dissipated"]
        print(STAGES[stage], *np.round([mean(map(whole, rows)), mean(r["MainDecay"] for r in rows)] +
              [mean(100*r[f]/r["Work"] for r in rows) for f in fields], 6))
    spatial_summary(data, modes, STAGES, COMPARE, baseline=5)


if __name__ == "__main__":
    run_analysis(__doc__, "d7-level", IDS, validate, summarize, partial(audit, stages=STAGES))
