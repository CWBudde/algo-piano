"""Refine treble unison tuning and phases after full_force.py."""
from pathlib import Path
import subprocess

p = Path("scripts/steinway-physical/dwg/main.go.in")
s = p.read_text()
a = s.index("func lossPolish()")
head, s = s[:a], s[a:]
s = s.replace("9251 + n", "21811 + n").replace("NewDefaultConfig(18)", "NewDefaultConfig(28)")
s = s.replace("make([]float64, 18)", "make([]float64, 28)")
s = s.replace("c.MaxIterations = 120", "c.MaxIterations = 165")
s = s.replace("cost += .18*attack + .12*linear", """
                early, ring, _ := distance(ref[l][:5], frames[:5])
                cost += .40*attack + .38*linear + .28*early + .32*ring""")
s = s.replace(".045*min(15.", ".021*min(30.")
s = s.replace("z.Loops[j][0] += x[6+j] * min(6., base.Loops[j][0]*.0015)", """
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
start = head.index("for l := range 2 {", head.index("func spatial()"))
end = head.index("for vel := 1;", start)
s = s.replace("*v = winner", "*v = winner\n"+head[start:end])
p.write_bytes(subprocess.check_output(["gofmt"], input=(head+s).encode()))
