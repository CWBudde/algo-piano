package coupling

import (
	"fmt"
	"math"
	"testing"
)

// Decompose absolute sine velocities by completing the kinetic square.
// The endpoint remainder includes the static spring and the positive
// mass left by the truncated basis. Bins refer to each partial's nominal
// frequency, not to an acoustic spectrum of the coupled modes.
func wireBands(s *System, i int, threshold float64) (low, high, end float64) {
	z := &s.wires[i]
	var u, v float64
	for j, p := range z.shape {
		u += p * s.body[j].x
		v += p * s.body[j].v
	}
	remainder := z.mass
	for j := range z.modes {
		m := &z.modes[j]
		speed := m.v + m.cross/m.mass*v
		e := .5 * (m.mass*speed*speed + m.stiffness*m.x*m.x)
		remainder -= m.cross * m.cross / m.mass
		if m.stiffness/m.mass < threshold {
			low += e
		} else {
			high += e
		}
	}
	return low, high, .5 * (remainder*v*v + z.stiffness*u*u)
}

func TestTrebleTransfer(t *testing.T) {
	keys := developmentKeys(t)
	modes := Pilot(2.56)
	shape := make([][]float64, len(keys))
	var owner []int
	for i, k := range keys {
		shape[i] = control{name: "spatial"}.geometry(k.Key, k.Key, len(modes))
		for range wireCount(k.Key) {
			owner = append(owner, k.Key)
		}
	}
	cut := math.Pow(96000*math.Tan(math.Pi*1200/48000), 2)
	var out []string
	for i, k := range keys {
		if k.Key != 98 && k.Key != 101 {
			continue
		}
		for _, loaded := range []bool{false, true} {
			for _, extra := range []float64{0, 120} {
				observe := func(s *System, n, start, count int) {
					switch n + 1 {
					case 480, 2400, 4800, 9600, 14400, 24000, 43200:
					default:
						return
					}
					var source, low, high, end, board, memory, peak float64
					var receivers [128]float64
					var top int
					for j := range s.wires {
						if j >= start && j < start+count {
							x, _ := s.WireEnergy(j)
							source += x
							continue
						}
						l, h, e := wireBands(s, j, cut)
						low += l
						high += h
						end += e
						a := owner[j]
						receivers[a] += l
						if receivers[a] > peak {
							top, peak = a, receivers[a]
						}
					}
					for j := range s.body {
						board += s.body[j].energy()
					}
					for _, p := range s.loads {
						memory += p.scale * p.memory * p.memory
					}
					stored, _ := s.Energy()
					if !(end >= 0 && math.Abs(stored-source-low-high-end-board-memory) < 1e-14) {
						t.Fatal("band decomposition", stored)
					}
					out = append(out, fmt.Sprintf("%d,%t,%g,%d,%.10g,%.10g,%.10g,%.10g,%.10g,%.10g,%d,%.10g\n", k.Key, loaded, extra, (n+1)/48, source, low, high, end, board, memory, top, peak))
				}
				_, _, _, a := runStrike(keys, i, 32, modes, shape, extra, renderOptions{loaded: loaded, observe: observe})
				if !(a.MaxResidual < 1e-10 && a.Work > 0) {
					t.Fatal(a)
				}
			}
		}
	}
	compareArchive(t, "treble.csv", out)
}
