package main

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/coupling"
)

// Retain the successful 0.25 m/s controller. Regulation changes flight,
// not the command. MIDI 32 and up use the same nominal anchors as Level.
func combinedSpeed(k calibration, v, gap float64) float64 {
	speed := 0.
	if v >= 32 {
		speed = oldSpeed(k, int(v))
	} else {
		speed = fractionalImpact(k, v, .25, .6)
	}
	if gap == letOff {
		return speed
	}
	return coupling.Flight(coupling.ReleaseSpeed(speed, letOff, launchG), gap, launchG).Speed
}

func combinedGap(g int) float64 {
	if g == 4 {
		return letOff
	}
	return .0254 / 32 * (1 + float64(g)/8)
}

func (b *feltBench) combinedStep(x feltSetting, limit float64) feltStep {
	var d feltStep
	for _, g := range []int{4, 8, 0} {
		gap := combinedGap(g)
		end := 32
		if g == 4 {
			end = 127
		}
		var prev, wide, first float64
		for v := 1; v <= end; v++ {
			f := b.mech.Forces(x.K, x.S, combinedSpeed(x.K, float64(v), gap), launchG, gap)
			if f == nil {
				return feltStep{Peak: 100}
			}
			y := b.attack.render(f, 4800)
			a, w := reactionH1(x.K, y, 1), kit.DB20(kit.RMS(y))
			if !(math.Abs(a) < 1000 && math.Abs(w) < 1000) {
				panic("bad sweep")
			}
			if v == 1 {
				first = w
			} else {
				d.Peak = max(d.Peak, math.Abs(a-prev), math.Abs(w-wide))
				if d.Peak > limit {
					return d
				}
			}
			if g == 4 && v == 32 {
				d.Range = w - first
			}
			prev, wide = a, w
		}
	}
	return d
}

type combinedSearch struct {
	X                                    feltSetting
	Before, After, Peak, Rise, StartRise float64
	Scored, Screened, Accepted           int
}

func (b *feltBench) adjustContact(x feltSetting, train []trainingPair, seed uint64) combinedSearch {
	start := b.combinedStep(x, 100)
	initial := b.train(x, train)
	if !(initial < 100 && start.Peak < 100) {
		panic("bad seed")
	}
	out := combinedSearch{X: x, Before: initial, After: initial, Peak: start.Peak, Rise: start.Range, StartRise: start.Range}
	rng := rand.New(rand.NewPCG(seed, 691))
	for i := range 1536 {
		y := feltProposal(x, out.X, i, "depth", rng)
		if rng.IntN(2) == 0 {
			y = out.X
			delta := math.Exp2(-float64(rng.IntN(7))) * rng.NormFloat64()
			switch rng.IntN(6) {
			case 0:
				y.K.GapLeft = kit.Clip(y.K.GapLeft+delta*3e-5, -.00015, .00015)
			case 1:
				y.K.GapRight = kit.Clip(y.K.GapRight+delta*3e-5, -.00015, .00015)
			case 2:
				y.K.Stiffness = kit.Clip(y.K.Stiffness*math.Exp(.1*delta), 1e9, 64e9)
			case 3:
				y.K.RateLoss = kit.Clip(y.K.RateLoss+delta*.1, 0, .75)
			case 4:
				y.S.RateSpeed = kit.Clip(y.S.RateSpeed*math.Exp(delta), .01, 1)
			case 5:
				y.S.Gradient = kit.Clip(y.S.Gradient+delta*1500, 0, 12000)
			}
		} else if rng.IntN(3) == 0 {
			y.S.Gradient = math.Exp(5 + 4*rng.Float64())
		}
		if y == out.X {
			continue
		}
		cost := b.train(y, train)
		out.Scored++
		if cost >= out.After {
			continue
		}
		out.Screened++
		d := b.combinedStep(y, 2.85)
		if d.Peak > 2.85 || math.Abs(d.Range-start.Range) > 1.5 {
			continue
		}
		out.Accepted++
		out.X, out.After, out.Peak, out.Rise = y, cost, d.Peak, d.Range
	}
	return out
}

