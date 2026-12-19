package struck

import (
	"math"
	"math/cmplx"
	"os"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"gonum.org/v1/gonum/mat"
)

func TestHarpBarScrews(t *testing.T) {
	modes := []supportMode{{1, .1, 0}, {2, math.Sqrt(.99), 0}, {3, 0, 1}}
	for _, eta := range []float64{0, .4, 1} {
		got := supportPole(barScrews(modes), 0, eta, eta)
		if cmplx.Abs(got-supportPole(modes, 0, eta, eta)) > 1e-12 {
			t.Fatal(eta, got)
		}
	}
}

func TestHarpBarPole(t *testing.T) {
	// Rotate both support coordinates into the lateral plane. The
	// restraints are isotropic, so even unequal u/r losses must give
	// the same pole. The vertical projection scales with the cosine.
	ref := []supportMode{{1, .1, .2}, {2, .8, .15}, {3, -.05, .7}}
	law := modeLoss{Translation: .8, Rotation: .3}
	want := supportPole(ref, 0, law.Translation, law.Rotation)
	var center, slope complex128
	for _, phi := range []float64{0, .4, 1.3} {
		s, c := math.Sincos(phi)
		var modes []barMode
		for _, b := range ref {
			modes = append(modes, barMode{b.w, [4]float64{c * b.u, c * b.r, s * b.u, s * b.r}})
		}
		got, u, r := barPole(modes, 0, law)
		if phi == 0 {
			center, slope = u, r
		}
		if !(cmplx.Abs(got-want)+cmplx.Abs(u-complex(c, 0)*center)+cmplx.Abs(r-complex(c, 0)*slope) < 1e-12) {
			t.Fatal(phi, got, want, u, r)
		}
	}
}

func TestHarpBarProjection(t *testing.T) {
	// Both sides of the slot boundary and the lowest offset bar.
	for _, k := range []int{28, 52, 53, 63} {
		a := pilotAssembly(k, pilotParams{Mount: 400000, SpringLocation: .88, SpringGrams: .18})
		const n = 24
		m := geometryFund(pilotModes(a, n, .3))
		basis, target := supportBasis(a, m, n)
		law := modeLoss{Translation: 1, Rotation: .39}
		want := supportPole(basis, target, law.Translation, law.Rotation)
		ref := barStudy(a, k, n, false, 0, law)
		if !(math.Abs(ref.strain.Tine-m.strain.Tine)+math.Abs(ref.strain.Bar-m.strain.Bar) < 1e-9) {
			t.Fatal("wrong energy shares", k, ref.strain, m.strain)
		}
		if !(cmplx.Abs(ref.pole-want) < 1e-8 && ref.lateral < 1e-12 && ref.roll < 1e-12) {
			t.Fatal(k, ref, want)
		}
		both := barStudy(a, k, n, true, 0, law)
		if !(both.lateral > 0 && both.lateral < .5 && both.roll < 1e-12 && imag(both.pole) > 0) {
			t.Fatal(k, both)
		}
		if k == 28 {
			plus := barStudy(a, k, n, true, 1, law)
			minus := barStudy(a, k, n, true, -1, law)
			if !(plus.roll > 0 && cmplx.Abs(plus.pole-minus.pole) < 1e-8) {
				t.Fatal(plus, minus)
			}
		}
	}
}

// Two independent restraints at the ends of the assumed one-inch span.
// The orthogonal change of basis preserves the total elastic energy.
func barScrews(modes []supportMode) []supportMode {
	out := make([]supportMode, len(modes))
	for i, m := range modes {
		out[i] = supportMode{m.w, (m.u - m.r) / math.Sqrt2, (m.u + m.r) / math.Sqrt2}
	}
	return out
}

type barMode struct {
	w float64
	v [4]float64 // vertical displacement and slope, lateral displacement and slope
}

