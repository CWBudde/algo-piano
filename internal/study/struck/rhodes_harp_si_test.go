package struck

import (
	"math"
	"os"
	"sort"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Hit a stationary support. For an elastic Hertz contact, integration
// of F=K d^1.5 gives K d_max^2.5 / 2.5 = m v² / 2.
func TestHarpSIImpact(t *testing.T) {
	for _, mass := range []float64{.00275, .011, .022} {
		for _, speed := range []float64{1, 4} {
			const force = 40.
			m := []forkCoordinate{{}}
			tip := impactContact{Shapes: make([][]float64, impactSteps+1), relax: &relaxTip{1, .0001}}
			for i := range tip.Shapes {
				tip.Shapes[i] = []float64{0}
			}
			h := siHammer{mass: mass, v: speed, tip: tip, modalMass: .0005, force: force}
			for i := 0; i < sr && h.hit(m, 0, 1, 1./(32*sr)); i++ {
			}
			d := math.Pow(1.25*mass*speed*speed*math.Pow(impactReference, 1.5)/force, .4)
			if !(math.Abs(h.depth/d-1) < 2e-5 && math.Abs(h.v/speed+1) < 2e-5 && h.episodes == 1) {
				t.Fatal(mass, speed, d, h.depth, h.v, h.episodes)
			}
		}
	}
}

func TestHarpSIImpulse(t *testing.T) {
	// Equal physical impulses projected through the contact Jacobian.
	const dt = 1e-6
	h := siHammer{mass: .011, modalMass: .0006, v: 1, force: 45, x: impactReference - dt/2}
	h.tip = impactContact{Shapes: make([][]float64, impactSteps+1), relax: &relaxTip{1, .0001}}
	for i := range h.tip.Shapes {
		h.tip.Shapes[i] = []float64{.2, -.8}
	}
	m := make([]forkCoordinate, 2)
	h.hit(m, 0, .9, dt)
	for _, j := range []float64{(1 - h.v) * h.mass, m[0].v * h.modalMass / (.2 * .9), m[1].v * h.modalMass / (-.8)} {
		if !(math.Abs(j-45*dt) < 1e-15) {
			t.Fatal(j)
		}
	}
}

// Physical parameters shared by all strikes. Force at 0.5 mm applies
// to the lowest zone. Keep the existing hardness ratios and rank ramp.
type siSetting struct{ mass, speed, force float64 }
type siTarget struct {
	s                lowStrike
	key              coupledKey
	scale, zone, amp float64
	clear            bool
}

func siTargetFor(s lowStrike, fit coupledFit, params tunedParams) siTarget {
	a := fit.observations[s.Key-28][s.Rank].points[0]
	zone, _, _ := registerZones(s.Key)
	return siTarget{s: s, key: fit.keys[s.Key-28], scale: fit.speed, zone: params.Hardness[zone] / params.Hardness[0], amp: a.excursion * rhodesInch, clear: a.clear}
}

// Convert the existing b*v² modal loss to SI exactly once. The drive
// and deflection use SI throughout, with no inherited launch multiplier.
func (a siTarget) system(p siSetting, sub int) (*coupledSystem, *siHammer) {
	s := a.s
	v := s.Voice.v
	modes := coupledModes(s)
	for i := range modes {
		modes[i].energyLoss /= a.scale * a.scale
	}
	sys := newCoupled(a.key, 1, coupledGroup(s.Key), 1/float64(sub*sr), modes, v.primary, true)
	h := &siHammer{mass: p.mass, modalMass: a.key.mass, force: p.force * a.zone,
		v:   p.speed * s.Voice.m.Tine.Base.Orbit.Fork.at(s.Rank).Speed,
		tip: impactContact{Shapes: v.pressure, Law: s.Voice.m.Models["both"], relax: v.relax}}
	sys.hammer = h
	return sys, h
}

type siImpact struct {
	duration, last, depth, force, episodes float64
	rebound, contact, fund, higher, other  float64
	envelope                               float64
}

func (a siTarget) summary(sys *coupledSystem, h *siHammer, launch float64) siImpact {
	r := siImpact{duration: 1000 * h.active, last: 1000 * h.last, depth: 1000 * h.depth, force: h.peak, episodes: float64(h.episodes)}
	r.rebound = .5 * h.mass * h.v * h.v / launch
	r.contact = 1 - r.rebound - h.work/launch
	for i, m := range sys.modes {
		energy := .5 * h.modalMass * (m.v*m.v + (m.omega*m.omega+m.decay*m.decay)*m.q*m.q) / launch
		switch {
		case i == 0:
			r.fund = energy
		case a.s.Voice.v.modes[i].Order > 0:
			r.higher += energy
		default:
			r.other += energy
		}
	}
	r.envelope = mechanicalEnvelope(mountHandoff{state: sys.modes, TimeMS: h.elapsed * 1000}, .55)
	return r
}

func (a siTarget) screen(p siSetting, sub int) siImpact {
	sys, h := a.system(p, sub)
	launch := .5 * h.mass * h.v * h.v
	for sys.hammer != nil && h.elapsed < .05 {
		sys.step()
	}
	if sys.hammer != nil {
		return siImpact{}
	}
	return a.summary(sys, h, launch)
}

type siTrial struct {
	setting siSetting
	rms     float64
	bad     int
}

func siTrain(rows []siTarget, p siSetting) siTrial {
	trial := siTrial{setting: p}
	for _, a := range rows {
		r := a.screen(p, 4)
		if !(r.envelope > 0 && r.contact >= -1e-4 && r.contact < 1 && r.depth < 1000*impactReference*math.Pow(impactLimit/a.s.Voice.m.Models["both"].Width, 2)) {
			trial.bad++
			continue
		}
		d := kit.DB20(r.envelope / a.amp)
		trial.rms += d * d
	}
	trial.rms = math.Sqrt(trial.rms / float64(len(rows)))
	if trial.bad > 0 {
		trial.rms = math.Inf(1)
	}
	return trial
}

func siProfile(t *testing.T, rows []siTarget) []siTrial {
	var all []siSetting
	// Use the published power law only as a force reference at d0.
	ref := 1.5e11 * math.Pow(impactReference, 2.8)
	masses := []float64{.00275, .004125, .0055, .006875, .00825, .009625, .011, .0165, .022}
	for _, mass := range masses {
		for _, v := range []float64{1, 1.5, 2, 2.5, 3, 3.5, 4} {
			for i := -4; i <= 1; i++ {
				all = append(all, siSetting{mass, v, math.Ldexp(ref, i)})
			}
		}
	}
	out := make([]siTrial, len(all))
	kit.Parallel(len(out), 5, func(i int) { out[i] = siTrain(rows, all[i]) })
	sort.SliceStable(out, func(i, j int) bool { return out[i].rms < out[j].rms })
	var best []siTrial
	for _, m := range masses {
		n := 0
		var b siTrial
		for _, x := range out {
			if x.setting.mass != m || x.bad > 0 {
				continue
			}
			if n == 0 {
				b = x
			}
			n++
		}
		t.Logf("mass %.2fg feasible %d best v %.3f F %.3f N RMS %.4f dB", 1000*m, n, b.setting.speed, b.setting.force, b.rms)
		if n > 0 {
			best = append(best, b)
		}
	}
	if len(best) == 0 {
		t.Fatal("no feasible impact")
	}
	// Refine each mass independently. Permit a further octave of
	// compliance, but keep the maximum launch at the reference speed.
	var local []siSetting
	for _, b := range best {
		for i := -2; i <= 2; i++ {
			for j := -2; j <= 2; j++ {
				p := b.setting
				p.speed += float64(i) * .125
				p.force *= math.Exp2(float64(j) / 2)
				if p.speed >= 1 && p.speed <= 4 && p.force <= 2*ref && (i != 0 || j != 0) {
					local = append(local, p)
				}
			}
		}
	}
	trials := make([]siTrial, len(local))
	kit.Parallel(len(local), 5, func(i int) { trials[i] = siTrain(rows, local[i]) })
	for _, x := range trials {
		for i, b := range best {
			if x.setting.mass == b.setting.mass && x.rms < b.rms {
				best[i] = x
			}
		}
	}
	t.Logf("screened %d global and %d local settings", len(all), len(local))
	return best
}

func TestLowHarpSI(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" || os.Getenv("HARP_SI") != "1" {
		t.Skip()
	}
	train, held, read := siPanel(t, root, false)
	profile := siProfile(t, train)
	chosen := siFit(t, train, profile)
	t.Logf("chosen kg m/s N %+v", chosen)
	evaluateSI(t, held, chosen, read)
}