func combinedBanks(dir string, r fieldState, name string, omit bool) fieldState {
	s := r.fork()
	fields := map[[2]int]combinedField{}
	var factors map[int][]float64
	if name == "combined" || name == "geometry" || name == "joint" || name == "limited-projected" {
		factors = combinedProjection(r.Bodies[0].Poles)
	}
	for i, k := range r.Keys {
		skip := -1
		if omit {
			skip = fieldOmit(k.Key)
		}
		id := [2]int{k.Held, skip}
		field, ok := fields[id]
		if !ok {
			c := combinedFit{Name: name, Held: k.Held, Skip: skip}
			field = combinedField{c.load(dir), factors}
			fields[id] = field
		}
		s.Bodies[i].Gains = field.gains(k.Key)
	}
	return s
}

func TestCombinedContact(t *testing.T) {
	runContactSearch(t, "combined", "contacts.json")
}

func TestMatchedContact(t *testing.T) {
	runContactSearch(t, "hammer", "matched.json")
}

func runContactSearch(t *testing.T, field, filename string) {
	dir, r := launchState(t)
	_, d, _ := fieldInput(t)
	train := d.Data.training()
	checkIdentificationSplit(r.Keys, train)
	x := combinedSettings(dir, r, true)
	s := combinedBanks(dir, r, field, false)
	rows := make([]combinedSearch, len(x))
	kit.Parallel(len(x), runtime.GOMAXPROCS(0), func(i int) {
		p, n := feltPanel(s, r.Keys[i], x[i])
		b := p.prepare(n)
		defer b.close()
		rows[i] = b.adjustContact(x[i], train[i], uint64(712300+i))
		z := rows[i]
		t.Logf("%d %d %.6f -> %.6f peak %.4f accepted %d", z.X.K.Key, z.X.K.Held, z.Before, z.After, z.Peak, z.Accepted)
	})
	kit.Check(os.WriteFile(filepath.Join(dir, filename), kit.Must(json.Marshal(rows)), 0600))
}

func combinedContacts(dir string, r fieldState) []feltSetting {
	x, _ := loadContactSearch(dir, r, "contacts.json")
	return x
}

func loadContactSearch(dir string, r fieldState, filename string) ([]feltSetting, []combinedSearch) {
	var rows []combinedSearch
	kit.Check(json.Unmarshal(kit.Must(os.ReadFile(filepath.Join(dir, filename))), &rows))
	if len(rows) != len(r.Keys) {
		panic("wrong number of contacts")
	}
	x := make([]feltSetting, len(rows))
	for i, row := range rows {
		x[i] = row.X
		k := r.Keys[i]
		check := x[i].K
		check.GapLeft, check.GapRight, check.RateLoss, check.Stiffness = k.GapLeft, k.GapRight, k.RateLoss, k.Stiffness
		if check != k || !(row.Before >= row.After && math.Abs(row.Rise-row.StartRise) <= 1.5) {
			panic("contact drift")
		}
	}
	return x, rows
}

func TestCombinedRecalibrate(t *testing.T) {
	dir, r := launchState(t)
	_, d, _ := fieldInput(t)
	train := d.Data.training()
	checkIdentificationSplit(r.Keys, train)
	x := combinedContacts(dir, r)
	factors := combinedProjection(r.Bodies[0].Poles)
	kit.Parallel(3, 3, func(l int) {
		c := combinedFit{Name: "combined", Held: grandGrid[l], Skip: -1}
		field := combinedField{nodes: c.load(dir), factors: factors}
		c.Name = "joint"
		c.calibrate(r, train, x, field, 192).save(dir)
		t.Log("recalibrated", c.Held)
	})
}

func TestCombinedLaunch(t *testing.T) {
	for _, k := range []calibration{{}, {Top: 5, Exponent: 1.25}} {
		for g := range 9 {
			speeds := make([]float64, 127)
			for j := range speeds {
				v := j + 1
				speeds[j] = combinedSpeed(k, float64(v), combinedGap(g))
				if !(speeds[j] > 0) || g == 4 && v >= 32 && speeds[j] != oldSpeed(k, v) {
					t.Fatal(g, v)
				}
				if math.Abs(speeds[j]-coupling.Flight(coupling.ReleaseSpeed(launchCurve(k, v, .25, .6), letOff, launchG), combinedGap(g), launchG).Speed) > 1e-12 {
					t.Fatal("launch mismatch", g, v)
				}
			}
			if !slices.IsSorted(speeds) {
				t.Fatal(fmt.Sprint(speeds))
			}
		}
	}
}
