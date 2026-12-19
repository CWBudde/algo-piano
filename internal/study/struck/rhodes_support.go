package struck

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Low-mode approximation. In the compliant plane the tine and bar share
// one massless root u. In units of the tine modal mass and stiffness,
// 2V=(x-u)^2 + m*b*(z-u)^2 + support*u^2. Eliminate u by force balance
// and mass-normalize z. The perpendicular bending plane has a fixed root.
type rhodesSupport struct {
	Angle, Split, BarHz, Mix float64
	other                    []float64
}

func sharedRoot(hz, barHz, support, mass, angle float64) rhodesSupport {
	kit.Assert(hz > barHz && barHz > 0 && support > 0 && mass > 0 && math.Abs(angle) < 90, "invalid root parameters")
	b := math.Pow(barHz/hz, 2)
	den := 1 + mass*b + support
	a, d, h := 1-1/den, b*(1+support)/den, math.Sqrt(mass)*b/den
	high := (a + d + math.Hypot(a-d, 2*h)) / 2
	low := b * support / (den * high)
	// The high mode has opposite tine and bar signs. Its observed pitch
	// fixes the common time scale, leaving the rigid direction slightly sharp.
	scale := hz / math.Sqrt(high)
	return rhodesSupport{Angle: angle, Split: scale - hz, BarHz: scale * math.Sqrt(low), Mix: .5 * math.Atan2(2*h, a-d) * 180 / math.Pi}
}

// Contact projects onto both axes. Return plane responses divided by
// their excitation factors for the existing orbit pickup rotation.
// The high partials are unchanged and present in both outputs, so their
// lateral component cancels. No second hammer is launched.
func (r *rhodesSupport) project(coords []forkCoordinate, weights []float64, tip *impactContact, dt float64) ([]forkCoordinate, []float64, []float64) {
	s, c := math.Sincos(r.Angle * math.Pi / 180)
	bar := len(coords) - 1
	side := coords[0]
	side.omega += 2 * math.Pi * r.Split
	side.free = forkTransition(side.omega, side.decay, dt)
	side.shape = s * math.Hypot(coords[0].shape, coords[bar].shape)
	coords[0].shape *= c
	coords[bar].shape *= c
	// Reproject all pressure widths, preserving the original strike position.
	sn, cs := math.Sincos(r.Mix * math.Pi / 180)
	for i, row := range tip.Shapes {
		base := math.Hypot(row[0], row[bar])
		row[0], row[bar] = base*c*cs, base*c*sn
		tip.Shapes[i] = append(row, base*s)
	}
	cross := slices.Clone(weights)
	cross[0], cross[bar] = 0, 0
	weights[0] /= c
	weights[bar] /= c
	gain := 0.
	if s != 0 {
		gain = 1 / s
	}
	return append(coords, side), append(weights, 0), append(cross, gain)
}

func (m impactPatch) supportRender(rank int, r rhodesSupport, n int) ([]float64, impactStats) {
	base := m.Tine.Base
	f := base.Orbit.Fork
	a := f.at(rank)
	p := base.Models["both"]
	p.Coupling, p.BarHz = r.Mix, r.BarHz
	p = base.dynamicLoss(rank, p)
	field := base.Orbit.Fields["both"]
	field.Angle = r.Angle
	tip := impactContact{Law: m.Models["both"], support: &r}
	if tip.Law.Width > 0 {
		tip.Shapes = make([][]float64, len(m.Shapes))
		for j, row := range m.Shapes {
			tip.Shapes[j] = slices.Clone(row)
		}
	}
	y := impactMotion(a.Hz, f.Modes, a.Speed, f.Hardness, f.Position, f.Damping, p, nil, m.Tine.Profiles["both"], n, &tip)
	field.pickup(y, y, r.other, f.Gap, 4)
	return y, tip.impactStats
}

// Compare modulation of 100 ms RMS after subtracting the best straight
// line in dB. This detects fluctuations, not their mechanical origin.
func supportRipple(x []float64) []float64 {
	var levels []float64
	for i := sr; i < 5*sr; i += sr / 10 {
		levels = append(levels, transitionDB(kit.RMS(x[i:i+sr/10])))
	}
	mean := kit.Mean(levels)
	var xx, xy float64
	center := float64(len(levels)-1) / 2
	for i, v := range levels {
		t := float64(i) - center
		xx += t * t
		xy += t * (v - mean)
	}
	for i := range levels {
		levels[i] -= mean + (float64(i)-center)*xy/xx
	}
	return levels
}

type supportScore struct {
	Key, Rank                                                                    int
	Model                                                                        string
	Spectral, Attack, Envelope, ReferenceRipple, Ripple, RippleError, DurationMS float64
	Angle, Split, BarHz, Mix                                                     float64
}

func rhodesSupportStudy(args []string) {
	kit.Args(args, 3, 3, "rhodes-support ZIP JOINT NEWDIR")
	root := workspace(args[2])
	kit.Check(os.Mkdir(root, 0700))
	z := kit.Must(zip.OpenReader(args[0]))
	defer z.Close()
	ix := etiCatalog(&z.Reader)
	keys := []int{28, 29, 45}
	kit.Parallel(len(keys), 3, func(i int) {
		k := keys[i]
		var m jointPatch
		kit.Check(json.Unmarshal(kit.Must(os.ReadFile(filepath.Join(args[1], fmt.Sprintf("%d.json", k)))), &m))
		base := m.Base.Tine.Base
		field := base.Orbit.Fields["both"]
		params := base.Models["both"]
		control := jointControl{m.Base.Models["both"].Stiffness, 1, 1}
		phase := rhodesPhaseAnalyzer()
		var rows []supportScore
		var drift []rhodesDrift
		for _, rank := range etiHeldRanks(etiJob{key: k, ranks: jointDense}) {
			x := ix[k][rank-1].decode(root, sr)[:6*sr]
			ref := gapMeasure(x)
			target := supportRipple(x)
			drift = append(drift, phase(x, k, "eti", rank)...)
			score := func(name string, y []float64, stats impactStats, r rhodesSupport) {
				kit.Assert(kit.Finite(y), "invalid support output")
				err := ref.compare(gapMeasure(y))
				ripple := supportRipple(y)
				rms := kit.RMS(ripple)
				for j := range ripple {
					ripple[j] -= target[j]
				}
				rows = append(rows, supportScore{k, rank, name, err.spectral, err.attack, err.envelope, kit.RMS(target), rms, kit.RMS(ripple), stats.DurationMS, r.Angle, r.Split, r.BarHz, r.Mix})
				drift = append(drift, phase(y, k, name, rank)...)
			}
			y, stats := m.render(rank, control, 6*sr)
			score("original", y, stats, rhodesSupport{Angle: field.Angle, Split: field.Split, BarHz: params.BarHz, Mix: params.Coupling})
			hz := base.Orbit.Fork.at(rank).Hz
			for _, v := range []struct {
				name             string
				stiffness, angle float64
			}{
				{"aligned", 100, 0}, {"soft", 30, 1.5}, {"middle", 100, 1.5}, {"stiff", 300, 1.5},
			} {
				r := sharedRoot(hz, params.BarHz, v.stiffness, 10, v.angle)
				y, stats := m.Base.supportRender(rank, r, 6*sr)
				score(v.name, y, stats, r)
			}
		}
		save := func(name string, v any) {
			kit.Check(os.WriteFile(filepath.Join(root, fmt.Sprintf("%d-%s.json", k, name)), kit.Must(json.Marshal(v)), 0600))
		}
		save("scores", rows)
		save("phase", drift)
	})
}