func siCalibration(t *testing.T, root string) ([]lowStrike, coupledFit, func(lowStrike) []float64) {
	var panel []lowStrike
	for _, s := range strikePanel(true) {
		if s.Key < 64 && s.Rank >= 30 {
			panel = append(panel, s)
		}
	}
	panel = harpStrikes(root, panel)
	read := harpReader(t)
	frames := make([][]cycleFrame, len(panel))
	kit.Parallel(len(panel), 5, func(i int) { s := panel[i]; frames[i] = cycleTake(s, read(s)) })
	var raw []cycleFrame
	for _, f := range frames {
		raw = append(raw, f...)
	}
	return panel, calibrateCoupled(t, root, panel, raw), read
}

func siPanel(t *testing.T, root string, openingOnly bool) ([]siTarget, []siTarget, func(lowStrike) []float64) {
	params, _ := circuitParams(root)
	panel, fit, read := siCalibration(t, root)
	var train, held []siTarget
	for _, s := range panel {
		a := siTargetFor(s, fit, params)
		if s.Split == "train" && a.clear && (openingOnly || (s.Key < 52 && fit.observations[s.Key-28][s.Rank].points[8].clear)) {
			train = append(train, a)
		}
		if s.Split == "rank" || s.Split == "both" {
			held = append(held, a)
		}
	}
	if len(train) == 0 || len(held) != 144 {
		t.Fatal(len(train), len(held))
	}
	t.Logf("screening n %d held %d", len(train), len(held))
	return train, held, read
}

