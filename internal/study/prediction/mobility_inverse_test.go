package main

import (
	"cmp"
	"encoding/json"
	"fmt"
	"math"
	"math/cmplx"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/coupling"
)

// Infer a coarse body from the previous effective load. No spectral
// residuals, bridge taps or key-dependent gains are added. All 8
// coordinates move the whole plate in one training fold.
type plateMove [8]float64

func (v plateMove) build(full bool) mobilityBoard {
	p := mobilityPlates[0]
	p.aspect += .4 * v[2]
	p.damping *= math.Exp2(.5 * v[3])
	if !full {
		p.level = 0
	}
	return p.build(v)
}

// The coarse frequency integral uses all positions at every eighth key
// and 190 frequencies. Exact 1 Hz normalization in each final solve.
func coarseMobility(b mobilityBoard) float64 {
	var total float64
	for key := 25; key <= 101; key += 8 {
		for j := range 190 {
			total += cmplx.Abs(b.response(key, key, 52.5+5*float64(j)))
		}
	}
	return total / (10 * 190)
}

// In-phase decay rate and reactive shift of an isolated partial, using
// first-order loading. Both expressions refer to amplitude in 1/s.
// Approximation only. Actual selection of mechanics uses full strikes.
func plateRates(b mobilityBoard, k calibration, mass float64, n int) (added, old complex128) {
	j := float64(n)
	f := k.Hz * j * math.Sqrt((1+k.B*j*j)/(1+k.B))
	t := math.Pi * f / 48000
	c := 4 * mass * math.Pow(f/j*math.Sin(t)/t, 2)
	corner := k.Corner
	if corner == 0 {
		corner = 1200
	}
	a := math.Exp(-2 * math.Pi * corner / 48000)
	z := cmplx.Exp(complex(0, 2*t))
	return complex(c, 0) * b.response(k.Key, k.Key, f), complex(.75*k.Strength*(1-a), 0) * (z + 1) / (z - complex(a, 0))
}

func inverseCost(b mobilityBoard, keys []calibration, scale float64) float64 {
	var total float64
	for _, k := range keys {
		var cost, weight float64
		for n := 1; n <= 12 && float64(n)*k.Hz < 6800; n++ {
			a, z := plateRates(b, k, coupling.ScaleMass(k.Key), n)
			a *= complex(scale, 0)
			// The passive residual can fill some missing dissipation but
			// cannot remove excess. A change of tension absorbs a common
			// shift in the fundamental. Other partials can move differently.
			e := real(a - z)
			u := imag(a - z)
			w := 1 / float64(n)
			cost += w * (math.Log1p(e*e)*mapPenalty(e) + .18*math.Log1p(u*u))
			weight += w
		}
		total += cost / weight
	}
	return total / float64(len(keys))
}

func mapPenalty(excess float64) float64 {
	if excess < 0 {
		return .15
	}
	return 1
}

type plateSearch struct {
	Input        string
	Held         int
	Moves        []plateMove
	Scores       []float64
	Start, Final float64
}

