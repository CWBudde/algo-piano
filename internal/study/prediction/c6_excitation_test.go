package main

import (
	"fmt"
	"math"
	"math/cmplx"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/globalfit"
	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/coupling"
)

type excitationPanel struct {
	x     feltSetting
	id    int
	mass  float64
	wires []coupling.Wire
	bench feltBench
}

type excitation struct {
	samples                     int
	peak, impulse, work, spread float64
	dc, first, second, ideal    float64
}

func (p *excitationPanel) strike(x feltSetting, speed float64) (excitation, [][]float64) {
	f := p.bench.mech.Forces(x.K, x.S, speed, launchG, letOff)
	kit.Assert(inverseReversal(f, x.K.Mass, speed), "invalid excursion")
	a := excitation{samples: len(f[0]), work: p.bench.mech.InputWork(f)}
	var moment, square float64
	for _, wire := range f {
		impulse := kit.Sum(wire) / 48000
		a.dc += impulse * impulse
	}
	for j := range f[0] {
		v := f[0][j] + f[1][j] + f[2][j]
		a.peak = max(a.peak, v)
		a.impulse += v / 48000
		moment += v / 48000 * float64(j)
		square += v / 48000 * float64(j*j)
	}
	centre := moment / a.impulse
	a.spread = math.Sqrt(square/a.impulse-centre*centre) / 48
	var e1, e2 float64
	a.first, e1 = partialDrive(p.wires, f, 0, a.samples, p.mass)
	a.second, e2 = partialDrive(p.wires, f, 1, a.samples, p.mass)
	a.ideal = kit.DB10(e2 / e1)
	return a, f
}

// Evaluate the fitted instruments with their actual controllers, including
// regulated flight below 32. Both acoustic ratios use the original masks.
// No recording is synthesized or interpolated between the three anchors.
func (p *excitationPanel) sweep() string {
	var out strings.Builder
	k := p.x.K
	for v := 1; v <= 127; v++ {
		speed := combinedSpeed(k, float64(v), letOff)
		a, f := p.strike(p.x, speed)
		frames := globalfit.FrameSpectra(p.bench.full.render(f, 48000))
		var attack, late float64
		for i, r := range frames {
			db := kit.DB10(partialBand(k, 1, r) / partialBand(k, 0, r))
			if i == 0 {
				attack = db
			}
			if i >= 5 {
				late += db / 17
			}
		}
		fmt.Fprintf(&out, "%d,%d,%d,%g,%d,%g,%g,%g,%g,%g,%g,%g,%g,%g,%g\n", k.Held, p.id, v, speed, a.samples, a.peak, a.impulse, a.work, a.spread, a.dc, a.first, a.second, a.ideal, attack, late)
	}
	return out.String()
}

// Diagnose the difference between the two fitted force spectra at
// MIDI 80 and 127. Switch only whole physical inputs to the collision,
// always re-solving the simultaneous loaded contact. The panel bit
// selects the complete coupled system including the force patch.
// No parameter search, acoustic output or model export for these tests.
func excitationContrast(from, to *excitationPanel, mask int) string {
	p := from
	if mask&1 != 0 {
		p = to
	}
	x := from.x
	k := p.x.K
	choose := func(bit int) feltSetting {
		if mask&bit != 0 {
			return to.x
		}
		return from.x
	}
	k.Mass = choose(2).K.Mass
	k.Stiffness = choose(4).K.Stiffness
	k.HalfSteps = choose(4).K.HalfSteps
	x.S.Depth, x.S.Rounded = choose(8).S.Depth, choose(8).S.Rounded
	rate := choose(16)
	k.RateLoss = rate.K.RateLoss
	x.S.RateSpeed, x.S.Gradient, x.S.Relax = rate.S.RateSpeed, rate.S.Gradient, rate.S.Relax
	k.GapLeft, k.GapRight = choose(32).K.GapLeft, choose(32).K.GapRight
	x.S.Face = choose(64).S.Face
	x.K = k
	var out strings.Builder
	for _, v := range []int{80, 127} {
		speed := oldSpeed(choose(128).K, v)
		a, _ := p.strike(x, speed)
		fmt.Fprintf(&out, "%d,%d,%g,%d,%g,%g,%g,%g,%g,%g,%g\n", mask, v, speed, a.samples, a.spread, a.work, a.dc, a.first, a.second, a.ideal, a.impulse)
	}
	return out.String()
}

