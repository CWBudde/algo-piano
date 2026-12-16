#!/usr/bin/env python3
"""CPU experiments on the saved keyboard overlay only."""

import gzip
import json
from pathlib import Path

from keyboard_play import build, d

src = Path(__file__).resolve().parent
build()
(d / "refined.json").write_bytes(
    gzip.decompress((src / "results/followup/parameters.json.gz").read_bytes())
)
ov = json.loads((d / "keyboard.json").read_text())["Replace"]


def patch(name, changes):
    k = str(Path("piano", name).resolve())
    s = Path(ov.get(k, k)).read_text()
    for before, after in changes:
        assert s.count(before) == 1, before
        s = s.replace(before, after)
    dst = d / ("cpu_" + name)
    dst.write_text(s)
    ov[k] = str(dst)


patch(
    "ringing.go",
    [
        ("g.quietBlocks > 24 {", "g.quietBlocks > 24 {\n g.retireAxis()"),
        (
            "secondAxis *RingingStringGroup",
            "secondAxis *RingingStringGroup\n cpuFast,cpuGate,cpuVector,axisLive bool\n vec axisVector",
        ),
        (
            "s.InjectForceAtPosition(energy*g.stringGain(i), 0.82)",
            """pos:=s.writePos+s.injectionOffset(.82)
 if pos>=len(s.delayLine){pos-=len(s.delayLine)}
 s.delayLine[pos]+=energy*g.stringGain(i)""",
        ),
    ],
)
patch(
    "fitted.go",
    [
        (
            "if g.secondAxis != nil {exchangeAxes(g)}",
            "if g.secondAxis != nil {if g.cpuFast{fastExchange(g)}else{exchangeAxes(g)}}",
        ),
        ("g.secondAxis = nil", "g.secondAxis = nil\n g.axisLive=false"),
        (
            "\n}\n\nfunc exchangeAxes",
            "\n g.vec.init(g.secondAxis)\n}\n\nfunc exchangeAxes",
        ),
        (
            "x := s.delayLine[(s.writePos+delayHeadroom)%len(s.delayLine)]",
            "pos:=s.writePos+delayHeadroom\n if pos>=len(s.delayLine){pos-=len(s.delayLine)}\n x:=s.delayLine[pos]",
        ),
        (
            "s.writePos = (s.writePos + 1) % len(s.delayLine)",
            "s.writePos++\n if s.writePos==len(s.delayLine){s.writePos=0}",
        ),
    ],
)
ov[str(Path("piano/cpu_axis.go").resolve())] = str(src / "cpu_axis.go.in")
ov[str(Path("piano/cpu_compare_test.go").resolve())] = str(
    src / "cpu_compare_test.go.in"
)
(d / "cpu.json").write_text(json.dumps({"Replace": ov}))
# Hash the full 12-second isolated signal in separate original and experimental builds.
for kind in ("keyboard", "cpu"):
    target = json.loads((d / f"{kind}.json").read_text())["Replace"]
    held = (src / "cpu_held_test.go.in").read_text()
    if kind == "cpu":
        held = held.replace(
            "// CPU_MODE", "g.cpuFast,g.cpuVector,g.cpuGate=true,true,true"
        )
        keyboard = (
            (src / "keyboard_test.go.in")
            .read_text()
            .replace(
                "return inst",
                'if mode:=os.Getenv("CPU_MODE");mode!=""{setCPU(inst,mode)}\n return inst',
            )
        )
        (d / "run_keyboard_test.go").write_text(keyboard)
        target[str(Path("piano/keyboard_test.go").resolve())] = str(
            d / "run_keyboard_test.go"
        )
    file = d / f"{kind}_held_test.go"
    file.write_text(held)
    target[str(Path("piano/cpu_held_test.go").resolve())] = str(file)
    target[str(Path("piano/global_study.go").resolve())] = str(
        d / "axis/global_study.go"
    )
    (d / f"{kind}.json").write_text(json.dumps({"Replace": target}))
