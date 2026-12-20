package coupling

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/prediction/physical"
)

func TestWires(t *testing.T) {
	k := physical.CampaignKey{Key: 57, Count: 3, Cents: 1.75, Skew: .1, Hz: 220, B: .0003, Position: .12, Hammer: 4, Base: 1, Slope: .21, Lag: 6, Weight: .3, LossTilt: .4}
	wires := Wires(k, []float64{1, -1})
	var cents, mass float64
	if len(wires) != 3 {
		t.Fatal("wrong wire count")
	}
	for i, w := range wires {
		mass += w.Mass
		if len(w.Partials) < 2 || w.Width != .024 {
			t.Fatal("wrong width or partial count")
		}
		f := w.Partials[0].Hz
		offset := 1200 * math.Log2(f/k.Hz)
		cents += offset
		if !(math.Abs(offset-[]float64{-1.65, -.2, 1.85}[i]) < 1e-10 && w.Partials[1].Hz > 2*f) {
			t.Fatal("tuning")
		}
		if i > 0 && w.Partials[0].Loss <= wires[i-1].Partials[0].Loss {
			t.Fatal("loss tilt")
		}
	}
	if !(math.Abs(mass-.012*math.Pow(260./220, .65)) < 1e-14 && math.Abs(cents) < 1e-10) {
		t.Fatal("group mass or tuning")
	}
}

type control struct {
	name string
	mass float64
}

func (c control) geometry(key, active, n int) []float64 {
	shape := make([]float64, n)
	if c.name == "single" && key != active {
		return shape
	}
	for j := range shape {
		x := .1 + .8*float64(key-25)/76
		shape[j] = math.Sin(math.Pi * x * float64(j+1))
		if c.name == "uniform" {
			shape[j] = math.Sqrt(.5)
		}
	}
	return shape
}

type result struct {
	work, active, other, dissipated, body, residual, drift float64
	top                                                    int
	share                                                  float64
}

func simulate(keys []physical.CampaignKey, source int, force []float64, c control) result {
	active := keys[source].Key
	var wires []Wire
	var owner []int
	board := Pilot(c.mass)
	if c.name == "rigid" {
		board = nil
	}
	for _, k := range keys {
		for _, w := range Wires(k, c.geometry(k.Key, active, len(board))) {
			if c.name == "muted" && k.Key != active {
				for j := range w.Partials {
					w.Partials[j].Loss += 120
				}
			}
			wires = append(wires, w)
			owner = append(owner, k.Key)
		}
	}
	count := float64(wireCount(active))
	s := New(48000, wires, board)
	f, v := make([]float64, len(wires)), make([]float64, len(wires))
	var r result
	var prev float64
	for i, load := range force {
		for j, key := range owner {
			if key == active {
				f[j] = load / count
			}
		}
		s.Step(f, v)
		for j, x := range f {
			r.work += x * v[j] / 48000
		}
		if i%480 == 479 {
			stored, lost := s.Energy()
			r.residual = max(r.residual, math.Abs(stored+lost-r.work))
			if i >= 9600 {
				r.drift = max(r.drift, stored-prev)
			}
			prev = stored
		}
		if i == 23999 {
			var receiver [128]float64
			for j, key := range owner {
				a, b := s.WireEnergy(j)
				if key == active {
					r.active += a
					continue
				}
				receiver[key] += a
				r.other += a
				r.dissipated += b
			}
			for key, x := range receiver {
				if x > r.share {
					r.top, r.share = key, x
				}
			}
			r.body = s.bodyLost
			for j := range s.body {
				r.body += s.body[j].energy()
			}
		}
	}
	return r
}

var developmentPanel = []int{25, 28, 31, 33, 39, 40, 43, 46, 50, 53, 57, 60, 62, 64, 67, 70, 73, 76, 81, 84, 88, 93, 98, 101}
var arms = []control{{"rigid", 0}, {"single", 2.56}, {"uniform", 2.56}, {"spatial", 2.56}, {"muted", 2.56}, {"light", .64}, {"heavy", 10.24}}

// Private replays compare measured scalars only. Allow floating-point
// variation across hosts in small residuals and rounded measurements.
func compareArchive(t *testing.T, name string, output []string) {
	t.Helper()
	raw, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Fields(string(raw))[1:]
	got := strings.Fields(strings.Join(output, ""))
	if len(want) != len(got) {
		t.Fatal(name, len(want), len(got))
	}
	for i, line := range want {
		a, b := strings.Split(line, ","), strings.Split(got[i], ",")
		if len(a) != len(b) {
			t.Fatal(name, i, line, got[i])
		}
		for j, x := range a {
			if x == b[j] {
				continue
			}
			v, e1 := strconv.ParseFloat(x, 64)
			w, e2 := strconv.ParseFloat(b[j], 64)
			if e1 != nil || e2 != nil || !(math.Abs(v-w) <= 1e-12+1e-7*math.Abs(v)) {
				t.Fatal(name, i, line, got[i])
			}
		}
	}
	t.Log("verified", name, len(want), "rows")
}