// Compare with the original dimensionless contact for as long as it
// remains loaded. Under a pure unit change every velocity and coordinate
// scales by U, the stiffness coefficient by 1/sqrt(U), and patch width
// at a fixed physical indentation by 1/sqrt(U).
func TestHarpSIUnits(t *testing.T) {
	v, m, q := pilotVoice(29, pilotParameters(make([]float64, 11)), 48)
	v.hammerMass = .25
	v.relax = &relaxTip{.9, .0001}
	law := m.Models["both"]
	law.Exponent = 1.5
	m.Models["both"] = law
	s := lowStrike{Key: 29, Rank: 41, Voice: stagedVoice{v: v, m: m, q: q}, Loss: modeLoss{Tine110: .15, Bar: 1, Energy: 256}}
	k := coupledKey{mass: 1 / (v.modes[0].Tip * v.modes[0].Tip), pickup: coupledPickup{offset: .22, gap: .5, shortening: 12, energy: 42e-6, linkage: .00055}, shape: restoringShape{elastic: 12, inertia: 10}}
	f := m.Tine.Base.Orbit.Fork
	for _, scale := range []float64{1, 100} {
		orig := newCoupled(k, scale, 4, 1./(4*sr), coupledModes(s), v.primary, true)
		orig.hammer = &coupledHammer{v: f.at(s.Rank).Speed, hardness: f.Hardness, tip: impactContact{Shapes: v.pressure, Law: law, relax: v.relax, hammerMass: v.hammerMass}}
		target := siTarget{s: s, key: k, scale: scale, zone: 1}
		sys, h := target.system(siSetting{k.mass * v.hammerMass, scale, .25 * 5.5e7 * k.mass * f.Hardness * math.Pow(impactReference, 1.5) / math.Sqrt(scale)}, 4)
		h.tip.Law.Width /= math.Sqrt(scale)
		for step := 0; step < sr/10; step++ {
			a, b := orig.step(), sys.step()
			if !(math.Abs(a-b) < 1e-8) {
				t.Fatal(scale, step, a, b)
			}
			if orig.hammer == nil {
				break
			}
		}
		if orig.hammer != nil || h.episodes != 1 {
			t.Fatal("failed to release")
		}
	}
}