// Four-coordinate version of supportPole. Eliminate the other modes,
// then solve (I + C i eta) x = v at the mounts. Return the pole
// and the vertical support coordinates for unit target amplitude.
func barPole(modes []barMode, target int, law modeLoss) (complex128, complex128, complex128) {
	m := modes[target]
	z := complex(m.w, 0)
	eta := [4]float64{law.Translation, law.Rotation, law.Translation, law.Rotation}
	for range 100 {
		var a [4][5]complex128
		for i, b := range modes {
			if i == target {
				continue
			}
			f := z / complex(b.w, 0)
			g := 1 / (1 - f*f)
			for j, u := range b.v {
				for k, v := range b.v {
					a[j][k] += complex(u*v, 0) * g
				}
			}
		}
		for j := range 4 {
			for k, h := range eta {
				a[j][k] *= complex(0, h)
			}
			a[j][j]++
			a[j][4] = complex(m.v[j], 0)
		}
		for j := range 4 {
			for i := j + 1; i < 4; i++ {
				if cmplx.Abs(a[i][j]) > cmplx.Abs(a[j][j]) {
					a[j], a[i] = a[i], a[j]
				}
			}
			pivot := a[j][j]
			for k := j; k <= 4; k++ {
				a[j][k] /= pivot
			}
			for i := range 4 {
				if i == j {
					continue
				}
				f := a[i][j]
				for k := j; k <= 4; k++ {
					a[i][k] -= f * a[j][k]
				}
			}
		}
		var corr complex128
		for j, u := range m.v {
			corr += complex(0, eta[j]*u) * a[j][4]
		}
		next := complex(m.w, 0) * cmplx.Sqrt(1+corr)
		if cmplx.Abs(next-z) < m.w*1e-14 {
			return next, a[0][4], a[1][4]
		}
		z = next
	}
	panic("bar pole did not converge")
}

type barSectionData struct{ weak, strong, theta, gj, polar float64 }

// US3644656A, through bar 53. Approximate the slotted region in
// torsion by two independent strips. Steel Poisson ratio assumed 0.30.
func barSectionAt(k int, x float64) barSectionData {
	const w, h = .490 * rhodesInch, .125 * rhodesInch
	slot, start, count := 0., 0., 1.
	if k < 53 {
		start = 1.55
		if x >= .2 && x < 1.2 {
			slot, count = .25*rhodesInch, 2
		}
	}
	weak := (w - slot) * h * h * h / 12
	strong := h * (w*w*w - slot*slot*slot) / 12
	theta := math.Pi / 2 * min(1., max(0., (x-start)/.5))
	width := (w - slot) / count
	a, b := max(h, width), min(h, width)
	r := b / a
	j := count * a * b * b * b * (1./3 - .21*r*(1-math.Pow(r, 4)/12))
	return barSectionData{rhodesYoung * weak, rhodesYoung * strong, theta, rhodesYoung / 2.6 * j, rhodesDensity * (weak + strong)}
}

// Eccentric mass surrogate for the double bend in Fig. 4. Interpolate
// D in inches between bars 1 and 12. Half-inch ramps are approximate.
// Keep a straight elastic axis and omit the extra length of the bends.
func barOffset(k int, x float64) float64 {
	if k > 39 {
		return 0
	}
	d := 6.5 - 1.2*float64(k-28)/11
	return .25 * rhodesInch * max(0., min(1., 2*(x-d+2.5), 2*(d+.5-x)))
}

type barResult struct {
	pole, farNear             complex128
	w, lateral, roll, overlap float64
	strain                    modeStrain
}

// Duplicate the circular tine, rigid block and support in the second
// bending plane. Only the bar mixes planes. In local principal axes
// K = I as in rootModes. Add n piecewise constant twist rates with
// zero roll at the block. Rows are weighted by sqrt(mass), so the
// Gram matrix includes the consistent kinetic energy of both planes.
func barStudy(a forkAssembly, k, n int, mix bool, bend float64, law modeLoss) barResult {
	return barSolve(a, k, n, mix, bend, law, nil)
}

