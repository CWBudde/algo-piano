package struck

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Compare the unmodified hammer with a shared Hertz coefficient change
// and with the existing 20 ms recontact path. No new strike controls.
// Extra contact time above the escape result indicates further loading.
// The recontact integrator also delays free decay until handoff, so
// a changed output alone does not establish a second impact.
func TestLowHammerStudy(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" {
		t.Skip("requires private strike panel")
	}
	rows := [][]string{strings.Fields("key rank split factor recontact duration_ms extra_ms compression hammer_fraction higher_tine_fraction reference_high_db high_db attack body tail")}
	analyze := pilotAnalyzer()
	fft := etiPowerWindow(4096, 4096)
	lowEach(func(s lowStrike) {
		v := s.Voice
		// The acoustic band is not mode-specific. It includes pickup harmonics.
		high := func(x []float64) float64 {
			p := fft(x)
			var all, upper float64
			for i, power := range p[:1024] {
				all += power
				if float64(i)*sr/4096 > 4.5*kit.PitchHz(s.Key) {
					upper += power
				}
			}
			return 10 * math.Log10(max(1e-14, upper/all))
		}
		ref := analyze(s.X)
		refHigh := high(s.X)
		var baseline float64
		for i, factor := range []float64{1, 1, .7071067811865476, math.Sqrt2} {
			m := v.m
			params := m.Tine.Base.Models["both"]
			params.Recontact = i == 1
			m.Tine.Base.Models = map[string]resonatorParams{"both": params}
			fork := &m.Tine.Base.Orbit.Fork
			fork.Hardness *= factor
			var tr mountTrace
			_, stats := v.v.renderLoss(m, s.Rank, pilotLength, v.q, &tr, &s.Loss)
			var higher float64
			for j, e := range tr.Handoff.Modes {
				if v.v.modes[j].Order > 0 {
					higher += e
				}
			}
			y := make([]float64, pilotLength)
			field := m.Tine.Base.Orbit.Fields["both"]
			field.Angle = v.v.angle
			field.pickup(y, tr.x, tr.z, fork.Gap, 4)
			score := pilotMetric(ref, analyze(y))
			extra := 0.
			if i == 0 {
				baseline = stats.DurationMS
				ctrl := pilotMetric(ref, analyze(s.Y))
				if math.Abs(ctrl.Error-score.Error) > .001 {
					t.Fatalf("baseline mismatch %d/%d %g vs %g", s.Key, s.Rank, ctrl.Error, score.Error)
				}
			} else if i == 1 {
				extra = stats.DurationMS - baseline
			}
			row := []string{fmt.Sprint(s.Key), fmt.Sprint(s.Rank), s.Split, fmt.Sprint(factor), fmt.Sprint(i == 1)}
			for _, f := range []float64{stats.DurationMS, extra, stats.Compression, tr.Handoff.Hammer, higher, refHigh, high(y), score.Attack, score.Body, score.Tail} {
				if math.IsNaN(f) || math.IsInf(f, 0) {
					t.Fatal("nonfinite metric")
				}
				row = append(row, fmt.Sprintf("%.9g", f))
			}
			rows = append(rows, row)
		}
	})
	writeGapCSV(filepath.Join(root, "hammer.csv"), rows)
}

// Fit a single stiffness multiplier by mean attack error on hard bass
// calibration strikes only. Use the same factor on all other rows.
// The endpoints bound a sensitivity test, not a material calibration.
func TestLowHammerFit(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" {
		t.Skip("requires private strike panel")
	}
	rows := [][]string{strings.Fields("key rank split factor attack body tail")}
	analyze := pilotAnalyzer()
	var grid [9]float64
	for i := range grid {
		grid[i] = math.Exp2(float64(i-6) / 2)
	}
	var costs [len(grid)]float64
	var held []lowStrike
	score := func(s lowStrike, factor float64) float64 {
		v := s.Voice
		v.m.Tine.Base.Orbit.Fork.Hardness *= factor
		y, _ := v.v.renderLoss(v.m, s.Rank, pilotLength, v.q, nil, &s.Loss)
		a := pilotMetric(analyze(s.X), analyze(y))
		if math.IsNaN(a.Error) || math.IsInf(a.Error, 0) {
			t.Fatal("nonfinite metric")
		}
		rows = append(rows, []string{fmt.Sprint(s.Key), fmt.Sprint(s.Rank), s.Split, fmt.Sprint(factor), fmt.Sprint(a.Attack), fmt.Sprint(a.Body), fmt.Sprint(a.Tail)})
		return a.Attack
	}
	count := 0
	lowEach(func(s lowStrike) {
		s.Y = nil
		s.X = append([]float64(nil), s.X[:pilotLength]...)
		if s.Split == "train" && s.Rank >= 30 {
			count++
			for i, f := range grid {
				costs[i] += score(s, f)
			}
		} else {
			held = append(held, s)
		}
	})
	best := 6
	for i, f := range grid {
		t.Logf("factor %.5g mean attack %.5g", f, costs[i]/float64(count))
		if costs[i] < costs[best] {
			best = i
		}
	}
	t.Log("selected", grid[best])
	for _, s := range held {
		score(s, 1)
		if best != 6 {
			score(s, grid[best])
		}
	}
	writeGapCSV(filepath.Join(root, "hammer-fit.csv"), rows)
}
