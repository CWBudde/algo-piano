package struck

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

type lowProbe struct {
	family string
	value  float64
}

func lowProbes() []lowProbe {
	probes := []lowProbe{{"base", 1}}
	add := func(name string, values ...float64) {
		for _, x := range values {
			probes = append(probes, lowProbe{name, x})
		}
	}
	add("backing", .25, .5, 1, 2, 4, 8)
	add("mass", .9, 1.1)
	add("gyration_mm", 1, 2)
	add("position", -.06, -.03, .03, .06)
	add("width", .5, 1.5, 2)
	add("width_mm", 3, 6)
	add("log_slope", .75, 1.25)
	add("launch_scale", .7, .85, 1.15, 1.3)
	return probes
}

// Retune after changing the spring. All other comparisons keep the
// identical assembly. Changing strike position requires new projections
// at the center and on both sides of the contact patch.
func (q lowProbe) voice(k int, p tunedParams, base stagedVoice) (stagedVoice, float64) {
	u := base
	f := &u.m.Tine.Base.Orbit.Fork
	v := q.value
	switch q.family {
	case "backing":
		u.v.compliance = v
	case "mass", "gyration_mm":
		local, a := p.tuneFrame(k)
		if q.family == "mass" {
			a.SpringMass *= v
		} else {
			a.SpringInertia = a.SpringMass * math.Pow(.001*v, 2)
		}
		sol := solveSpring(func(x float64) float64 {
			a.SpringPosition = x
			return 1200 * math.Log2(geometryFund(pilotModes(a, 48, local.Strike)).Hz/kit.PitchHz(k))
		})
		a.SpringPosition = sol.position
		u.v, _, u.q = pilotVoiceFrom(k, local, 48, a)
		return u, sol.position
	case "position":
		f.Position += v
		modes := append([]geometryMode(nil), u.v.modes...)
		for i := range modes {
			modes[i].Contact = modes[i].at(f.Position)
		}
		u.v = geometryBasis{Vertical: modes}.contact(0, f.Position)
	case "width", "width_mm":
		law := u.m.Models["both"]
		if q.family == "width" {
			law.Width *= v
		} else {
			law.Width = .001 * v / nominalTine(k)
		}
		u.m.Models = map[string]impactLaw{"both": law}
	case "log_slope", "launch_scale":
		f.Anchors = append([]forkAnchor(nil), f.Anchors...)
		for i := range f.Anchors {
			a := &f.Anchors[i]
			if q.family == "launch_scale" {
				a.Speed *= v
			} else {
				a.Speed = math.Pow(a.Speed, v)
			}
		}
	case "base":
	default:
		panic(q.family)
	}
	return u, 0
}

