package struck

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"math/cmplx"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Use complete player tracks for the common peak ceiling. Keep real
// context beyond 1 s so padding cannot create a false release.
// First second of the same spectra as the comparison. Left to right:
// recording, elastic, difference, viscoelastic, difference.
func TestLowRelaxInspect(t *testing.T) {
	root, dir := os.Getenv("LOW_ROOT"), os.Getenv("RELAX_INSPECT")
	if root == "" || dir == "" {
		t.Skip()
	}
	kit.Check(os.Mkdir(dir, 0700))
	panel, p, mass := contactPanel(root)
	x := relaxBest(root)
	inspectSheets(dir, panel, []int{0, 2, 5, 3, 6}, func(s lowStrike) [][]float64 { return lossAudio(relaxTracks(x, p, mass, s)) })
}

func inspectSheets(dir string, panel []lowStrike, ids []int, render func(lowStrike) [][]float64) {
	const width = 288
	for _, keys := range [][]int{{28, 29, 33, 39}, {40, 45, 51, 52}, {55, 66, 69, 77}, {80, 88, 91}} {
		img := image.NewRGBA(image.Rect(0, 0, len(ids)*(width+4), len(keys)*(lossRows+6)))
		for row, k := range keys {
			var tracks [][]float64
			for _, s := range panel {
				if s.Key == k && s.Rank == 41 {
					tracks = render(s)
					break
				}
			}
			kit.Parallel(len(ids), 5, func(col int) {
				spec := lossSpectrum(tracks[ids[col]][:sr*10/9])
				for j := range lossRows {
					for i := range width {
						v := int(spec[j*lossCols+i*3])
						clip := func(c int) uint8 { return uint8(min(255, max(0, c))) }
						img.SetRGBA(col*(width+4)+i, row*(lossRows+6)+j, color.RGBA{clip(2*v - 80), clip(3*v - 345), clip(min(3*v, 330-2*v) + max(0, 5*v-950)), 255})
					}
				}
			})
		}
		f := kit.Must(os.OpenFile(filepath.Join(dir, fmt.Sprintf("from-%d.png", keys[0])), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600))
		kit.Check(png.Encode(f, img))
		kit.Check(f.Close())
	}
}

func TestInspectPitch(t *testing.T) {
	for _, tc := range []struct{ hz, delta, level float64 }{{41.2, -.19, .5}, {830, 3.2, 1.1}, {440, 0, 1}} {
		ref, model := make([]float64, 6*sr/5), make([]float64, 6*sr/5)
		for i := range ref {
			sec := float64(i) / sr
			ref[i] = math.Cos(turn*tc.hz*sec+.9) + .6*math.Cos(2*(turn*tc.hz*sec+.9))
			model[i] = tc.level*math.Cos(turn*(tc.hz+tc.delta)*sec) + .6*math.Cos(2*turn*(tc.hz+tc.delta)*sec)
		}
		a, b := phaseBands(ref, tc.hz), phaseBands(model, tc.hz+tc.delta)
		for _, h := range []int{1, 2} {
			d := inspectHz(b, h, .25, .95) - inspectHz(a, h, .25, .95)
			if math.IsNaN(d) || math.Abs(d-tc.delta) > .003 {
				t.Fatalf("%+v H%d got %f", tc, h, d)
			}
		}
		fixed, tuned, tracked := inspectControls(model, a, b)
		err := func(y []float64) float64 { return kit.RMS(kit.Sub(ref, y)[sr/4 : sr]) }
		want := math.Abs(tc.level-1) / math.Sqrt2
		if math.Abs(err(tuned)-want) > .005 || math.Abs(err(tracked)-want) > .005 || tc.delta != 0 && err(fixed) <= err(tuned) {
			t.Fatalf("%+v %v %v %v", tc, err(fixed), err(tuned), err(tracked))
		}
	}
}

