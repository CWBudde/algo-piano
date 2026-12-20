package struck

import (
	"math"
	"math/cmplx"
	"os"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestHarpBranchMatch(t *testing.T) {
	shape := []float64{1, 0}
	i, s := branchMatch(shape, [][]float64{{0, 1}, {-.8, .6}})
	if i != 1 || math.Abs(s-.64) > 1e-12 {
		t.Fatal(i, s)
	}
}

func TestHarpBranchReadout(t *testing.T) {
	a, f := syntheticHarpStrike()
	for j, m := range f.contact.modes {
		if math.Abs(barStrain(f.vectors[j], 24).Tine-m.strain.Tine) > 1e-10 {
			t.Fatal("mismatched mode", j)
		}
	}
	idx := branchNearest(f, harpPeakCenter(f))
	y := branchReadout(a, f, []int{idx, idx})
	ref, _ := f.system(a, 4)
	if !slices.Equal(y.full, ref.render(a.s, 4, opening).audio) || !slices.Equal(y.deltas[0], y.deltas[1]) || !(kit.RMS(y.deltas[0]) > 0) {
		t.Fatal("readout changed motion or lost mode")
	}
	// With no tip coupling the mode can still carry mechanical
	// energy, but its removal must have no effect on the readout.
	f.contact.primary[idx] = 0
	silent := branchReadout(a, f, []int{idx})
	if !(kit.RMS(silent.deltas[0]) < 1e-10*kit.RMS(silent.full)) {
		t.Fatal("spurious pickup coupling")
	}
}

// Match normalized stiffness vectors on identical meshes. Projected
// tip motion alone cannot distinguish the two bending planes and bar twist.
func branchMatch(ref []float64, vectors [][]float64) (idx int, best float64) {
	for i, v := range vectors {
		kit.Assert(len(ref) == len(v), "incompatible meshes")
		d := kit.Dot(ref, v)
		if d*d > best {
			best, idx = d*d, i
		}
	}
	return
}

func branchNearest(f strikeFork, hz float64) int {
	best := 0
	for i, m := range f.contact.modes {
		if math.Abs(m.Hz-hz) < math.Abs(f.contact.modes[best].Hz-hz) {
			best = i
		}
	}
	return best
}

type branchSignals struct {
	full   []float64
	deltas [][]float64
}

// Remove a mode only from the readout of the measured trajectory.
// Recompute the pickup gradient as well as velocity. Each difference
// includes interactions with the remaining modes and is not additive.
func branchReadout(a siTarget, f strikeFork, indices []int) branchSignals {
	const sub = 4
	sys, _ := f.system(a, sub)
	p := sys.k.pickup
	probe := attackProbe{velocity: make([]float64, len(sys.modes))}
	out := branchSignals{full: make([]float64, opening)}
	circuits := make([]coupledCircuit, len(indices))
	q := make([]float64, len(indices))
	for _, idx := range indices {
		kit.Assert(idx > 0, "cannot remove fundamental")
		out.deltas = append(out.deltas, make([]float64, opening))
	}
	sign := 1.
	if a.s.Voice.m.Tine.Base.Orbit.Fields["both"].reversed {
		sign = -1
	}
	for i := range out.full {
		var sum float64
		for range sub {
			for j, idx := range indices {
				m := sys.modes[idx]
				q[j] = sys.speed * sys.weights[idx] * (m.free.qq*m.q + m.free.qv*m.v)
			}
			sum += sys.observedStep(&probe)
			vel := kit.Sum(probe.velocity)
			for j, idx := range indices {
				b := p.field(probe.tip-q[j], probe.fund)
				e := -p.linkage * (b.sense[0]*(vel-probe.velocity[idx]) + b.sense[1]*probe.velocity[0])
				_, line := circuits[j].advance(sys.n, probe.emf-e, sys.dt)
				out.deltas[j][i] += sign * 10000 * line / sub
			}
		}
		out.full[i] = sign * sum / sub
	}
	lowCircuit{hp: true}.apply(out.full, out.full)
	for _, x := range out.deltas {
		lowCircuit{hp: true}.apply(x, x)
	}
	return out
}

const branchTarget = 4574.

// Test the two recurring ETI peaks as first and second upper
// sidebands. A single nearby harmonic is not evidence for this pair.
func branchHits(f harpFrame, carrier float64) (direct, pair bool) {
	lines := recurringLines(f)
	_, direct = nearbyPeak(lines, carrier, 12)
	for _, p := range lines {
		if math.Abs(p.Hz-carrier-f.Pitch) > 12 {
			continue
		}
		for _, q := range lines {
			if math.Abs(q.Hz-carrier-2*f.Pitch) <= 12 && math.Abs(q.Hz-p.Hz-f.Pitch) <= 8 {
				return direct, true
			}
		}
	}
	return direct, false
}

func TestHarpBranchHits(t *testing.T) {
	f := harpFrame{Pitch: 277, Lines: []harpPeak{{4851, -72, 20, false}, {5128, -79, 14, false}}}
	if d, p := branchHits(f, branchTarget); d || !p {
		t.Fatal(d, p)
	}
	f.Lines[1].Hz += 10
	if _, p := branchHits(f, branchTarget); p {
		t.Fatal("wrong spacing")
	}
	f.Lines[1].Hz -= 10
	f.Lines[0].Harmonic = true
	if _, p := branchHits(f, branchTarget); p {
		t.Fatal("harmonic")
	}
}

func TestHarpBranchLevel(t *testing.T) {
	for _, gain := range []float64{.01, 2} {
		x := make([]float64, opening)
		for i := range x {
			u := turn * float64(i) / sr
			x[i] = gain * (math.Cos(277*u) + .003*math.Cos(4851*u) + .004*math.Sin(5128*u))
		}
		if db := branchDB(x, kit.RMS(x), 277, branchTarget); !(math.Abs(db-kit.DB20(.005)) < .05) {
			t.Fatal(db)
		}
	}
}

// Combined RMS of the two predicted sidebands relative to the
// complete strike. Keep subthreshold lines for this level comparison.
func branchDB(x []float64, rms, f, carrier float64) float64 {
	a := cmplx.Abs(closureTone(x[:closureWidth], carrier+f))
	b := cmplx.Abs(closureTone(x[:closureWidth], carrier+2*f))
	return kit.DB20(math.Sqrt2 * math.Hypot(a, b) / (.42 * (closureWidth - 1) * rms))
}

type branchReport struct {
	n, direct, recorded, sim, directSim, held, heldPair, both int
	dbRec, dbSim, dbDelta                                     []float64
}

func (b *branchReport) add(rank int, carrier float64, rec, sim stageStrike, delta []float64) {
	rf, sf := rec.frames[0], sim.frames[0]
	// Mask entire +/-12 Hz search windows in both spectra.
	for _, f := range []float64{rf.Pitch, sf.Pitch} {
		if math.Abs(carrier-f*math.Round(carrier/f)) < 12+2.5*sr/closureWidth {
			return
		}
	}
	b.n++
	d, r := branchHits(rf, carrier)
	e, s := branchHits(sf, carrier)
	if d {
		b.direct++
	}
	if e {
		b.directSim++
	}
	if r {
		b.recorded++
	}
	if s {
		b.sim++
	}
	if s && r {
		b.both++
	}
	if familyHeld(rank) {
		b.held++
		if r {
			b.heldPair++
		}
	}
	rms := kit.RMS(sim.x[:opening])
	b.dbRec = append(b.dbRec, branchDB(rec.x, kit.RMS(rec.x[:opening]), rf.Pitch, carrier))
	b.dbSim = append(b.dbSim, branchDB(sim.x, rms, sf.Pitch, carrier))
	b.dbDelta = append(b.dbDelta, branchDB(delta, rms, sf.Pitch, carrier))
}

func TestLowHarpBranch(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" || os.Getenv("LOW_ZIP") == "" || os.Getenv("HARP_BRANCH") != "1" {
		t.Skip()
	}
	params, law := circuitParams(root)
	byKey, read := stagePanel(t, root)
	ref := strikeReference(params, law, 61, false)
	kit.Parallel(11, 4, func(i int) {
		key := i + 53
		models := ref
		if key != 61 {
			models = strikeReference(params, law, key, false)
		}
		scan := newPeakScanFor([][2]int{{0, 120}})
		collect := func(x []float64) stageStrike { return stageStrike{x, scan(x, key, branchTarget)} }
		records := familyRecordings(byKey[i], read, collect)
		for h, model := range models {
			var ids []int
			var carriers, overlaps []float64
			var reports [2][2]branchReport
			for _, hz := range []float64{branchTarget, harpPeakCenter(ref[h])} {
				anchor := branchNearest(ref[h], hz)
				j, s := branchMatch(ref[h].vectors[anchor], model.vectors)
				ids = append(ids, j)
				overlaps = append(overlaps, s)
				carriers = append(carriers, ref[h].contact.modes[anchor].Hz)
			}
			for r, a := range byKey[i] {
				y := branchReadout(a, model, ids)
				sim := collect(y.full)
				for u, j := range ids {
					c := model.contact.modes[j].Hz
					// The anchored check transfers only the frequency ratio from
					// C#4. It does not change any oscillator in the simulation.
					reports[u][0].add(a.s.Rank, c, records[r], sim, y.deltas[u])
					reports[u][1].add(a.s.Rank, branchTarget*c/carriers[u], records[r], sim, y.deltas[u])
				}
			}
			for u, j := range ids {
				c := model.contact.modes[j].Hz
				for v, b := range reports[u] {
					target := c
					if v == 1 {
						target = branchTarget * c / carriers[u]
					}
					t.Logf("branch %d %d %d %d hz %.1f overlap %.4f n %d direct %d %d pairs %d %d both %d held %d %d db %.1f %.1f %.1f", key, h, u, v, target, overlaps[u], b.n, b.direct, b.directSim, b.recorded, b.sim, b.both, b.held, b.heldPair, kit.Median(b.dbRec), kit.Median(b.dbSim), kit.Median(b.dbDelta))
				}
			}
		}
	})
}

