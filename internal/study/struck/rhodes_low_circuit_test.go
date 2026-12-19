package struck

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Identical uncoupled pickups. Each parallel group contributes one
// coil impedance divided by group size. The excited coil's source
// voltage gets the same division, canceled by opening normalization.
const harpFactor = 1./4 + 23./3

type lowCircuit struct {
	l, bass float64
	hp      bool
}
type lowSection struct{ b0, b1, b2, a1, a2 float64 }

// Bilinear transform of (b0+b1*s+b2*s²)/(a0+a1*s+a2*s²).
func lowBilinear(b0, b1, b2, a0, a1, a2 float64) lowSection {
	const k = 2. * sr
	d := a0 + k*a1 + k*k*a2
	return lowSection{(b0 + k*b1 + k*k*b2) / d, 2 * (b0 - k*k*b2) / d, (b0 - k*b1 + k*k*b2) / d, 2 * (a0 - k*k*a2) / d, (a0 - k*a1 + k*k*a2) / d}
}
func (s lowSection) apply(dst, x []float64) {
	var u, v float64
	for i, a := range x {
		b := s.b0*a + u
		u = s.b1*a - s.a1*b + v
		v = s.b2*a - s.a2*b
		dst[i] = b
	}
}
func (c lowCircuit) apply(out, x []float64) {
	if c.l == 0 {
		copy(out, x)
	} else {
		const load = 10000.
		const r = load + 180*harpFactor
		// Series harp R,L and bass resistor shunted by 47 nF, then volume load.
		if c.bass == 0 {
			// First order case avoids a removable pole at Nyquist.
			k := 2 * sr * c.l
			b := load / (r + k)
			lowSection{b, b, 0, (r - k) / (r + k), 0}.apply(out, x)
		} else {
			tau := c.bass * 47e-9
			lowBilinear(load, load*tau, 0, r+c.bass, c.l+r*tau, c.l*tau).apply(out, x)
		}
	}
	if c.hp {
		// Sensitivity to the documented steep 35 Hz edit. Its exact slope
		// and phase response are unknown. Use a fourth-order Butterworth.
		w := 2 * sr * math.Tan(math.Pi*35/sr)
		for _, a := range []float64{math.Pi / 8, 3 * math.Pi / 8} {
			lowBilinear(0, 0, 1, w*w, 2*w*math.Cos(a), 1).apply(out, out)
		}
	}
}

func circuitParams(root string) (tunedParams, modeLoss) {
	var reg registerParams
	var law modeLoss
	kit.Check(json.Unmarshal(kit.Must(os.ReadFile(filepath.Join(root, "LOW_REGISTER.json"))), &reg))
	kit.Check(json.Unmarshal(kit.Must(os.ReadFile(filepath.Join(root, "LOW_LOSS.json"))), &law))
	return tunedDecode(reg, make([]float64, tunedDim)), law
}

func TestLowCircuitStudy(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" {
		t.Skip()
	}
	lowLoadPanel(root, "loading.csv", nil, stagedField{})
}

