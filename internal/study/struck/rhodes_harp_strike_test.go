package struck

import (
	"math"
	"os"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestHarpStrikeBasis(t *testing.T) {
	// With the bending axes uncoupled the vertical transfer function
	// must reproduce the existing fork, including off-center contacts.
	const n = 24
	p := pilotParams{Mount: 395000, SpringLocation: .85, SpringGrams: .162, Strike: .37}
	for _, k := range []int{28, 52, 53, 63} {
		a := pilotAssembly(k, p)
		law := modeLoss{Translation: 1, Rotation: .39}
		var modes []geometryMode
		r := barSolve(a, k, n, false, 0, law, &modes)
		ref := pilotModes(a, n, p.Strike)
		fund := geometryFund(modes)
		if math.Abs(turn*fund.Hz/r.w-1) > 1e-10 || math.Abs(fund.Tip/geometryFund(ref).Tip-1) > 1e-8 {
			t.Fatal(k, fund.Hz, fund.Tip)
		}
		for _, x := range []float64{.32, .37, .42, 1} {
			var s [2]float64
			for j, set := range [][]geometryMode{ref, modes} {
				for _, m := range set {
					s[j] += m.Tip * m.at(x) / math.Pow(turn*m.Hz, 2)
				}
			}
			if !(math.Abs(s[1]/s[0]-1) < 1e-8) {
				t.Fatal(k, x, s)
			}
		}
	}
}

func TestHarpStrikeBands(t *testing.T) {
	const k = 55
	hz := kit.PitchHz(k) * math.Exp2(16./1200)
	fft := etiPowerWindow(8192, 16384)
	var got [2]strikeBands
	for j, scale := range []float64{.01, 2} {
		x := make([]float64, sr)
		for i := range x {
			u := turn * hz * float64(i) / sr
			x[i] = scale * (math.Sin(3*u) + .2*math.Sin(7*u) + .1*math.Sin(17*u))
		}
		got[j] = strikeSpectrum(x, k, .55, fft)
		for i, want := range []float64{.2, .1} {
			b := got[j][i]
			if !(b.clear && math.Abs(b.db-kit.DB20(want/math.Sqrt(1.05))) < .1) {
				t.Fatal(i, b)
			}
			if j > 0 && math.Abs(got[0][i].db-b.db) > 1e-9 {
				t.Fatal("gain sensitivity")
			}
		}
	}
}

// Preserve unit generalized mass in the full two-plane system. The
// contact and pickup see only the vertical component of each mode.
func strikeProjection(a forkAssembly, n int, w float64, v []float64) geometryMode {
	m := assemblyMode{Hz: w / turn, length: a.Tine.Length, shape: make([]float64, 2+2*n), strain: barStrain(v, n)}
	m.shape[1] = w * v[1] / math.Sqrt(a.Rotation)
	m.shape[0] = w*v[0]/math.Sqrt(a.Translation) - a.SupportOffset*m.shape[1]
	for i := range n {
		ei, _ := a.TineSection((float64(i) + .5) / float64(n))
		scale := w / math.Sqrt(ei*a.Tine.Length/float64(n))
		m.shape[2+2*i] = v[2+2*i] * scale
		m.shape[3+2*i] = v[3+2*i] * scale
	}
	if m.at(1) < 0 {
		for i := range m.shape {
			m.shape[i] *= -1
		}
	}
	m.Root, m.Slope, m.Tip = m.shape[0], m.shape[1], m.at(1)
	return geometryMode{assemblyMode: m, Order: -1}
}

type strikeFork struct {
	contact geometryContact
	shape   restoringShape
	pole    complex128
	vectors [][]float64
}

func makeStrikeFork(a forkAssembly, k, n int, pos float64, law modeLoss) strikeFork {
	var modes []geometryMode
	r := barSolve(a, k, n, true, 1, law, &modes)
	for i := range modes {
		modes[i].Contact = modes[i].at(pos)
	}
	v := geometryBasis{Vertical: modes}.contact(0, pos)
	m := v.modes[0].assemblyMode
	kit.Assert(math.Abs(turn*m.Hz/r.w-1) < 1e-10 && m.Tip > 0, "incorrect primary")
	return strikeFork{v, restoringBeam(a, m), r.pole, r.vectors}
}

// Reuse the expanded shared SI hammer, pickup calibration and rank
// mapping. Recompute tip mass and shortening from the new geometry.
// Keep the raw frequencies, with the condensed support pole only on
// the tracked fundamental. Higher modes use the existing modal loss.
func (f strikeFork) system(a siTarget, sub int) (*coupledSystem, *siHammer) {
	v := f.contact
	v.relax = a.s.Voice.v.relax
	v.baseHz = a.s.Voice.m.Tine.Base.Orbit.Fork.at(a.s.Rank).Hz // cancel automatic pitch scaling
	a.s.Voice.v = v
	a.key.mass = 1 / (v.modes[0].Tip * v.modes[0].Tip)
	a.key.shape = f.shape
	a.key.pickup.shortening = f.shape.shortening
	p := siSetting{.0055, 3.25, 2 * 1.5e11 * math.Pow(impactReference, 2.8)}
	sys, h := a.system(p, sub)
	bare := a.s.Loss
	bare.Translation, bare.Rotation = 0, 0
	m := &sys.modes[0]
	m.omega = real(f.pole)
	base, energy := bare.rates(m.omega, v.modes[0].strain)
	m.decay = base + imag(f.pole)
	m.energyLoss = energy / (a.scale * a.scale)
	m.free = forkTransition(m.omega, m.decay, sys.dt/2)
	return sys, h
}

type strikeBand struct {
	db    float64
	clear bool
}
type strikeBands [2]strikeBand

// Sum equal-width regions around harmonics and between adjacent
// harmonics. Only the recording determines eligibility, so a model
// that loses the entire band cannot remove itself from the score.
func strikeSpectrum(x []float64, k int, sec float64, fft func([]float64) []float64) strikeBands {
	power := fft(x[int(math.Round(sec*sr))-4096:])
	hz := clockPitch(power, kit.PitchHz(k))
	bin := float64(sr) / float64(2*(len(power)-1))
	width := min(18., .22*hz)
	area := func(h float64) float64 {
		lo, hi := int(math.Ceil((h*hz-width)/bin)), int(math.Ceil((h*hz+width)/bin))
		return kit.Sum(power[lo:hi])
	}
	var bands strikeBands
	for j, span := range [][2]int{{6, 12}, {13, 24}} {
		var near, between float64
		for h := span[0]; h <= span[1]; h++ {
			near += area(float64(h))
			between += .5 * (area(float64(h)-.5) + area(float64(h)+.5))
		}
		db := kit.DB20(math.Sqrt(near / kit.Power(x[:opening])))
		bands[j] = strikeBand{max(-60., db), db >= -60 && near >= 4*between}
	}
	return bands
}

type strikeObservation struct {
	attack pilotFeatures
	band   [4]strikeBands
	high   float64
}

func observeStrike(k int, x []float64) strikeObservation {
	r := strikeObservation{attack: panelAnalyzer()(x)}
	// Energy from 2 to 6 kHz in the first 85 ms, including nonharmonic sound.
	p := etiPowerWindow(4096, 4096)(x)
	r.high = kit.DB20(math.Sqrt(kit.Sum(p[171:512]) / kit.Power(x[:opening])))
	fft := etiPowerWindow(8192, 16384)
	for i, sec := range []float64{.1, .55, 1.15, 2.15} {
		r.band[i] = strikeSpectrum(x, k, sec, fft)
	}
	return r
}

type strikeCompare struct {
	key, rank int
	obs       [3]strikeObservation
	contact   [2]float64
}

func compareStrike(a siTarget, read func(lowStrike) []float64, models [2]strikeFork, sub int) strikeCompare {
	s := a.s
	r := strikeCompare{key: s.Key, rank: s.Rank}
	r.obs[0] = observeStrike(s.Key, read(s))
	for j, m := range models {
		if j == 1 && models[0].pole == m.pole {
			r.obs[2], r.contact[1] = r.obs[1], r.contact[0]
			continue
		}
		sys, h := m.system(a, sub)
		out := sys.render(s, sub, 23*sr/10)
		kit.Assert(h.active > 0 && h.v < 0 && h.depth < impactReference*math.Pow(impactLimit/h.tip.Law.Width, 2), "invalid impact key %d rank %d", s.Key, s.Rank)
		r.obs[j+1] = observeStrike(s.Key, out.audio)
		r.contact[j] = 1000 * h.active
	}
	return r
}

type strikeMetric struct {
	measured, old, next, delta, oldErr, newErr []float64
	wins                                       int
}

func (m *strikeMetric) add(ref, old, next float64) {
	x, y := math.Abs(old-ref), math.Abs(next-ref)
	kit.Assert(!math.IsNaN(x+y) && !math.IsInf(x+y, 0), "invalid strike score")
	if y < x {
		m.wins++
	}
	m.measured = append(m.measured, ref)
	m.old = append(m.old, old)
	m.next = append(m.next, next)
	m.oldErr = append(m.oldErr, x)
	m.newErr = append(m.newErr, y)
	m.delta = append(m.delta, y-x)
}
func (m strikeMetric) report(t *testing.T, label string) {
	t.Helper()
	if len(m.delta) == 0 {
		t.Logf("%s n 0", label)
		return
	}
	t.Logf("%s n %d medians %.4f abs %.4f to %.4f paired %+.4f wins %d", label, len(m.delta), [3]float64{kit.Median(m.measured), kit.Median(m.old), kit.Median(m.next)}, kit.Median(m.oldErr), kit.Median(m.newErr), kit.Median(m.delta), m.wins)
}

func reportStrikes(t *testing.T, rows []strikeCompare, lo, hi, rank int) {
	t.Helper()
	var attack, high strikeMetric
	var bands [2][4]strikeMetric
	var falls [2][3]strikeMetric
	var contact [2][]float64
	for _, r := range rows {
		if r.key < lo || r.key > hi || rank != 0 && rank != r.rank {
			continue
		}
		x, a, b := r.obs[0], r.obs[1], r.obs[2]
		attack.add(0, pilotMetric(x.attack, a.attack).Attack, pilotMetric(x.attack, b.attack).Attack)
		high.add(x.high, a.high, b.high)
		for j, d := range r.contact {
			contact[j] = append(contact[j], d)
		}
		for i, frame := range x.band {
			for j, v := range frame {
				if !v.clear {
					continue
				}
				bands[j][i].add(v.db, a.band[i][j].db, b.band[i][j].db)
				if i > 0 && x.band[0][j].clear {
					falls[j][i-1].add(x.band[0][j].db-v.db, a.band[0][j].db-a.band[i][j].db, b.band[0][j].db-b.band[i][j].db)
				}
			}
		}
		if lo == 53 && hi == 63 && rank == 41 {
			t.Logf("key %d attack %.3f to %.3f high %.3f H13-24 at 100ms %.3f clear %v", r.key, pilotMetric(x.attack, a.attack).Attack, pilotMetric(x.attack, b.attack).Attack, [3]float64{x.high, a.high, b.high}, [3]float64{x.band[0][1].db, a.band[0][1].db, b.band[0][1].db}, x.band[0][1].clear)
		}
	}
	t.Logf("MIDI %d-%d rank %d contact ms %.4f to %.4f", lo, hi, rank, kit.Median(contact[0]), kit.Median(contact[1]))
	attack.report(t, "attack")
	high.report(t, "2-6k")
	for j, band := range bands {
		for i, m := range band {
			label := []string{"H6-12 ", "H13-24 "}[j] + []string{"100", "550", "1150", "2150"}[i]
			m.report(t, label)
			if i > 0 {
				falls[j][i-1].report(t, "fall "+label)
			}
		}
	}
}

// Build the retuned research reference once per key, independently
// of recordings. Both meshes replay the same 48-element tuning.
func strikeReference(p tunedParams, law modeLoss, k int, fine bool) [2]strikeFork {
	_, _, _, pos := p.voice(k, 48)
	_, a := p.tuneFrame(k)
	a.SpringPosition = pos
	b := photoBar(p, k, a)
	if a.Bar.Length != b.Bar.Length {
		sol := retunePhotoBar(b, k, 48, law, turn*kit.PitchHz(k))
		kit.Assert(math.Abs(sol.cents) <= .001, "failed to retune MIDI %d", k)
		b.SpringPosition = sol.position
	}
	n := 48
	if fine {
		n = 96
	}
	old := makeStrikeFork(a, k, n, p.Strike, law)
	tuned := old
	if a.Bar.Length != b.Bar.Length {
		tuned = makeStrikeFork(b, k, n, p.Strike, law)
	}
	return [2]strikeFork{old, tuned}
}

func TestLowHarpStrike(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" || os.Getenv("HARP_STRIKE") != "1" {
		t.Skip()
	}
	p, law := circuitParams(root)
	_, held, read := siPanel(t, root, true)
	var models [36][2]strikeFork
	kit.Parallel(36, 4, func(i int) { models[i] = strikeReference(p, law, i+28, false) })
	t.Log("48 elements, 4 substeps")
	scores := make([]strikeCompare, len(held))
	kit.Parallel(len(scores), 4, func(i int) {
		a := held[i]
		scores[i] = compareStrike(a, read, models[a.s.Key-28], 4)
	})
	for _, span := range [][2]int{{28, 49}, {50, 51}, {52, 52}, {53, 56}, {57, 63}, {53, 63}} {
		for _, rank := range []int{0, 32, 35, 38, 41} {
			if rank != 0 && rank != 41 && span[0] != 53 {
				continue
			}
			reportStrikes(t, scores, span[0], span[1], rank)
		}
	}
	var hard []siTarget
	for _, a := range held {
		if a.s.Key >= 53 && a.s.Rank == 41 {
			hard = append(hard, a)
		}
	}
	if len(hard) != 11 {
		t.Fatal(len(hard))
	}
	for _, fine := range []bool{false, true} {
		sub := 8
		if fine {
			sub = 4
		}
		t.Logf("fine mesh %t substeps %d", fine, sub)
		check := make([]strikeCompare, len(hard))
		kit.Parallel(len(check), 4, func(i int) {
			a := hard[i]
			model := models[a.s.Key-28]
			if fine {
				model = strikeReference(p, law, a.s.Key, true)
			}
			check[i] = compareStrike(a, read, model, sub)
		})
		reportStrikes(t, check, 53, 63, 41)
	}
}