func inverseBoard(t *testing.T, dir string, seed fieldState) mobilityBoard {
	t.Helper()
	out := mobilityBoard{Name: "inferred", Split: map[int]mobilityBoard{}}
	for _, held := range grandGrid {
		var keys []calibration
		for _, k := range seed.Keys {
			if k.Held == held {
				keys = append(keys, k)
			}
		}
		if len(keys) != 24 {
			t.Fatal("missing keys")
		}
		path := filepath.Join(dir, fmt.Sprintf("inverse-%d.json", held))
		h := campaignHash(keys)
		var s plateSearch
		if data, err := os.ReadFile(path); err == nil {
			kit.Check(json.Unmarshal(data, &s))
			if s.Input != h || s.Held != held || len(s.Moves) != 25 || len(s.Scores) != 25 {
				t.Fatal("inverse checkpoint")
			}
		} else {
			if !os.IsNotExist(err) {
				t.Fatal(err)
			}
			s.Input, s.Held = h, held
			s.Start = inverseCost(plateMove{}.build(true), keys, 1)
			r := rand.New(rand.NewPCG(442, 993))
			type candidate struct {
				v    plateMove
				cost float64
			}
			pop := make([]candidate, 192)
			for i := 1; i < len(pop); i++ {
				for j := range pop[i].v {
					pop[i].v[j] = 2*r.Float64() - 1
				}
			}
			for g := range 25 {
				kit.Parallel(len(pop), runtime.GOMAXPROCS(0), func(i int) {
					if g > 0 && i < 16 {
						return
					}
					b := pop[i].v.build(false)
					pop[i].cost = inverseCost(b, keys, .00066/coarseMobility(b))
				})
				slices.SortStableFunc(pop, func(a, b candidate) int { return cmp.Compare(a.cost, b.cost) })
				s.Moves = append(s.Moves, pop[0].v)
				s.Scores = append(s.Scores, pop[0].cost)
				for i := 16; i < len(pop); i++ {
					v := pop[r.IntN(16)].v
					a, c := pop[r.IntN(48)].v, pop[r.IntN(48)].v
					for j := range v {
						if r.Float64() < .45 {
							v[j] = kit.Clip(v[j]+.45*(a[j]-c[j])+.3*r.NormFloat64()*math.Exp2(-float64(g)/6), -1, 1)
						}
					}
					pop[i].v = v
				}
			}
			s.Final = inverseCost(s.Moves[24].build(true), keys, 1)
			kit.Check(os.WriteFile(path+".tmp", kit.Must(json.Marshal(s)), 0600))
			kit.Check(os.Rename(path+".tmp", path))
		}
		b := s.Moves[24].build(true)
		for i, v := range s.Moves {
			if kit.Peak(v[:]) > 1 || i > 0 && s.Scores[i] > s.Scores[i-1] {
				t.Fatal("bad inverse path")
			}
			q := v.build(false)
			if inverseCost(q, keys, .00066/coarseMobility(q)) != s.Scores[i] {
				t.Fatal("inverse search drift")
			}
		}
		if inverseCost(b, keys, 1) != s.Final || !(s.Final < s.Start) {
			t.Fatal("no surrogate improvement")
		}
		out.Split[held] = gaugeBoard(b)
		t.Log("inverse", held, s.Start, s.Final, s.Moves[24])
	}
	return out
}

func TestMobilityInverse(t *testing.T) {
	dir, d, _ := fieldInput(t)
	seed := loadField(dir, "loop-07-strike")
	b := inverseBoard(t, dir, seed)
	ini := b
	ini.Name += "-initial"
	ini.run(t, dir, d, []mobilityStage{{0, 1, "locked", false}})
	b.run(t, dir, d, longSchedule())
}

// Hold the complete 448-proposal mechanism and acoustic field fixed.
// Independently perturb the support and restore the same mean magnitude.
func nudgePlate(b mobilityBoard, kind string) mobilityBoard {
	out := b
	out.Name += "-" + kind
	if b.Split != nil {
		out.Split = map[int]mobilityBoard{}
		for v, c := range b.Split {
			out.Split[v] = nudgePlate(c, kind)
		}
		return out
	}
	out.Modes = slices.Clone(b.Modes)
	for j := range out.Modes {
		m := &out.Modes[j]
		switch kind {
		case "lower", "upper":
			ratio := .99
			if kind == "upper" {
				ratio = 1.01
			}
			m.Hz *= ratio
			m.Loss *= ratio
		case "broader":
			if j < 80 {
				m.Loss *= math.Sqrt2
			}
		case "narrower":
			if j < 80 {
				m.Loss /= math.Sqrt2
			}
		default:
			panic("unknown displacement")
		}
	}
	factor := out.meanMobility() / .00066
	for i := range out.Modes {
		out.Modes[i].Mass *= factor
	}
	return out
}

func TestMobilitySensitivity(t *testing.T) {
	dir, d, _ := fieldInput(t)
	seed := loadField(dir, "loop-07-strike")
	for _, b := range []mobilityBoard{gaugeBoard(mobilityPlates[0].board()), inverseBoard(t, dir, seed)} {
		r := b.trained(t, dir, d, longSchedule())
		for _, kind := range []string{"lower", "upper", "narrower", "broader"} {
			c := nudgePlate(b, kind)
			fit := c.fit(t, dir, c.Name, seed, r, d.Data.training(), mobilityStage{0, 1, "locked", false}, 13)
			c.check(t, dir, c.Name, d, fit)
		}
	}
}
