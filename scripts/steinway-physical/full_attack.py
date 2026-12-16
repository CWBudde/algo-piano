#!/usr/bin/env python3
"""Refine treble unison tuning and phases after full_force.py."""
import subprocess
from pathlib import Path

p = Path("scripts/steinway-physical/dwg/main.go.in")
s = p.read_text()
a = s.index("func lossPolish()")
head, s = s[:a], s[a:]
reduced = "func contrastOffsets(" in s
before, after = (15, 24) if reduced else (18, 28)
if f"NewDefaultConfig({before})" not in s:
    raise ValueError("Expected the joint DWG solver from full_refine.py")
s = s.replace("9251 + n", "21811 + n")
s = s.replace(f"NewDefaultConfig({before})", f"NewDefaultConfig({after})")
s = s.replace(f"make([]float64, {before})", f"make([]float64, {after})")
s = s.replace("c.MaxIterations = 120", "c.MaxIterations = 165")
s = s.replace("cost += .18*attack + .12*linear", """
                early, ring, _ := distance(ref[l][:5], frames[:5])
                cost += .40*attack + .38*linear + .28*early + .32*ring""")
s = s.replace(".045*min(15.", ".021*min(30.")
tuning = "z.Loops[j][0] += x[6+j] * min(6., base.Loops[j][0]*.0015)"
if s.count(tuning) != 1:
    raise ValueError("Unexpected DWG pitch search")
if reduced:
    s = s.replace("z := base", "z := base\n shifts := tuningShifts(n, base.Loops, x[6], x[7], x[8])")
    s = s.replace(tuning, "z.Loops[j][0] += shifts[j]")
else:
    s = s.replace(tuning, """
                // A shared shift follows the measured stretch. Smaller
                // independent moves correct the unison beating.
                limit:=min(21., .006*base.Loops[j][0])
                if n>=107 {limit=49}
                z.Loops[j][0] += x[18]*limit + x[6+j]*min(8., .002*base.Loops[j][0])""")
i = s.index("for k := range 24 {")
j = s.index("}", i)
s = s[:i]+"""
                    si,co:=math.Sincos(1.3*x[19+3*l+j])
                    for k:=range 12 {
                        q:=24*j+2*k
                        u,v:=base.Force[l][q],base.Force[l][q+1]
                        z.Force[l][q]=gain*(co*u-si*v)
                        z.Force[l][q+1]=gain*(si*u+co*v)
                    """+s[j:]
if reduced:
    s = s.replace("x[19+3*l+j]", "x[15+3*l+j]")
else:
    start = head.index("for l := range 2 {", head.index("func spatial()"))
    end = head.index("for vel := 1;", start)
    s = s.replace("*v = winner", "*v = winner\n"+head[start:end])
p.write_bytes(subprocess.check_output(["gofmt"], input=(head+s).encode()))