// When requested retain vertical projections of all modes in the
// strike bandwidth. Pitch searches need only the fundamental pole.
func barSolve(a forkAssembly, k, n int, mix bool, bend float64, law modeLoss, vertical *[]geometryMode) barResult {
	d := 2 + 4*n
	size := 2*d + n
	rows := mat.NewDense(20*n+4, size, nil)
	var ref []float64
	lateral := make([]bool, 20*n+4)
	r := 0
	for part, b := range []assemblyBeam{a.Tine, a.Bar} {
		h := b.Length / float64(n)
		section := a.TineSection
		if part == 1 {
			section = a.BarSection
		}
		type scale struct{ vv, vh, hv, hh, twist, rho, polar float64 }
		mesh := make([]scale, n)
		for i := range n {
			u := (float64(i) + .5) / float64(n)
			ei, rho := section(u)
			q := &mesh[i]
			q.rho = rho
			q.vv = 1 / math.Sqrt(ei*h)
			q.hh = q.vv
			if part == 1 {
				p := barSectionAt(k, u*b.Length/rhodesInch)
				s, c := math.Sincos(p.theta)
				q.polar, q.twist = p.polar, math.Sqrt(h/p.gj)
				q.hh = math.Sqrt((s*s/p.weak + c*c/p.strong) / h)
				if mix {
					q.vv, q.vh = c/math.Sqrt(h*p.weak), s/math.Sqrt(h*p.strong)
					q.hv, q.hh = -s/math.Sqrt(h*p.weak), c/math.Sqrt(h*p.strong)
				}
			}
		}
		add := func(u float64, local []float64, mass, polar float64) {
			v, y := rows.RawRowView(r), rows.RawRowView(r+1)
			lateral[r+1] = true
			v[0] = local[0] / math.Sqrt(a.Translation)
			v[1] = (local[1] - local[0]*a.SupportOffset) / math.Sqrt(a.Rotation)
			y[d], y[d+1] = v[0], v[1]
			for j, z := range local[2:] {
				q := mesh[j/2]
				idx := 2 + part*2*n + j
				v[idx], v[d+idx] = z*q.vv, z*q.vh
				y[idx], y[d+idx] = z*q.hv, z*q.hh
			}
			if part == 1 {
				roll := rows.RawRowView(r + 2)
				e := bend * barOffset(k, u*b.Length/rhodesInch)
				for j, q := range mesh {
					angle := q.twist * min(1., max(0., u*float64(n)-float64(j)))
					roll[2*d+j] = math.Sqrt(polar) * angle
					v[2*d+j] = e * angle
				}
				r++
			} else {
				// Match pilotModes' clamped fundamental by kinetic overlap.
				f := forkParticipation(0, u)
				if local[0] == 0 {
					const du = 1e-5
					f = (forkParticipation(0, u+du) - forkParticipation(0, u-du)) / (2 * du * b.Length)
				}
				ref = append(ref, math.Sqrt(mass)*f, 0)
			}
			for j := range v {
				v[j] *= math.Sqrt(mass)
				y[j] *= math.Sqrt(mass)
			}
			r += 2
		}
		nodes := [4]float64{-.8611363115940526, -.3399810435848563, .3399810435848563, .8611363115940526}
		weights := [4]float64{.3478548451374539, .6521451548625461, .6521451548625461, .3478548451374539}
		for i, q := range mesh {
			for j, t := range nodes {
				u := (float64(i) + (1+t)/2) / float64(n)
				add(u, assemblyShape(b.Length, n, u), weights[j]*h*q.rho/2, weights[j]*h*q.polar/2)
			}
		}
		if part == 0 {
			add(a.SpringPosition, assemblyShape(b.Length, n, a.SpringPosition), a.SpringMass, 0)
			add(a.SpringPosition, assemblySlope(b.Length, n, a.SpringPosition), a.SpringInertia, 0)
		}
	}
	var mass mat.SymDense
	mass.SymOuterK(1, rows.T())
	off := a.SupportOffset
	for _, i := range []int{0, d} {
		mass.SetSym(i, i, mass.At(i, i)+a.BlockMass/a.Translation)
		mass.SetSym(i, i+1, mass.At(i, i+1)+(a.BlockFirstMoment-off*a.BlockMass)/math.Sqrt(a.Translation*a.Rotation))
		mass.SetSym(i+1, i+1, mass.At(i+1, i+1)+(a.Inertia-2*off*a.BlockFirstMoment+off*off*a.BlockMass)/a.Rotation)
	}
	var eig mat.EigenSym
	kit.Assert(eig.Factorize(&mass, true), "two-plane eigensolve")
	var vec mat.Dense
	eig.VectorsTo(&vec)
	modes := make([]barMode, size)
	target := -1
	var out barResult
	var projected mat.VecDense
	projected.MulVec(rows.Slice(0, len(ref), 0, size).T(), mat.NewVecDense(len(ref), ref))
	norm := math.Sqrt(kit.Dot(ref, ref))
	for i, lambda := range eig.Values(nil) {
		kit.Assert(lambda > 0, "invalid mass")
		w := 1 / math.Sqrt(lambda)
		modes[i] = barMode{w, [4]float64{vec.At(0, i), vec.At(1, i), vec.At(d, i), vec.At(d+1, i)}}
		score := math.Abs(w*mat.Dot(&projected, vec.ColView(i))) / norm
		if score > out.overlap {
			out.overlap, target, out.w = score, i, w
		}
	}
	pole, u, slope := barPole(modes, target, law)
	out.pole = pole
	// The stiffness normalization already includes the half-span.
	out.farNear = (u - slope) / (u + slope)
	shape := mat.Col(nil, target, &vec)
	for i, lat := range lateral {
		if lat {
			out.lateral += math.Pow(out.w*kit.Dot(rows.RawRowView(i), shape), 2)
		}
	}
	out.roll = kit.Dot(shape[2*d:], shape[2*d:])
	out.strain = barStrain(shape, n)
	if vertical != nil {
		*vertical = nil
		for i := size - 1; i >= 0 && modes[i].w <= turn*6000; i-- {
			m := strikeProjection(a, n, modes[i].w, mat.Col(nil, i, &vec))
			if i == target {
				m.Order = 0
			}
			*vertical = append(*vertical, m)
		}
	}
	return out
}

