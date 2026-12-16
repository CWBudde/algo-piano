#!/usr/bin/env python3
"""Aggregate paired coupling sweeps from coupling.sh."""

import csv
import math
import sys
from statistics import mean

with open(sys.argv[1]) as f:
    rows = list(csv.DictReader(f))

for piano in sorted({r["sound"] for r in rows}):
    data = {}
    for r in rows:
        if r["sound"] == piano:
            data.setdefault(r["mode"], {})[int(r["key"]), int(r["v"])] = {
                k: float(v) for k, v in r.items() if k not in ("sound", "mode")
            }
    base = data["stock"]
    print(piano, "strikes", len(base))
    print(
        "mode eligible late_MAE mid_MAE attack_shift attack_spectrum spectrum2 late11_max wins"
    )
    for mode, g in data.items():
        tail = [i for i in g if math.isfinite(g[i]["half_mae"])]
        print(
            mode,
            len(tail),
            *(
                round(x, 4)
                for x in [
                    mean(g[i]["half_mae"] for i in tail),
                    mean(abs(r["mid"]) for r in g.values()),
                    mean(abs(g[i]["attack_db"] - base[i]["attack_db"]) for i in g),
                    mean(r["attack_spec"] for r in g.values()),
                    mean(r["spec2"] for r in g.values()),
                    max(r["late11"] for r in g.values()),
                ]
            ),
            sum(g[i]["half_mae"] < base[i]["half_mae"] for i in tail),
        )
    modes = ["stock", "passive", "none", "axis05", "axis1", "axis2"]
    print("key", *modes)
    for k in sorted({i[0] for i in base}):
        print(
            k,
            *(
                round(mean(a), 2)
                if (
                    a := [
                        r["half_mae"]
                        for i, r in data[m].items()
                        if i[0] == k and math.isfinite(r["half_mae"])
                    ]
                )
                else "-"
                for m in modes
            ),
        )
