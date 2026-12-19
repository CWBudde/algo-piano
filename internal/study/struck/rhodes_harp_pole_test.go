package struck

import (
	"math"
	"math/cmplx"
	"os"
	"testing"

	algofft "github.com/cwbudde/algo-fft"
	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestHarpPoleProjection(t *testing.T) {
	for _, gap := range []float64{0, .02, .06} {
		field := lowRawField(gap)
		for _, amp := range []float64{.6, 1.7, 4.2, 12, 33} {
			got := poleProjector(field, .3)(amp)
			var v [40]float64
			if gap == 0 {
				v = harpVoltage(amp, .3)
			} else {
				// Independent midpoint quadrature of the flux without a lookup table.
				const n = 2048
				for i := range n {
					theta := (float64(i) + .5) * math.Pi / n
					y := surfaceAtGap(grooveEdge+gap*(.3+amp*math.Cos(theta)), gap, 128)
					for h := 1; h <= 24; h++ {
						v[h-1] += y * float64(h) * math.Cos(float64(h)*theta)
					}
				}
			}
			want := poleEntry(amp, v)
			if !(identDiff(got.low, want.low, 5) < 1e-10 && math.Abs(got.high-want.high) < .1) {
				t.Errorf("gap %g amp %g got %+v want %+v", gap, amp, got, want)
			}
		}
	}
}

func TestHarpPolePhase(t *testing.T) {
	const hz = 41.37
	fft := etiPowerWindow(8192, 16384)
	measure := func(start, gain, extra float64) polePhases {
		x := make([]float64, 8192)
		for i := range x {
			a := start + turn*hz*float64(i)/sr
			x[i] = gain * (math.Sin(a) + .8*math.Sin(2*a) + .3*math.Sin(4*a) + .08*math.Sin(17*a+extra) + .12*math.Sin(18*a) + .09*math.Sin(19*a))
		}
		return measurePolePhases(x, fft(x), hz+.5, kit.RMS(x))
	}
	a := measure(.15, 1, 0)
	b := measure(2.1, .07, math.Pi)
	c := measure(-.5, 2, .6)
	if a[14].ok || !a[2].ok || !a[17].ok || !b[17].ok || !c[17].ok {
		t.Fatalf("incorrect line mask %+v", a)
	}
	for _, base := range []int{1, 2} {
		if d := poleDrift(a, b, 17, base); !(d < 1) {
			t.Errorf("sign, gain and timing changed phase %g", d)
		}
		if d := poleDrift(a, c, 17, base); !(math.Abs(d-.6*180/math.Pi) < 1) {
			t.Errorf("missed phase change %g", d)
		}
	}
}

// One period of sinusoidal displacement. Multiply each flux coefficient
// by order to obtain relative voltage. The omitted speed factor cancels.
func poleProjector(field lowFluxTable, offset float64) func(float64) transferEntry {
	const n = 1024
	plan := kit.Must(algofft.NewPlanReal64(n))
	var axis, x [n]float64
	var bins [n/2 + 1]complex128
	for i := range axis {
		axis[i] = math.Cos(turn * float64(i) / n)
	}
	return func(a float64) transferEntry {
		for i, c := range axis {
			x[i] = poleFluxAt(field, offset+a*c)
		}
		kit.Check(plan.Forward(bins[:], x[:]))
		var v [40]float64
		for i := range 24 {
			v[i] = float64(i+1) * real(bins[i+1])
		}
		return poleEntry(a, v)
	}
}

type polePhases [25]rhodesLine

// Refine the fundamental using only local H1–5 peaks. The comb search
// can be off by a fraction of a bin, which is magnified 24x at H24.
func polePitch(p []float64, hz float64) float64 {
	return refineHarmonicPitch(p, hz, 1, 5)
}

func refineHarmonicPitch(p []float64, hz, first, last float64) float64 {
	bin := float64(sr) / (2 * float64(len(p)-1))
	var weight, sum float64
	for h := first; h <= last; h++ {
		j := int(math.Round(h * hz / bin))
		if p[j-1] > p[j] {
			j--
		} else if p[j+1] > p[j] {
			j++
		}
		if p[j] <= 0 || p[j-1] >= p[j] || p[j+1] >= p[j] {
			continue
		}
		a, c := math.Log(max(1e-30, p[j-1])/p[j]), math.Log(max(1e-30, p[j+1])/p[j])
		if a+c >= 0 {
			continue
		}
		w := h * h * p[j]
		sum += w * (float64(j) + .5*(a-c)/(a+c)) * bin / h
		weight += w
	}
	if weight == 0 {
		return hz
	}
	return sum / weight
}

func measurePolePhases(x, p []float64, hz, openingRMS float64) polePhases {
	hz = polePitch(p, hz)
	w := kit.Hann(len(x))
	norm := math.Sqrt2 / kit.Sum(w)
	bin := float64(sr) / (2 * float64(len(p)-1))
	var out polePhases
	for h := 1; h <= 24; h++ {
		if h > 2 && h < 13 {
			continue
		}
		f := hz * float64(h)
		// Compare a line to the same bandwidth on either side. Require
		// appreciable coherent power at the predicted frequency itself.
		area := func(center float64) float64 {
			width := min(.18*hz, 12.)
			return kit.Sum(p[int(math.Ceil((center-width)/bin)):int(math.Ceil((center+width)/bin))])
		}
		on := area(f)
		if on <= 0 || on < 10*max(area(f-.5*hz), area(f+.5*hz)) {
			continue
		}
		step := cmplx.Rect(1, -turn*f/sr)
		z, v := complex(1., 0), complex(0., 0)
		for i, a := range x {
			v += complex(a*w[i], 0) * z
			z *= step
		}
		rms := norm * cmplx.Abs(v)
		db := kit.DB20(rms / openingRMS)
		if db < -60 || rms*rms < .5*on {
			continue
		}
		out[h] = rhodesLine{cmplx.Phase(v), db, true}
	}
	return out
}

// Compare the same harmonic across two observations of the same key.
// Ignore sign reversals of the upper line. H2 has an ambiguous half-cycle
// for odd h if its own sign reverses, so cross-check with H1.
func poleDrift(a, b polePhases, h, base int) float64 {
	d := a[h].phase - b[h].phase - float64(h)/float64(base)*(a[base].phase-b[base].phase)
	return math.Abs(math.Remainder(d, math.Pi)) * 180 / math.Pi
}

// Fifth-order interpolation suppresses artificial high harmonics in
// weak signals. Use symmetry to extend the table by one sample at zero.
func poleFluxAt(field lowFluxTable, x float64) float64 {
	u := math.Abs(field.edge+x) * lowDensity
	i := int(u)
	t := u - float64(i)
	v := field.values[i : i+5]
	left := v[3]
	if i > 0 {
		left = field.values[i-1]
	}
	// Lagrange nodes -2,-1,0,1,2,3.
	l, r := (t+2)*(t+1)*t, (t-1)*(t-2)*(t-3)
	return r*(-left*(t+1)*t/120+v[0]*(t+2)*t/24-v[1]*(t+2)*(t+1)/12) +
		l*(v[2]*(t-2)*(t-3)/12-v[3]*(t-1)*(t-3)/24+v[4]*(t-1)*(t-2)/120)
}

func poleLibraryAt(field lowFluxTable, offset float64, stride int) transferLibrary {
	project := func(a float64) transferEntry { return poleEntry(a, harpVoltage(a, offset)) }
	if field.edge != 0 {
		project = poleProjector(field, offset)
	}
	out := make(transferLibrary, 4000/stride+1)
	for i := range out {
		a := math.Exp(float64(i*stride-2600) / 400)
		out[i] = project(a)
	}
	return out
}

type poleFit struct {
	gap, offset, loss float64
	field             lowFluxTable
}

// Give every frame its own unknown amplitude. Optimize a single
// geometry for the entire hard bass training set using H1–5 alone.
func fitHarpPole(t *testing.T, train []poleSpectrum) [2]poleFit {
	gaps := []float64{0, .02, .03, .04, .05, .06, .07, .08, .09, .10, .11, .12}
	fits := make([]poleFit, len(gaps))
	kit.Parallel(len(gaps), 5, func(j int) {
		gap := gaps[j]
		field := lowRawField(gap)
		best := poleFit{gap: gap, field: field, loss: math.Inf(1)}
		search := func(offset float64, stride int) {
			if offset < -field.edge || offset > 2 || (gap == 0 && offset == 0) {
				return
			}
			lib := poleLibraryAt(field, offset, stride)
			var sum float64
			for _, low := range train {
				d := math.Inf(1)
				for k := range lib {
					d = min(d, identDiff(low, lib[k].low, 5))
				}
				sum += d
			}
			if loss := math.Sqrt(sum / float64(len(train))); loss < best.loss {
				best.loss, best.offset = loss, offset
			}
		}
		for i := -40; i <= 40; i++ {
			search(float64(i)/20, 10)
		}
		center := best.offset
		best.loss = math.Inf(1)
		for i := -10; i <= 10; i++ {
			search(center+float64(i)/200, 4)
		}
		fits[j] = best
	})
	selected := fits[1]
	for j, f := range fits {
		t.Logf("training gap %.3f offset %.3f RMS %.6f", f.gap, f.offset, f.loss)
		if j > 0 && f.loss < selected.loss {
			selected = f
		}
	}
	return [2]poleFit{fits[0], selected}
}

type poleIndex struct{ key, rank, j int }
type poleFrame struct {
	transferFrame
	phase polePhases
}

func polePanel(t *testing.T, obs []transferObservation) ([]poleSpectrum, map[poleIndex]poleFrame) {
	// Reuse the previous low-only matches. Read phase at every target,
	// its next frame and the matching rank's frame.
	needed := map[poleIndex]bool{}
	for _, o := range obs {
		if !o.usable() {
			continue
		}
		i := poleTarget(o)
		needed[i] = true
		i.j++
		needed[i] = true
		needed[poleMatch(o)] = true
	}
	panel := transferPanel()
	read := harpReader(t)
	frames := make([][]poleFrame, len(panel))
	kit.Parallel(len(panel), 5, func(i int) {
		s := panel[i]
		x := read(s)
		ref := kit.RMS(x[:opening])
		fft := etiPowerWindow(8192, 16384)
		for j := range 28 {
			center := (3 + 2*j) * sr / 10
			if center+4096 > len(x) {
				break
			}
			y := x[center-4096 : center+4096]
			p := fft(y)
			m := poleFrame{transferFrame: transferMeasure(p, kit.PitchHz(s.Key), ref)}
			if needed[poleIndex{s.Key, s.Rank, j}] {
				m.phase = measurePolePhases(y, p, m.hz, ref)
			}
			frames[i] = append(frames[i], m)
		}
	})
	var train []poleSpectrum
	all := map[poleIndex]poleFrame{}
	for i, s := range panel {
		f := frames[i]
		for j, m := range f {
			all[poleIndex{s.Key, s.Rank, j}] = m
			if s.Key < 52 && s.Rank >= 30 && s.Split == "train" && j > 0 && j+1 < len(f) && min(f[j-1].level, m.level, f[j+1].level) >= -45 {
				train = append(train, m.low)
			}
		}
	}
	for _, o := range obs {
		m, ok := all[poleTarget(o)]
		donor, found := all[poleMatch(o)]
		if !ok || !found || math.Abs(m.high-o.high) > 1e-5 || math.Abs(m.level-o.level) > 1e-5 || math.Abs(donor.high-o.within.match.high) > 1e-5 {
			t.Fatal("transfer data mismatch", o)
		}
	}
	t.Logf("%d strikes, %d training frames", len(panel), len(train))
	return train, all
}

func poleTarget(o transferObservation) poleIndex {
	return poleIndex{o.key, o.rank, int(math.Round((o.sec - .3) * 5))}
}
func poleMatch(o transferObservation) poleIndex {
	return poleIndex{o.key, o.within.rank, o.within.index}
}

func TestLowHarpPole(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" || os.Getenv("HARP_POLE") != "1" {
		t.Skip()
	}
	obs := readHarpTransfer(t, root)
	train, all := polePanel(t, obs)
	fits := fitHarpPole(t, train)
	var lib [2]transferLibrary
	for j, f := range fits {
		lib[j] = poleLibraryAt(f.field, f.offset, 1)
	}
	var groups [6][]harpPoleResult
	for _, o := range obs {
		if !o.usable() {
			continue
		}
		i := poleTarget(o)
		a := all[i]
		i.j++
		r := harpPoleResult{o, [3]transferProjection{o.p, lib[0].invert(a.low), lib[1].invert(a.low)}, a.phase, all[i].phase, all[poleMatch(o)].phase}
		k := (o.key - 28) / 12
		groups[k] = append(groups[k], r)
		if k == 0 && o.rank >= 39 {
			groups[4] = append(groups[4], r)
		}
		if o.split == "both" {
			groups[5] = append(groups[5], r)
		}
	}
	for i, name := range []string{"E1", "E2", "E3", "E4", "loud E1", "both"} {
		reportHarpPole(t, name, groups[i])
	}
}

