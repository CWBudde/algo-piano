package main

import (
	"fmt"
	"math"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/radiation"
)

func TestImpactDrive(t *testing.T) {
	k := calibration{Key: 98, Held: 32, Count: 3, Cents: .6, Hz: 2350, B: .001, Stiffness: 4e9, Position: .11, Low: 55, High: 6000, Decay: 1, Base: 1}
	b := bridgeBody{Reaction: true, Poles: []bridgePole{{400, .2, false}, {360, 1.4, true}}, Gains: []float64{-.25, .35}}
	a := b
	a.Impact = &impactLaw{Compression: .5, Scale: 15}
	for _, wave := range []bool{false, true} {
		f := a.filter(k)
		for _, v := range grandGrid {
			x, h := b.drives(k, v, wave)
			y, p := a.drives(k, v, wave)
			if !slices.Equal(x, y) || math.Abs(kit.Norm(p)/kit.Norm(h)-15*math.Sqrt(80/float64(v))) > 1e-10 {
				t.Fatal("impact drive", v)
			}
			direct := a.render(k, v, wave)
			if !(kit.Norm(kit.Sub(f.render(k, v, wave), direct)) < 1e-10*kit.Norm(direct)) {
				t.Fatal("impact filter mismatch")
			}
		}
		f.plan.Close()
	}
}

// Reweight the *computed* contact force for the action path alone.
// The reference is MIDI 80, with a continuous power of launch speed.
// Scale is a fixed gain to put the narrow mode amplitudes into range.
type impactLaw struct {
	Compression, Scale float64
	Lag                int  `json:",omitempty"`
	Support            bool `json:",omitempty"`
}

func (a impactLaw) apply(k calibration, v int, h, bridge []float64) {
	if a.Support {
		copy(h, bridge)
	}
	if a.Lag > 0 {
		copy(h[a.Lag:], h)
		clear(h[:a.Lag])
	}
	exponent := k.Exponent
	if exponent == 0 {
		exponent = 1
	}
	factor := a.Scale * math.Pow(float64(v)/80, -a.Compression*exponent)
	for j := range h {
		h[j] *= factor
	}
}

func impactModes(long bool) []bridgePole {
	var p []bridgePole
	for j := range 16 {
		hz := 160 * math.Pow(5, float64(j)/16)
		p = append(p, bridgePole{hz, .37, true})
		if long {
			p = append(p, bridgePole{hz, 1.4, true})
		}
	}
	return p
}

// Add modes to a frozen parent and fit just the new terms. A single
// acoustic law covers the keyboard, with spatially varying residues.
func (r *fieldState) impactFit(train [][]trainingPair, mode string, nodes int, law impactLaw, p []bridgePole) {
	r.Nodes = slices.Clone(r.Nodes)
	for l, held := range grandGrid {
		var idx []int
		var shapes [][]float64
		for i, k := range r.Keys {
			if k.Held != held {
				continue
			}
			idx = append(idx, i)
			for _, pole := range r.Bodies[i].Poles {
				if pole.Action {
					panic("impact path already present")
				}
			}
			w := fieldShape(k.Key, mode, nodes)
			for range 4 {
				shapes = append(shapes, w)
			}
		}
		if len(idx) != 24 {
			panic("incomplete fold")
		}
		strike := func(j int) radiation.Strike {
			i := idx[j/4]
			k := r.Keys[i]
			x := train[i][j/2%2]
			if x.velocity == held {
				panic("impact leakage")
			}
			b := r.Bodies[i]
			dry, h := b.drives(k, x.velocity, j%2 == 1)
			s := radiation.Strike{Base: b.mix(k, dry, h), Mono: x.ref.mono, Power: x.ref.power}
			law.apply(k, x.velocity, h, dry)
			for _, pole := range p {
				s.Modes = append(s.Modes, pole.response(k, nil, h))
			}
			return s
		}
		gains := radiation.FitField(shapes, strike, make([]float64, nodes*len(p)), 3, .00002, 64)
		if len(r.Nodes) > 0 {
			old := r.Nodes[l]
			size := len(r.Bodies[idx[0]].Poles)
			if len(old) != nodes*size {
				panic("different impact geometry")
			}
			var joint []float64
			for j := range nodes {
				joint = append(joint, old[j*size:(j+1)*size]...)
				joint = append(joint, gains[j*len(p):(j+1)*len(p)]...)
			}
			r.Nodes[l] = joint
		}
		for j, i := range idx {
			b := &r.Bodies[i]
			b.Impact = &law
			b.Poles = append(slices.Clone(b.Poles), p...)
			b.Gains = append(slices.Clone(b.Gains), radiation.FieldMix(shapes[j*4], gains)...)
		}
		r.TrainingRenders += len(shapes)
	}
}

func TestFieldImpact(t *testing.T) {
	dir, d, b := fieldInput(t)
	parent := loadField(dir, "factory-144")
	train := d.Data.training()
	for _, long := range []bool{false, true} {
		for j, c := range []float64{0, .5, .9} {
			name := fmt.Sprintf("impact-%t-%d", long, j)
			fieldRun(t, dir, name, parent, d, b, func(r *fieldState) {
				r.impactFit(train, "split", 8, impactLaw{Compression: c, Scale: 15}, impactModes(long))
			})
		}
	}
}