// Estimate apparent fundamental independently from each harmonic.
func inspectHz(p phaseTrack, h int, lo, hi float64) float64 {
	if h > len(p.lines) {
		return math.NaN()
	}
	p.hz *= float64(h)
	p.lines = p.lines[h-1 : h]
	return phaseRate(p, lo, hi) / float64(h)
}

// Hold the same initial phase as the fixed control, but allow a single
// frequency difference. Reject gaps rather than extrapolate through them.
func inspectControls(y []float64, ref, m phaseTrack) (fixed, tuned, tracked []float64) {
	tracked, fixed = phaseAlign(y, ref, m)
	const first = 21 - phaseHalf/phaseHop
	for i := first; i <= 105-phaseHalf/phaseHop; i++ {
		if math.IsNaN(ref.hzAt(i)) || math.IsNaN(m.hzAt(i)) {
			return nil, nil, nil
		}
	}
	delta := inspectHz(ref, 1, .25, .95) - inspectHz(m, 1, .25, .95)
	line := make([]complex128, len(ref.lines[0]))
	offset := phaseUnit(ref.lines[0][first] * cmplx.Conj(m.lines[0][first]))
	// Center the synthetic reference on the model plus the measured
	// offset so even a large inter-carrier difference cannot alias.
	linear := ref
	linear.hz = m.hz + delta
	linear.lines = append([][]complex128{line}, ref.lines[1:]...)
	for i, z := range m.lines[0] {
		line[i] = phaseUnit(z) * offset * cmplx.Rect(ref.level, turn*(ref.hz-linear.hz)*phaseTime(first))
	}
	tuned, _ = phaseAlign(y, linear, m)
	return
}

func inspectPower(x []float64, fft func([]float64) []float64, start, end int) [2]float64 {
	var power [2]float64
	for center := start; center <= end; center += sr / 50 {
		for j, v := range fft(x[center-4096:]) {
			f := float64(j) * sr / 8192
			if f >= 25 && f < 120 {
				power[0] += v
			}
			if f >= 2000 && f < 6000 {
				power[1] += v
			}
		}
	}
	return power
}

func inspectLine(p phaseTrack, h int, start, end float64) float64 {
	if h > len(p.lines) {
		return math.NaN()
	}
	var power, n float64
	for i, z := range p.lines[h-1] {
		if phaseTime(i) >= start && phaseTime(i) <= end {
			power += cmplx.Abs(z) * cmplx.Abs(z)
			n++
		}
	}
	return 10 * math.Log10(power/(2*n*p.level*p.level))
}

func TestLowRelaxPitch(t *testing.T) {
	root, dir := os.Getenv("LOW_ROOT"), os.Getenv("RELAX_PITCH")
	if root == "" || dir == "" {
		t.Skip()
	}
	panel, p, mass := contactPanel(root)
	x := relaxBest(root)
	batch := make([][][]string, len(panel))
	kit.Parallel(len(panel), 6, func(i int) {
		s := panel[i]
		const n = 6 * sr / 5
		rec := kit.ReadF32(s.path())[:n]
		rec = kit.Scaled(rec, 1/kit.RMS(rec[:opening]))
		ref := phaseBands(rec, gapPitch(rec[:sr], s.Key))
		fft := etiPowerWindow(8192, 8192)
		for _, name := range []string{"elastic", "relax"} {
			b := relaxPrepare(name, x, p, mass)(s)
			u := b.Voice
			y, _ := u.v.renderLoss(u.m, s.Rank, n, u.q, nil, &b.Loss)
			y = kit.Scaled(y, 1/kit.RMS(y[:opening]))
			m := phaseBands(y, kit.PitchHz(s.Key))
			fixed, tuned, tracked := inspectControls(y, ref, m)
			var v []float64
			for _, t := range []phaseTrack{ref, m} {
				for _, h := range []int{1, 2, 3} {
					v = append(v, inspectHz(t, h, .25, .95))
				}
				v = append(v, inspectHz(t, 1, .12, .22), inspectHz(t, 1, .75, .9), inspectLine(t, 1, .25, .95))
			}
			for _, a := range [][]float64{y, fixed, tuned, tracked} {
				d := math.NaN()
				if a != nil {
					d = etiResidualDB(rec[sr/4:sr], kit.Sub(rec[sr/4:sr], a[sr/4:sr]))
				}
				v = append(v, d)
			}
			for _, h := range []int{1, 2, 3, 4, 5} {
				v = append(v, inspectLine(m, h, .25, .95)-inspectLine(ref, h, .25, .95))
			}
			for _, w := range [][2]int{{sr / 10, sr / 5}, {sr / 4, 95 * sr / 100}} {
				a, b := inspectPower(rec, fft, w[0], w[1]), inspectPower(y, fft, w[0], w[1])
				for j := range a {
					v = append(v, 10*math.Log10(b[j]/a[j]))
				}
			}
			c := inspectClock(ref, m)
			v = append(v, c[:]...)
			for _, track := range []phaseTrack{ref, m} {
				for _, h := range []int{2, 3, 4} {
					v = append(v, inspectHz(track, h, .12, .22), inspectHz(track, h, .75, .9), inspectLine(track, h, .25, .95))
				}
			}
			row := phaseRow(s.Key, s.Rank, name, v...)
			batch[i] = append(batch[i], row)
		}
	})
	rows := [][]string{strings.Fields(inspectColumns)}
	for _, pair := range batch {
		rows = append(rows, pair...)
	}
	writeGapCSV(filepath.Join(dir, "pitch-clock.csv"), rows)
}

