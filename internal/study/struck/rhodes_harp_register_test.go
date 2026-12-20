package struck

import (
	"math"
	"math/cmplx"
	"os"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestHarpETIReference(t *testing.T) {
	a, f := syntheticHarpStrike()
	collect := familyCollector(a.s.Key, harpPeakCenter(f))
	rawTip, rawVolt, rawG := solverReference.familySignals([]siTarget{a}, f, collect)
	tip, volt, g := etiReference.familySignals([]siTarget{a}, f, collect)
	if !slices.Equal(rawTip[0].x, tip[0].x) || !slices.Equal(kit.Scaled(rawVolt[0].x, -1), volt[0].x) {
		t.Fatal("only the jack voltage should reverse")
	}
	for tick, orders := range g[0] {
		for i, z := range orders {
			want := rawG[0][tick][i]
			if i%2 == 1 {
				want = -want
			}
			if cmplx.Abs(z-want) > 1e-10*cmplx.Abs(want) {
				t.Fatal("incorrect H1 reference", tick, i)
			}
		}
	}
}

func TestHarpRegisterPairs(t *testing.T) {
	frame := harpFrame{Pitch: 233, Lines: []harpPeak{
		{4495, -60, 14, false}, {4961, -70, 15, false}, {4728, -30, 18, true}, {5427, -84, 9, false},
	}}
	p := registerPairs(frame)
	if len(p) != 1 || p[0].hz != 4728 {
		t.Fatal(p)
	}
	// Many pairs in one strike cannot outvote two separate strikes.
	sets := make([][]registerPair, 13)
	sets[0] = []registerPair{{4100, -33}, {4105, -42}, {4110, -50}}
	sets[1] = p
	sets[3] = []registerPair{{4726, -80}}
	for i := range sets {
		if familyHeld(30 + i) {
			sets[i] = sets[0]
		}
	}
	if c := registerCenter(sets); c < 4726 || c > 4728 {
		t.Fatal(c)
	}
}

func TestHarpRegisterScreen(t *testing.T) {
	const center, pitch = 4728., 233.
	y := make([]stageStrike, 3)
	var slope familyTemplate
	slope[3], slope[5] = 1, 1
	g := make([][2]familyTemplate, len(y))
	sets := make([][]registerPair, len(y))
	for i := range y {
		g[i][0] = slope
		sets[i] = []registerPair{{center, -60}}
		x := make([]float64, closureWidth)
		sign := 1.
		if i > 0 {
			sign = -1
		}
		for j := range x {
			u := turn * float64(j) / sr
			x[j] = math.Cos(pitch*u) + .01*(math.Cos((center-pitch)*u)+sign*math.Cos((center+pitch)*u))
		}
		y[i] = stageStrike{x, []harpFrame{{Pitch: pitch}}}
	}
	got := registerScreen(sets, y, g)
	// Rank 31 fails the predicted sign. Rank 32 has the same signal
	// but must remain in the evaluation because it is reserved.
	if len(got[0]) != 1 || len(got[1]) != 0 || len(got[2]) != 1 {
		t.Fatal(got)
	}
}

type registerPair struct{ hz, db float64 }

// Test a mechanical carrier between first sidebands, independently of
// the earlier voltage anchor. No observed central line is required.
func registerPairs(f harpFrame) []registerPair {
	peaks := recurringLines(f)
	var out []registerPair
	for i, l := range peaks {
		for _, u := range peaks[i+1:] {
			if math.Abs(u.Hz-l.Hz-2*f.Pitch) > 8 {
				continue
			}
			c := (l.Hz + u.Hz) / 2
			if c >= 16*f.Pitch && c <= 23*f.Pitch {
				out = append(out, registerPair{c, min(l.DB, u.DB)})
			}
		}
	}
	return out
}

func registerNear(set []registerPair, center float64) (registerPair, bool) {
	var best registerPair
	for _, p := range set {
		if math.Abs(p.hz-center) <= 12 && (best.hz == 0 || p.db > best.db) {
			best = p
		}
	}
	return best, best.hz != 0
}

// Equal weight per strike. Keep the existing 12 Hz recurrence tolerance
// and break ties with the median level of the weaker member of the pair.
func registerCenter(sets [][]registerPair) float64 {
	n, level, center := 0, -1000., 0.
	for i, set := range sets {
		if familyHeld(i + 30) {
			continue
		}
		for _, p := range set {
			var db []float64
			for j, others := range sets {
				if familyHeld(j + 30) {
					continue
				}
				if q, ok := registerNear(others, p.hz); ok {
					db = append(db, q.db)
				}
			}
			if len(db) > n || len(db) == n && kit.Median(db) > level {
				n, level, center = len(db), kit.Median(db), p.hz
			}
		}
	}
	return center
}

func registerPhase(z, pred familyVector) float64 {
	e := z[3] * cmplx.Conj(z[1]) * pred[1] * cmplx.Conj(pred[3])
	if e == 0 {
		return math.NaN()
	}
	return math.Abs(closureDegrees(e))
}

// Two peaks separated by 2F can also be higher sidebands. Check
// whether the phase across the pair has the predicted sign for -1,+1.
// Never screen the reserved strikes by their phase.
func registerScreen(sets [][]registerPair, y []stageStrike, g [][2]familyTemplate) [][]registerPair {
	out := make([][]registerPair, len(sets))
	for i, set := range sets {
		if familyHeld(i + 30) {
			out[i] = set
			continue
		}
		for _, p := range set {
			f := y[i].frames[0].Pitch
			z := familyRead(y[i].x[:closureWidth], p.hz, f)
			if registerPhase(z, g[i][0].predict(p.hz, f, 0)) < 90 {
				out[i] = append(out[i], p)
			}
		}
	}
	return out
}

type registerEstimate struct {
	train []float64
	held  []familyFrame
}

// Diagnostic only. A geometric mean describes a locally constant
// frequency ratio per key. It never selects or changes the measured
// assignment. Test the nearest alternative on the same five slots.
func registerContinuity(t *testing.T, name string, keys [11]registerEstimate) {
	for i := 1; i < len(keys)-1; i++ {
		left, right := keys[i-1].train, keys[i+1].train
		if len(left) < 3 || len(right) < 3 || len(keys[i].held) == 0 {
			continue
		}
		expected := math.Sqrt(kit.Median(left) * kit.Median(right))
		var freq, score, smooth, dist []float64
		for _, r := range keys[i].held {
			m := int(math.Round((expected - r.center) / r.f))
			if m < -2 || m > 2 {
				continue
			}
			freq = append(freq, r.center)
			score = append(score, r.scores[2])
			smooth = append(smooth, r.scores[m+2])
			dist = append(dist, float64(m))
		}
		t.Logf("continuity %s %d expected %.1f observed %.1f n %d score %.3f nearest %.0f score %.3f", name, i+53, expected, kit.Median(freq), len(score), kit.Median(score), kit.Median(dist), kit.Median(smooth))
	}
}

// Freeze both the earlier five-line assignment and the independent
// midpoint cluster before examining the four held ranks.
func registerReport(t *testing.T, k int, name string, y, tip []stageStrike, g [][2]familyTemplate, center float64) (est registerEstimate) {
	sets := make([][]registerPair, len(y))
	for i, v := range y {
		sets[i] = registerPairs(v.frames[0])
	}
	raw := registerCenter(sets)
	sets = registerScreen(sets, y, g)
	anchor := registerCenter(sets)
	t.Logf("selection %d %s raw %.1f screened %.1f", k, name, raw, anchor)
	rows := familyFrames(y, tip, g, center, true)
	var train []familyFrame
	for _, r := range rows {
		if !r.later && !familyHeld(r.rank) {
			train = append(train, r)
		}
	}
	if len(train) == 0 || anchor == 0 {
		t.Logf("missing %d %s train %d midpoint %.1f", k, name, len(train), anchor)
	}
	mean := familyMean(train)
	m := familyBest(mean)
	var prev, prevScore, paired, score, err, levels, diff [2][]float64
	var direct, truth [2]int
	var later []float64
	for i, s := range y {
		split := 0
		if familyHeld(i + 30) {
			split = 1
		}
		var prior float64
		for _, r := range rows {
			if len(train) == 0 || r.later || r.rank != i+30 {
				continue
			}
			prior = r.center + float64(m)*r.f
			prev[split] = append(prev[split], prior)
			prevScore[split] = append(prevScore[split], r.scores[m+2])
		}
		p, ok := registerNear(sets[i], anchor)
		if !ok {
			continue
		}
		f := s.frames[0]
		if prior > 0 {
			diff[split] = append(diff[split], math.Abs(p.hz-prior))
		}
		if _, ok := nearbyPeak(recurringLines(f), p.hz, 8); ok {
			direct[split]++
		}
		if tip != nil {
			if _, ok := nearbyPeak(recurringLines(tip[i].frames[0]), p.hz, 8); ok {
				truth[split]++
			}
		}
		paired[split] = append(paired[split], p.hz)
		levels[split] = append(levels[split], p.db)
		z := familyRead(s.x[:closureWidth], p.hz, f.Pitch)
		pred := g[i][0].predict(p.hz, f.Pitch, 0)
		scores := familyScores(z, g[i][0], p.hz, f.Pitch)
		score[split] = append(score[split], scores[2])
		err[split] = append(err[split], registerPhase(z, pred))
		if split == 1 {
			est.held = append(est.held, familyFrame{center: p.hz, f: f.Pitch, scores: scores})
		}
		if q, ok := registerNear(registerPairs(s.frames[1]), p.hz); ok {
			later = append(later, q.hz-p.hz)
		}
	}
	for j := range 2 {
		t.Logf("band %d %s held %d m %d prior %d %.1f %.3f pairs %d %.1f score %.3f error %.2f weaker %.1f direct %d tip %d common %d diff %.2f", k, name, j, m, len(prev[j]), kit.Median(prev[j]), kit.Median(prevScore[j]), len(paired[j]), kit.Median(paired[j]), kit.Median(score[j]), kit.Median(err[j]), kit.Median(levels[j]), direct[j], truth[j], len(diff[j]), kit.Median(diff[j]))
	}
	t.Logf("drift %d %s n %d shift %.2f", k, name, len(later), kit.Median(later))
	est.train = paired[0]
	return est
}

func TestLowHarpRegister(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" || os.Getenv("HARP_REGISTER") != "1" {
		t.Skip()
	}
	params, law := circuitParams(root)
	byKey, read := stagePanel(t, root)
	var estimates [2][11]registerEstimate
	kit.Parallel(11, 4, func(i int) {
		k := i + 53
		models := strikeReference(params, law, k, false)
		center := harpPeakCenter(models[1])
		collect := familyCollector(k, center)
		rec := familyRecordings(byKey[i], read, collect)
		for h, model := range models {
			name := [2]string{"original", "retuned"}[h]
			tip, volt, templates := etiReference.familySignals(byKey[i], model, collect)
			registerReport(t, k, name, volt, tip, templates, center)
			estimates[h][i] = registerReport(t, k, "eti-"+name, rec, nil, templates, center)
			t.Logf("mode %d %s hz %.1f", k, name, harpPeakCenter(model))
		}
	})
	for h, name := range []string{"original", "retuned"} {
		registerContinuity(t, name, estimates[h])
	}
}