func lowLoadPanel(root, name string, field map[int]lowFluxTable, f stagedField) {
	p, law := circuitParams(root)
	cases := []lowCircuit{{}, {hp: true}}
	for _, l := range []float64{.3, .6, .9} {
		for _, b := range []float64{0, 10000, 50000} {
			cases = append(cases, lowCircuit{l, b, false}, lowCircuit{l, b, true})
		}
	}
	panel := lowPanel()
	results := make([][][]string, len(panel))
	windows := make([][][]string, len(panel))
	const n = 4*sr + 8192
	kit.Parallel(73, 6, func(i int) {
		k := 28 + i
		var u stagedVoice
		y := make([]float64, n)
		analyze := panelAnalyzer(decayStarts...)
		fft := etiPowerWindow(8192, 8192)
		for j, s := range panel {
			if k != s.Key {
				continue
			}
			if u.v.modes == nil {
				u.v, u.m, u.q, _ = p.voice(k, 48)
			}
			s.Voice, s.Loss = u, law
			x := kit.ReadF32(s.path())
			ref := analyze(x)
			bands := lowBands(fft(x[4*sr:]), kit.PitchHz(k))
			norm := kit.Power(x[:opening])
			tr, orbit := lowMechanical(s, n)
			starts := []int{9600, 24000, 48000, 72000, 120000, 192000}
			balance := func(x []float64) float64 {
				b := lowBands(fft(x), kit.PitchHz(k))
				return 10 * math.Log10(max(1e-20, b[2])/max(1e-20, b[0]))
			}
			var refRatios []float64
			for _, start := range starts {
				refRatios = append(refRatios, balance(x[start:]))
			}
			z := make([]float64, n)
			if field == nil {
				orbit.Fields["both"].pickup(z, tr.x, tr.z, orbit.Fork.Gap, 4)
			} else {
				f.read(k, z, tr.x, field[k].flux)
			}
			for _, c := range cases {
				c.apply(y, z)
				a := decayMetric(ref, analyze(y))
				b := lowBands(fft(y[4*sr:]), kit.PitchHz(k))
				vals := []float64{c.l, c.bass, 0, stageSpectral(a), a.Attack, a.Body, a.Tail, a.Late}
				if c.hp {
					vals[2] = 1
				}
				power := kit.Power(y[:opening])
				for h := range b {
					vals = append(vals, 10*math.Log10(max(1e-20, b[h]/power)/max(1e-20, bands[h]/norm)))
				}
				kit.Assert(kit.Finite(vals), "invalid load")
				results[j] = append(results[j], phaseRow(k, s.Rank, s.Split, vals...))
				if c == (lowCircuit{}) || c == (lowCircuit{.6, 10000, true}) || c == (lowCircuit{.9, 0, true}) {
					for w, start := range starts {
						exc := kit.Peak(tr.x[start:start+8192]) / orbit.Fork.Gap
						windows[j] = append(windows[j], phaseRow(k, s.Rank, s.Split, c.l, c.bass, vals[2], float64(start)/sr, exc, refRatios[w], balance(y[start:])))
					}
				}
			}
		}
	})
	rows := [][]string{strings.Fields("key rank split harp_h bass_ohm hp score attack body early late h1_db h2to5_db h6plus_db between_db")}
	for _, a := range results {
		rows = append(rows, a...)
	}
	fmt.Println("load cases", len(rows)-1)
	writeGapCSV(filepath.Join(root, name), rows)
	timeRows := [][]string{strings.Fields("key rank split harp_h bass_ohm hp start_s control_excursion recorded_db modeled_db")}
	for _, w := range windows {
		timeRows = append(timeRows, w...)
	}
	writeGapCSV(filepath.Join(root, "windows-"+name), timeRows)
}

func lowReadCSV(root, name string) [][]string {
	f := kit.Must(os.Open(filepath.Join(root, name)))
	defer f.Close()
	return kit.Must(csv.NewReader(f).ReadAll())[1:]
}
func lowFloat(s string) float64 { return kit.Must(strconv.ParseFloat(s, 64)) }

// Hold the open-circuit calibration fixed when connecting the load.
func TestLowLoadedFields(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" {
		t.Skip()
	}
	rows := lowReadCSV(root, "volume-full.csv")
	for _, family := range []string{"inverse", "volume", "groove"} {
		type option struct {
			model string
			beta  float64
		}
		scores := map[option]float64{}
		params := map[option]stagedField{}
		counts := map[option]int{}
		for _, r := range rows {
			if !strings.HasPrefix(r[3], family) || r[2] != "train" || lowFloat(r[1]) < 30 {
				continue
			}
			id := option{r[3], lowFloat(r[4])}
			scores[id] += lowFloat(r[8])
			counts[id]++
			params[id] = stagedField{lowFloat(r[5]), lowFloat(r[6]), lowFloat(r[7])}
		}
		var best option
		for id, v := range scores {
			if counts[id] != 144 {
				t.Fatal(id, counts[id])
			}
			if best.model == "" || v < scores[best] || v == scores[best] && (id.model < best.model || id.model == best.model && id.beta < best.beta) {
				best = id
			}
		}
		if best.model == "" {
			t.Fatal(family)
		}
		fields := map[int]lowFluxTable{}
		if family == "inverse" {
			b := lowRawField(0)
			for _, s := range lowPanel() {
				fields[s.Key] = b
			}
		} else {
			gap := lowFloat(best.model[len(best.model)-2:]) / 1000
			for k, a := range volumeTable(gap, family == "groove") {
				fields[k] = a.circuit(best.beta)
			}
		}
		t.Log(family, best)
		lowLoadPanel(root, "loaded-"+family+".csv", fields, params[best])
	}
}

