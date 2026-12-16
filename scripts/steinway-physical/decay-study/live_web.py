#!/usr/bin/env python3
"""Stage the same measured DWG parameters in the demo's 36-key WASM engine."""

import gzip
import json
import os
import shutil
import subprocess
from pathlib import Path

src = Path(__file__).resolve().parent
d = Path(os.environ["D"])
web = d / "web"
web.mkdir(exist_ok=True)
bank = json.loads(gzip.decompress((src / "results/dwg-yamaha-c3.json.gz").read_bytes()))
revised = json.loads((d / "refined.json").read_text())
attach = []
for k, c in revised.items():
    if 48 <= int(k) <= 83:
        bank[k] = c["key"]
        if c["rate"] > 0:
            attach.append(
                f"connectAxes(inst.ringing.bank.groups[{k}],{c['rate']},{c['loss']})"
            )
(web / "bank.gz").write_bytes(gzip.compress(json.dumps(bank).encode()))
print("web secondary keys", len(attach))
shutil.copyfile(
    Path(subprocess.check_output(["go", "env", "GOROOT"], text=True).strip())
    / "lib/wasm/wasm_exec.js",
    web / "wasm_exec.js",
)
batch = os.getenv("BATCH") == "1"
wat = src / "live_vector.wat"
if batch:
    base = wat.read_text().rstrip()
    assert base.endswith(")")
    wat = d / "batch.wat"
    wat.write_text(
        base[:-1].replace(
            '(func (export "disperse")', '(func $disperse (export "disperse")'
        )
        + "\n"
        + (src / "batch.wat.in").read_text()
        + ")"
    )
subprocess.run(["wat2wasm", wat, "-o", web / "axis.wasm"], check=True)
v = (
    (d / "batch_cpu_axis.go" if batch else src / "cpu_axis.go.in")
    .read_text()
    .replace('import "simd/archsimd"', 'import "unsafe"')
)
v = (
    v[: v.index("// One lane")]
    + """//go:wasmimport piano disperse
func disperseWASM(v,u unsafe.Pointer)
func(v *axisVector) disperse(u *[4]float32){disperseWASM(unsafe.Pointer(v),unsafe.Pointer(u))}

"""
    + v[v.index("// Both delay") :]
)
if batch:
    v = v[: v.index("// Interleave two")] + (src / "batch_web.go.in").read_text()
(d / "wasm_vector.go").write_text(v)
for kind in ("batch",) if batch else ("keyboard", "cpu"):
    ov = json.loads((d / f"{kind}.json").read_text())["Replace"]
    ov = {
        k: v for k, v in ov.items() if not k.endswith(("_test.go", "global_study.go"))
    }
    k = str(Path("piano/fitted.go").resolve())
    code = Path(ov[k]).read_text()
    hookup = "inst:=NewPiano(rate,voices,&cfg)\n" + "\n".join(attach)
    if kind in ("cpu", "batch"):
        ov[str(Path("piano/cpu_axis.go").resolve())] = str(d / "wasm_vector.go")
        code = code.replace("import (", 'import (\n "syscall/js"', 1)
        hookup += """
        vector:=js.Global().Get("useVector").Bool()
        for n:=48;n<=83;n++{g:=inst.ringing.bank.groups[n];g.cpuFast=true;g.cpuGate=true;g.cpuVector=vector}
        """
        if batch:
            hookup += """
            sb:=inst.ringing.bank
            for n:=48;n<=83;n++{
                g:=sb.groups[n]
                if js.Global().Get("useBatch").Bool(){g.queue=&sb.batch}
                if js.Global().Get("useCheap").Bool(){g.enableProxy(&sb.attackAge[n])}
            }
            """
    needle = "return NewPiano(rate, voices, &cfg), nil"
    assert code.count(needle) == 1
    file = d / f"web_{kind}.go"
    file.write_text(code.replace(needle, hookup + "\nreturn inst,nil"))
    ov[k] = str(file)
    overlay = d / f"web_{kind}.json"
    overlay.write_text(json.dumps({"Replace": ov}))
    subprocess.run(
        [
            "go",
            "build",
            "-tags",
            "pianoweb",
            f"-overlay={overlay}",
            "-o",
            web / f"{kind}.wasm",
            "./cmd/piano-wasm",
        ],
        env=dict(os.environ, GOOS="js", GOARCH="wasm"),
        check=True,
    )
