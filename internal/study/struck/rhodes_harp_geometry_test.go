package struck

import (
	"math"
	"os"
	"testing"

	algofft "github.com/cwbudde/algo-fft"
	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestHarpGeometryLimit(t *testing.T) {
	// A narrow source approaches the inverse point field.
	for _, x := range []float64{0, .05, .1, .3} {
		want := .08 / (.08*.08 + x*x)
		got := ridgeFlux(x, .08, .00001, 0)
		if !(math.Abs(got/want-1) < 1e-6) {
			t.Fatalf("point limit at %g got %g want %g", x, got, want)
		}
	}
}

func TestHarpGeometryIntegral(t *testing.T) {
	const w = .125
	for _, s := range []float64{0, .35, 1.2} {
		for _, x := range []float64{-.09, 0, .03, .125, .54} {
			const n = 10000
			var ref float64
			for i := range n {
				u := w * (2*(float64(i)+.5)/n - 1)
				g := .0625 + s*math.Abs(u)
				ref += g / (g*g + (x-u)*(x-u)) / n
			}
			if got := ridgeFlux(x, .0625, w, s); !(math.Abs(got/ref-1) < 1e-7) {
				t.Errorf("slope %g x %g got %g want %g", s, x, got, ref)
			}
		}
	}
}

// Uniform axial magnetization, a long ridge transverse to motion and
// two sloping faces. Integrate the normal field across the projected
// face [-w,w], with depth s*abs(u). The line kernel at axial distance
// d is d/(d²+(x-u)²). Overall strength is immaterial.
func ridgeFlux(x, g, w, s float64) float64 {
	edge := g + s*w
	b := edge*edge + x*x + w*w
	a := g*g + x*x
	logTerm := .5 * s * math.Log((b-2*x*w)*(b+2*x*w)/(a*a))
	return (logTerm + math.Atan2(2*w*edge, edge*edge+x*x-w*w)) / (2 * w * (1 + s*s))
}

const ridgeWidth = .125

type ridgePosition struct{ gap, offset, excursion float64 }
type ridgeVector [24]float64

// Signed sine coefficients, in voltage units apart from a common
// speed factor. Keep one FFT scratch buffer local to each worker.
func ridgeProjector(slope float64) func(ridgePosition) ridgeVector {
	const n = 512
	plan := kit.Must(algofft.NewPlanReal64(n))
	var axis [n/2 + 1]float64
	for i := range axis {
		axis[i] = math.Cos(turn * float64(i) / n)
	}
	var x [n]float64
	var bins [n/2 + 1]complex128
	return func(p ridgePosition) (v ridgeVector) {
		for i, c := range axis {
			f := ridgeFlux(p.offset+p.excursion*c, p.gap, ridgeWidth, slope)
			x[i] = f
			if i > 0 {
				x[n-i] = f
			}
		}
		kit.Check(plan.Forward(bins[:], x[:]))
		for i := range v {
			v[i] = float64(i+1) * real(bins[i+1]) * 2 / n
		}
		return
	}
}

func ridgeReference(z cycleSpectrum) (v ridgeVector) {
	z = cycleRotate(z, cycleOrigin(z, 12))
	for j := range v {
		v[j] = imag(z[j+1])
	}
	return v.unit()
}
func (v ridgeVector) unit() ridgeVector {
	n := kit.Norm(v[:])
	for j := range v {
		v[j] /= n
	}
	return v
}

// Project out a real gain. A reversal of displacement changes all odd
// signs. Voltage polarity can reverse the entire vector.
func ridgeLoss(a, b ridgeVector) float64 {
	var even, odd float64
	for j := 0; j < len(a); j += 2 {
		odd += a[j] * b[j]
		even += a[j+1] * b[j+1]
	}
	c := math.Abs(even) + math.Abs(odd)
	return max(0, 1-c*c)
}

type ridgeFit struct {
	pos  ridgePosition
	loss float64
}
type ridgeTarget struct {
	key int
	ref ridgeVector
}
type ridgeSearch struct {
	slope               float64
	common, fixed, free []ridgeFit
	score               float64
}

func ridgeOptimize(project func(ridgePosition) ridgeVector, target ridgeVector, start ridgeFit, controls int, minGap float64) ridgeFit {
	best := start
	// Search both physical distances and dimensionless displacement
	// ratios, so a change of clearance can retain the waveform width.
	for step := .08; step > .00005; step *= .5 {
		for it := 0; it < 10; it++ {
			p := best.pos
			trial := func(q ridgePosition) {
				if q.gap < minGap || q.gap > .125 || q.offset < 0 || q.offset > .125 || q.excursion < .005 || q.excursion > 1 {
					return
				}
				if v := ridgeLoss(target, project(q).unit()); v < best.loss {
					best = ridgeFit{q, v}
				}
			}
			for _, d := range []float64{-step, step} {
				trial(ridgePosition{p.gap, p.offset, p.excursion * (1 + d)})
				if controls >= 1 {
					trial(ridgePosition{p.gap, p.offset + .1*d, p.excursion})
					trial(ridgePosition{p.gap, p.offset * (1 + d), p.excursion * (1 + d)})
				}
				if controls >= 2 {
					trial(ridgePosition{p.gap * (1 + d), p.offset, p.excursion})
					trial(ridgePosition{p.gap * (1 + d), p.offset * (1 + d), p.excursion * (1 + d)})
				}
			}
			if best.pos == p {
				break
			}
		}
	}
	return best
}

func ridgeEmpty(n int) []ridgeFit {
	a := make([]ridgeFit, n)
	for i := range a {
		a[i].loss = math.Inf(1)
	}
	return a
}

func ridgeTraining(targets []ridgeTarget, fits []ridgeFit) float64 {
	var sum, n float64
	for i, t := range targets {
		if t.key < 52 && !rhodesPanelHold(t.key) {
			sum += fits[i].loss
			n++
		}
	}
	return math.Sqrt(sum / n)
}

// Scan the same set of reference amplitudes for every setting. Each
// key contributes just one rank-42 frame. Only training keys select
// the common parameters. A held key gets its own rank-42 calibration.
func ridgeScan(slope float64, targets []ridgeTarget, minGap float64) ridgeSearch {
	project := ridgeProjector(slope)
	r := ridgeSearch{slope: slope, free: ridgeEmpty(len(targets))}
	commonLoss, fixedLoss := math.Inf(1), math.Inf(1)
	for ig := 16; ig >= 0; ig-- {
		gap := max(minGap, float64(ig)/128)
		fixed := ridgeEmpty(len(targets))
		for id := 0; id <= 25; id++ {
			offset := float64(id) / 200
			common := ridgeEmpty(len(targets))
			for ia := 0; ia <= 90; ia++ {
				p := ridgePosition{gap, offset, math.Exp(-float64(ia) / 20)}
				v := project(p).unit()
				for j, key := range targets {
					if loss := ridgeLoss(key.ref, v); loss < common[j].loss {
						common[j] = ridgeFit{p, loss}
					}
				}
			}
			if loss := ridgeTraining(targets, common); loss < commonLoss {
				commonLoss = loss
				r.common = common
			}
			for j, f := range common {
				if f.loss < fixed[j].loss {
					fixed[j] = f
				}
			}
		}
		if loss := ridgeTraining(targets, fixed); loss < fixedLoss {
			fixedLoss = loss
			r.fixed = fixed
		}
		for j, f := range fixed {
			if f.loss < r.free[j].loss {
				r.free[j] = f
			}
		}
		if gap == minGap {
			break
		}
	}
	for j, t := range targets {
		r.common[j] = ridgeOptimize(project, t.ref, r.common[j], 0, minGap)
		r.fixed[j] = ridgeOptimize(project, t.ref, r.fixed[j], 1, minGap)
		r.free[j] = ridgeOptimize(project, t.ref, r.free[j], 2, minGap)
		if r.fixed[j].loss < r.free[j].loss {
			r.free[j] = ridgeOptimize(project, t.ref, r.fixed[j], 2, minGap)
		}
	}
	r.score = ridgeTraining(targets, r.free)
	return r
}

func ridgeTrain(t *testing.T, targets []ridgeTarget, minGap float64) ridgeSearch {
	trials := make([]ridgeSearch, 13)
	kit.Parallel(len(trials), 5, func(j int) { trials[j] = ridgeScan(float64(j)/10, targets, minGap) })
	best := trials[0]
	for _, r := range trials {
		t.Logf("slope %.2f training RMS %.5f", r.slope, r.score)
		if r.score < best.score {
			best = r
		}
	}
	return best
}

func ridgeLibrary(project func(ridgePosition) ridgeVector, p ridgePosition) []cyclePrediction {
	var lib []cyclePrediction
	for j := 20; j <= 400; j++ {
		q := p
		ratio := float64(j) / 400
		q.excursion *= ratio
		var z cycleSpectrum
		for i, v := range project(q) {
			z[i+1] = complex(0, v)
		}
		lib = append(lib, cycleEntry(z, ratio))
	}
	return lib
}

func TestHarpGeometryRecovery(t *testing.T) {
	project := ridgeProjector(.8)
	truth := ridgePosition{.077, .041, .44}
	ref := project(truth).unit()
	for i := range ref {
		if i%2 == 0 {
			ref[i] *= -1
		}
	}
	p := ridgePosition{.08, .04, .45}
	f := ridgeOptimize(project, ref, ridgeFit{p, ridgeLoss(ref, project(p).unit())}, 2, .0625)
	if !(f.loss < 1e-6 && math.Abs(f.pos.gap-truth.gap) < .001 && math.Abs(f.pos.offset-truth.offset) < .001 && math.Abs(f.pos.excursion-truth.excursion) < .003) {
		t.Fatal(f)
	}
}

// Check the tightest clearance and largest search excursion against a
// denser independent cosine projection, including the scoring band.
func TestHarpGeometryProjection(t *testing.T) {
	const n = 4096
	for _, s := range []float64{0, .6, 1.2} {
		p := ridgePosition{.02, .08, 1}
		got := ridgeProjector(s)(p)
		var ref ridgeVector
		for i := range n {
			angle := turn * (float64(i) + .5) / n
			f := ridgeFlux(p.offset+p.excursion*math.Cos(angle), p.gap, ridgeWidth, s)
			for j := range ref {
				h := float64(j + 1)
				ref[j] += 2 * h * math.Cos(h*angle) * f / n
			}
		}
		if d := math.Sqrt(ridgeLoss(got.unit(), ref.unit())); !(d < .001) {
			t.Fatalf("slope %g relative projection error %.5f", s, d)
		}
	}
}

func TestHarpGeometryTrainingSplit(t *testing.T) {
	targets := []ridgeTarget{{key: 28}, {key: 30}, {key: 52}}
	fits := []ridgeFit{{loss: .25}, {loss: .81}, {loss: 1}}
	if ridgeTraining(targets, fits) != .5 {
		t.Fatal("held or upper key influenced geometry")
	}
}

func TestLowHarpGeometry(t *testing.T) {
	if os.Getenv("LOW_ROOT") == "" || os.Getenv("HARP_GEOMETRY") != "1" {
		t.Skip()
	}
	chain := cycleChain{lowCircuit: lowCircuit{l: .9, hp: true}}
	frames := correctCyclePanel(readCyclePanel(t), chain)
	var targets []ridgeTarget
	for _, f := range frames {
		if f.rank == 42 && f.tick == 1 {
			targets = append(targets, ridgeTarget{f.key, ridgeReference(f.z)})
		}
	}
	for _, minGap := range []float64{.0625, .020} {
		best := ridgeTrain(t, targets, minGap)
		ridgeRepeat(t, targets, best, frames, minGap)
		ridgeReport(t, targets, best, frames, chain, minGap)
	}
}

// The pickup did not move between strikes. Re-estimate positions using
// a distinct non-reserved rank, without changing the predictions.
func ridgeRepeat(t *testing.T, targets []ridgeTarget, best ridgeSearch, frames []cycleFrame, minGap float64) {
	original := map[int]ridgeFit{}
	for j, key := range targets {
		original[key.key] = best.free[j]
	}
	var test []ridgeTarget
	for _, f := range frames {
		if f.rank == 40 && f.tick == 1 && f.key < 52 {
			test = append(test, ridgeTarget{f.key, ridgeReference(f.z)})
		}
	}
	check := ridgeScan(best.slope, test, minGap)
	var gap, offset, relative, refLoss []float64
	for j, key := range test {
		a, ok := original[key.key]
		if !ok {
			continue
		}
		b := check.free[j]
		gap = append(gap, math.Abs(a.pos.gap-b.pos.gap))
		offset = append(offset, math.Abs(a.pos.offset-b.pos.offset))
		relative = append(relative, math.Abs(a.pos.offset/a.pos.gap-b.pos.offset/b.pos.gap))
		refLoss = append(refLoss, math.Sqrt(a.loss))
		if max(a.loss, b.loss) > .04 {
			t.Logf("key %d reference residual rank42 %.3f rank40 %.3f", key.key, math.Sqrt(a.loss), math.Sqrt(b.loss))
		}
	}
	t.Logf("rank42 vs 40 n %d median absolute differences gap %.5f offset %.5f offset/gap %.4f, median rank42 residual %.4f", len(gap), kit.Median(gap), kit.Median(offset), kit.Median(relative), kit.Median(refLoss))
}

type ridgeRow [5]cycleResult

// Identical held frames and normalized low-only excursion search.
// The per-key reference and unchanged shared reference are the two
// empirical controls from TestLowHarpCurve.
func ridgeReport(t *testing.T, targets []ridgeTarget, best ridgeSearch, frames []cycleFrame, c cycleChain, minGap float64) {
	banks := cycleBanks(frames)
	shared := sharedCycle(banks, frames)
	project := ridgeProjector(best.slope)
	var groups [7][]ridgeRow
	var boundary int
	for j, key := range targets {
		p := best.free[j].pos
		if key.key < 52 {
			if p.gap <= minGap+.0001 || p.gap >= .125-.0001 {
				boundary++
			}
			t.Logf("key %d gap %.5f offset %.5f excursion %.5f residual %.4f", key.key, p.gap, p.offset, p.excursion, math.Sqrt(best.free[j].loss))
		}
		b := banks[key.key]
		libs := [5][]cyclePrediction{shared.curve, ridgeLibrary(project, best.common[j].pos), ridgeLibrary(project, best.fixed[j].pos), ridgeLibrary(project, p), b.curve}
		for _, f := range frames {
			if f.key != key.key || !f.highOK || (f.split != "both" && f.split != "rank") {
				continue
			}
			var row ridgeRow
			for i, lib := range libs {
				bank := cycleBank{key: f.key, trace: b.trace, curve: lib}
				row[i] = scoreCycle(f, &bank, shared, c)
				if math.IsNaN(row[i].high) || math.IsInf(row[i].high, 0) {
					t.Fatalf("invalid result key %d rank %d tick %d", f.key, f.rank, f.tick)
				}
			}
			k := (f.key - 28) / 12
			groups[k] = append(groups[k], row)
			if k == 0 && f.rank == 41 {
				groups[4] = append(groups[4], row)
			}
			if k < 2 && f.split == "both" {
				groups[5] = append(groups[5], row)
			}
			if k < 2 && f.split == "rank" {
				groups[6] = append(groups[6], row)
			}
		}
	}
	t.Logf("min gap %.4f slope %.2f common gap/offset %.4f %.4f fixed gap %.4f boundary bass keys %d", minGap, best.slope, best.common[0].pos.gap, best.common[0].pos.offset, best.fixed[0].pos.gap, boundary)
	for j, name := range []string{"lowest", "next", "third", "fourth", "lowest rank41", "bass both", "bass rank"} {
		if len(groups[j]) > 0 {
			ridgeSummary(t, name, groups[j])
		}
	}
}

func ridgeSummary(t *testing.T, name string, rows []ridgeRow) {
	type strike struct {
		n                       int
		high, wave, upper, bias [5]float64
		first                   ridgeRow
	}
	by := map[[2]int]strike{}
	var change [5][]float64
	for _, row := range rows {
		id := [2]int{row[0].key, row[0].rank}
		s := by[id]
		if row[0].tick == 1 {
			s.first = row
		}
		for j, r := range row {
			s.high[j] += r.high
			s.wave[j] += r.wave
			s.upper[j] += r.upper
			s.bias[j] += r.bias
			if r.tick == 69 && s.first[j].tick == 1 {
				delta := (r.predictedDB - s.first[j].predictedDB) - (r.measuredDB - s.first[j].measuredDB)
				change[j] = append(change[j], delta)
			}
		}
		s.n++
		by[id] = s
	}
	var high, wave, upper, bias [5][]float64
	var wins [5]int
	for _, s := range by {
		for j := range high {
			high[j] = append(high[j], s.high[j]/float64(s.n))
			wave[j] = append(wave[j], s.wave[j]/float64(s.n))
			upper[j] = append(upper[j], s.upper[j]/float64(s.n))
			bias[j] = append(bias[j], s.bias[j]/float64(s.n))
			if s.high[3] < s.high[j] {
				wins[j]++
			}
		}
	}
	med := func(v [5][]float64) (m [5]float64) {
		for j := range m {
			m[j] = kit.Median(v[j])
		}
		return
	}
	t.Logf("%s n %d frames %d [shared common offset both empirical] high MAE %.3f bias %.3f wins %v wave %.4f upper %.4f", name, len(by), len(rows), med(high), med(bias), wins, med(wave), med(upper))
	if len(change[0]) > 0 {
		signed := med(change)
		for _, a := range change {
			for j, x := range a {
				a[j] = math.Abs(x)
			}
		}
		t.Logf("%s change n %d signed %.3f absolute %.3f", name, len(change[0]), signed, med(change))
	}
}
