package struck

import (
	"math"
	"os"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestHarpInertia(t *testing.T) {
	p := siSetting{.004, 3, 10}
	for _, tc := range []struct {
		key   int
		ratio float64
	}{
		{28, 1}, {50, 1}, {51, 1.25}, {60, 1.25}, {61, 1.5}, {63, 1.5},
	} {
		if inertiaSetting(p, tc.key, 0) != p {
			t.Fatal("shared setting changed", tc.key)
		}
		for _, share := range []float64{.125, .5, 1} {
			got := inertiaSetting(p, tc.key, share)
			want := p
			want.mass *= 1 + share*(tc.ratio-1)
			if got != want {
				t.Fatal(tc.key, share, got, want)
			}
		}
	}
}

// Rhodes service manual, ch. 4, 88-key numbering (A0 = 1).
// Only the first three heights occur in the coupled panel. Keep the
// contact stiffness map independent of this hypothetical tip mass.
func inertiaSetting(p siSetting, key int, share float64) siSetting {
	if key < 28 || key > 63 || !(share >= 0 && share <= 1) {
		panic("outside inertia study")
	}
	switch {
	case key >= 61:
		p.mass *= 1 + .5*share
	case key >= 51:
		p.mass *= 1 + .25*share
	}
	return p
}

type inertiaFit struct {
	p          siSetting
	share, rms float64
}

// Use the same speed and reference force profile for every share.
// Render the unchanged bass once per setting, then vary only the tip.
func profileInertia(t *testing.T, train []siTarget, profile []siTrial) (inertiaFit, inertiaFit) {
	const steps = 8
	var best [steps + 1]inertiaFit
	for i := range best {
		best[i].rms = math.Inf(1)
	}
	for _, trial := range profile {
		p := trial.setting
		errors := make([][steps + 1]float64, len(train))
		kit.Parallel(len(train), 5, func(i int) {
			a := train[i]
			for j := range errors[i] {
				q := inertiaSetting(p, a.s.Key, float64(j)/steps)
				if j > 0 && q == p {
					errors[i][j] = errors[i][0]
					continue
				}
				if j > 0 && siTrain(train[i:i+1], q).bad != 0 {
					errors[i][j] = math.Inf(1)
					continue
				}
				sys, _ := a.system(q, 4)
				out := sys.render(a.s, 4, 3*sr/5)
				errors[i][j] = kit.DB20(out.excursion / a.amp)
			}
		})
		var scores [steps + 1]float64
		for j := range scores {
			var sum float64
			for _, v := range errors {
				sum += v[j] * v[j]
			}
			scores[j] = math.Sqrt(sum / float64(len(train)))
			if scores[j] < best[j].rms {
				best[j] = inertiaFit{p, float64(j) / steps, scores[j]}
			}
		}
		t.Logf("base %.3fg speed %.3f force %.4f RMS by tip share %.5f", 1000*p.mass, p.speed, p.force, scores)
	}
	positive := best[1]
	for _, v := range best[1:] {
		if v.rms < positive.rms {
			positive = v
		}
	}
	if !(best[0].rms < math.Inf(1) && positive.rms < math.Inf(1)) {
		t.Fatal("no feasible fit")
	}
	t.Logf("shared %+v best positive %+v", best[0], positive)
	return best[0], positive
}

func TestLowHarpInertia(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" || os.Getenv("HARP_INERTIA") != "1" {
		t.Skip()
	}
	train, held, read := siPanel(t, root, true)
	var counts [36]int
	for _, a := range train {
		counts[a.s.Key-28]++
	}
	t.Logf("clear training counts from E1 %v", counts)
	shared, graded := profileInertia(t, train, siProfile(t, train))
	t.Log("best shared vs best graded")
	compareInertia(t, held, read, shared, graded)
	// The profile can select a different base mass, speed and force.
	// Remove only the height term at the graded optimum. Lower keys
	// have zero height increment and are identical by construction.
	if shared.p != graded.p {
		t.Log("matched settings, height term off vs on")
		var changed []siTarget
		for _, a := range held {
			if inertiaSetting(graded.p, a.s.Key, graded.share) != graded.p {
				changed = append(changed, a)
			}
		}
		compareInertia(t, changed, read, inertiaFit{p: graded.p}, graded)
	}
}

func compareInertia(t *testing.T, held []siTarget, read func(lowStrike) []float64, shared, graded inertiaFit) {
	type score struct{ exc, attack [2]float64 }
	scores := make([]score, len(held))
	kit.Parallel(len(held), 5, func(i int) {
		a := held[i]
		analyze := panelAnalyzer()
		ref := analyze(read(a.s))
		for j, fit := range []inertiaFit{shared, graded} {
			p := inertiaSetting(fit.p, a.s.Key, fit.share)
			kit.Assert(a.amp > 0 && siTrain(held[i:i+1], p).bad == 0, "invalid held impact %d/%d", a.s.Key, a.s.Rank)
			sys, _ := a.system(p, 4)
			out := sys.render(a.s, 4, 3*sr/5)
			scores[i].exc[j] = kit.DB20(out.excursion / a.amp)
			scores[i].attack[j] = pilotMetric(ref, analyze(out.audio)).Attack
		}
	})
	spans := [][2]int{{51, 60}, {61, 63}, {51, 63}}
	if len(held) == 144 {
		spans = append(spans, [2]int{28, 50}, [2]int{28, 63})
	}
	for _, span := range spans {
		for _, clear := range []bool{false, true} {
			var d, attack [2][]float64
			var wins, awins int
			var keys [36]float64
			for i, a := range held {
				if a.s.Key < span[0] || a.s.Key > span[1] || clear && !a.clear {
					continue
				}
				s := scores[i]
				for j := range 2 {
					d[j] = append(d[j], math.Abs(s.exc[j]))
					attack[j] = append(attack[j], s.attack[j])
				}
				delta := math.Abs(s.exc[1]) - math.Abs(s.exc[0])
				keys[a.s.Key-28] += delta
				if delta < 0 {
					wins++
				}
				if s.attack[1] < s.attack[0] {
					awins++
				}
			}
			if len(d[0]) == 0 {
				continue
			}
			var better, worse int
			for _, x := range keys {
				if x < 0 {
					better++
				} else if x > 0 {
					worse++
				}
			}
			t.Logf("%v clearOnly %t n %d excursion RMS %.5f %.5f median abs %.5f %.5f wins %d keys +/- %d/%d attack %.5f %.5f wins %d", span, clear, len(d[0]), kit.RMS(d[0]), kit.RMS(d[1]), kit.Median(d[0]), kit.Median(d[1]), wins, better, worse, kit.Median(attack[0]), kit.Median(attack[1]), awins)
		}
	}
}