// Compare finalists on actual integrated displacement. Attack uses the
// existing electrical score and has no vote in parameter selection.
func siFit(t *testing.T, train []siTarget, profile []siTrial) siSetting {
	ref := make([]pilotFeatures, len(train))
	analyze := panelAnalyzer()
	for i, a := range train {
		ref[i] = analyze(kit.ReadF32(a.s.path()))
	}
	best := math.Inf(1)
	var chosen siSetting
	for _, candidate := range profile {
		p := candidate.setting
		err, attack := make([]float64, len(train)), make([]float64, len(train))
		kit.Parallel(len(train), 5, func(i int) {
			a := train[i]
			sys, _ := a.system(p, 4)
			out := sys.render(a.s, 4, 3*sr/5)
			err[i] = kit.DB20(out.excursion / a.amp)
			attack[i] = pilotMetric(ref[i], panelAnalyzer()(out.audio)).Attack
		})
		rms := kit.RMS(err)
		t.Logf("profile g %.3f V %.3f F %.4f screen %.4f integrated %.4f bias %.4f attack %.3f", 1000*p.mass, p.speed, p.force, candidate.rms, rms, kit.Median(err), kit.Median(attack))
		if rms < best {
			best, chosen = rms, p
		}
	}
	if !(chosen.mass > 0) {
		t.Fatal("no SI fit")
	}
	return chosen
}

type siCheck struct {
	impact   siImpact
	old, new float64
	clear    bool
}

func evaluateSI(t *testing.T, held []siTarget, p siSetting, read func(lowStrike) []float64) {
	const count = 42 * sr / 10
	checks := make([]siCheck, len(held))
	scores := make([]coupledScore, len(held))
	for _, lo := range []int{28, 40, 52} {
		kit.Parallel(len(held), 5, func(i int) {
			a := held[i]
			s := a.s
			if s.Key < lo || s.Key >= lo+12 {
				return
			}
			r := &scores[i]
			r.key, r.rank = s.Key, s.Rank
			r.obs[0] = measureCoupled(s, read(s))
			old := a.key.strike(s, a.scale, 4, count, true)
			r.obs[1] = measureCoupled(s, old.audio)
			sys, _ := a.system(p, 4)
			out := sys.render(s, 4, count)
			r.obs[2] = measureCoupled(s, out.audio)
			r.heat, r.peak = out.heat, out.peak/nominalTine(s.Key)
			impact := a.screen(p, 4)
			kit.Assert(impact.envelope > 0 && impact.contact >= -1e-4 && impact.contact < 1 && a.amp > 0, "invalid held strike %d/%d", s.Key, s.Rank)
			checks[i] = siCheck{impact, kit.DB20(old.excursion / a.amp), kit.DB20(out.excursion / a.amp), a.clear}
			if s.Key == lo+1 && s.Rank == 41 {
				dense, _ := a.system(p, 8)
				fine := dense.render(s, 8, count)
				b := a.screen(p, 8)
				t.Logf("step check key %d duration change %.6f ms fundamental fraction change %.7f excursion change %.6f dB waveform RMS ratio %.6f", lo+1, b.duration-impact.duration, b.fund-impact.fund, kit.DB20(fine.excursion/out.excursion), kit.RMS(kit.Sub(out.audio, fine.audio))/kit.RMS(fine.audio))
			}
		})
		t.Logf("key %d first = previous coupled, second = SI", lo)
		for _, rank := range []int{0, 41} {
			if rank == 41 && lo != 28 {
				continue
			}
			var group []coupledScore
			var summary []siCheck
			for i, r := range scores {
				if r.key >= lo && r.key < lo+12 && (rank == 0 || r.rank == rank) {
					group = append(group, r)
					summary = append(summary, checks[i])
				}
			}
			reportSI(t, summary)
			reportCoupled(t, lo, rank, group)
		}
	}
}