func TestLowLoadResponse(t *testing.T) {
	for _, c := range []lowCircuit{{.3, 0, false}, {.6, 10000, false}, {.9, 50000, true}} {
		for _, hz := range []float64{40, 200, 1000, 6000} {
			x, y := make([]float64, sr), make([]float64, sr)
			for j := range x {
				x[j] = math.Sin(turn * hz * float64(j) / sr)
			}
			c.apply(y, x)
			w := 2 * sr * math.Tan(math.Pi*hz/sr)
			z := complex(180*harpFactor, w*c.l) + complex(c.bass, 0)/complex(1, w*c.bass*47e-9)
			expected := 10000 / math.Hypot(10000+real(z), imag(z))
			if c.hp {
				expected /= math.Sqrt(1 + math.Pow(2*sr*math.Tan(math.Pi*35/sr)/w, 8))
			}
			got := kit.RMS(y[sr/2:]) * math.Sqrt2
			if math.Abs(got-expected) > 1e-9 {
				t.Fatal(c, hz, got, expected)
			}
		}
	}
}

// Keep excursion bins fixed across readouts. Use the same strikes at
// each time. The windows are repeated observations, not extra strikes.
func TestLowCircuitReport(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" {
		t.Skip()
	}
	stats := [][]string{strings.Fields("field beta inductance bass hp group n mean_score attack late median_bias_db median_abs_bias_db")}
	windows := [][]string{strings.Fields("field inductance bass hp excursion_min n median_bias_db median_abs_bias_db")}
	type summary struct {
		score, attack, late float64
		bias, absolute      []float64
	}
	emit := func(dst *[][]string, groups map[string]*summary, score bool) {
		keys := make([]string, 0, len(groups))
		for id := range groups {
			keys = append(keys, id)
		}
		slices.Sort(keys)
		for _, id := range keys {
			a := groups[id]
			n := float64(len(a.bias))
			row := append(strings.Fields(id), fmt.Sprint(len(a.bias)))
			if score {
				for _, v := range []float64{a.score, a.attack, a.late} {
					row = append(row, fmt.Sprintf("%.6f", v/n))
				}
			}
			for _, v := range [][]float64{a.bias, a.absolute} {
				row = append(row, fmt.Sprintf("%.6f", kit.Median(v)))
			}
			*dst = append(*dst, row)
		}
	}
	for _, file := range []string{"volume-full", "loading", "loaded-inverse", "loaded-volume", "loaded-groove"} {
		groups := map[string]*summary{}
		for _, r := range lowReadCSV(root, file+".csv") {
			k, rank := int(lowFloat(r[0])), int(lowFloat(r[1]))
			id, i := file+" - "+strings.Join(r[3:6], " "), 6
			if file == "volume-full" {
				id, i = r[3]+" "+r[4]+" - - -", 8
			}
			var subsets []string
			switch {
			case k >= 52:
				if rank >= 30 {
					subsets = []string{"upper"}
				} else {
					subsets = []string{"upper_soft"}
				}
			case r[2] == "train":
				if rank >= 30 {
					subsets = []string{"train"}
				}
			case rank < 30:
				subsets = []string{"soft"}
			default:
				subsets = []string{"held", r[2]}
				if rank >= 39 {
					if k < 40 {
						subsets = append(subsets, "lowest")
					} else {
						subsets = append(subsets, "next")
					}
				}
			}
			for _, s := range subsets {
				key := id + " " + s
				if groups[key] == nil {
					groups[key] = &summary{}
				}
				a := groups[key]
				a.score += lowFloat(r[i])
				a.attack += lowFloat(r[i+1])
				a.late += lowFloat(r[i+4])
				d := lowFloat(r[i+7]) - lowFloat(r[i+5])
				a.bias = append(a.bias, d)
				a.absolute = append(a.absolute, math.Abs(d))
			}
		}
		emit(&stats, groups, true)
		if file == "volume-full" {
			continue
		}
		bins := map[string]*summary{}
		all := lowReadCSV(root, "windows-"+file+".csv")
		if len(all) != 544*3*6 {
			t.Fatal(file, len(all))
		}
		for _, r := range all {
			if lowFloat(r[0]) >= 52 || lowFloat(r[1]) < 30 || r[2] == "train" {
				continue
			}
			x := lowFloat(r[7])
			edge := 0.
			for _, u := range []float64{.5, 1, 1.5, 2, 3, 4} {
				if x >= u {
					edge = u
				}
			}
			id := file + " " + strings.Join(r[3:6], " ") + " " + fmt.Sprint(edge)
			if bins[id] == nil {
				bins[id] = &summary{}
			}
			d := lowFloat(r[9]) - lowFloat(r[8])
			a := bins[id]
			a.bias = append(a.bias, d)
			a.absolute = append(a.absolute, math.Abs(d))
		}
		emit(&windows, bins, false)
	}
	writeGapCSV(filepath.Join(root, "circuit-summary.csv"), stats)
	writeGapCSV(filepath.Join(root, "circuit-excursion.csv"), windows)
}