type harpPoleResult struct {
	transferObservation
	fields           [3]transferProjection
	now, next, match polePhases
}

func reportHarpPole(t *testing.T, name string, rows []harpPoleResult) {
	if len(rows) == 0 {
		t.Log(name, "no usable frames")
		return
	}
	type strike struct {
		n         int
		high, mid [3]float64
	}
	strikes := map[[2]int]strike{}
	var close, under, over, lockedUnder [3]int
	var distance, bias [3][]float64
	var common, opposite int
	var lockedFractions []float64
	for _, r := range rows {
		id := [2]int{r.key, r.rank}
		s := strikes[id]
		s.n++
		// Sum only lines resolved twice with small H2-relative phase drift.
		// Compare this partial energy against the entire predicted band.
		var locked float64
		for h := 13; h <= 24; h++ {
			if polePair(r.now, r.next, h, 2) && poleDrift(r.now, r.next, h, 2) <= 15 {
				locked += math.Pow(10, (r.now[h].level-r.level)/10)
			}
		}
		lockedDB := 10 * math.Log10(locked)
		lockedFractions = append(lockedFractions, math.Pow(10, (lockedDB-r.high)/10))
		if r.fields[1].dist <= transferTolerance && r.fields[2].dist <= transferTolerance {
			common++
			if r.high > r.fields[1].max+3 && r.high < r.fields[2].min-3 {
				opposite++
			}
		}
		for j, p := range r.fields {
			s.high[j] += math.Abs(p.high - r.high)
			s.mid[j] += math.Abs(p.mid - r.mid)
			distance[j] = append(distance[j], p.dist)
			bias[j] = append(bias[j], p.high-r.high)
			if p.dist > transferTolerance {
				continue
			}
			close[j]++
			if r.high > p.max+3 {
				under[j]++
			}
			if r.high < p.min-3 {
				over[j]++
			}
			if lockedDB > p.max+3 {
				lockedUnder[j]++
			}
		}
		strikes[id] = s
	}
	var high, mid [3][]float64
	wins := 0
	for _, s := range strikes {
		for i := range high {
			high[i] = append(high[i], s.high[i]/float64(s.n))
			mid[i] = append(mid[i], s.mid[i]/float64(s.n))
		}
		if s.high[2] < s.high[1] {
			wins++
		}
	}
	t.Logf("%s %d strikes %d frames, finite wins vs refit %d, common compatible %d opposite %d, median locked fraction %.3f", name, len(strikes), len(rows), wins, common, opposite, kit.Median(lockedFractions))
	for i, label := range []string{"fixed", "refit", "finite"} {
		t.Logf("%s %s median distance %.4f mid/high MAE %.3f %.3f bias %.3f compatible %d under %d over %d locked under %d", name, label, kit.Median(distance[i]), kit.Median(mid[i]), kit.Median(high[i]), kit.Median(bias[i]), close[i], under[i], over[i], lockedUnder[i])
	}
	for _, matched := range []bool{false, true} {
		reportPoleDrift(t, name, rows, matched)
	}
}

