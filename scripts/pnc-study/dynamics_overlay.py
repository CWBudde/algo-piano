#!/usr/bin/env python3
"""Overlay the pinned renderer with optional note-on correction tables."""

import json
import sys
from pathlib import Path

root = Path(sys.argv[1])
engine = root / "engine"
out = root / "dynamics"
out.mkdir(exist_ok=True)
replace = {}


def add(name, source, edits):
    text = source.read_text()
    for before, after in edits:
        if text.count(before) != 1:
            raise ValueError(f"{name}: unexpected source at {before}")
        text = text.replace(before, after)
    dest = out / Path(name).name
    dest.write_text(text)
    replace[str(engine / name)] = str(dest)


bank = "internal/physicalfit/bank.go"
add(
    bank,
    engine / bank,
    [
        (
            "type Note struct {",
            """// Indexed by MIDI velocity. Multipliers are linear, not dB.
type Dynamics struct {
    Band [128][12]float32
    Gain, Gain44 [128]float32
}

func (d *Dynamics) Scale(vel, band int, sr float64) float64 {
    if d == nil { return 1 }
    gain := d.Gain[vel]
    if sr == 44100 { gain = d.Gain44[vel] }
    return float64(gain*d.Band[vel][band])
}

type Note struct {
    Dynamics *Dynamics""",
        )
    ],
)
fit = "piano/fitted.go"
add(
    fit,
    engine / fit,
    [
        (
            "ev.modalWeights[i] = complex64(c * inv / resp)",
            """band := min(11,max(0,int(math.Round(p.Hz / float64(midiNoteToFreq(ev.note))))-1))
            ev.modalWeights[i] = complex64(c * inv / resp * complex(v.Dynamics.Scale(vel,band,sr),0))""",
        ),
        (
            "weights[k] = float32(math.Hypot(a, b))",
            "weights[k] = float32(math.Hypot(a, b)*v.Dynamics.Scale(vel,k,sr))",
        ),
    ],
)
add(
    "piano/pnc_render_test.go",
    Path("render_test.go.txt"),
    [
        (
            "// Read a private copy",
            """func pncEngine(t *testing.T, dir string, model StringModel, condition string, chords []pncChord) *Piano {
    return pncEngineRate(t,dir,model,condition,chords,pncRate)
}
// Read a private copy""",
        ),
        (
            "func pncEngine(t *testing.T, dir string, model StringModel, condition string, chords []pncChord) *Piano {\n\tf, err",
            "func pncEngineRate(t *testing.T, dir string, model StringModel, condition string, chords []pncChord, rate int) *Piano {\n\tf, err",
        ),
        ("NewPiano(pncRate, 16, p)", "NewPiano(rate, 16, p)"),
    ],
)
replace[str(engine / "piano/dynamics_test.go")] = str(
    Path("dynamics_test.go.txt").resolve()
)
(out / "overlay.json").write_text(json.dumps({"Replace": replace}))
