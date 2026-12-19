package struck

import (
	"math"
	"math/cmplx"
	"os"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestHarpEnergyPulse(t *testing.T) {
	// A single, lossless instantaneous impulse into one mode.
	// At equal hammer and driving-point mass all energy can transfer.
	const tipMass = .0006
	const shape = .2
	const speed = 4.
	const drive = tipMass / (shape * shape)
	for _, m := range []float64{.0001, drive, .03} {
		j := 2 * speed / (1/m + 1/drive)
		work := .5 * j * j / drive
		for _, scale := range []float64{.1, 1, 100} {
			p := newEnergyPulse(j*scale, work*scale*scale, work*scale*scale)
			if math.Abs(p.drive/drive-1) > 1e-12 || math.Abs(p.maxEnergy(m, speed)/work-1) > 1e-12 {
				t.Fatal(m, p)
			}
			if got := p.maxEnergy(drive, speed); math.Abs(got-.5*drive*speed*speed) > 1e-12 {
				t.Fatal(got)
			}
		}
	}
}

func TestHarpEnergyPartition(t *testing.T) {
	// Only 25% of modal work remains in the fundamental. Verify both
	// the passive limit and the infinite-hammer-mass limit.
	p := newEnergyPulse(.02, .01, .0025)
	if math.Abs(p.maxEnergy(.02, 1)-.0025) > 1e-12 || math.Abs(p.maxEnergy(math.Inf(1), 1)-.01) > 1e-12 {
		t.Fatal(p)
	}
}

func TestHarpEnergyScale(t *testing.T) {
	// An uncalibrated normalized spectrum cannot set the field length.
	for _, k := range []float64{.01, .5, 4} {
		for i := range 32 {
			x := .02 + .45*math.Cos(turn*float64(i)/32)
			if d := k*ridgeFlux(k*x, k*.07, k*.125, 1.2) - ridgeFlux(x, .07, .125, 1.2); math.Abs(d) > 1e-12 {
				t.Fatal(k, x, d)
			}
		}
	}
}

// For a fixed normalized force history and patch, all modal velocities
// scale with the total impulse J. Thus W = J²/(2*drive) includes
// both stored modal energy and loss in the assembly during contact.
type energyPulse struct{ drive, share float64 }

func newEnergyPulse(j, work, fund float64) energyPulse {
	return energyPulse{j * j / (2 * work), fund / work}
}

// Passivity requires W <= vJ - J²/(2m). Equality is the largest
// possible impulse for this history, allowing zero loss in the tip.
func (p energyPulse) maxEnergy(m, v float64) float64 {
	j := 2 * v / (1/m + 1/p.drive)
	return p.share * j * j / (2 * p.drive)
}

// Check the strike-to-tip compliance against a separate static solution
// for the actual taper. The bending moments for unit loads at L and x
// are (L-s) and (x-s) on their common interval. Simpson is exact here.
func energyCompliance(a forkAssembly, n int, strike float64) float64 {
	length := a.Tine.Length
	x := strike * length
	want := 1/a.Translation + (x-a.SupportOffset)*(length-a.SupportOffset)/a.Rotation
	bend := func(u float64) float64 { return (length - u) * (x - u) }
	for i := range n {
		start := length * float64(i) / float64(n)
		if start >= x {
			break
		}
		end := min(x, length*float64(i+1)/float64(n))
		ei := a.Tine.EI
		if a.TineSection != nil {
			ei, _ = a.TineSection((float64(i) + .5) / float64(n))
		}
		want += (end - start) * (bend(start) + 4*bend((start+end)/2) + bend(end)) / (6 * ei)
	}
	var got float64
	for _, m := range a.modes(n, strike) {
		got += m.Contact * m.Tip / math.Pow(turn*m.Hz, 2)
	}
	return math.Abs(got/want - 1)
}

func TestHarpEnergyCompliance(t *testing.T) {
	for _, key := range []int{28, 45, 63} {
		p := pilotParameters(make([]float64, 11))
		if d := energyCompliance(pilotAssembly(key, p), 24, p.Strike); !(d < 1e-10) {
			t.Fatal(key, d)
		}
	}
}

type energyTransfer struct {
	tipMass, hammerMass, launchSpeed, projection float64
	pulse                                        energyPulse
	rebound, fund, overtones, remaining, contact float64
	coherence, patch, decay                      float64
	omega, envelope                              float64
}

// Use the same pre-field trajectory that supplied U in calibrateCoupled.
// Accumulate the work of every modal velocity jump, including rebound.
func traceEnergy(s lowStrike) energyTransfer {
	v := s.Voice.v
	mode := v.modes[0]
	mass := 1 / (mode.Tip * mode.Tip)
	speed := s.Voice.m.Tine.Base.Orbit.Fork.at(s.Rank).Speed
	hammer := v.hammerMass * mass
	launch := .5 * hammer * speed * speed
	r := energyTransfer{tipMass: mass, hammerMass: hammer, launchSpeed: speed, projection: mode.Contact / mode.Tip}
	var impulse, work, projected float64
	var phasor complex128
	const dt = 1. / (4 * sr)
	s.Voice.v.audit = &contactAudit{sub: 4, observe: func(coords []forkCoordinate, depth, closing, j float64) {
		impulse += mass * j
		for _, m := range coords {
			dv := j * m.shape
			work += mass * dv * (m.v + .5*dv)
		}
		m := coords[0]
		kick := m.shape * j
		projected += math.Abs(kick)
		phasor = (phasor + complex(kick, 0)) * cmplx.Rect(math.Exp(-m.decay*dt), m.omega*dt)
	}}
	tr, _ := lowMechanical(s, 0)
	h := tr.Handoff
	m := h.state[0]
	r.omega = m.omega
	r.rebound = h.Hammer
	r.fund = h.Modes[0]
	for i, e := range h.Modes {
		if i == 0 {
			continue
		}
		if v.modes[i].Order > 0 {
			r.overtones += e
		} else {
			r.remaining += e
		}
	}
	r.contact = 1 - h.Hammer - work/launch
	r.pulse = newEnergyPulse(impulse, work, launch*r.fund)
	r.patch = projected * mass / (impulse * math.Abs(r.projection))
	r.coherence = cmplx.Abs(phasor) / projected
	r.envelope = mechanicalEnvelope(h, .55)
	r.decay = r.envelope / mechanicalEnvelope(h, h.TimeMS/1000)
	// The negative rebound velocity determines total hammer impulse.
	predicted := speed * (1 + math.Sqrt(h.Hammer)) * hammer / mass * math.Abs(r.projection) * r.patch * r.coherence * r.decay / r.omega
	kit.Assert(math.Abs(predicted/r.envelope-1) < 1e-9 && r.contact >= 0 && r.pulse.share <= 1, "inconsistent transfer %d/%d", s.Key, s.Rank)
	return r
}

type energyRow struct {
	energyTransfer
	key, rank   int
	split       string
	target      float64
	clear, pair bool
}

func energyRows(t *testing.T, root string) []energyRow {
	var panel []lowStrike
	for _, s := range strikePanel(true) {
		if s.Key < 64 && s.Rank >= 30 {
			panel = append(panel, s)
		}
	}
	panel = harpStrikes(root, panel)
	read := harpReader(t)
	params, _ := circuitParams(root)
	grid := calibrationGrid(ridgeProjector(1.2))
	var keys [36][]energyRow
	var checks [36]float64
	kit.Parallel(len(keys), 4, func(i int) {
		k := i + 28
		local, a := params.tuneFrame(k)
		_, _, _, a.SpringPosition = params.voice(k, 48)
		checks[i] = energyCompliance(a, 48, local.Strike)
		var frames []cycleFrame
		for _, s := range panel {
			if s.Key == k {
				frames = append(frames, cycleTake(s, read(s))...)
			}
		}
		frames = correctCyclePanel(frames, cycleChain{lowCircuit: lowCircuit{l: .9, hp: true}})
		project := ridgeProjector(1.2)
		p := calibrateRidge(project, grid, calibrationSamples(frames, k), .0625)
		lib := calibrationLibrary(project, p)
		for _, s := range panel {
			if s.Key != k {
				continue
			}
			row := energyRow{energyTransfer: traceEnergy(s), key: k, rank: s.Rank, split: s.Split}
			for _, f := range frames {
				if f.rank != s.Rank || (f.tick != 1 && f.tick != 33) {
					continue
				}
				pred := matchCycle(lib, f.z)
				clear := clearExcursion(f.z, lib, pred)
				if f.tick == 1 {
					row.target = pred.ratio * rhodesInch
					row.clear = clear
				} else {
					row.pair = clear
				}
			}
			keys[i] = append(keys[i], row)
		}
	})
	var rows []energyRow
	var worst float64
	for i, list := range keys {
		worst = max(worst, checks[i])
		rows = append(rows, list...)
	}
	if !(worst < 1e-9) {
		t.Fatal("compliance", worst)
	}
	t.Logf("max static compliance error %.4g", worst)
	return rows
}

func TestLowHarpEnergy(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" || os.Getenv("HARP_ENERGY") != "1" {
		t.Skip()
	}
	rows := energyRows(t, root)
	var training []float64
	for _, r := range rows {
		if r.split == "train" && r.key < 52 && r.clear && r.pair {
			training = append(training, r.target/r.envelope)
		}
	}
	if len(training) == 0 {
		t.Fatal("empty training subset")
	}
	t.Logf("shared U n %d median %.6f 10–90 %.3f %.3f", len(training), kit.Median(training), kit.Percentile(training, 10), kit.Percentile(training, 90))
	for _, lo := range []int{28, 40, 52} {
		var held, loud []energyRow
		for _, r := range rows {
			if r.key >= lo && r.key < lo+12 && (r.split == "rank" || r.split == "both") {
				held = append(held, r)
				if r.rank == 41 {
					loud = append(loud, r)
				}
			}
		}
		if len(held) != 48 || len(loud) != 12 {
			t.Fatal(lo, len(held), len(loud))
		}
		reportEnergy(t, lo, 0, held)
		reportEnergy(t, lo, 41, loud)
		reportEnergyRanks(t, lo, held)
	}
}

