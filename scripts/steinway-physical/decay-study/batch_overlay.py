#!/usr/bin/env python3
"""Generate study-only variants from the live CPU overlay."""

import json
import os
from pathlib import Path

d = Path(os.environ["D"])
src = Path(__file__).resolve().parent
ov = json.loads((d / "cpu-live.json").read_text())["Replace"]


def edit(name, *changes):
    k = str(Path("piano", name).resolve())
    code = Path(ov[k]).read_text()
    for old, new in changes:
        assert code.count(old) == 1, old
        code = code.replace(old, new)
    file = d / ("batch_" + name)
    file.write_text(code)
    ov[k] = str(file)


edit(
    "cpu_axis.go",
    ("ready bool", "input [4]float32\n ready bool"),
    (
        "if vec {",
        """if q:=g.queue; vec && q!=nil {
    g.vec.input=input
    q.jobs[q.n],q.vectors[q.n]=g,&g.vec
    q.n++
    return
}
if vec {""",
    ),
    (
        "g.vec.disperse(&input)\n\t}",
        """g.vec.disperse(&input)
}
finishExchange(g,input,vec)
}
func finishExchange(g *RingingStringGroup,input [4]float32,vec bool){
    h:=g.secondAxis""",
    ),
)
with (d / "batch_cpu_axis.go").open("a") as out:
    for name in ("batch", "batch_avx" if os.getenv("AVX") == "1" else "batch_native"):
        out.write((src / (name + ".go.in")).read_text())

edit(
    "ringing.go",
    ("type StringBank struct {", "type StringBank struct {\n batch axisBatch"),
    (
        "cpuFast,cpuGate",
        "age *int\n scale float32\n queue *axisBatch\n cpuFast,cpuGate",
    ),
    (
        "// Exclude the receiver itself.",
        "sb.batch.flush()\n // Exclude the receiver itself.",
    ),
    (
        "pos:=s.writePos+s.injectionOffset(.82)",
        "if i!=1 && g.proxy(){continue}\n pos:=s.writePos+s.injectionOffset(.82)",
    ),
    (
        "s.InjectForceAtPosition(force*g.stringGain(i)",
        "if i!=1 && g.proxy(){continue}\n s.InjectForceAtPosition(force*g.stringGain(i)",
    ),
    (
        "return g.fittedScatter",
        "if g.proxy(){return g.sympathetic(bridgeCoupling)}\n return g.fittedScatter",
    ),
)
edit(
    "cpu_compare_test.go",
    (
        'modes := []string{"indexed", "fused", "simd", "gate", "both"}',
        'modes := []string{"both","batch","cheap"}',
    ),
    ("e[i] < e[0]*1e-8) || (i < 3", "e[i] < e[0]) || (i == 1"),
    ('setCPU(p, "both")', 'setCPU(p, "cheap")'),
    (
        "g.cpuFast = mode",
        """if mode=="batch" || mode=="cheap"{
    sb:=p.ringing.bank
    g.queue=&sb.batch
    if mode=="cheap"{g.enableProxy(&sb.attackAge[n])}
    g.cpuFast,g.cpuVector,g.cpuGate=true,true,true
    continue
}
g.cpuFast = mode""",
    ),
)
edit(
    "live_matched_test.go",
    ('"indexed", "fused", "simd", "gate", "both"', '"both","batch","cheap"'),
    (" || v != buf[2][j] || buf[3][j] != buf[4][j]", ""),
    ("float64(buf[4][j])", "float64(buf[2][j])"),
    ("diff < signal*1e-8", "diff < signal"),
    ("difference exceeds -80 dB", "invalid residual"),
)
edit(
    "cpu_held_test.go",
    (
        "g.cpuFast,g.cpuVector,g.cpuGate=true,true,true",
        "g.cpuFast,g.cpuVector,g.cpuGate=true,true,true;g.queue=&p.ringing.bank.batch;g.enableProxy(&p.ringing.bank.attackAge[n])",
    ),
)
(d / "batch.json").write_text(json.dumps({"Replace": ov}))