func TestLowPhysicsStudy(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" {
		t.Skip()
	}
	var reg registerParams
	var law modeLoss
	kit.Check(json.Unmarshal(kit.Must(os.ReadFile(filepath.Join(root, "LOW_REGISTER.json"))), &reg))
	kit.Check(json.Unmarshal(kit.Must(os.ReadFile(filepath.Join(root, "LOW_LOSS.json"))), &law))
	p := tunedDecode(reg, make([]float64, tunedDim))
	panel := lowPanel()
	keys := map[int][]lowStrike{}
	var ordered []int
	for _, s := range panel {
		if len(keys[s.Key]) == 0 {
			ordered = append(ordered, s.Key)
		}
		keys[s.Key] = append(keys[s.Key], s)
	}
	results := make([][][]string, len(ordered))
	kit.Parallel(len(ordered), 6, func(idx int) {
		k := ordered[idx]
		v, m, q, pos := p.voice(k, 48)
		base := stagedVoice{v: v, m: m, q: q}
		analyzer := panelAnalyzer(decayStarts...)
		fft := etiPowerWindow(8192, 8192)
		levels := func(x []float64) [4]float64 {
			power := lowBands(fft(x[4*sr:]), kit.PitchHz(k))
			for j := range power {
				power[j] = 10 * math.Log10(max(1e-20, power[j]/kit.Power(x[:opening])))
			}
			return power
		}
		type target struct {
			ref       pilotFeatures
			levels    [4]float64
			peak, rms float64
		}
		targets := map[int]target{}
		const n = 4*sr + 8192
		for _, s := range keys[k] {
			x := kit.ReadF32(s.path())[:n]
			targets[s.Rank] = target{analyzer(x), levels(x), kit.Peak(x), kit.RMS(x[:opening])}
		}
		for _, probe := range lowProbes() {
			u, location := probe.voice(k, p, base)
			if location == 0 {
				location = pos
			}
			orbit := u.m.Tine.Base.Orbit
			for _, s := range keys[k] {
				r := s.Rank
				target := targets[r]
				var tr mountTrace
				_, stats := u.v.renderLoss(u.m, r, n, u.q, &tr, &law)
				high := 0.
				for j, energy := range tr.Handoff.Modes {
					if u.v.modes[j].Order > 0 {
						high += energy
					}
				}
				y := tr.x
				field := orbit.Fields["both"]
				field.Angle = u.v.angle
				field.pickup(y, tr.x, tr.z, orbit.Fork.Gap, 4)
				c := decayMetric(target.ref, analyzer(y))
				b := levels(y)
				vals := []float64{probe.value, stageSpectral(c), c.Attack, c.Body, c.Tail, c.Late,
					stats.DurationMS, stats.Compression, stats.HalfWidth, high, location, 1200 * math.Log2(u.v.baseHz/kit.PitchHz(k)),
					orbit.Fork.at(r).Speed, kit.DB20(target.peak), kit.DB20(kit.Peak(y)), kit.DB20(target.rms), kit.DB20(kit.RMS(y[:opening]))}
				for j := range b {
					vals = append(vals, b[j]-target.levels[j])
				}
				kit.Assert(kit.Finite(vals), "nonfinite physics probe")
				row := phaseRow(k, r, s.Split, vals...)
				results[idx] = append(results[idx], append([]string{probe.family}, row...))
			}
		}
		fmt.Println("finished", k)
	})
	rows := [][]string{strings.Fields("family key rank split value score attack body early late contact_ms indentation half_width higher_fraction spring_position pitch_cents speed record_peak_db model_peak_db record_rms_db model_rms_db h1_db h2to5_db h6plus_db between_db")}
	for _, a := range results {
		rows = append(rows, a...)
	}
	writeGapCSV(filepath.Join(root, "physics.csv"), rows)
}

func TestLowSeriesContact(t *testing.T) {
	for _, c := range []float64{0, .25, 1, 8} {
		tip := impactContact{compliance: c, Law: impactLaw{Exponent: 1.6}}
		last := 0.
		for _, d := range []float64{0, .0001, .1, 1, 5, 20} {
			q := tip.indentation(d*impactReference) / impactReference
			if math.Abs(q+c*math.Pow(q, 1.6)-d) > 1e-10 || q < last || q > d+1e-10 {
				t.Fatal(c, d, q)
			}
			last = q
		}
	}
}

func TestLowRotaryMass(t *testing.T) {
	a := forkAssembly{Tine: assemblyBeam{.18, .06, .015}, Bar: assemblyBeam{.1, 10, .1}, BlockMass: .05, Inertia: 1e-5, Translation: 1e11, Rotation: 1e10, SpringMass: .00025, SpringPosition: .88}
	m := a.modes(16, .275)[0]
	for _, x := range []float64{.1, .5, .88} {
		const step = 1e-6
		slope := (m.at(x+step) - m.at(x-step)) / (2 * step * m.length)
		if math.Abs(slope-m.slopeAt(x)) > 1e-6 {
			t.Fatal(slope, m.slopeAt(x))
		}
	}
	a.SpringInertia = a.SpringMass * .002 * .002
	v := a.modes(16, .275)[0]
	if v.Hz >= m.Hz || v.Hz < .999*m.Hz {
		t.Fatal(m.Hz, v.Hz)
	}
}