// Compare with the published 4 m/s maximum on every strike. This is
// deliberately generous to weaker ranks and assumes no post-impact loss.
func reportEnergy(t *testing.T, lo, rank int, rows []energyRow) {
	const speed, reference = 4., .011
	var budget, geometry, amplitude, scales, limits [][]float64
	var counts [2][5]int
	for _, r := range rows {
		budget = append(budget, []float64{100 * r.rebound, 100 * r.fund, 100 * r.overtones, 100 * r.remaining, 100 * r.contact, 100 * (1 - r.rebound - r.fund - r.overtones - r.remaining - r.contact)})
		geometry = append(geometry, []float64{1000 * r.hammerMass, 1000 * r.tipMass, r.projection, 1000 * r.tipMass / (r.projection * r.projection), 1000 * r.pulse.drive, r.pulse.share, r.patch, r.coherence, r.decay})
		if r.target == 0 {
			continue
		}
		e := .5 * r.tipMass * math.Pow(r.omega*r.target, 2)
		u := r.target / r.envelope
		need := 2 * e / (speed * speed)
		amplitude = append(amplitude, []float64{1000 * r.target, 1000 * r.envelope, 1000 * e, 1000 * need, u, u * r.launchSpeed, 1000 * coupledWidth * speed / u})
		capacity := []float64{.5 * r.hammerMass * speed * speed, .5 * reference * speed * speed, r.pulse.maxEnergy(reference, speed), r.pulse.maxEnergy(math.Inf(1), speed)}
		limits = append(limits, []float64{speed * math.Sqrt(e/capacity[0]), speed * math.Sqrt(e/capacity[1]), speed * math.Sqrt(e/capacity[2]), speed * math.Sqrt(e/capacity[3]), r.pulse.maxEnergy(r.hammerMass, 1) / (.5 * r.hammerMass * r.fund)})
		for i := range counts {
			if i == 1 && !r.clear {
				continue
			}
			counts[i][0]++
			for j, cap := range capacity {
				if e > cap {
					counts[i][j+1]++
				}
			}
		}
		if r.clear {
			scales = append(scales, []float64{1000 * need, u})
		}
	}
	med := func(x [][]float64) []float64 {
		if len(x) == 0 {
			return nil
		}
		y := make([]float64, len(x[0]))
		for j := range y {
			col := make([]float64, len(x))
			for i := range x {
				col[i] = x[i][j]
			}
			y[j] = kit.Median(col)
		}
		return y
	}
	t.Logf("key %d rank %d n %d rebound/fund/higher/other/contact/modal %% %.4f", lo, rank, len(rows), med(budget))
	t.Logf("mass g hammer/tip, shape, g strike/pulse, share/patch/coherence/decay %.5f", med(geometry))
	t.Logf("target/model mm, mJ, min g, U, speed, width mm %.4f clear min g/U %.4f", med(amplitude), med(scales))
	t.Logf("minimum speeds current/11g/fixed pulse 11g/infinite, lossless energy gain %.4f", med(limits))
	t.Logf("all/clear [n exceeding current/11g/fixed pulse 11g/infinite] %v", counts)
}