// Split the *same* collision in time at the fraction of total impulse
// specified by q. Split one sample proportionally at the boundary.
// Accumulate power per wire, so the cross term here is exclusively
// between times on one wire, never between two different wires.
func pulseParts(f [][]float64, w []coupling.Wire, n int, q float64) (early, late, cross float64) {
	var left float64
	for _, u := range f {
		left += kit.Sum(u) * q
	}
	var a, b [3]complex128
	for i := range f[0] {
		var sum float64
		for _, wire := range f {
			sum += wire[i]
		}
		if sum == 0 {
			continue
		}
		part := kit.Clip(left/sum, 0, 1)
		left -= sum
		for j, u := range f {
			z := cmplx.Rect(u[i]/48000, -2*math.Pi*w[j].Partials[n].Hz*float64(i)/48000)
			a[j] += z * complex(part, 0)
			b[j] += z * complex(1-part, 0)
		}
	}
	for j, z := range a {
		early += real(z * cmplx.Conj(z))
		late += real(b[j] * cmplx.Conj(b[j]))
		cross += 2 * real(z*cmplx.Conj(b[j]))
	}
	return
}

func (p *excitationPanel) check(panel speedPanel, n int, loss coupling.WireLoss) string {
	var out strings.Builder
	k := p.x.K
	for _, v := range []int{32, 64, 65, 80, 127} {
		speed := oldSpeed(k, v)
		a, f := p.strike(p.x, speed)
		h, r, audit, tr := loss.TraceImpact(p.x.S, panel.keys, n, speed, launchG, letOff, panel.b.Modes, panel.shape, 120, panel.mass)
		kit.Assert(audit.MaxResidual < 1e-10 && tr.MaxResidual < 1e-14 && audit.FeltStored == 0 && math.Abs(a.work/audit.Work-1) < 1e-9, "direct energy")
		for j, wire := range tr.Force {
			for i, z := range wire {
				if i >= a.samples {
					kit.Assert(z == 0, "late recontact")
					continue
				}
				kit.Assert(math.Abs(z-f[j][i]) < 1e-9, "direct force")
			}
		}
		bank := panel.banks[n]
		bank.Impact.apply(k, v, h, r)
		y := bank.mix(k, r, h)
		diff := kit.Norm(kit.Sub(p.bench.full.render(f, 48000), y)) / kit.Norm(y)
		kit.Assert(diff < 1e-8, "direct waveform")
		for band := range 2 {
			for _, percent := range []int{40, 50, 60} {
				e, l, c := pulseParts(tr.Force, p.wires, band, float64(percent)/100)
				fmt.Fprintf(&out, "%d,%d,%d,%d,%g,%g,%g,%g,%g,%g\n", k.Held, v, band+1, percent, e, l, c, tr.Steps[a.samples-1][band].Energy, audit.MaxResidual, diff)
			}
		}
	}
	return out.String()
}

func TestC6Excitation(t *testing.T) {
	dir, s, x, idx := unisonReference(t)
	rows, _ := dualHistory(dir, x, idx)
	var panels [3]excitationPanel
	var results, checks [3]string
	kit.Parallel(3, 3, func(l int) {
		id := jointParents(rows, grandGrid[l])[0]
		z := rows[id].Point
		p, n := feltPanel(s, s.Keys[idx[l]], z.X)
		panels[l] = excitationPanel{z.X, id + 3, p.mass[n], coupling.Wires(z.X.K, p.shape[n]), p.prepareLoss(n, z.Loss)}
		results[l] = panels[l].sweep()
		checks[l] = panels[l].check(p, n, z.Loss)
	})
	for j := range panels {
		defer panels[j].bench.close()
	}
	feltWrite(dir, "pulse", "Held,Velocity,Partial,Percent,Early,Late,Cross,Energy,Residual,Error", checks[:])
	feltWrite(dir, "sweep", "Held,Id,Velocity,Speed,Samples,Peak,Impulse,Work,SpreadMS,DC,H1,H2,IdealDB,FirstDB,LateDB", results[:])
	var probes []string
	for mask := range 256 {
		probes = append(probes, excitationContrast(&panels[2], &panels[1], mask))
	}
	feltWrite(dir, "probes", "Mask,Velocity,Speed,Samples,SpreadMS,Work,DC,H1,H2,IdealDB,Impulse", probes)
}

// Separate wires add in power even when their force transforms
// have opposite phase. Two times on one wire can cancel exactly.
func TestExcitationSplit(t *testing.T) {
	w := []coupling.Wire{{Partials: []coupling.Partial{{Hz: 12000}}}, {Partials: []coupling.Partial{{Hz: 12000}}}}
	for _, tc := range []struct {
		f     [][]float64
		cross float64
	}{
		{[][]float64{{48000, 0, 48000}, {0, 0, 0}}, -2},
		{[][]float64{{48000, 0, 0}, {0, 0, 48000}}, 0},
		{[][]float64{{96000}, {0}}, 2},
	} {
		a, b, c := pulseParts(tc.f, w, 0, .5)
		if a != 1 || b != 1 || math.Abs(c-tc.cross) > 1e-12 {
			t.Fatal("pulse partition", a, b, c)
		}
	}
}
