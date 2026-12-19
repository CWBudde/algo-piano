package struck

import (
	"math"
	"os"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestHarpCalibrationRobust(t *testing.T) {
	project := ridgeProjector(1.2)
	truth := ridgePosition{.082, .041, 0}
	var samples []ridgeSample
	for _, rank := range []int{30, 31, 33, 34, 36, 37, 39, 40, 42} {
		for i := range 5 {
			p := truth
			p.excursion = (.23 + .014*float64(rank-30)) * math.Exp(-.24*float64(i))
			if rank == 42 && i == 0 {
				p = ridgePosition{.12, .001, .006}
			}
			samples = append(samples, ridgeSample{rank, 1 + 20*i, project(p).unit()})
		}
	}
	got := calibrateRidge(project, calibrationGrid(project), samples, .0625)
	if !(math.Abs(got.gap-truth.gap) < .002 && math.Abs(got.offset-truth.offset) < .001) {
		t.Fatalf("outlier moved estimate %+v", got)
	}
}

func TestHarpCalibrationSplits(t *testing.T) {
	var frames []cycleFrame
	for _, s := range strikePanel(true) {
		if s.Key == 28 || s.Key == 30 {
			f := cycleFrame{key: s.Key, rank: s.Rank, split: s.Split, tick: 1}
			f.z[2] = 1i
			frames = append(frames, f)
		}
	}
	for _, k := range []int{28, 30} {
		samples := calibrationSamples(frames, k)
		if len(samples) != 9 {
			t.Fatal(k, len(samples))
		}
		for _, s := range samples {
			if s.rank < 30 || s.rank%3 == 2 {
				t.Fatal("reserved observation", s)
			}
		}
	}
}

func TestHarpCalibrationProfile(t *testing.T) {
	project := ridgeProjector(1.2)
	p := ridgePosition{.08, .04, .356}
	ref := project(p).unit()
	table := calibrationTable(project, p)
	if d := profileRidge(ref, table); !(d < 1e-5) {
		t.Fatalf("interior loss %g", d)
	}
}

type ridgeSample struct {
	rank, tick int
	ref        ridgeVector
}

func calibrationSamples(frames []cycleFrame, key int) []ridgeSample {
	var samples []ridgeSample
	for _, f := range frames {
		if f.key == key && f.rank >= 30 && (f.split == "train" || f.split == "key") {
			samples = append(samples, ridgeSample{f.rank, f.tick, ridgeReference(f.z)})
		}
	}
	return samples
}

type ridgeProject func(ridgePosition) ridgeVector

func calibrationTable(project ridgeProject, p ridgePosition) []ridgeVector {
	table := make([]ridgeVector, 134)
	for i := range table {
		p.excursion = math.Exp(math.Log(.005) * float64(i) / float64(len(table)-1))
		table[i] = project(p).unit()
	}
	return table
}

// Profile out the unknown motion without imposing a damping curve.
// Interpolate along the two neighboring chords on the unit sphere.
// Keep the orientation of the nearest grid point throughout each chord.
func profileRidge(ref ridgeVector, table []ridgeVector) float64 {
	best, index := math.Inf(1), 0
	for i := range table {
		if d := ridgeLoss(ref, table[i]); d < best {
			best, index = d, i
		}
	}
	v := table[index]
	var odd, even float64
	for j := 0; j < len(v); j += 2 {
		odd += ref[j] * v[j]
		even += ref[j+1] * v[j+1]
	}
	start := math.Abs(odd) + math.Abs(even)
	for _, i := range []int{index - 1, index + 1} {
		if i < 0 || i >= len(table) {
			continue
		}
		w := table[i]
		var a, b, cos float64
		for j := 0; j < len(v); j += 2 {
			a += ref[j] * w[j]
			b += ref[j+1] * w[j+1]
			cos += v[j]*w[j] + v[j+1]*w[j+1]
		}
		end := a*math.Copysign(1, odd) + b*math.Copysign(1, even)
		// Orthogonal projection into span(v,w), if its direction lies
		// inside the arc. Outside it the grid endpoint is already best.
		if cos < 1 && end > cos*start && start > cos*end {
			diff := end - cos*start
			best = min(best, max(0, 1-start*start-diff*diff/(1-cos*cos)))
		}
	}
	return best
}

type calibrationNode struct {
	p     ridgePosition
	table []ridgeVector
}

func calibrationGrid(project ridgeProject) []calibrationNode {
	var grid []calibrationNode
	for i := 16; i >= 2; i-- {
		for j := 0; j <= 25; j++ {
			p := ridgePosition{gap: max(.02, float64(i)/128), offset: float64(j) / 200}
			grid = append(grid, calibrationNode{p, calibrationTable(project, p)})
		}
	}
	return grid
}

// Cauchy loss at five percent relative RMS. Each rank has equal total
// weight even if only a few of its late cycles are still resolved.
func calibrationCost(samples []ridgeSample, table []ridgeVector) float64 {
	var counts [43]int
	var loss [43]float64
	for _, s := range samples {
		loss[s.rank] += math.Log1p(profileRidge(s.ref, table) / (.05 * .05))
		counts[s.rank]++
	}
	var sum, n float64
	for rank, count := range counts {
		if count > 0 {
			sum += loss[rank] / float64(count)
			n++
		}
	}
	return sum / n
}

func calibrateRidge(project ridgeProject, grid []calibrationNode, samples []ridgeSample, minGap float64) ridgePosition {
	best := ridgeFit{loss: math.Inf(1)}
	for _, node := range grid {
		if node.p.gap < minGap {
			continue
		}
		if loss := calibrationCost(samples, node.table); loss < best.loss {
			best = ridgeFit{node.p, loss}
		}
	}
	for step := .004; step > .00003; step /= 2 {
		for it := 0; it < 10; it++ {
			p := best.pos
			trial := func(g, d float64) {
				if g < minGap || g > .125 || d < 0 || d > .125 {
					return
				}
				q := ridgePosition{gap: g, offset: d}
				if loss := calibrationCost(samples, calibrationTable(project, q)); loss < best.loss {
					best = ridgeFit{q, loss}
				}
			}
			for _, s := range []float64{-step, step} {
				trial(p.gap, p.offset+s)
				trial(p.gap+s, p.offset)
				trial(p.gap+s, p.offset*(p.gap+s)/p.gap)
			}
			if best.pos == p {
				break
			}
		}
	}
	return best.pos
}

func TestHarpCalibrationEqualRank(t *testing.T) {
	a, b := ridgeVector{1}, ridgeVector{.8, .6}
	x := []ridgeSample{{30, 1, a}, {42, 1, b}}
	table := []ridgeVector{a}
	want := calibrationCost(x, table)
	for range 24 {
		x = append(x, x[1])
	}
	if math.Abs(calibrationCost(x, table)-want) > 1e-10 {
		t.Fatal("rank weight depends on window count")
	}
}

// No per-key excursion ceiling is carried from the calibration strike.
// Match the same H1–5 observation as the single-window experiment.
func calibrationLibrary(project ridgeProject, p ridgePosition) []cyclePrediction {
	lib := make([]cyclePrediction, 1061)
	for i := range lib {
		p.excursion = math.Exp(math.Log(.005) * float64(i) / float64(len(lib)-1))
		var z cycleSpectrum
		for j, v := range project(p) {
			z[j+1] = complex(0, v)
		}
		lib[i] = cycleEntry(z, p.excursion)
	}
	return lib
}

// A secondary, stricter diagnostic rejects poorly matched or ambiguous
// inversions. Do not select among competing branches using mechanics.
func clearExcursion(z cycleSpectrum, lib []cyclePrediction, p cyclePrediction) bool {
	if p.distance > .1 {
		return false
	}
	low := cycleEntry(z, 0).low
	lo, hi := p.ratio, p.ratio
	for i := range lib {
		if identDiff(low, lib[i].low, 5) <= math.Pow(p.distance+.02, 2) {
			lo = min(lo, lib[i].ratio)
			hi = max(hi, lib[i].ratio)
		}
	}
	return hi <= 1.25*lo && lo > .00501 && hi < .99999
}

func TestHarpCalibrationAmbiguity(t *testing.T) {
	var z cycleSpectrum
	z[1] = 1i
	point := cycleEntry(z, .12)
	lib := []cyclePrediction{point, cycleEntry(z, .24)}
	if clearExcursion(z, lib, point) || !clearExcursion(z, lib[:1], point) {
		t.Fatal("failed to distinguish ambiguous excursion")
	}
}

type calibrationFit struct {
	key                   int
	p                     ridgePosition
	ranks, frames         int
	splitGap, splitOffset float64
	reference, median     float64
}

func fitCalibration(project ridgeProject, grid []calibrationNode, key int, samples []ridgeSample, minGap float64) calibrationFit {
	f := calibrationFit{key: key, frames: len(samples)}
	f.p = calibrateRidge(project, grid, samples, minGap)
	table := calibrationTable(project, f.p)
	var halves [2][]ridgeSample
	var residual []float64
	groups := map[int]int{}
	for _, s := range samples {
		group, seen := groups[s.rank]
		if !seen {
			group = len(groups) % 2
			groups[s.rank] = group
		}
		halves[group] = append(halves[group], s)
		e := math.Sqrt(profileRidge(s.ref, table))
		residual = append(residual, e)
		if s.rank == 42 && s.tick == 1 {
			f.reference = e
		}
	}
	f.ranks = len(groups)
	f.median = kit.Median(residual)
	if key < 52 && f.ranks >= 4 {
		a := calibrateRidge(project, grid, halves[0], minGap)
		b := calibrateRidge(project, grid, halves[1], minGap)
		f.splitGap = math.Abs(a.gap - b.gap)
		f.splitOffset = math.Abs(a.offset - b.offset)
	}
	return f
}

// Unit-speed convention from low-scaling.md. Only a single conversion
// between these coordinates and the ridge scale is identifiable here.
func mechanicalEnvelope(h mountHandoff, sec float64) float64 {
	return math.Sqrt(phaseEnergy(h, 1, sec)) / h.state[0].omega
}

func TestHarpCalibrationEnvelope(t *testing.T) {
	var h mountHandoff
	m := forkCoordinate{q: .002, v: .27, omega: 300, decay: .15, energyLoss: .24}
	h.state = []forkCoordinate{m}
	h.TimeMS = 12
	initial := math.Hypot(m.q, (m.v+m.decay*m.q)/m.omega)
	motion := fluxMotion{linear: m.decay, quadratic: m.energyLoss * m.omega * m.omega}
	for _, sec := range []float64{.012, .55, 2.15, 3.95, 5.35} {
		if d := mechanicalEnvelope(h, sec)/motion.advance(initial, sec-.012, fluxLoad{}) - 1; math.Abs(d) > 1e-10 {
			t.Fatal(sec, d)
		}
	}
}

type calibrationRow struct {
	key, rank, tick       int
	split                 string
	highOK, clear         bool
	inferred, mechanical  float64
	old, updated          cycleResult
	openError, anchoredDB float64
}

// Repeat the late band prediction using only the early inferred motion
// and the frozen mechanical decay ratio. No voltage gain is refitted.
func anchoredBand(project ridgeProject, p ridgePosition, chain cycleChain, hz float64) float64 {
	response := cycleResponse(chain, hz)
	var z cycleSpectrum
	for i, v := range project(p) {
		z[i+1] = response[i+1] * complex(0, v)
	}
	return 10*math.Log10(cyclePower(z, 13, 24)) + kit.DB20(hz)
}

func calibrationData(t *testing.T, frames []cycleFrame, chain cycleChain, handoffs map[[2]int]mountHandoff, minGap float64) []calibrationRow {
	const slope = 1.2
	var targets []ridgeTarget
	for _, f := range frames {
		if f.rank == 42 && f.tick == 1 {
			targets = append(targets, ridgeTarget{f.key, ridgeReference(f.z)})
		}
	}
	prior := ridgeScan(slope, targets, minGap)
	grid := calibrationGrid(ridgeProjector(slope))
	banks := cycleBanks(frames)
	results := make([][]calibrationRow, len(targets))
	fits := make([]calibrationFit, len(targets))
	kit.Parallel(len(targets), 5, func(j int) {
		k := targets[j].key
		project := ridgeProjector(slope)
		samples := calibrationSamples(frames, k)
		fits[j] = fitCalibration(project, grid, k, samples, minGap)
		old := *banks[k]
		old.curve = ridgeLibrary(project, prior.free[j].pos)
		open := *banks[k]
		open.curve = calibrationLibrary(project, prior.free[j].pos)
		updated := *banks[k]
		updated.curve = calibrationLibrary(project, fits[j].p)
		start := map[int]calibrationRow{}
		for _, f := range frames {
			if f.key != k || f.rank < 30 {
				continue
			}
			held := f.split == "both" || f.split == "rank"
			if !held && f.tick != 1 {
				continue
			}
			h := handoffs[[2]int{k, f.rank}]
			p := matchCycle(updated.curve, f.z)
			row := calibrationRow{
				key: k, rank: f.rank, tick: f.tick, split: f.split, highOK: f.highOK,
				inferred: p.ratio, mechanical: mechanicalEnvelope(h, .5+float64(f.tick)*clockHop),
				clear: clearExcursion(f.z, updated.curve, p),
			}
			if held && f.highOK {
				row.old = scoreCycle(f, &old, banks[k], chain)
				row.openError = scoreCycle(f, &open, banks[k], chain).high
				row.updated = scoreCycle(f, &updated, banks[k], chain)
				if f.tick == 1 {
					start[f.rank] = row
				}
				if a, ok := start[f.rank]; ok && f.tick == 69 {
					pos := fits[j].p
					pos.excursion = a.inferred * row.mechanical / a.mechanical
					row.anchoredDB = anchoredBand(project, pos, chain, f.hz)
				}
			}
			results[j] = append(results[j], row)
		}
	})
	var rows []calibrationRow
	var dg, do, ref, all []float64
	var total, boundary int
	for j, f := range fits {
		if f.frames == 0 || f.p.excursion != 0 || f.p.gap < minGap {
			t.Fatal("invalid calibration", f)
		}
		if f.key < 52 {
			total += f.frames
			if f.ranks != 9 {
				t.Fatalf("missing rank on %d: %d", f.key, f.ranks)
			}
			dg = append(dg, f.splitGap)
			do = append(do, f.splitOffset)
			ref = append(ref, f.reference)
			all = append(all, f.median)
			if f.p.gap <= minGap+.0001 || f.p.gap >= .125-.0001 {
				boundary++
			}
			t.Logf("key %d n %d gap %.5f offset %.5f split %.5f %.5f median %.4f 42/first %.4f", f.key, f.frames, f.p.gap, f.p.offset, f.splitGap, f.splitOffset, f.median, f.reference)
		}
		rows = append(rows, results[j]...)
	}
	t.Logf("min gap %.4f bass n %d boundary %d split gap %.5f offset %.5f residual %.4f ref %.4f", minGap, total, boundary, kit.Median(dg), kit.Median(do), kit.Median(all), kit.Median(ref))
	return rows
}

func TestLowHarpCalibration(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" || os.Getenv("HARP_CALIBRATE") != "1" {
		t.Skip()
	}
	chain := cycleChain{lowCircuit: lowCircuit{l: .9, hp: true}}
	frames := correctCyclePanel(readCyclePanel(t), chain)
	panel := harpStrikes(root, transferPanel())
	handoffs := map[[2]int]mountHandoff{}
	for _, s := range panel {
		if s.Rank < 30 {
			continue
		}
		tr, _ := lowMechanical(s, 0)
		handoffs[[2]int{s.Key, s.Rank}] = tr.Handoff
	}
	var supports map[int]supportAudit
	if os.Getenv("HARP_SUPPORT") == "1" {
		supports = auditSupports(t, root)
	}
	var roots map[int]rootKey
	if os.Getenv("HARP_ROOT") == "1" {
		roots = rootPanel(t, root)
	}
	for _, minGap := range []float64{.0625, .02} {
		rows := calibrationData(t, frames, chain, handoffs, minGap)
		reportCalibration(t, rows)
		reportDissipation(t, panel, handoffs, rows)
		if supports != nil {
			reportSupport(t, supports, rows)
		}
		if roots != nil {
			reportRoot(t, roots, rows, frames, minGap)
		}
	}
}

