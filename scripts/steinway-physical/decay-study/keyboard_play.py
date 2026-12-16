#!/usr/bin/env python3
"""Build a test-only full Yamaha keyboard with per-key damper-linked polarizations."""

import json
from pathlib import Path

from refine88 import d, prior


def build():
    edits = {
        "ringing.go": [
            (
                "secondAxis *RingingStringGroup",
                "secondAxis *RingingStringGroup\n exchangeRate, lossScale float64",
            ),
            (
                "damping := g.damperAmount()",
                """damping := g.damperAmount()
            if g.secondAxis != nil {
                for _,aux := range g.secondAxis.strings {aux.SetDamperAmount(damping)}
            }""",
            ),
        ],
        "fitted.go": [
            (
                "g.secondAxis = nil",
                "g.secondAxis = nil\n g.exchangeRate,g.lossScale=rate,lossScale",
            ),
            (
                "h.strings[i] = &v",
                "v.baseReflection=v.reflection\n v.SetDamperAmount(g.damperAmount())\n h.strings[i] = &v",
            ),
            (
                "strings, out := dst.strings, dst.stringOut",
                "savedAux:=dst.secondAxis\n strings, out := dst.strings, dst.stringOut",
            ),
            (
                "*dst = *src\n\t\tdst.strings",
                """*dst = *src
            if aux:=src.secondAxis;aux!=nil{
                if savedAux==nil {
                    savedAux=&RingingStringGroup{strings:make([]*StringWaveguide,len(aux.strings)),stringOut:make([]float32,len(aux.stringOut))}
                    for i,s:=range aux.strings {savedAux.strings[i]=&StringWaveguide{delayLine:make([]float32,len(s.delayLine))}}
                }
                dst.secondAxis=savedAux
                for i,s:=range aux.strings{
                    line:=savedAux.strings[i].delayLine
                    *savedAux.strings[i]=*s
                    savedAux.strings[i].delayLine=line
                    copy(line,s.delayLine)
                }
            }
            dst.strings""",
            ),
        ],
        "reset.go": [
            (
                "case *ModalStringGroup:",
                "if g.secondAxis!=nil{connectAxes(g,g.exchangeRate,g.lossScale)}\n case *ModalStringGroup:",
            )
        ],
    }
    ov = {}
    for name, pairs in edits.items():
        src = Path("piano") / name
        s = (src if name == "reset.go" else d / "axis" / name).read_text()
        for a, b in pairs:
            assert s.count(a) == 1, a
            s = s.replace(a, b)
        out = d / ("keyboard_" + name)
        out.write_text(s)
        ov[str(src.resolve())] = str(out)
    ov[str(Path("piano/keyboard_test.go").resolve())] = str(
        Path(__file__).with_name("keyboard_test.go.in").resolve()
    )
    (d / "keyboard.json").write_text(json.dumps({"Replace": ov}))
    (d / "prior.json").write_text(json.dumps(prior))


if __name__ == "__main__":
    build()