func TestLowProbeIsolation(t *testing.T) {
	p := tunedParams{registerParams: registerParams{Strike: .35, Width: .05, Mount: 4e5, Clearance: 1, BarScale: [3]float64{1, 1, 1}, SpringGrams: [4]float64{.25, .2, .17, .1}}, Exponent: 1.6}
	v, m, q, _ := p.voice(29, 12)
	base := stagedVoice{v: v, m: m, q: q}
	for _, a := range lowProbes() {
		if a.family == "mass" || a.family == "gyration_mm" {
			continue
		}
		b, _ := a.voice(29, p, base)
		if a.family == "position" && b.v.pressure[0][0] == base.v.pressure[0][0] {
			t.Fatal("strike unchanged")
		}
	}
	f := base.m.Tine.Base.Orbit.Fork
	if f.Position != p.Strike || f.at(1).Speed != .01 || f.at(42).Speed != 1 || base.m.Models["both"].Width != p.Width || base.v.compliance != 0 {
		t.Fatal("probe modified control")
	}
}

// Compare dynamics within a key in dB relative to rank 30. A fixed
// interface gain or a constant edit of a whole key cancels here.
func TestLowPhysicsReport(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" {
		t.Skip()
	}
	f := kit.Must(os.Open(filepath.Join(root, "physics.csv")))
	data := kit.Must(csv.NewReader(f).ReadAll())
	kit.Check(f.Close())
	read := func(s string) float64 { return kit.Must(strconv.ParseFloat(s, 64)) }
	type id struct {
		lowProbe
		k, r int
	}
	type metrics struct {
		split string
		x     [25]float64
	}
	all := map[id]metrics{}
	for _, row := range data[1:] {
		var m metrics
		m.split = row[3]
		for i := 4; i < len(row); i++ {
			m.x[i] = read(row[i])
		}
		key := id{lowProbe{row[0], m.x[4]}, int(read(row[1])), int(read(row[2]))}
		if _, ok := all[key]; ok {
			t.Fatal("duplicate", key)
		}
		all[key] = m
	}
	panel := lowPanel()
	if len(all) != len(panel)*len(lowProbes()) {
		t.Fatal("incomplete panel")
	}
	rows := [][]string{strings.Fields("family value group n score attack body early late contact_ms higher_fraction raw_pitch_mae_cents peak_mae_db rms_mae_db median_h1_db median_h6plus_db median_balance_db wins")}
	for _, q := range lowProbes() {
		for _, g := range strings.Fields("train key rank both held low next loud_low loud_next soft upper upper_soft") {
			var sums [10]float64
			var h1, h6, balance []float64
			wins := 0
			for _, s := range panel {
				k, r := s.Key, s.Rank
				held := k < 52 && s.Split != "train"
				ok := r >= 30 && s.Split == g
				switch g {
				case "held":
					ok = held && r >= 30
				case "low":
					ok = held && r >= 30 && k < 40
				case "next":
					ok = held && r >= 30 && k >= 40
				case "loud_low":
					ok = held && r >= 39 && k < 40
				case "loud_next":
					ok = held && r >= 39 && k >= 40
				case "soft":
					ok = held && r < 30
				case "upper_soft":
					ok = k >= 52 && r < 30
				}
				if !ok {
					continue
				}
				m := all[id{q, k, r}]
				if m.split != s.Split {
					t.Fatal("split mismatch")
				}
				a := m.x
				b := all[id{q, k, 30}].x
				if a[5] < all[id{lowProbe{"base", 1}, k, r}].x[5] {
					wins++
				}
				for i, v := range []float64{a[5], a[6], a[7], a[8], a[9], a[10], a[13], math.Abs(a[15]), math.Abs((a[18] - b[18]) - (a[17] - b[17])), math.Abs((a[20] - b[20]) - (a[19] - b[19]))} {
					sums[i] += v
				}
				h1 = append(h1, a[21])
				h6 = append(h6, a[23])
				balance = append(balance, a[23]-a[21])
			}
			n := len(h1)
			row := []string{q.family, fmt.Sprint(q.value), g, fmt.Sprint(n)}
			for _, v := range sums {
				row = append(row, fmt.Sprintf("%.6f", v/float64(n)))
			}
			for _, v := range [][]float64{h1, h6, balance} {
				row = append(row, fmt.Sprintf("%.6f", kit.Median(v)))
			}
			rows = append(rows, append(row, fmt.Sprint(wins)))
		}
	}
	writeGapCSV(filepath.Join(root, "physics-summary.csv"), rows)
}
