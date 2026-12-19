package struck

import (
	"math"
	"math/cmplx"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestHarpSupportPole(t *testing.T) {
	// Two modes coupled by the translational restraint. Compare the
	// condensed solution with the roots of the full 2x2 determinant.
	for _, eta := range []float64{0, .001, .1, 1} {
		modes := []supportMode{{1, .1, 0}, {2, math.Sqrt(.99), 0}}
		z := complex(0, eta)
		trace := 5 + (0.01+4*.99)*z
		want := cmplx.Sqrt((trace - cmplx.Sqrt(trace*trace-16*(1+z))) / 2)
		got := supportPole(modes, 0, eta, 0)
		if !(cmplx.Abs(got-want) < 1e-11) {
			t.Fatal(eta, got, want)
		}
	}
}

func TestHarpSupportRotatedBasis(t *testing.T) {
	// Orthogonal rotation of two equally lossy coordinates must
	// leave the complex frequency unchanged, including cross terms.
	for _, phi := range []float64{0, .3, 1.1} {
		s, c := math.Sincos(phi)
		modes := []supportMode{{1, .1 * c, .1 * s}, {2, math.Sqrt(.99) * c, math.Sqrt(.99) * s}, {3, -s, c}}
		want := supportPole([]supportMode{{1, .1, 0}, {2, math.Sqrt(.99), 0}}, 0, .7, 0)
		got := supportPole(modes, 0, .7, .7)
		if !(cmplx.Abs(got-want) < 1e-11) {
			t.Fatal(phi, got, want)
		}
	}
}

func TestHarpSupportAir(t *testing.T) {
	for _, re := range []float64{5, 12, 75, 220} {
		a, b := cylinderLoss(re, 64), cylinderLoss(re, 256)
		if !(a > 0 && math.Abs(a/b-1) < 1e-7) {
			t.Fatal(re, a, b)
		}
	}
	// Leading two terms of the large Re expansion of the Bessel ratio.
	const re = 200
	want := math.Sqrt(8.0/re) + 2./re
	if v := cylinderLoss(re, 256); !(math.Abs(v/want-1) < .001) {
		t.Fatal(v, want)
	}
}

func TestHarpSupportBounds(t *testing.T) {
	for _, r := range []float64{.1, 1, 2, 20} {
		for _, x := range []float64{1e-8, .1, 1, 10, 1e8} {
			loss := func(a float64) float64 { return a / (1 + a*a) }
			if !compatibleRelaxation(1, loss(x), r, loss(x*r)) {
				t.Fatal(x, r)
			}
		}
	}
	if compatibleRelaxation(1, 1, 2, .4) || compatibleRelaxation(1, 1, 2, 2.1) {
		t.Fatal("outside passive relaxation bounds")
	}
}

// The last two coordinates are signed square roots of elastic fractions.
type supportMode struct{ w, u, r float64 }

// Condense every other elastic mode onto the translation and rotation
// coordinates. With exp(i*z*t), positive Im(z) gives decay. The frozen
// loss factors are local complex stiffnesses, not a time-domain filter.
func supportPole(modes []supportMode, target int, translation, rotation float64) complex128 {
	m := modes[target]
	z := complex(m.w, 0)
	du, dr := complex(0, translation), complex(0, rotation)
	for range 80 {
		var uu, ur, rr complex128
		for i, b := range modes {
			if i == target {
				continue
			}
			v := z / complex(b.w, 0)
			f := 1 / (1 - v*v)
			uu += complex(b.u*b.u, 0) * f
			ur += complex(b.u*b.r, 0) * f
			rr += complex(b.r*b.r, 0) * f
		}
		// v' (I + D C)^-1 D v
		a, b := 1+du*uu, 1+dr*rr
		det := a*b - du*dr*ur*ur
		corr := (du*b*complex(m.u*m.u, 0) + dr*a*complex(m.r*m.r, 0) - 2*du*dr*ur*complex(m.u*m.r, 0)) / det
		next := complex(m.w, 0) * cmplx.Sqrt(1+corr)
		if cmplx.Abs(next-z) < m.w*1e-14 {
			return next
		}
		z = next
	}
	panic("support pole failed to converge")
}

// Imaginary part of Sader's circular-cylinder hydrodynamic function.
// K_n(z) = integral exp(-z cosh t) cosh(nt) dt. Factor out exp(-z)
// from both integrals. The omitted tail at t=5 is negligible for Re>=5.
func cylinderLoss(re float64, n int) float64 {
	z := cmplx.Sqrt(complex(0, -re))
	var k0, k1 complex128
	for i := range n {
		c := math.Cosh((float64(i) + .5) * 5 / float64(n))
		v := cmplx.Exp(z * complex(1-c, 0))
		k0 += v
		k1 += v * complex(c, 0)
	}
	return imag(4 * k1 / (z * k0))
}

// A positive sum of Maxwell loss stiffnesses at two frequencies obeys
// the same ratio bounds as each term x/(1+x²). Normalize both by the
// same reference stiffness, not separate dynamic storage moduli.
func compatibleRelaxation(f1, y1, f2, y2 float64) bool {
	r := math.Max(f2/f1, f1/f2) * (1 + 1e-12)
	return y1 >= 0 && y2 >= 0 && y1 <= r*y2 && y2 <= r*y1
}

// Crossflow damping of the bare tine in still air, evaluated in the
// small-motion limit. The mass-normalized mode already includes the
// spring and bar. Exclude flow around those parts.
func tineAir(a forkAssembly, m assemblyMode, w float64) float64 {
	const rho, mu = 1.20, 1.81e-5
	const n = 192
	var sum float64
	for j := range n {
		x := (float64(j) + .5) / n
		_, mass := a.TineSection(x)
		area := mass / rhodesDensity
		re := rho * w * area / (math.Pi * mu)
		q := m.at(x)
		sum += rho * area * w * cylinderLoss(re, 64) * q * q
	}
	return .5 * sum * a.Tine.Length / n
}

// All quantities are amplitude decay rates in 1/s except w (rad/s)
// and stiffness (N/m). unit is the loss rate at unit loss stiffness
// relative to the installed reference, common to both restraints.
type supportAudit struct {
	w, stiffness, unit, air, tine, bar, translation, rotation, coupled float64
}

func (s supportAudit) mount() float64 { return s.translation + s.rotation }

func supportBasis(a forkAssembly, fund geometryMode, n int) ([]supportMode, int) {
	all := a.modes(n, .5)
	modes := make([]supportMode, len(all))
	var su, sr, cross float64
	target := -1
	for i, m := range all {
		om := turn * m.Hz
		u := math.Sqrt(a.Translation) * (m.Root + a.SupportOffset*m.Slope) / om
		r := math.Sqrt(a.Rotation) * m.Slope / om
		su += u * u
		sr += r * r
		cross += u * r
		modes[i] = supportMode{om, u, r}
		if math.Abs(m.Hz/fund.Hz-1) < 1e-9 {
			target = i
		}
	}
	kit.Assert(target >= 0 && math.Abs(su-1)+math.Abs(sr-1)+math.Abs(cross) < 1e-8, "incomplete support basis")
	m := modes[target]
	s := fund.strain
	kit.Assert(math.Abs(m.u*m.u-s.Translation)+math.Abs(m.r*m.r-s.Rotation) < 1e-10, "wrong support projection")
	return modes, target
}

func supportAt(a forkAssembly, fund geometryMode, n int, w float64, law modeLoss) supportAudit {
	modes, target := supportBasis(a, fund, n)
	pole := supportPole(modes, target, law.Translation, law.Rotation)
	m := modes[target]
	s := fund.strain
	// Choose dt so that the linear terms in dB equal their rates in 1/s.
	parts := dissipationDB(law, s, w, 0, math.Ln10/20)
	return supportAudit{
		w: w, stiffness: a.Translation, unit: .5 * w * (m.u*m.u + m.r*m.r),
		air: tineAir(a, fund.assemblyMode, w), tine: parts.tine, bar: parts.bar,
		translation: parts.translation, rotation: parts.rotation, coupled: imag(pole) * w / m.w,
	}
}

func auditSupports(t *testing.T, root string) map[int]supportAudit {
	p, law := circuitParams(root)
	const count = 36
	var studies [count][2]supportAudit
	kit.Parallel(count, 4, func(i int) {
		k := 28 + i
		v, _, _, pos := p.voice(k, 48)
		_, a := p.tuneFrame(k)
		a.SpringPosition = pos
		w := turn * kit.PitchHz(k)
		studies[i][0] = supportAt(a, v.modes[0], 48, w, law)
		// Freeze the tuning weight location even on the refined mesh.
		fine := geometryFund(pilotModes(a, 96, p.Strike))
		studies[i][1] = supportAt(a, fine, 96, w, law)
	})
	out := map[int]supportAudit{}
	for i, row := range studies {
		s, b := row[0], row[1]
		out[i+28] = s
		t.Logf("mesh %d rates [tine bar air unit trans rot coupled fineTrans fineRot fineCoupled] %.7f", i+28, []float64{s.tine, s.bar, s.air, s.unit, s.translation, s.rotation, s.coupled, b.translation, b.rotation, b.coupled})
	}
	return out
}

func reportSupport(t *testing.T, supports map[int]supportAudit, rows []calibrationRow) {
	index := map[[3]int]calibrationRow{}
	for _, r := range rows {
		if r.split == "rank" || r.split == "both" {
			index[[3]int{r.key, r.rank, r.tick}] = r
		}
	}
	for _, end := range []int{33, 69} {
		dt := float64(end-1) * clockHop
		factor := dt * 20 / math.Ln10
		eta := map[int]float64{}
		clear := map[int]bool{}
		var bassMissing []float64
		for lo := 28; lo <= 52; lo += 12 {
			var columns [12][]float64
			var neg, over, clearN, insufficient, afterAir int
			baseline := kit.Median(bassMissing)
			for k := lo; k < lo+12; k++ {
				a, b := index[[3]int{k, 32, 1}], index[[3]int{k, 32, end}]
				c, d := index[[3]int{k, 41, 1}], index[[3]int{k, 41, end}]
				db, ok := linearContrast(a.inferred, b.inferred, c.inferred, d.inferred)
				if !ok {
					continue
				}
				s := supports[k]
				clear[k] = a.clear && b.clear && c.clear && d.clear
				if clear[k] {
					clearN++
				}
				bare := s.tine + s.bar
				needed := db/factor - bare
				eta[k] = needed / s.unit
				mobility := 2 * s.w * eta[k] / s.stiffness
				if eta[k] < 0 {
					neg++
				}
				if eta[k] > .5 {
					over++
				}
				err := db - factor*(bare+s.mount())
				coupledErr := db - factor*(bare+s.coupled)
				if lo == 28 {
					bassMissing = append(bassMissing, err/factor)
					if err > s.air*factor {
						afterAir++
					}
				} else if needed < baseline {
					insufficient++
				}
				vals := []float64{db, bare * factor, s.mount() * factor, s.coupled * factor, s.air * factor, err, coupledErr, eta[k], mobility, math.Abs(err), math.Abs(coupledErr), err - s.air*factor}
				if !kit.Finite(vals) {
					t.Fatal(k, vals)
				}
				t.Logf("budget %d clear %t %.6f", k, clear[k], vals)
				for i, v := range vals {
					columns[i] = append(columns[i], v)
				}
			}
			if len(columns[0]) == 0 || lo == 28 && len(bassMissing) != 12 {
				t.Fatal("missing support comparisons", lo, end)
			}
			if lo == 28 {
				t.Logf("bass missing %.6f/s above air %d/%d", kit.Median(bassMissing), afterAir, len(bassMissing))
			} else {
				t.Logf("MIDI %d insufficient room for bass rate at zero mount loss %d/%d", lo, insufficient, len(columns[0]))
			}
			var median [12]float64
			for i, x := range columns {
				median[i] = kit.Median(x)
			}
			t.Logf("support %.2fs %d n %d clear %d negative %d above half %d [observed bare mount coupled air missing coupledMissing eta mobility absMissing absCoupledMissing missingMinusAir] %.6f", .55+dt, lo, len(columns[0]), clearN, neg, over, median)
		}
		// Matched pitch classes avoid treating every upper/lower
		// combination as an independent observation.
		for _, octaves := range []int{1, 2} {
			var pairs, failed, clearPairs, clearFailed int
			for k := 28; k < 40; k++ {
				j := k + 12*octaves
				y1, ok1 := eta[k]
				y2, ok2 := eta[j]
				if !ok1 || !ok2 {
					continue
				}
				pairs++
				fail := !compatibleRelaxation(supports[k].w, y1, supports[j].w, y2)
				if fail {
					failed++
				}
				if clear[k] && clear[j] {
					clearPairs++
					if fail {
						clearFailed++
					}
				}
			}
			t.Logf("relaxation %d octaves incompatible %d/%d clear %d/%d", octaves, failed, pairs, clearFailed, clearPairs)
		}
	}
}