func barStrain(shape []float64, n int) modeStrain {
	d := 2 + 4*n
	var strain modeStrain
	// Each normalized stiffness coordinate contributes its squared
	// amplitude, including both principal axes and bar torsion.
	strain.Bar = kit.Dot(shape[2*d:], shape[2*d:])
	for _, start := range []int{0, d} {
		v := shape[start : start+d]
		strain.Translation += v[0] * v[0]
		strain.Rotation += v[1] * v[1]
		tine, bar := v[2:2+2*n], v[2+2*n:]
		strain.Tine += kit.Dot(tine, tine)
		strain.Bar += kit.Dot(bar, bar)
	}
	return strain
}

type barAudit struct {
	shape                                                                              restoringShape
	original, total, base, equal, minimum, planes, bent, lateral, roll, overlap, shift float64
}

func auditBar(p tunedParams, law modeLoss, k int) barAudit {
	const n = 48
	voice, _, _, pos := p.voice(k, n)
	_, a := p.tuneFrame(k)
	a.SpringPosition = pos
	m := voice.modes[0]
	basis, target := supportBasis(a, m, n)
	screws := barScrews(basis)
	w := turn * kit.PitchHz(k)
	factor := 1.6 * 20 / math.Ln10 * w
	bare := law
	bare.Translation, bare.Rotation = 0, 0
	intrinsic, _ := bare.rates(w, m.strain)
	b := barAudit{shape: restoringBeam(a, m.assemblyMode), total: (a.Bar.Length/rhodesInch + 1.75), base: factor * intrinsic / w}
	b.minimum = math.Inf(1)
	for j := -100; j <= 100; j++ {
		f := float64(j) / 100
		z := supportPole(screws, target, law.Translation*(1+f), law.Translation*(1-f))
		db := factor * imag(z) / basis[target].w
		b.minimum = min(b.minimum, db)
		if j == 0 {
			b.equal = db
		}
	}
	ref := supportPole(basis, target, law.Translation, law.Rotation)
	b.original = factor * imag(ref) / basis[target].w
	mixed := barStudy(a, k, n, true, 0, law)
	bent := mixed
	if k <= 39 {
		bent = barStudy(a, k, n, true, 1, law)
	}
	b.planes, b.bent = factor*imag(mixed.pole)/mixed.w, factor*imag(bent.pole)/bent.w
	b.lateral, b.roll, b.overlap = bent.lateral, bent.roll, bent.overlap
	b.shift = 1200 * math.Log2(bent.w/basis[target].w)
	return b
}

