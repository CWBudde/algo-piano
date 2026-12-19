package struck

import (
	"encoding/csv"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Reconstruct only the fundamental after separation using its actual
// handoff state. No second strike or recording-derived phase enters.
func lowFundamental(tr mountTrace, v geometryContact) []float64 {
	h := tr.Handoff
	m := h.state[0]
	y := make([]float64, len(tr.x))
	n := int(math.Round(h.TimeMS * sr / 1000))
	gain := m.omega / (2 * .25 * forkParticipation(0, .18)) * v.primary[0]
	ringImpact(y[n:], m, gain, resonatorParams{}, true)
	return y
}

func lowMechanical(s lowStrike, n int) (mountTrace, orbitPatch) {
	var tr mountTrace
	u := s.Voice
	kit.Assert(u.v.angle == 0 && !u.q.elastic, "requires one-axis full tip motion")
	u.v.renderLoss(u.m, s.Rank, n, u.q, &tr, &s.Loss)
	return tr, u.m.Tine.Base.Orbit
}

func TestLowFluxIsolation(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" {
		t.Skip()
	}
	rows := [][]string{strings.Fields("key rank split start_s excursion_gap displacement_db velocity_db electric_db fundamental_only_db recording_db difference_h6_db h1_db h2to5_db h6plus_db between_db")}
	const size = 8192
	fft := etiPowerWindow(size, size)
	lowEach(func(s lowStrike) {
		tr, o := lowMechanical(s, 4*sr+size)
		x := tr.x
		fund := lowFundamental(tr, s.Voice.v)
		field := o.Fields["both"]
		read := func(m []float64, f orbitFlux) []float64 {
			y := make([]float64, len(x))
			field.readFlux(y, m, m, o.Fork.Gap, 4, f)
			return y
		}
		velocity := read(x, func(_ orbitField, x, _ float64) float64 { return x })
		electric := read(x, orbitField.flux)
		isolated := read(fund, orbitField.flux)
		diff := kit.Sub(electric, isolated)
		norm := kit.Power(electric[:opening])
		kit.Assert(kit.RMS(kit.Sub(kit.Scaled(electric, 1/math.Sqrt(norm)), s.Y[:len(x)])) < 1e-8, "different baseline")
		for _, i := range []int{9600, 24000, 48000, 72000, 120000, 192000} {
			bands := func(z []float64) [4]float64 { return lowBands(fft(z[i:]), kit.PitchHz(s.Key)) }
			ratio := func(b [4]float64) float64 { return 10 * math.Log10(max(1e-20, b[2])/max(1e-20, b[0])) }
			b := bands(electric)
			vals := []float64{float64(i) / sr, kit.Peak(x[i:i+size]) / (o.Fork.Gap * field.Gap), ratio(bands(x)), ratio(bands(velocity)), ratio(b), ratio(bands(isolated)), ratio(bands(s.X)), 10 * math.Log10(max(1e-20, bands(diff)[2])/max(1e-20, b[2]))}
			for _, a := range b {
				vals = append(vals, 10*math.Log10(max(1e-20, a/norm)))
			}
			rows = append(rows, phaseRow(s.Key, s.Rank, s.Split, vals...))
		}
	})
	writeGapCSV(filepath.Join(root, "flux-isolation.csv"), rows)
}

// Report signed per-strike ratios before pooling. Several subsets
// overlap. Each time window is reported separately.
func TestLowFluxReport(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" {
		t.Skip()
	}
	type group struct {
		name      string
		lo, hi, r int
		split     string
	}
	groups := []group{{"train", 28, 51, 30, "train"}, {"held", 28, 51, 30, ""}, {"both", 28, 51, 30, "both"}, {"lowest", 28, 39, 39, ""}, {"next", 40, 51, 39, ""}, {"upper", 52, 100, 30, "upper"}}
	read := func(name string, n int) [][]string {
		f := kit.Must(os.Open(filepath.Join(root, name+".csv")))
		rows := kit.Must(csv.NewReader(f).ReadAll())
		kit.Check(f.Close())
		if len(rows) != n+1 {
			t.Fatal(name, len(rows))
		}
		return rows[1:]
	}
	num := func(s string) float64 { return kit.Must(strconv.ParseFloat(s, 64)) }
	fields := read("flux-fields", 5440)
	isolation := read("flux-isolation", 3264)
	table := [][]string{strings.Fields("group gap saturation n mean_score mean_attack mean_late median_balance_db median_abs_balance_db")}
	motion := [][]string{strings.Fields("group start_s n median_excursion median_displacement_db median_velocity_db median_electric_db median_fund_only_db median_recording_db median_difference_db within_0.1_db")}
	for _, g := range groups {
		matches := func(row []string) bool {
			k, r := int(num(row[0])), int(num(row[1]))
			return k >= g.lo && k <= g.hi && r >= g.r && (row[2] == g.split || g.split == "" && row[2] != "train")
		}
		for _, gap := range []float64{-1, 0, .03, .06} {
			for _, sat := range []float64{0, 1, 2} {
				if gap < 0 && sat != 0 {
					continue
				}
				var sum, attack, late float64
				var signed, abs []float64
				for _, row := range fields {
					if num(row[3]) != gap || num(row[4]) != sat || !matches(row) {
						continue
					}
					sum += num(row[8])
					attack += num(row[9])
					late += num(row[12])
					d := num(row[15]) - num(row[13])
					signed = append(signed, d)
					abs = append(abs, math.Abs(d))
				}
				n := float64(len(abs))
				if n == 0 {
					t.Fatal(g)
				}
				table = append(table, strings.Fields(fmt.Sprintln(g.name, gap, sat, n, sum/n, attack/n, late/n, kit.Median(signed), kit.Median(abs))))
			}
		}
		for _, sec := range []float64{.2, .5, 1, 1.5, 2.5, 4} {
			var stats [7][]float64
			count := 0
			for _, row := range isolation {
				if num(row[3]) != sec || !matches(row) {
					continue
				}
				for j := range stats {
					stats[j] = append(stats[j], num(row[4+j]))
				}
				if math.Abs(num(row[7])-num(row[8])) < .1 {
					count++
				}
			}
			out := []string{g.name, fmt.Sprint(sec), fmt.Sprint(len(stats[0]))}
			for _, a := range stats {
				out = append(out, fmt.Sprint(kit.Median(a)))
			}
			motion = append(motion, append(out, fmt.Sprint(count)))
		}
	}
	writeGapCSV(filepath.Join(root, "flux-summary.csv"), table)
	writeGapCSV(filepath.Join(root, "flux-motion.csv"), motion)
}