func TestInspectClock(t *testing.T) {
	// A delay rotates each line by its order times a shared angle. A
	// polarity reversal adds pi to every order, which a delay cannot do.
	for _, sign := range []float64{1, -1} {
		a, b := make([]float64, 6*sr/5), make([]float64, 6*sr/5)
		for i := range a {
			sec := float64(i) / sr
			wave := func(p float64) float64 { return .05*math.Cos(p) + math.Cos(2*p) + .8*math.Cos(3*p) }
			a[i] = wave(turn*100*sec + .3)
			b[i] = sign * wave(turn*100.7*sec)
		}
		v := inspectClock(phaseBands(a, 100), phaseBands(b, 100.7))
		good, bad := v[1], v[2]
		if sign < 0 {
			good, bad = bad, good
		}
		if !(good < -35 && bad > -12 && v[3] < -50 && v[0] > 0) {
			t.Fatal(sign, v)
		}
	}
}

// Compare complex harmonic vectors, without synthesizing or changing
// audio. Allow a common phase at each frame, then independent phases.
// Use the opposite polarity as a separate check on the whole strike.
func inspectClock(ref, m phaseTrack) [4]float64 {
	var e [4]float64
	var total float64
	const steps = 720
	var grid [steps]complex128
	for i := range grid {
		grid[i] = cmplx.Rect(1, turn*float64(i)/steps)
	}
	n := min(len(ref.lines), len(m.lines))
	cross := make([]complex128, n)
	for i := range ref.lines[0] {
		t := phaseTime(i)
		if t < .25 || t > .95 {
			continue
		}
		var sum float64
		for j := range cross {
			a, b := ref.lines[j][i], m.lines[j][i]
			cross[j] = a * cmplx.Conj(b)
			x, y := cmplx.Abs(a), cmplx.Abs(b)
			sum += x*x + y*y
			total += x * x
			e[3] += (x - y) * (x - y)
		}
		err := func(rot complex128) float64 {
			var z complex128
			for j := n - 1; j >= 0; j-- {
				z = (z + cross[j]) * rot
			}
			return sum - 2*real(z)
		}
		e[0] += err(cmplx.Rect(1, turn*(ref.hz-m.hz)*t))
		plus, minus := sum, sum
		for _, rot := range grid {
			d := err(rot)
			plus = min(plus, d)
			minus = min(minus, 2*sum-d)
		}
		e[1] += plus
		e[2] += minus
	}
	for j := range e {
		e[j] = 10 * math.Log10(max(1e-14, e[j]/total))
	}
	return e
}

