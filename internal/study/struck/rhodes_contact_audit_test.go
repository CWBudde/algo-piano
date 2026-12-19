package struck

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestContactRigid(t *testing.T) {
	// A rigid plane with zero contact participation leaves a one-body
	// nonlinear spring. Integrate dx/v from zero to peak using beta.
	for _, n := range []float64{1.25, 1.5, 1.6, 2} {
		const mass = .25
		const speed = .7
		k := mass * 5.5e7 * math.Pow(impactReference, 1.5-n)
		peak := math.Pow((n+1)*mass*speed*speed/(2*k), 1/(n+1))
		a := 1 / (n + 1)
		duration := 2 * peak / speed * a * math.Gamma(a) * math.Gamma(.5) / math.Gamma(a+.5)
		h := mountHandoff{}
		tip := impactContact{handoff: &h, Law: impactLaw{Stiffness: 1, Exponent: n}, audit: &contactAudit{sub: 16}}
		mode := forkCoordinate{omega: 440, free: forkTransition(440, 0, 1./(16*sr))}
		advanceImpact([]forkCoordinate{mode}, []float64{1}, nil, nil, speed, 1, resonatorParams{}, nil, 0, &tip)
		if math.Abs(h.Hammer-1) > 1e-5 || math.Abs(tip.Compression/peak-1) > 1e-5 || math.Abs(tip.DurationMS*.001-duration) > 2./(16*sr) {
			t.Fatal(n, tip.DurationMS, duration, tip.Compression, peak, h.Hammer)
		}
	}
}

// Reconstruct all modes by summing the damped impulse responses at
// separation. This uses the sampled force history without propagating
// the production oscillator recurrence.
func auditContact(s lowStrike, sub int) []float64 {
	v := s.Voice
	f := v.m.Tine.Base.Orbit.Fork
	speed := f.at(s.Rank).Speed
	loss := v.m.Tine.Base.Models["both"].TipLoss
	ref := 1 / math.Pow(v.v.modes[0].Tip, 2)
	mass := v.v.hammerMass
	if mass == 0 {
		mass = .25
	}
	launch := .5 * mass * speed * speed
	dt := 1 / float64(sub*sr)
	var loading, returning, work, peak, drag, impulse, active float64
	var kicks []float64
	obs := func(coords []forkCoordinate, depth, closing, j float64) {
		if j > 0 {
			active += dt
		}
		peak = max(peak, j/dt)
		impulse += j
		if closing >= 0 {
			loading += j * closing
		} else {
			returning -= j * closing
		}
		if j > 0 {
			drag += j * loss * closing * closing / (1 + loss*closing)
		}
		for _, m := range coords {
			dv := j * m.shape
			work += dv * (m.v + .5*dv)
			kicks = append(kicks, dv)
		}
	}
	v.v.audit = &contactAudit{sub: sub, observe: obs}
	var tr mountTrace
	_, stats := v.v.renderLoss(v.m, s.Rank, 0, v.q, &tr, &s.Loss)
	h := tr.Handoff
	n := len(kicks) / len(h.state)
	kit.Assert(h.TimeMS < 100 && math.Abs(h.TimeMS-1000*dt*float64(n)) < 1e-8, "truncated impact")
	kit.Assert(math.Abs(active*1000-stats.DurationMS) < 1e-8, "force duration mismatch")
	rebound := speed - impulse/mass
	kit.Assert(math.Abs(math.Pow(rebound/speed, 2)-h.Hammer) < 1e-10, "hammer momentum mismatch")
	var higher, other, err float64
	for i, m := range h.state {
		var q, vel float64
		for k := range n {
			t := float64(n-k) * dt
			j := kicks[k*len(h.state)+i] * math.Exp(-t*m.decay)
			a, b := math.Sincos(t * m.omega)
			q += j * a / m.omega
			vel += j * (b - m.decay*a/m.omega)
		}
		err = max(err, math.Hypot((q-m.q)*m.omega, vel-m.v)/speed)
		if i > 0 {
			if v.v.modes[i].Order > 0 {
				higher += h.Modes[i]
			} else {
				other += h.Modes[i]
			}
		}
	}
	kit.Assert(err < 1e-9, "modal impulse reconstruction failed")
	modal := kit.Sum(h.Modes)
	freeLoss := work/launch - modal
	contactLoss := 1 - h.Hammer - work/launch
	kit.Assert(freeLoss > -1e-10, "negative modal damping")
	return []float64{stats.DurationMS, stats.Compression * 1e6, peak * ref, launch * ref * 1e6, rebound / speed, h.Hammer, h.Modes[0], higher, other, freeLoss, contactLoss, drag / launch, contactLoss - drag/launch, loading / launch, returning / launch, err}
}

func TestLowContactAudit(t *testing.T) {
	parent := os.Getenv("LOW_ROOT")
	if parent == "" {
		t.Skip()
	}
	panel, p, mass := contactPanel(parent)
	best := contactBest(parent)
	rows := [][]string{strings.Fields("key rank split method duration_ms depth_um peak_N launch_uJ rebound_ratio hammer fundamental higher_tine other modal_loss contact_loss drag residual loading unloading state_error dt_ms_delta fundamental_delta higher_delta contact_delta fine_residual")}
	for _, name := range contactCases {
		prepare := contactPrepare(name, p, mass, best)
		batch := make([][]string, len(panel))
		kit.Parallel(len(panel), 6, func(i int) {
			s := prepare(panel[i])
			a, b := auditContact(s, 4), auditContact(s, 16)
			for _, j := range []int{0, 6, 7, 10} {
				a = append(a, math.Abs(a[j]-b[j]))
			}
			a = append(a, b[12])
			kit.Assert(kit.Finite(a), "nonfinite contact")
			r := phaseRow(s.Key, s.Rank, s.Split, a...)
			batch[i] = append(append(r[:3:3], name), r[3:]...)
		})
		rows = append(rows, batch...)
		t.Log(name)
	}
	writeGapCSV(filepath.Join(parent, "contact-audit.csv"), rows)
}

// Lossless contact should return all elastic work. Hold the projection
// fixed at the center as a numerical control for the moving patch.
func TestLowContactWork(t *testing.T) {
	parent := os.Getenv("LOW_ROOT")
	if parent == "" {
		t.Skip()
	}
	panel, p, mass := contactPanel(parent)
	best := contactBest(parent)
	best.loss = 0
	errors := make([]float64, len(panel))
	kit.Parallel(len(panel), 6, func(i int) {
		s := best.trial(panel[i], p, mass).apply(panel[i])
		m := s.Voice.m.Models["both"]
		m.Width = 0
		s.Voice.m.Models["both"] = m
		errors[i] = math.Abs(auditContact(s, 16)[10])
	})
	var worst float64
	for _, e := range errors {
		worst = max(e, worst)
	}
	t.Logf("fixed projection 16x max %.9g median %.9g", worst, kit.Median(errors))
	if !(worst < 1e-5) {
		t.Fatal("unexplained elastic work")
	}
}