func reportSI(t *testing.T, rows []siCheck) {
	var errors [2][]float64
	var signed, clear []float64
	var impact [9][]float64
	var closer, multi int
	var minLoss, maxDepth float64
	minLoss = 1
	for _, r := range rows {
		x := r.impact
		for i, v := range []float64{x.duration, x.last, x.depth, x.force, x.rebound * 100, x.contact * 100, x.fund * 100, x.higher * 100, x.other * 100} {
			impact[i] = append(impact[i], v)
		}
		if x.episodes > 1 {
			multi++
		}
		maxDepth = max(maxDepth, x.depth)
		minLoss = min(minLoss, x.contact)
		signed = append(signed, r.new)
		errors[0] = append(errors[0], math.Abs(r.old))
		errors[1] = append(errors[1], math.Abs(r.new))
		if r.clear {
			clear = append(clear, math.Abs(r.new))
		}
		if math.Abs(r.new) < math.Abs(r.old) {
			closer++
		}
	}
	var med [9]float64
	for i, v := range impact {
		med[i] = kit.Median(v)
	}
	t.Logf("n %d SI active/last ms, depth mm, force N, rebound/contact/fund/higher/other %% %.4f multiple contacts %d max depth %.4f mm min loss %.5f", len(rows), med, multi, maxDepth, minLoss)
	t.Logf("excursion abs dB old %.4f SI %.4f signed %.4f wins %d clear %d SI %.4f", kit.Median(errors[0]), kit.Median(errors[1]), kit.Median(signed), closer, len(clear), kit.Median(clear))
}

func TestHarpSIRelease(t *testing.T) {
	h := siHammer{mass: .011, modalMass: .0005, v: 1, force: 30}
	h.tip = impactContact{Shapes: make([][]float64, impactSteps+1), relax: &relaxTip{.9, .0001}}
	for i := range h.tip.Shapes {
		h.tip.Shapes[i] = []float64{1}
	}
	m := make([]forkCoordinate, 1)
	const dt = 1e-5
	if !h.hit(m, 0, 1, dt) || !h.loaded {
		t.Fatal("missing initial loading")
	}
	v := h.v
	if !h.hit(m, .001, 1, dt) || h.loaded || h.v != v {
		t.Fatal("pull or premature escape")
	}
	if !h.hit(m, 0, 1, dt) || h.episodes != 2 {
		t.Fatal("missing second contact")
	}
	h.x, h.v = -.001, -1
	if h.hit(m, 0, 1, dt) {
		t.Fatal("failed to escape")
	}
}

func TestHarpSIEnergy(t *testing.T) {
	// Account for energy at escape on the real modal basis with a
	// conservative tip and no field or damping. Check the entire contact.
	for _, k := range []int{29, 45, 56} {
		v, m, q := pilotVoice(k, pilotParameters(make([]float64, 11)), 48)
		v.relax = &relaxTip{1, .0001}
		s := lowStrike{Key: k, Rank: 41, Voice: stagedVoice{v: v, m: m, q: q}}
		a := siTarget{s: s, key: coupledKey{mass: 1 / (v.modes[0].Tip * v.modes[0].Tip), pickup: coupledPickup{offset: .22, gap: .5}}, scale: 1, zone: 1}
		for _, p := range []siSetting{{.0055, 3, 5.36}, {.011, 2, 85.74}} {
			r := a.screen(p, 16)
			if err := math.Abs(r.rebound + r.fund + r.higher + r.other - 1); !(r.duration > 0 && err < .0001 && math.Abs(r.contact) < .0001) {
				t.Fatal(k, p, err, r)
			}
		}
	}
}