const inspectColumns = `
key rank method
rec_hz rec_h2_hz rec_h3_hz rec_early rec_late rec_h1_db
model_hz model_h2_hz model_h3_hz model_early model_late model_h1_db
raw_db fixed_db tuned_db tracked_db
h1_db h2_db h3_db h4_db h5_db bass_early_db high_early_db bass_db high_db
lines_raw_db lines_common_db lines_reverse_db lines_magnitude_db
rec_h2_early rec_h2_late rec_h2_db rec_h3_early rec_h3_late rec_h3_db rec_h4_early rec_h4_late rec_h4_db
model_h2_early model_h2_late model_h2_db model_h3_early model_h3_late model_h3_db model_h4_early model_h4_late model_h4_db`

func TestLowRelaxPitchReport(t *testing.T) {
	dir := os.Getenv("RELAX_PITCH")
	if dir == "" {
		t.Skip()
	}
	rows := lowReadCSV(dir, "pitch-clock.csv")
	panel := lowPanel()
	if len(rows) != 2*len(panel) {
		t.Fatal("incomplete panel")
	}
	columns := strings.Fields(inspectColumns)
	for i, r := range rows {
		s := panel[i/2]
		if len(r) != len(columns) || lowFloat(r[0]) != float64(s.Key) || lowFloat(r[1]) != float64(s.Rank) || r[2] != []string{"elastic", "relax"}[i%2] {
			t.Fatal("unpaired row", i)
		}
	}
	for _, g := range []struct {
		name                     string
		lo, hi, minRank, maxRank int
	}{
		{"loud", 28, 39, 39, 42}, {"held", 28, 39, 39, 42}, {"loud bass", 28, 51, 39, 42}, {"hard bass", 28, 51, 30, 42}, {"soft lowest", 28, 39, 6, 24}, {"soft bass", 28, 51, 6, 24}, {"above E3", 53, 100, 30, 42},
	} {
		for _, method := range []string{"elastic", "relax"} {
			vals := map[string][]float64{}
			var match, clear, weak, n int
			for i, r := range rows {
				s := panel[i/2]
				if r[2] != method || s.Key < g.lo || s.Key > g.hi || s.Rank < g.minRank || s.Rank > g.maxRank || g.name == "held" && s.Split == "train" {
					continue
				}
				n++
				v := map[string]float64{}
				for j := 3; j < len(columns); j++ {
					v[columns[j]] = lowFloat(r[j])
				}
				// One relative sign convention for the harp. Four at the bottom,
				// then alternating triples. Never select by the error of this key.
				wired, other := v["lines_common_db"], v["lines_reverse_db"]
				if (orbitField{}).wired73(s.Key).reversed {
					wired, other = other, wired
				}
				if wired < other {
					match++
				}
				if other-wired > 1 {
					clear++
				}
				if v["high_db"] < 0 {
					weak++
				}
				v["wired"] = wired
				v["h2_cents"] = 1200 * math.Log2(v["model_h2_hz"]/v["rec_h2_hz"])
				for k, x := range v {
					if !math.IsNaN(x) {
						vals[k] = append(vals[k], x)
					}
				}
			}
			med := func(k string) float64 { return kit.Median(vals[k]) }
			t.Logf("%s %s n=%d sign=%d (>1dB %d) lines raw/common/wired/magnitude %.2f %.2f %.2f %.2f", g.name, method, n, match, clear, med("lines_raw_db"), med("lines_common_db"), med("wired"), med("lines_magnitude_db"))
			t.Logf("waveform n=%d raw/fixed/tuned/tracked %.2f %.2f %.2f %.2f H2 cents %.2f H1/bass/high %.2f %.2f %.2f high below %d", len(vals["tracked_db"]), med("raw_db"), med("fixed_db"), med("tuned_db"), med("tracked_db"), med("h2_cents"), med("h1_db"), med("bass_db"), med("high_db"), weak)
		}
	}
}