func reportEnergyRanks(t *testing.T, lo int, rows []energyRow) {
	for _, rank := range []int{35, 38, 41} {
		var observed, predicted, err, strict []float64
		for _, x := range rows {
			if x.rank != 32 || x.target == 0 {
				continue
			}
			for _, y := range rows {
				if y.key != x.key || y.rank != rank || y.target == 0 {
					continue
				}
				a, b := kit.DB20(y.target/x.target), kit.DB20(y.envelope/x.envelope)
				observed = append(observed, a)
				predicted = append(predicted, b)
				err = append(err, b-a)
				if x.clear && y.clear {
					strict = append(strict, b-a)
				}
			}
		}
		t.Logf("from %d rank 32 to %d n %d dB inferred %.3f predicted %.3f excess %.3f clear n %d excess %.3f", lo, rank, len(err), kit.Median(observed), kit.Median(predicted), kit.Median(err), len(strict), kit.Median(strict))
	}
}

func TestHarpEnergyTrace(t *testing.T) {
	// Exercise the same impulse accounting without private recordings.
	// Compare with the existing modal work audit at the solver's unit speed.
	v, m, q := pilotVoice(29, pilotParameters(make([]float64, 11)), 48)
	v.relax = &relaxTip{.75, .0003}
	v.hammerMass = .25
	law := m.Models["both"]
	law.Exponent = 1.5
	m.Models["both"] = law
	res := m.Tine.Base.Models["both"]
	res.TipLoss = 0
	m.Tine.Base.Models["both"] = res
	s := lowStrike{Key: 29, Rank: 41, Voice: stagedVoice{v: v, m: m, q: q}, Loss: modeLoss{Tine110: .15, Bar: 1}}
	r := traceEnergy(s)
	a := auditContact(s, 4)
	for i, x := range []float64{r.rebound, r.fund, r.overtones, r.remaining, 1 - r.rebound - r.fund - r.overtones - r.remaining - r.contact, r.contact} {
		if !(math.Abs(x-a[5+i]) < 1e-10) {
			t.Fatal(i, x, a[5+i])
		}
	}
	if !(r.coherence > 0 && r.coherence <= 1 && r.decay > 0 && r.decay < 1 && r.pulse.maxEnergy(r.hammerMass, r.launchSpeed) >= a[3]*1e-6*r.fund) {
		t.Fatal(r)
	}
}