// Check adjacent sidebands from the same existing mode, including
// the opposite side of higher carriers. Choose on geometry alone.
func branchAlternative(f strikeFork, pitch float64) (idx, order int, offset float64) {
	offset = math.Inf(1)
	for j, m := range f.contact.modes {
		if m.Tip == 0 {
			continue
		}
		for n := -4; n < 4; n++ {
			d := m.Hz + float64(n)*pitch - (branchTarget + pitch)
			if math.Abs(d) < math.Abs(offset) {
				idx, order, offset = j, n, d
			}
		}
	}
	return
}

func TestHarpBranchAlternative(t *testing.T) {
	var f strikeFork
	for _, m := range []assemblyMode{{Hz: 4574}, {Hz: 5695, Tip: 1}, {Hz: 5152, Tip: 70}} {
		f.contact.modes = append(f.contact.modes, geometryMode{assemblyMode: m})
	}
	// The exact match cannot couple. 5695 - 3*277 is 13 Hz high.
	i, n, d := branchAlternative(f, 277)
	if i != 1 || n != -3 || d != 13 {
		t.Fatal(i, n, d)
	}
}

func TestLowHarpBranchSidebands(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" || os.Getenv("LOW_ZIP") == "" || os.Getenv("HARP_BRANCH") != "1" {
		t.Skip()
	}
	params, law := circuitParams(root)
	byKey, read := stagePanel(t, root)
	const key = 61
	scan := newPeakScanFor([][2]int{{0, 120}})
	for _, fine := range []bool{false, true} {
		for h, model := range strikeReference(params, law, key, fine) {
			idx, order, miss := branchAlternative(model, kit.PitchHz(key))
			m := model.contact.modes[idx]
			t.Logf("alternative %t %d mode %.2f order %d miss %.2f", fine, h, m.Hz, order, miss)
			for _, a := range byKey[key-53] {
				if a.s.Rank < 36 || a.s.Rank > 41 {
					continue
				}
				x := read(a.s)
				y := branchReadout(a, model, []int{idx})
				rec := scan(x, key, branchTarget)[0]
				sim := scan(y.full, key, branchTarget)[0]
				_, ok := branchHits(rec, branchTarget)
				_, pair := branchHits(sim, branchTarget)
				level := kit.RMS(y.full[:opening])
				// Use the full simulated strike as reference for the difference.
				delta := kit.Scaled(y.deltas[0], 1/level)
				center := m.Hz + float64(order-1)*sim.Pitch
				_, own := branchHits(sim, center)
				t.Logf("alternativePair %t %d %d ETI %t sim %t own %t offset %.2f db %.2f %.2f %.2f ownDelta %.2f", fine, h, a.s.Rank, ok, pair, own, center-branchTarget, branchDB(x, kit.RMS(x[:opening]), rec.Pitch, branchTarget), branchDB(y.full, level, sim.Pitch, branchTarget), branchDB(delta, 1, sim.Pitch, branchTarget), branchDB(delta, 1, sim.Pitch, center))
			}
		}
	}
}

