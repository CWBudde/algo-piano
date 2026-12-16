#!/usr/bin/env python3
"""Apply the extended fit. DWG_CONTRASTS=1 enables the reduced DWG search."""
import os
import subprocess
from pathlib import Path


def change(s, before, after):
    if s.count(before) != 1:
        raise ValueError(before)
    return s.replace(before, after)


def write(p, s):
    p.write_bytes(subprocess.check_output(["gofmt"], input=s.encode()))


# Treble upper partials vanish quickly. Search the full residual bandwidth
# to capture lower board modes once the fundamental is established.
base = Path("scripts/steinway-physical")
p = base / "modal/main.go.in"
s = change(p.read_text(), "f < min(75., .8*f0)", "f < 20")
s = change(s, "bonus := math.Pow(1+math.Pow(f/1500, 2), .72)",
           "bonus := math.Pow(1+math.Pow(f/1500, 2), .23)")
s = change(s, "math.Abs(f-f0) > .05*f0", "math.Abs(f-f0) > .06*f0")
write(p, s)

# Restart from the calibrated standard solution. Allow relatively large
# changes for the fast treble losses. Fit the per-string excitation jointly
# with the three pole parameters so a quiet slow component can outlive
# a louder hammer transient. No new runtime parameters are required.
p = base / "dwg/main.go.in"
s = p.read_text()
start = s.index("func lossPolish()")
head, s = s[:start], s[start:]
s = change(s, "seed := int64(45 + n)", "seed := int64(9251 + n)")
s = change(s, "NewDefaultConfig(9)", "NewDefaultConfig(18)")
s = change(s, "make([]float64, 9)", "make([]float64, 18)")
s = change(s, "c.MaxIterations = 38", "c.MaxIterations = 120")
s = change(s, "s, q, e := distance(ref[l], a.frames(y))", """
                frames := a.frames(y)
                s, q, e := distance(ref[l], frames)
                attack, linear, _ := distance(ref[l][:2], frames[:2])
                cost += .18*attack + .12*linear""")
s = change(s, ".045*math.Abs(tail(y)-tails[l])",
           ".045*min(15.,math.Abs(tail(y)-tails[l]))")
i = s.index("z.Loops[j][1] =")
j = s.index("return score(z)", i)
s = s[:i] + """
                z.Loops[j][1] = clip(base.Loops[j][1]*math.Exp(2.8*x[j]), .06, 65)
                z.Loops[j][2] *= math.Exp(2*x[3+j])
                z.Loops[j][0] += x[6+j] * min(6., base.Loops[j][0]*.0015)
                for l := range 3 {
                    gain := math.Exp(2*x[9+3*l+j])
                    for k := range 24 {
                        z.Force[l][24*j+k] *= gain
                    }
                }
            }
            """ + s[j:]
if os.environ.get("DWG_CONTRASTS") == "1":
    s = change(s, "NewDefaultConfig(18)", "NewDefaultConfig(15)")
    s = change(s, "make([]float64, 18)", "make([]float64, 15)")
    s = change(s, "gain := math.Exp(2*x[9+3*l+j])", """
                    g := contrastOffsets(x[9+2*l], x[10+2*l], [3]float64{2,2,2})
                    gain := math.Exp(g[j])""")
    # Anchor FFT scores discard absolute scale. Fix it before blending, then
    # refresh orientations and regenerate both rate-specific gain tables.
    start = head.index("for l := range 2 {", head.index("func spatial()"))
    end = head.index("for vel := 1;", start)
    s = change(s, "clear(v.Adjust44[:])", """
        clear(v.Adjust44[:])
        for l, vel := range velocities {
            r := rms(render(vel, 9600))
            if !(r > 0) || math.IsInf(r,0) {panic("invalid anchor level")}
            for i := range v.Force[l] {v.Force[l][i] *= levels[l]/r}
        }
        """ + head[start:end])
    helper = Path(__file__).with_name("contrasts") / "coordinates.go.in"
    s += helper.read_text().removeprefix("package main")
write(p, head+s)
