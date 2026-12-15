"""Reproject DWG strikes after loop optimization, on the full_refine.py snapshot."""
from pathlib import Path
import subprocess

path = Path("scripts/steinway-physical/dwg/main.go.in")
s = path.read_text()
a = s.index("func amplitudes(")
b = s.index("func spatial()", a)
c = s.index("func loops()", b)
solver, spatial = s[a:b], s[b:c]
# Keep both initializations, evaluate the actual instrument at checkpoints
# and keep the original excitation unless a complete render improves.
solver = solver.replace("start coeff) coeff", "start coeff, consider func(coeff))")
solver = solver.replace("range 58", "range 144")
solver = solver.replace("clear(y)", """if it==4 || it==16 || it==57 || it==143 { consider(x) }
            clear(y)""")
solver = solver.replace("return winner", "consider(winner)")
spatial = spatial.replace("v.Spatial = true", """v.Spatial = true
        clear(v.Adjust[:])
        clear(v.Adjust44[:])""")
i = spatial.index("var start coeff")
j = spatial.index("for k := range cols", i)
spatial = spatial[:i]+"""
            start:=coeff(v.Force[l])
            for i:=range start {start[i]/=levels[l]}
            best:=math.Inf(1)
            var winner coeff
            consider:=func(x coeff) {
                v.Force[l]=x
                y:=render(vel,96000)
                g:=levels[l]/rms(y[:9600])
                if !(g>0 && g<1e6) {return}
                // Use both short and long windows, with an explicit attack
                // term and a capped contribution from the late noise floor.
                fields:=strings.Fields(metrics(n,l,t,y))
                var m [14]float64
                for i,f:=range fields[2:] {
                    z,err:=strconv.ParseFloat(f,64);must(err);m[i]=z
                }
                cost:=m[6]+.7*m[7]+.02*m[8]+.18*m[9]+.12*m[10]+.15*m[4]+.025*min(15.,m[12])
                if cost<best {
                    best=cost;winner=x
                    for i:=range winner {winner[i]*=g}
                }
            }
            consider(start)
            """+spatial[j:]
i = spatial.index("h := k % 24 / 2")
j = spatial.index("for l := range 2", i)
spatial = spatial[:i]+"""
            }
            amplitudes(cols, ref, start, consider)
            if math.IsInf(best,1){panic("missing force solution")}
            v.Force[l]=winner
        }
        """+spatial[j:]
s = (s[:a] + solver + spatial + s[c:]).replace('"strconv"', '"strconv"; "strings"')
path.write_bytes(subprocess.check_output(["gofmt"], input=s.encode()))
