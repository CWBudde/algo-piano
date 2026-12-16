#!/usr/bin/env python3
"""Stage two cycles of the measured Prelude and a growing sustained chord."""

import json
import os
from pathlib import Path

src = Path(__file__).resolve().parent
d = Path(os.environ["D"])
events = []
keys = [
    65,
    76,
    36,
    48,
    55,
    60,
    64,
    72,
    43,
    52,
    59,
    62,
    67,
    69,
    71,
    74,
    26,
    40,
    44,
    57,
    61,
    70,
    78,
    81,
]
for base in (0, 60):
    for e in json.loads((src.parent / "midi.json").read_text()):
        events.append(dict(e, time=e["time"] + base))

    def add(at, kind, n, v=0, base=base):
        events.append({"time": base + at, "type": kind, "key": n, "value": v})

    add(39, 176, 64, 127)
    for i in range(18):
        for n in keys[8 * (i % 3) : 8 * (i % 3 + 1)]:
            add(39 + i, 144, n, 38)
            add(39.5 + i, 128, n)
    add(57, 176, 64)
(d / "events.json").write_text(json.dumps(sorted(events, key=lambda e: e["time"])))
for kind in ["keyboard", "cpu"]:
    ov = json.loads((d / f"{kind}.json").read_text())
    ov["Replace"][str(Path("piano/live_test.go").resolve())] = str(
        src / "live_test.go.in"
    )
    if kind == "cpu":
        ov["Replace"][str(Path("piano/live_matched_test.go").resolve())] = str(
            src / "live_matched_test.go.in"
        )
    (d / f"{kind}-live.json").write_text(json.dumps(ov))