func polePair(a, b polePhases, h, base int) bool {
	return a[h].ok && b[h].ok && a[base].ok && b[base].ok && min(a[base].level, b[base].level) >= -30
}

func reportPoleDrift(t *testing.T, name string, rows []harpPoleResult, matched bool) {
	var out [3][]float64
	var paired, early, late []float64
	var perOrder [12][]float64
	var frames, small, large int
	byStrike := map[[2]int][]float64{}
	for _, r := range rows {
		a, b := r.now, r.next
		if matched {
			b = r.match
		}
		before := len(out[1])
		for h := 13; h <= 24; h++ {
			if !polePair(a, b, h, 2) {
				continue
			}
			d := poleDrift(a, b, h, 2)
			out[1] = append(out[1], d)
			perOrder[h-13] = append(perOrder[h-13], d)
			id := [2]int{r.key, r.rank}
			byStrike[id] = append(byStrike[id], d)
			if d <= 15 {
				small++
			}
			if d >= 45 {
				large++
			}
			if polePair(a, b, h, 1) {
				out[0] = append(out[0], poleDrift(a, b, h, 1))
				paired = append(paired, d)
			}
			if r.sec < 1.5 {
				early = append(early, d)
			}
			if r.sec >= 3.5 {
				late = append(late, d)
			}
			// Second phase difference cancels any linear-in-order phase
			// change, even if the H2 clock itself is perturbed.
			if h > 13 && h < 24 && a[h-1].ok && a[h+1].ok && b[h-1].ok && b[h+1].ok {
				curve := func(p polePhases) float64 { return p[h-1].phase - 2*p[h].phase + p[h+1].phase }
				out[2] = append(out[2], math.Abs(math.Remainder(curve(a)-curve(b), math.Pi))*180/math.Pi)
			}
		}
		if before < len(out[1]) {
			frames++
		}
	}
	var typical []float64
	for _, ds := range byStrike {
		typical = append(typical, kit.Median(ds))
	}
	t.Logf("%s matched %t frames %d strikes %d median of strike medians %.2f H1 %d %.2f H2 %d %.2f <=15 %d >=45 %d triplets %d %.2f", name, matched, frames, len(typical), kit.Median(typical), len(out[0]), kit.Median(out[0]), len(out[1]), kit.Median(out[1]), small, large, len(out[2]), kit.Median(out[2]))
	t.Logf("%s H2 matched %t paired %.2f early %d %.2f late %d %.2f", name, matched, kit.Median(paired), len(early), kit.Median(early), len(late), kit.Median(late))
	if name == "loud E1" {
		var counts [12]int
		var med [12]float64
		for i, d := range perOrder {
			counts[i] = len(d)
			med[i] = kit.Median(d)
		}
		t.Logf("H13–24 counts %v medians %.2f", counts, med)
	}
}

// A static inverse pickup on a single sinusoid should give the same
// relative phases for distinct excursions and pitches within a key.
func TestHarpPoleSingleMotion(t *testing.T) {
	fft := etiPowerWindow(8192, 16384)
	frame := func(hz, amp, phase float64) polePhases {
		x := make([]float64, 8192)
		for i := range x {
			s, c := math.Sincos(phase + turn*hz*float64(i)/sr)
			u := .35 + amp*c
			x[i] = 2 * u * amp * s / ((1 + u*u) * (1 + u*u))
		}
		p := fft(x)
		m := transferMeasure(p, kit.PitchHz(28), kit.RMS(x))
		return measurePolePhases(x, p, m.hz, kit.RMS(x))
	}
	a, b := frame(41.38, 4.2, .3), frame(41.04, 3.8, 2.4)
	n := 0
	for h := 13; h <= 24; h++ {
		if !polePair(a, b, h, 2) {
			continue
		}
		n++
		if d := poleDrift(a, b, h, 2); !(d < 1) {
			t.Errorf("H%d drift %g", h, d)
		}
	}
	if n < 9 {
		t.Errorf("only %d resolved lines", n)
	}
}