type calibrationPairs struct {
	ref, model, diff, abs []float64
	positive              int
}

func (p *calibrationPairs) add(ref, model float64) {
	p.ref = append(p.ref, ref)
	p.model = append(p.model, model)
	p.diff = append(p.diff, model-ref)
	p.abs = append(p.abs, math.Abs(model-ref))
	if model > ref {
		p.positive++
	}
}

func (p calibrationPairs) report(t *testing.T, name string) {
	if len(p.ref) == 0 {
		return
	}
	if v := kit.Median(p.abs); math.IsNaN(v) || math.IsInf(v, 0) {
		t.Fatal(name, "non-finite error")
	}
	t.Logf("%s n %d reference %.3f predicted %.3f signed %.3f absolute %.3f dB positive %d",
		name, len(p.ref), kit.Median(p.ref), kit.Median(p.model), kit.Median(p.diff), kit.Median(p.abs), p.positive)
}

func reportCalibration(t *testing.T, rows []calibrationRow) {
	var scale []float64
	early := map[[2]int]calibrationRow{}
	scored := map[[2]int]bool{}
	frames := 0
	for _, r := range rows {
		if !(r.mechanical > 0 && r.inferred > 0) {
			t.Fatal("invalid excursion", r.key, r.rank, r.tick)
		}
		if r.highOK && (r.split == "rank" || r.split == "both") {
			if !kit.Finite([]float64{r.old.high, r.openError, r.updated.high, r.updated.predictedDB, r.updated.upper}) {
				t.Fatal("invalid band prediction", r.key, r.rank, r.tick)
			}
			frames++
			scored[[2]int{r.key, r.rank}] = true
		}
		if r.tick != 1 {
			continue
		}
		if r.split == "train" && r.key < 52 {
			scale = append(scale, kit.DB20(r.inferred/r.mechanical))
		}
		if r.split == "rank" || r.split == "both" {
			early[[2]int{r.key, r.rank}] = r
		}
	}
	// Preserve the preceding geometry study's comparison panel. In
	// particular a failed inversion must never silently drop a strike.
	if len(scale) != 16*9 || frames != 1554 || len(scored) != 109 {
		t.Fatal("unexpected training/held coverage", len(scale), frames, len(scored))
	}
	conversion := kit.Median(scale)
	t.Logf("global conversion n %d %.3f dB", len(scale), conversion)
	for _, group := range []struct {
		name         string
		lo, hi, rank int
		heldKey      bool
	}{
		{"lowest", 28, 39, 0, false}, {"lowest r41", 28, 39, 41, false},
		{"F#1", 30, 30, 0, false}, {"second", 40, 51, 0, false},
		{"bass held keys", 28, 51, 0, true}, {"third", 52, 63, 0, false},
		{"fourth", 64, 71, 0, false},
	} {
		type strike struct {
			n   int
			sum [8]float64
		}
		by := map[[2]int]strike{}
		var level, rank, decay, clearDecay, old, updated, anchored calibrationPairs
		var frames, clear, resolved int
		for _, r := range rows {
			if r.key < group.lo || r.key > group.hi || group.rank != 0 && group.rank != r.rank ||
				r.split != "rank" && r.split != "both" || group.heldKey && r.split != "both" {
				continue
			}
			id := [2]int{r.key, r.rank}
			if r.tick == 1 {
				level.add(kit.DB20(r.inferred), conversion+kit.DB20(r.mechanical))
				if r.clear {
					clear++
				}
				if a, ok := early[[2]int{r.key, 32}]; ok && r.rank == 41 && group.rank == 0 {
					rank.add(kit.DB20(r.inferred/a.inferred), kit.DB20(r.mechanical/a.mechanical))
				}
			}
			if a, ok := early[id]; ok && r.tick == 69 {
				x, y := kit.DB20(r.inferred/a.inferred), kit.DB20(r.mechanical/a.mechanical)
				decay.add(x, y)
				if r.clear && a.clear {
					clearDecay.add(x, y)
				}
				if r.highOK && a.highOK {
					actual := r.updated.measuredDB - a.updated.measuredDB
					old.add(actual, r.old.predictedDB-a.old.predictedDB)
					updated.add(actual, r.updated.predictedDB-a.updated.predictedDB)
					anchored.add(actual, r.anchoredDB-a.updated.predictedDB)
				}
			}
			if !r.highOK {
				continue
			}
			frames++
			if r.clear {
				resolved++
			}
			s := by[id]
			s.n++
			for i, v := range []float64{r.old.high, r.openError, r.updated.high, r.updated.shared, r.old.wave, r.updated.wave, r.old.upper, r.updated.upper} {
				s.sum[i] += v
			}
			by[id] = s
		}
		if len(by) > 0 {
			var vals [8][]float64
			var wins, openWins int
			for _, s := range by {
				if s.sum[2] < s.sum[0] {
					wins++
				}
				if s.sum[2] < s.sum[1] {
					openWins++
				}
				for i, v := range s.sum {
					vals[i] = append(vals[i], v/float64(s.n))
				}
			}
			var median [8]float64
			for i, v := range vals {
				median[i] = kit.Median(v)
			}
			t.Logf("%s %d strikes %d frames %d clear [old open updated empirical old/new wave old/new upper] %.4f wins %d vs open %d", group.name, len(by), frames, resolved, median, wins, openWins)
		}
		t.Logf("%s clear at 0.55 s %d/%d", group.name, clear, len(level.ref))
		level.report(t, group.name+" excursion")
		rank.report(t, group.name+" excursion 41/32")
		decay.report(t, group.name+" excursion decay")
		clearDecay.report(t, group.name+" clear decay")
		old.report(t, group.name+" old band decay")
		updated.report(t, group.name+" updated band decay")
		anchored.report(t, group.name+" mechanical band decay")
	}
}

func TestHarpCalibrationVoltage(t *testing.T) {
	project := ridgeProjector(1.2)
	p := ridgePosition{gap: .065, offset: .07}
	chain := cycleChain{lowCircuit: lowCircuit{l: .9, hp: true}}
	lib := calibrationLibrary(project, p)
	b := &cycleBank{trace: lib, curve: lib}
	for _, i := range []int{135, 320} {
		f := cycleFrame{}
		f.z, f.hz = lib[i].z, 47.2
		p.excursion = lib[i].ratio
		want := scoreCycle(f, b, b, chain).predictedDB
		if got := anchoredBand(project, p, chain, f.hz); !(math.Abs(got-want) < 1e-8) {
			t.Fatalf("anchored voltage %g want %g", got, want)
		}
	}
}