func developmentKeys(t *testing.T) []physical.CampaignKey {
	t.Helper()
	path := os.Getenv("COUPLING_ROUND")
	if path == "" {
		t.Skip("set COUPLING_ROUND to private bridge round 43")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var snapshot struct {
		Round struct{ Keys []physical.CampaignKey }
	}
	if err = json.Unmarshal(data, &snapshot); err != nil {
		t.Fatal(err)
	}
	var keys []physical.CampaignKey
	for _, k := range snapshot.Round.Keys {
		if k.Held == 80 {
			keys = append(keys, k)
		}
	}
	slices.SortFunc(keys, func(a, b physical.CampaignKey) int { return a.Key - b.Key })
	panel := developmentPanel
	if len(keys) != len(panel) {
		t.Fatal("expected 24 development keys")
	}
	for i, k := range keys {
		if k.Key != panel[i] {
			t.Fatal("unexpected key")
		}
	}
	return keys
}

func TestCampaign(t *testing.T) {
	keys := developmentKeys(t)
	out := make([]string, len(keys))
	for i, k := range keys {
		t.Run(fmt.Sprint(k.Key), func(t *testing.T) {
			t.Parallel()
			_, force := k.Driven(80, false)
			if len(force) != 48000 || slices.ContainsFunc(force[9600:], func(x float64) bool { return x != 0 }) {
				t.Fatal("invalid free decay")
			}
			for _, c := range arms {
				r := simulate(keys, i, force, c)
				if !(r.work > 0 && r.residual < 1e-10 && r.drift < 1e-12 && r.other >= 0 && r.body >= 0) {
					t.Fatal(c, r)
				}
				if (r.other == 0) != (c.name == "rigid" || c.name == "single") {
					t.Fatal("unexpected coupling", c, r)
				}
				out[i] += fmt.Sprintf("%d,%s,%.10g,%.10g,%.10g,%.10g,%.10g,%d,%.10g,%.6g,%.6g\n", k.Key, c.name, r.work, r.active, r.other, r.dissipated, r.body, r.top, r.share, r.residual, r.drift)
			}
		})
	}
	t.Cleanup(func() {
		if t.Failed() {
			return
		}
		compareArchive(t, "prescribed.csv", out)
	})
}

func TestImpulse(t *testing.T) {
	keys := []physical.CampaignKey{
		{Key: 84, Count: 2, Hz: 1048, Cents: .6, B: .0004, Base: 2, Position: .14},
		{Key: 60, Count: 3, Hz: 262, Cents: 1, B: .0003, Base: 1, Position: .12},
	}
	shape := [][]float64{{-.6, .5}, {.7, .3}}
	modes := Pilot(2.56)[:2]
	const mute = 100.
	ir := Impulse(keys, 1, modes, shape, mute)
	if len(ir) != 2 || len(ir[0]) != 48000 || len(ir[1]) != 48000 {
		t.Fatal("impulse dimensions")
	}
	receiver := Wires(keys[0], shape[0])
	for _, w := range receiver {
		for j := range w.Partials {
			w.Partials[j].Loss += mute
		}
	}
	wires := append(receiver, Wires(keys[1], shape[1])...)
	s := New(48000, wires, modes)
	f, v := make([]float64, len(wires)), make([]float64, len(wires))
	input := []float64{1, 5, 12, 16, 15, 12, 5, 1}
	var mismatch, peak float64
	for i := range 48000 {
		clear(f)
		if i < len(input) {
			for j := len(receiver); j < len(wires); j++ {
				f[j] = input[i] / 3
			}
		}
		s.Step(f, v)
		for j, mode := range ir {
			y := 0.
			for r, x := range input[:min(i+1, len(input))] {
				y += mode[i-r] * x
			}
			peak = max(peak, math.Abs(y))
			mismatch = max(mismatch, math.Abs(y-s.BodyVelocity(j)))
		}
	}
	t.Log("peak, mismatch", peak, mismatch)
	if !(peak > 1e-8 && mismatch < peak*1e-10) {
		t.Fatal("convolution disagrees with direct motion")
	}
}

func BenchmarkImpulse(b *testing.B) {
	for _, panel := range [][]int{{60}, developmentPanel} {
		b.Run(fmt.Sprint(len(panel)), func(b *testing.B) {
			var keys []physical.CampaignKey
			var shape [][]float64
			var source int
			bank := Pilot(2.56)
			for i, key := range panel {
				if key == 60 {
					source = i
				}
				k := physical.CampaignKey{Key: key, Count: 3, Hz: 440 * math.Exp2(float64(key-69)/12), Cents: .85, B: .0003, Base: 1, Position: .12}
				keys = append(keys, k)
				shape = append(shape, control{name: "spatial"}.geometry(key, 60, len(bank)))
			}
			for b.Loop() {
				Impulse(keys, source, bank, shape, 0)
			}
		})
	}
}

func TestContactCampaign(t *testing.T) {
	keys := developmentKeys(t)
	out := make([]string, len(keys))
	for i, k := range keys {
		t.Run(fmt.Sprint(k.Key), func(t *testing.T) {
			t.Parallel()
			for _, velocity := range []int{32, 80, 127} {
				for _, c := range arms {
					if velocity != 80 && c.name != "spatial" && c.name != "rigid" {
						continue
					}
					board := Pilot(c.mass)
					if c.name == "rigid" {
						board = nil
					}
					shape := make([][]float64, len(keys))
					for j, key := range keys {
						shape[j] = c.geometry(key.Key, k.Key, len(board))
					}
					damping := 0.
					if c.name == "muted" {
						damping = 120
					}
					var remote, active, loss float64
					observe := func(s *System, sample, start, count int) {
						if sample != 23999 {
							return
						}
						for j := range s.wires {
							v, d := s.WireEnergy(j)
							if j >= start && j < start+count {
								active += v
							} else {
								remote += v
								loss += d
							}
						}
					}
					_, force, _, a := runStrike(keys, i, velocity, board, shape, damping, renderOptions{observe: observe})
					if !(a.MaxResidual < 1e-10 && a.Input > 0 && a.Rebound >= 0 && a.FeltLoss >= 0 && a.FeltStored == 0 && a.Work > 0 && a.Stored > 0 && a.Lost > 0 && remote >= 0 && active > 0 && loss >= 0) {
						t.Fatal(velocity, c, a)
					}
					if (remote == 0) != (c.name == "rigid" || c.name == "single") {
						t.Fatal("unexpected coupling", c, remote)
					}
					if slices.ContainsFunc(force[9600:], func(x float64) bool { return x != 0 }) {
						t.Fatal("invalid free decay")
					}
					out[i] += fmt.Sprintf("%d,%d,%s,%.10g,%.10g,%.10g,%.10g,%.10g,%.10g,%.10g,%.10g,%.10g,%.10g,%.6g\n", k.Key, velocity, c.name, a.Input, a.Rebound, a.FeltLoss, a.Work, a.Stored, a.Lost, active, remote, loss, slices.Max(force), a.MaxResidual)
				}
			}
		})
	}
	t.Cleanup(func() {
		if t.Failed() {
			return
		}
		compareArchive(t, "contact.csv", out)
	})
}

func TestWireLoss(t *testing.T) {
	k := physical.CampaignKey{Key: 84, Count: 3, Hz: 1046, B: .0009, Position: .12, Base: 2, Slope: .21}
	keys := []physical.CampaignKey{k, k}
	shape := [][]float64{{.2}, {.3}}
	build := func(loss WireLoss) *System {
		s, _, _ := loss.panel(keys, 1, Pilot(10)[:1], shape, 120, false, nil)
		return s
	}
	base := build(WireLoss{})
	factors := WireLoss{.5, 1.3, 1.8}
	modified := build(factors)
	for i, w := range base.wires {
		scale := 1.
		if i >= 3 {
			scale = factors[i-3]
		}
		for j, m := range w.modes {
			q := modified.wires[i].modes[j]
			if m.mass != q.mass || m.stiffness != q.stiffness || math.Abs(q.damping/m.damping-scale) > 1e-12 {
				t.Fatal(i, j, "unexpected change to wire")
			}
		}
	}
	for _, bad := range []float64{-1, 0, math.NaN(), math.Inf(1)} {
		for _, test := range []func(){
			func() { build(WireLoss{1, bad, 1}) },
			func() { c := contact{count: 3}; c.configure(Surface{Face: [3]float64{1, bad, 1}}) },
		} {
			func() {
				defer func() {
					if recover() == nil {
						t.Fatal("accepted invalid factor", bad)
					}
				}()
				test()
			}()
		}
	}
}
