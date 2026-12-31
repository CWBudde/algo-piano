package main

import (
	"fmt"
	"math"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Can a key take its strings and hammer from the fitted keys on both sides?
// The reason was that playback needs all 88 keys and only some can be
// fitted. That is wrong, because recordings exist for every key from 24 to
// 107. This was noticed after the result was known.
//
// Every plain development key from 43 to 88 has one setting that has heard pp, mf and ff,
// from three_dynamics_test.go and outer_keys_test.go. No fit is made here.
//
// Each of the 13 keys between them gives up parts of its setting and takes
// them from the next key on each side in neighbourKeys, by distance in
// semitones, in log units where the search uses them. Pitch and soundboard
// stay its own. All keys have the model without the second direction of the
// strings, so 88 lends the setting of its first run.
//
//	own      keeps all
//	both     takes all parts
//	strings  takes tuning, decay, bridge and stretch
//	hammer   takes contact and law
//	nearest  copies all parts of the nearer key, the lower one if level
//
// The other arms take one part alone. They show which numbers cause the loss.
//
// The rules were fixed before the first score. Taking over strings and
// hammer is good enough if the mean of both over the 13 keys, the three
// dynamics, fields and streams is
//
//  1. at most neighbourGoal, the goal of the campaign for strikes that were
//     not heard, because the key has given up all that its fit has heard,
//
//  2. below the mean of the settings that these keys had before they were
//     fitted to three dynamics, named old in the two studies.
//
// The soundboard has heard the key, so this is still no test of a key that
// has never been recorded.
const neighbourGoal = .25

var neighbourKeys = slices.Concat(outerLow, middleDirectionKeys, outerHigh[:1])

// neighbourParts lists the axes of secondAxes in each part of the strings.
// Stretch, contact and law are not among these axes.
var neighbourParts = map[string][]int{
	"tuning":  {0, 1},       // spread of the three wires
	"decay":   {3, 4, 5, 9}, // of each wire and with frequency
	"bridge":  {6, 7, 8},    // common load
	"stretch": nil,          // of the partials
	"contact": nil,          // strike point and hammer mass
	"law":     nil,          // of the felt and the launch
}

var neighbourArms = []struct {
	name  string
	parts []string
}{
	{"own", nil},
	{"both", []string{"tuning", "decay", "bridge", "stretch", "contact", "law"}},
	{"strings", []string{"tuning", "decay", "bridge", "stretch"}},
	{"hammer", []string{"contact", "law"}},
	{"nearest", []string{"tuning", "decay", "bridge", "stretch", "contact", "law"}},
	{"tuning", []string{"tuning"}},
	{"decay", []string{"decay"}},
	{"bridge", []string{"bridge"}},
	{"stretch", []string{"stretch"}},
	{"contact", []string{"contact"}},
	{"law", []string{"law"}},
}

func neighbourBlend(a, b, t float64, log bool) float64 {
	if log {
		return a * math.Pow(b/a, t)
	}
	return a + t*(b-a)
}

// neighbourTake gives p, the point of f, parts of the points lo and hi. T is
// the share of hi. Values lists the strings of a point as f does.
func neighbourTake(f *secondFit, p, lo, hi jointPoint, t float64, parts []string) jointPoint {
	hz := p.X.K.Hz
	v, a, b := f.values(&p), f.values(&lo), f.values(&hi)
	for _, name := range parts {
		ids, ok := neighbourParts[name]
		kit.Assert(ok, "neighbour part")
		for _, i := range ids {
			x := f.axis(i)
			v[i] = kit.Clip(neighbourBlend(a[i], b[i], t, x.log), x.lo, x.hi)
		}
	}
	p = f.with(p, v)
	k := &p.X.K
	k.Hz = hz
	if slices.Contains(parts, "stretch") {
		k.B = neighbourBlend(lo.X.K.B, hi.X.K.B, t, true)
	}
	if slices.Contains(parts, "contact") {
		least, most := threeMass(*k)
		k.Position = neighbourBlend(lo.X.K.Position, hi.X.K.Position, t, false)
		k.Mass = kit.Clip(neighbourBlend(lo.X.K.Mass, hi.X.K.Mass, t, true), least, most)
	}
	if slices.Contains(parts, "law") {
		w := omitBetween(lo.X, hi.X, k.Key)
		if t == 0 || t == 1 {
			w = lawFrom([]feltSetting{map[float64]feltSetting{0: lo.X, 1: hi.X}[t]})
		}
		p.X = f.run.apply(w, p.X)
	}
	return p
}

// TestNeighbourKeysVerify scores all arms. FIELD_RUN holds the fits to all
// three dynamics of both studies.
func TestNeighbourKeysVerify(t *testing.T) {
	in, d := lawData(t)
	type place struct{ key, field, stream int }
	fits, best := map[place]*threeFit{}, map[place]jointPoint{}
	all := slices.Concat(threeLoad(in, d, func(n int) bool { return n%len(threeArms) == 2 }),
		outerLoad(in, d, func(n int) bool { return n < 162 && n%len(outerArms) == 2 }))
	for _, f := range all {
		at := place{f.run.Key, f.run.Held, f.run.Stream}
		if !slices.Contains(neighbourKeys, at.key) {
			continue
		}
		c := limitsRead[threeState](f.path(in.dir)).Chains
		fits[at], best[at] = f, c[threeOrder(c)[0]].Keys[0]
	}
	kit.Assert(len(fits) == 6*len(neighbourKeys), "neighbour coverage")
	var jobs []place
	for stream := range lawStreams {
		for _, field := range heightsSplits {
			for _, key := range neighbourKeys[1 : len(neighbourKeys)-1] {
				jobs = append(jobs, place{key, field, stream})
			}
		}
	}
	rows := make([]string, len(jobs)*len(neighbourArms))
	kit.Parallel(len(rows), runtime.GOMAXPROCS(0), func(n int) {
		at, arm := jobs[n/len(neighbourArms)], neighbourArms[n%len(neighbourArms)]
		f, i := fits[at], slices.Index(neighbourKeys, at.key)
		kit.Assert(f.secondFit.arm == "one" && f.arm == "all", "neighbour fit")
		lo, hi := best[place{neighbourKeys[i-1], at.field, at.stream}], best[place{neighbourKeys[i+1], at.field, at.stream}]
		share := float64(at.key-neighbourKeys[i-1]) / float64(neighbourKeys[i+1]-neighbourKeys[i-1])
		if arm.name == "nearest" {
			share = float64(b2i(share > .5))
		}
		p := neighbourTake(f.secondFit, best[at], lo, hi, share, arm.parts)
		kit.Assert(arm.name != "own" || p == best[at], "neighbour own")
		var row strings.Builder
		c := threeChain{lawChain{Keys: []jointPoint{p, p}, Cost: []float64{0}, Violation: []float64{0}, Touch: []bool{false}}, hammerLaw{}}
		w := f.worker(&c)
		defer w.close()
		w.score(&c, nil)
		for l, v := range grandGrid {
			y := w.bench[0].render(p.X, v)
			kit.Assert(y != nil, "neighbour strike")
			var diff float64
			if n%len(neighbourArms) < 2 {
				z, _, _ := f.direct(in, p, v)
				diff = kit.Norm(kit.Sub(y, z)) / kit.Norm(z)
				y = z
			}
			fmt.Fprintf(&row, "%s,%d,%d,%d,%d", arm.name, at.key, at.field, at.stream, v)
			for _, x := range limitsParts(p.X.K, y, *f.refs[l]) {
				fmt.Fprintf(&row, ",%.9g", x)
			}
			fmt.Fprintf(&row, ",%.6g,%.3g\n", c.excess(), diff)
		}
		rows[n] = row.String()
	})
	feltWrite(in.dir, "neighbour-scores", "Arm,Key,Field,Stream,Velocity,EarlyBelow,EarlyAround,EarlyAbove,LateBelow,LateAround,LateAbove,Excess,Error", rows)
}

func TestNeighbourKeys(t *testing.T) {
	if len(neighbourKeys) != 15 || !slices.IsSorted(neighbourKeys) || neighbourKeys[0] != 43 || neighbourKeys[14] != 88 {
		t.Fatal(neighbourKeys)
	}
	seen := map[string]bool{}
	for _, a := range neighbourArms {
		for _, p := range a.parts {
			if _, ok := neighbourParts[p]; !ok || seen[a.name+p] {
				t.Fatal(a.name, p)
			}
			seen[a.name+p] = true
		}
	}
	point := func(key int, x float64) jointPoint {
		p := jointPoint{X: feltSetting{K: calibration{Key: key, Hz: 100 * x, Cents: 2 * x, Skew: .2 * x, Corner: 500 * x, Strength: .5 * x, B: 1e-4 * x, Position: .1 + .01*x, Mass: .008 * x, Stiffness: 1e10 * x, RateLoss: .1 * x, Top: 4, Exponent: 1.2, Base: 2}}, Loss: [3]float64{x, x, x}}
		p.X.S.RateSpeed = .1
		return p
	}
	own, lo, hi := point(62, 1.1), point(60, 1), point(64, 1.21)
	c := lawChain{Law: lawFrom([]feltSetting{own.X}), Keys: []jointPoint{own}}
	own.X = heightsApply(c.Law, own.X)
	c.Keys[0] = own
	l := &limitsFit{board: &boardFit{Chains: map[string][][][]lawChain{"old": {nil, nil, {{c}}}}}}
	f := &secondFit{limitsFit: l, arm: "one", run: refitRun{Key: 62, Arm: "even", heights: true}}
	if p := neighbourTake(f, own, lo, hi, .5, nil); p != own {
		t.Fatal("own", p, own)
	}
	near := func(a, b float64) bool { return math.Abs(a-b) < 1e-9*math.Abs(b) }
	p := neighbourTake(f, own, lo, hi, .5, neighbourArms[1].parts)
	if k := p.X.K; k.Hz != own.X.K.Hz || !near(k.B, 1.1e-4) || !near(k.Position, (.11+.1121)/2) || !near(k.Cents, 2.21) || !near(p.Loss[0], 1.1) || !near(k.Stiffness, 1.1e10) {
		t.Fatalf("%+v", p)
	}
	if p := neighbourTake(f, own, lo, hi, 0, []string{"law", "stretch"}); !near(p.X.K.Stiffness, 1e10) || !near(p.X.K.B, 1e-4) || p.X.K.Cents != own.X.K.Cents {
		t.Fatalf("copy %+v", p)
	}
}