// Inspect partial matches around C#4. Follow the strongest retuned
// mode by shape as before, and keep the original frequency tolerances.
func TestLowHarpBranchNeighbors(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" || os.Getenv("LOW_ZIP") == "" || os.Getenv("HARP_BRANCH") != "1" {
		t.Skip()
	}
	params, law := circuitParams(root)
	read := harpReader(t)
	ref := strikeReference(params, law, 61, false)[1]
	idx := branchNearest(ref, harpPeakCenter(ref))
	kit.Parallel(3, 3, func(i int) {
		key := 60 + i
		model := strikeReference(params, law, key, false)[1]
		j, _ := branchMatch(ref.vectors[idx], model.vectors)
		target := branchTarget * model.contact.modes[j].Hz / ref.contact.modes[idx].Hz
		scan := newPeakScanFor([][2]int{{0, 120}})
		for rank := 30; rank <= 42; rank++ {
			x := read(lowStrike{Key: key, Rank: rank})
			f := scan(x, key, target)[0]
			lines := recurringLines(f)
			c, ok := nearbyPeak(lines, target, 12)
			if !ok {
				continue
			}
			var orders []int
			var levels []float64
			for n := -3; n <= 3; n++ {
				if n == 0 {
					continue
				}
				if q, hit := nearbyPeak(lines, c.Hz+float64(n)*f.Pitch, 8); hit {
					orders = append(orders, n)
					levels = append(levels, q.DB-c.DB)
				}
			}
			t.Logf("neighbor %d %d target %.2f direct %.2f db %.1f orders %v relative %.1f", key, rank, target, c.Hz, c.DB, orders, levels)
		}
	})
}

func TestLowHarpBranchModes(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" || os.Getenv("HARP_BRANCH") != "1" {
		t.Skip()
	}
	p, law := circuitParams(root)
	const k = 61
	for _, fine := range []bool{false, true} {
		for h, model := range strikeReference(p, law, k, fine) {
			for j, m := range model.contact.modes {
				t.Logf("mode fine %t %d %d %.2f tip %.5g contact %.5g product %.5g tine %.6f bar %.6f", fine, h, j, m.Hz, m.Tip, m.Contact, m.Tip*m.Contact, m.strain.Tine, m.strain.Bar)
			}
		}
	}
}
