package physical

import (
	"fmt"
	"math"
)

// Four bending modes confined to the bay between two ribs. These are
// hypotheses for a projected, evenly spaced bridge, not surveyed dimensions.
type ribBoard struct {
	span, offset, gain, load float64
	uniform                  bool
}

func (r ribBoard) shape(key int) float64 {
	if r.uniform {
		return 1
	}
	u := float64(key-21)*13/r.span + r.offset
	return math.Sin(math.Pi * (u - math.Floor(u)))
}

type ribMode struct{ b, a, c, p, q float64 }
type ribBank struct {
	modes  [4]ribMode
	x1, x2 float64
}

// Unit peak bandpasses via bilinear transform, common Q=12.
func newRibBank(span, fs float64) ribBank {
	var bank ribBank
	for i := range bank.modes {
		ratio := (1 + .25*float64(i)) * 130 / span
		hz := 1600 * ratio * ratio
		bank.modes[i] = bandMode(hz, 12, fs)
	}
	return bank
}

func bandMode(hz, q, fs float64) ribMode {
	sn, cs := math.Sincos(2 * math.Pi * hz / fs)
	alpha := sn / (2 * q)
	return ribMode{b: alpha / (1 + alpha), a: 2 * cs / (1 + alpha), c: (1 - alpha) / (1 + alpha)}
}

func (z *ribMode) advance(d float64) float64 {
	v := z.b*d + z.a*z.p - z.c*z.q
	z.q, z.p = z.p, v
	return v
}

func (m *ribBank) step(x float64) float64 {
	d := x - m.x2
	m.x2, m.x1 = m.x1, x
	var sum float64
	for i := range m.modes {
		sum += m.modes[i].advance(d)
	}
	return sum
}

// Radiation uses a single mode-shape factor at the drive point.
// A signed observation gain belongs only to the acoustic output.
func (r ribBoard) radiate(key int, b board3, x []float64) []float64 {
	y := b.apply(x)
	if r.gain != 0 {
		m := newRibBank(r.span, rate)
		gain := r.gain * r.shape(key)
		for i, s := range y {
			y[i] += gain * m.step(s)
		}
	}
	return y
}

type ribLoad struct{ span, strength float64 }
type ribPort struct {
	bank ribBank
	loss float64
}

func (r ribBoard) drivingPoint(key int) ribLoad {
	if r.load == 0 {
		return ribLoad{}
	}
	shape := r.shape(key)
	return ribLoad{r.span, r.load * shape * shape}
}

func (l ribLoad) port(hz float64, n int, wave bool, fs float64) *ribPort {
	return &ribPort{newRibBank(l.span, fs), newPort(hz, l.strength/float64(n), wave, fs).loss}
}

// Each 1-2*bandpass is allpass. Mix their average with the identity
// using the same port normalization and passivity cap as bridgePort.
func (p *ribPort) feedback(sum float64, dim int) float64 {
	return -.5 * min(p.loss, 1/float64(dim)) * p.bank.step(sum)
}

func predictPanel(panel []fittedKey, b board3, target int, r ribBoard) []JointResult {
	out := make([]JointResult, len(panel))
	for i, k := range panel {
		k.localLoad = r.drivingPoint(k.Key)
		e := k.mechanics().predictWith(target, func(x []float64) []float64 { return r.radiate(k.Key, b, x) })
		out[i] = JointResult{Estimate: e, Stiffness: k.s.stiffness, Position: k.s.position}
	}
	return out
}

func (r ribBoard) String() string {
	return fmt.Sprintf("span=%gmm offset=%g uniform=%t gain=%g load=%g", r.span, r.offset, r.uniform, r.gain, r.load)
}

// Freeze the combined mechanics and global radiation. Fit the observing
// path on dry training strikes before allowing any local string feedback.
func spatialStudy(panel []fittedKey, b board3, target int) ([][]JointResult, []string, error) {
	dry := dryStrikes(panel)
	for i := range dry {
		dry[i].dry = b.apply(dry[i].dry)
	}
	base := 0.
	for _, d := range dry {
		e, _ := panel[d.key].Loss(d.layer, d.dry)
		base += e
	}
	base /= float64(len(dry))
	uniform, spatial := ribBoard{}, ribBoard{}
	uc, sc := math.Inf(1), math.Inf(1)
	for _, span := range []float64{104, 130, 156} {
		modes := make([][]float64, len(dry))
		for i, d := range dry {
			m := newRibBank(span, rate)
			modes[i] = make([]float64, len(d.dry))
			for j, x := range d.dry {
				modes[i][j] = m.step(x)
			}
		}
		y := make([]float64, rate)
		for _, offset := range []float64{-1, 0, .25, .5, .75} {
			for _, gain := range []float64{-1, -.5, .5, 1, 2} {
				r := ribBoard{span: span, offset: max(0., offset), gain: gain, uniform: offset < 0}
				var cost float64
				for i, d := range dry {
					k := panel[d.key]
					g := gain * r.shape(k.Key)
					for j, x := range d.dry {
						y[j] = x + g*modes[i][j]
					}
					e, _ := k.Loss(d.layer, y)
					cost += e
				}
				cost /= float64(len(dry))
				if r.uniform && cost < uc {
					uniform, uc = r, cost
				}
				if !r.uniform && cost < sc {
					spatial, sc = r, cost
				}
			}
		}
	}
	loaded, lc := spatial, math.Inf(1)
	trace := ""
	for _, load := range []float64{.5, 2, 8} {
		r := spatial
		r.load = load
		var cost float64
		for _, k := range panel {
			k.localLoad = r.drivingPoint(k.Key)
			cost += k.cost(k.strength, k.hammer, func(x []float64) []float64 { return r.radiate(k.Key, b, x) }, false)
		}
		cost /= float64(len(dry))
		trace += fmt.Sprintf(" load%g=%.8f", load, cost)
		if cost < lc {
			loaded, lc = r, cost
		}
	}
	var out [][]JointResult
	var reports []string
	for i, r := range []ribBoard{{}, uniform, spatial, loaded} {
		score := []float64{base, uc, sc, lc}[i]
		if !finiteCost(score) {
			return nil, nil, fmt.Errorf("invalid spatial cost %d", i)
		}
		out = append(out, predictPanel(panel, b, target, r))
		reports = append(reports, fmt.Sprintf("%s %s train=%.8f", b, r, score))
	}
	reports[3] += trace
	return out, reports, nil
}