// Same number of fitted gains. Vary only the second decay family, or
// give the same additional budget to shorter modes between existing ones.
func impactBank(variant string) []bridgePole {
	p := impactModes(true)
	for i := 1; i < len(p); i += 2 {
		switch variant {
		case "interleaved":
			p[i].T60 = .37
			p[i].Hz *= math.Pow(5, 1./32)
		case "cap":
			p[i].T60 = .85
		case "dual":
		case "shorter":
			p[i].T60 = 1.1
		case "longer":
			p[i].T60 = 1.8
		case "tilt":
			p[i].T60 = kit.Clip(1.4*math.Pow(360/p[i].Hz, .85), .5, 2)
		case "reverse":
			p[i].T60 = kit.Clip(1.4*math.Pow(p[i].Hz/360, .85), .5, 2)
		default:
			panic("unknown decay family")
		}
	}
	return p
}

var impactVariants = []string{"interleaved", "cap", "dual", "shorter", "longer", "tilt", "reverse"}

func TestFieldRates(t *testing.T) {
	dir, d, b := fieldInput(t)
	parent := loadField(dir, "factory-144")
	train := d.Data.training()
	for _, variant := range impactVariants {
		a := fieldRun(t, dir, "rate-"+variant, parent, d, b, func(r *fieldState) {
			r.impactFit(train, "split", 8, impactLaw{Compression: 0, Scale: 15}, impactBank(variant))
		})
		if variant == "dual" {
			actionCompare(t, loadField(dir, "impact-true-0").Rows, a.Rows)
		}
	}
}

func TestImpactArrival(t *testing.T) {
	for _, support := range []bool{false, true} {
		law := impactLaw{Scale: 2, Lag: 3, Support: support}
		h, b := []float64{1, 2, 3, 4, 5}, []float64{5, 4, 3, 2, 1}
		law.apply(calibration{}, 80, h, b)
		want := []float64{0, 0, 0, 2, 4}
		if support {
			want = []float64{0, 0, 0, 10, 8}
		}
		if !slices.Equal(h, want) || b[0] != 5 {
			t.Fatal(h)
		}
	}
}

func TestFieldArrival(t *testing.T) {
	dir, d, b := fieldInput(t)
	parent := loadField(dir, "arc-12")
	train := d.Data.training()
	for _, arm := range []struct {
		name string
		law  impactLaw
	}{
		{"delay-04", impactLaw{Scale: 15, Lag: 4 * 48}},
		{"delay-12", impactLaw{Scale: 15, Lag: 12 * 48}},
		{"delay-24", impactLaw{Scale: 15, Lag: 24 * 48}},
		{"delay-40", impactLaw{Scale: 15, Lag: 40 * 48}},
		{"support-low", impactLaw{Scale: 1.5, Support: true}},
		{"support-15", impactLaw{Scale: 15, Support: true}},
		{"support-150", impactLaw{Scale: 150, Support: true}},
	} {
		r := fieldRun(t, dir, arm.name, parent, d, b, func(r *fieldState) {
			r.impactFit(train, "arc", 12, arm.law, impactBank("dual"))
		})
		if !r.coherent("arc", 12) {
			t.Fatal("mixed arrival arms")
		}
	}
}

// Remove both impact families, retaining the warmed bridge field. Refit
// the same 32 gains per position from zero with either force as input.
func TestFieldDrive(t *testing.T) {
	dir, d, b := fieldInput(t)
	parent := loadField(dir, "loop-07-strike")
	const n = 80
	p := impactBank("dual")
	if !parent.coherent("arc", 12) {
		t.Fatal("unexpected response")
	}
	train := d.Data.training()
	for _, support := range []bool{false, true} {
		for i, scale := range []float64{1.5, 15} {
			name := fmt.Sprintf("drive-%t-%d", support, i)
			r := fieldRun(t, dir, name, parent, d, b, func(r *fieldState) {
				for j := range r.Bodies {
					bank := &r.Bodies[j]
					if !slices.Equal(bank.Poles[n:], p) {
						t.Fatal("changed impact bank")
					}
					bank.Poles, bank.Gains, bank.Impact = bank.Poles[:n], bank.Gains[:n], nil
				}
				r.Nodes = slices.Clone(r.Nodes)
				for l, row := range r.Nodes {
					var joint []float64
					for i := range 12 {
						first := i * (n + len(p))
						joint = append(joint, row[first:first+n]...)
					}
					r.Nodes[l] = joint
				}
				if !r.coherent("arc", 12) {
					t.Fatal("lost original field")
				}
				r.impactFit(train, "arc", 12, impactLaw{Scale: scale, Support: support}, p)
			})
			if !r.coherent("arc", 12) {
				t.Fatal("mismatched drive")
			}
		}
	}
}
