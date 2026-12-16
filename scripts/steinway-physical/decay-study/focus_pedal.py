#!/usr/bin/env python3
"""Compare the original held-note overlay with a damper-linked auxiliary axis."""

import json
import os
import subprocess
import sys
from pathlib import Path


def check(d):
    src = Path(__file__).resolve().parent
    dst = d / "0.45"
    ov = {}
    for name in ("ringing.go", "fitted.go", "reset.go"):
        p = Path("piano") / name
        s = (p if name == "reset.go" else dst / name).read_text()
        if name == "ringing.go":
            s = s.replace(
                "secondAxis *RingingStringGroup",
                "secondAxis *RingingStringGroup\n followDamper bool",
            )
            s = s.replace(
                "damping := g.damperAmount()",
                """damping := g.damperAmount()
    if g.followDamper && g.secondAxis != nil {
        for _,aux:= range g.secondAxis.strings {aux.SetDamperAmount(damping)}
    }""",
            )
        if name == "fitted.go":
            s = s.replace(
                "h.strings[i] = &v", "v.baseReflection=v.reflection\n h.strings[i] = &v"
            )
            # During retrigger, keep the old tail's phase and filter memory private.
            s = s.replace(
                "*dst = *src\n\t\tdst.strings",
                """*dst = *src
    if aux:=src.secondAxis;aux!=nil{
        connectAxes(dst,.45,.1)
        for i,v:=range aux.strings{
            clone:=*v
            clone.delayLine=append([]float32(nil),v.delayLine...)
            dst.secondAxis.strings[i]=&clone
        }
    }
    dst.strings""",
            )
        if name == "reset.go":
            s = s.replace(
                "case *ModalStringGroup:",
                "if g.secondAxis!=nil {connectAxes(g,.45,.1)}\n case *ModalStringGroup:",
            )
        output = d / name.replace(".go", "_pedal.go")
        output.write_text(s)
        ov[str(p.resolve())] = str(output)
    ov[str(Path("piano/focus_test.go").resolve())] = str(src / "focus_test.go.in")
    (d / "pedal.json").write_text(json.dumps({"Replace": ov}))
    subprocess.run(
        [
            "go",
            "test",
            "-tags",
            "asm",
            f"-overlay={d}/pedal.json",
            "./piano",
            "-run",
            "^TestFocusPedal$",
            "-bench",
            "^BenchmarkFocus$",
            "-benchtime",
            "600x",
            "-count=1",
            "-v",
        ],
        env=dict(os.environ, FOCUS_DIR=str(d)),
        check=True,
    )


if __name__ == "__main__":
    check(Path(sys.argv[1]).resolve())