func TestLowHarpBar(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" || os.Getenv("HARP_BAR") != "1" {
		t.Skip()
	}
	p, law := circuitParams(root)
	var keys [36]barAudit
	var shapes [36]restoringShape
	kit.Parallel(len(keys), 4, func(i int) {
		keys[i] = auditBar(p, law, i+28)
		shapes[i] = keys[i].shape
	})
	for i, b := range keys {
		t.Logf("MIDI %d inches %.3f [original equal min planes bent] %.5f lateral %.5g roll %.5g overlap %.4f shift %.4f c", 28+i, b.total, []float64{b.original, b.equal, b.minimum, b.planes, b.bent}, b.lateral, b.roll, b.overlap, b.shift)
	}
	for _, k := range []int{28, 52, 53} {
		_, _, _, pos := p.voice(k, 48)
		_, a := p.tuneFrame(k)
		a.SpringPosition = pos
		for _, n := range []int{24, 48, 96} {
			ref := barStudy(a, k, n, false, 0, law)
			full := barStudy(a, k, n, true, 1, law)
			db := func(r barResult) float64 { return 1.6 * 20 / math.Ln10 * turn * kit.PitchHz(k) * imag(r.pole) / r.w }
			t.Logf("mesh MIDI %d n %d original %.5f coupled %.5f diff %.5f overlap %.4f far/near %.3f phase %.2f deg", k, n, db(ref), db(full), db(full)-db(ref), full.overlap, cmplx.Abs(full.farNear), cmplx.Phase(full.farNear)*180/math.Pi)
		}
	}
	// Directional check using the ratio of working spans in Fig. 3.
	_, e := p.tuneFrame(52)
	_, _, _, pos := p.voice(53, 48)
	d := pilotDimensions(53)
	d.Bar = 1.22 * e.Bar.Length / p.BarScale[1]
	_, a := p.frame(53, d)
	a.SpringPosition = pos
	for _, n := range []int{48, 96} {
		b := barStudy(a, 53, n, true, 0, law)
		t.Logf("drawing ratio F3 n %d length %.3f loss %.5f overlap %.4f far/near %.3f phase %.2f deg", n, a.Bar.Length/rhodesInch, 1.6*20/math.Ln10*turn*kit.PitchHz(53)*imag(b.pole)/b.w, b.overlap, cmplx.Abs(b.farNear), cmplx.Phase(b.farNear)*180/math.Pi)
	}
	frames := correctCyclePanel(readCyclePanel(t), cycleChain{lowCircuit: lowCircuit{l: harpL, hp: true}})
	data, _ := restoringData(frames, shapes[:], .0625)
	for _, power := range []float64{1, 2} {
		for lo := 0; lo < 36; lo += 12 {
			var errors [5][]float64
			var lower, improve int
			for i := lo; i < lo+12; i++ {
				w, s := data[i][32].points, data[i][41].points
				step, ok := rootTransition(w[0].excursion, w[8].excursion, s[0].excursion, s[8].excursion, power)
				if !ok {
					continue
				}
				b := keys[i]
				needed := step.linearDB() - b.base
				if needed < b.minimum {
					lower++
				}
				for j, val := range []float64{b.original, b.equal, b.minimum, b.planes, b.bent} {
					errors[j] = append(errors[j], math.Abs(val-needed))
				}
				if math.Abs(b.bent-needed) < math.Abs(b.original-needed) {
					improve++
				}
				if lo == 24 {
					t.Logf("MIDI %d p %.0f available %.4f", 28+i, power, needed)
				}
			}
			var med [5]float64
			for j, values := range errors {
				med[j] = kit.Median(values)
			}
			t.Logf("MIDI %d p %.0f n %d abs err [original equal min planes bent] %.5f below min %d improved %d", lo+28, power, len(errors[0]), med, lower, improve)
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
