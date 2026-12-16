#!/usr/bin/env python3
"""Build a scratch-only per-instance second polarization for paired fits."""

import json
import subprocess
import sys
from pathlib import Path

from fit_dwg import fit


def build(d, rate=0.45, loss_scale=0.1, folder="axis", *, variable=False):
    src = Path(__file__).resolve().parent
    dst = d / folder
    dst.mkdir(exist_ok=True)
    overlay = {}

    def patch(fname, text, edits):
        for old, new in edits:
            if text.count(old) != 1:
                raise ValueError((fname, old))
            text = text.replace(old, new)
        path = dst / Path(fname).name
        path.write_text(text)
        overlay[str(Path(fname).resolve())] = str(path)

    patch(
        "piano/ringing.go",
        Path("piano/ringing.go").read_text(),
        [
            (
                "type RingingStringGroup struct {",
                "type RingingStringGroup struct {\n secondAxis *RingingStringGroup\n exchangeFraction [3]float32",
            )
        ],
    )
    axis = (src / "coupling_axis.go.in").read_text()
    axis = axis[axis.index("func connectAxes") :]
    axis = (
        axis.replace("primaryAxis = nil", "secondAxis = nil")
        .replace("primaryAxis = g", "")
        .replace("secondAxis", "g.secondAxis")
        .replace("exchangeFraction", "g.exchangeFraction")
    )
    patch(
        "piano/fitted.go",
        Path("piano/fitted.go").read_text() + axis,
        [
            (
                "g.reflectIncident(cross, bridge, sample, 0)",
                "g.reflectIncident(cross, bridge, sample, 0)\n if g.secondAxis != nil {exchangeAxes(g)}",
            )
        ],
    )
    access = (src.parent / "globalfit/access.go.in").read_text()
    args = ", rate, loss float64" if variable else ""
    params = "rate, loss" if variable else f"{rate:g}, {loss_scale:g}"
    call = ", job.Exchange, job.Loss" if variable else ""
    edits = [("p.Reset()", f"p.Reset()\n piano.SetStudyAxis(p,n{call})")]
    if variable:
        edits.append(
            ("type Job struct {", "type Job struct {\n Exchange, Loss float64")
        )
    patch(
        "piano/global_study.go",
        access
        + f"\nfunc SetStudyAxis(p *Piano,n int{args}) {{connectAxes(p.ringing.bank.groups[n], {params})}}\n",
        [],
    )
    patch(
        "global_render.go",
        (src.parent / "globalfit/render.go.in").read_text(),
        edits,
    )
    (dst / "overlay.json").write_text(json.dumps({"Replace": overlay}))
    subprocess.run(
        [
            "go",
            "build",
            "-tags",
            "asm",
            f"-overlay={dst}/overlay.json",
            "-o",
            dst / "render",
            "./global_render.go",
        ],
        check=True,
    )
    for name in ("yamaha-c3", "kawai-grand"):
        if (d / name).exists() and not (dst / name).exists():
            (dst / name).symlink_to((d / name).resolve())


if __name__ == "__main__":
    d = Path(sys.argv[1])
    if len(sys.argv) == 2:
        build(d)
    else:
        fit(d / "axis", sys.argv[2], int(sys.argv[3]), 10, baseline=d)
