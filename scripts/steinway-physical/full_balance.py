"""Reweight the treble solve after full_refine.py using the measured decay."""
from pathlib import Path
import subprocess

p = Path("scripts/steinway-physical/modal/main.go.in")
s = p.read_text()
needle = "for k, r := range []float64{.65, 3.8, 17, 75} {"
if s.count(needle) != 1:
    raise ValueError("Unexpected Modal study version")
s = s.replace(needle, """
    // Normalize relative to a smoothed three-layer RMS envelope. Cap
    // amplification at 20 dB, preserve the attack and taper the weight
    // beyond the 2 s scoring window. Apply the same weights to the
    // source and atom dictionaries, including derivative projections.
    cumulative := make([]float64, len(s.err)+1)
    for i, x := range s.err {
        w := 1 + min(3., float64(i)/sr)
        cumulative[i+1] = cumulative[i] + (x[0]*x[0]+x[1]*x[1]+x[2]*x[2])/(3*w*w)
    }
    for i:=range s.err {
        t:=float64(i)/sr
        lo,hi:=max(0,i-sr/12),min(len(s.err),i+sr/12)
        power:=(cumulative[hi]-cumulative[lo])/float64(hi-lo)
        attack:=clip((t-.05)/.18,0,1)
        weight:=1+attack*(math.Pow(max(.0001,min(1.,power)),-.25)-1)
        weight*=1-.65*clip((t-2)/.8,0,1)
        ratio:=weight/(1+min(3.,t))
        s.scale[i]*=ratio
        for l:=range 3 {s.err[i][l]*=ratio}
    }
    """ + needle)
s = s.replace('bonus := math.Pow(1+math.Pow(f/1500, 2), .23)', 'bonus := 1.')
p.write_bytes(subprocess.check_output(["gofmt"], input=s.encode()))
