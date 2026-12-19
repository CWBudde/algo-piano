package struck

import (
	"math"
	"os"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"gonum.org/v1/gonum/mat"
)

func TestHarpAirBar(t *testing.T) {
	a := bassDimensions[28].assembly(false)
	a.Rotation *= 300
	a.Translation *= 300
	for _, n := range []int{16, 48} {
		m := geometryFund(pilotModes(a, n, .3)).assemblyMode
		bar := airBar(a, m, n)
		if !(math.Abs(bar.at(1)-m.BarTip) < 1e-8 && bar.at(0) == m.Root && bar.slopeAt(0) == m.Slope) {
			t.Fatal(n, bar.at(1), m.BarTip)
		}
		// Independent quadrature of both beams and rigid masses.
		mass := a.BlockMass*m.Root*m.Root + 2*a.BlockFirstMoment*m.Root*m.Slope + a.Inertia*m.Slope*m.Slope + a.SpringMass*math.Pow(m.at(a.SpringPosition), 2)
		for j := range n {
			_, mt := a.TineSection((float64(j) + .5) / float64(n))
			_, mb := a.BarSection((float64(j) + .5) / float64(n))
			for l := range 64 {
				x := (float64(j) + (float64(l)+.5)/64) / float64(n)
				mass += (mt*a.Tine.Length*math.Pow(m.at(x), 2) + mb*a.Bar.Length*math.Pow(bar.at(x), 2)) / float64(64*n)
			}
		}
		if !(math.Abs(mass-1) < 1e-6) {
			t.Fatal(n, mass)
		}
	}
}

func TestHarpAirWork(t *testing.T) {
	// Rigid translation of a cylinder with a prescribed mass. Integrate
	// drag power in time and divide by twice the peak kinetic energy.
	const mass, diameter, length, w, amp = .002, .0015, .15, 300., .008
	m := assemblyMode{shape: []float64{1 / math.Sqrt(mass), 0, 0, 0}, length: length, Tip: 1 / math.Sqrt(mass)}
	b := airDrag(m, m.Tip, w, func(float64) float64 { return diameter }, 128)
	var work float64
	for j := range 4096 {
		v := w * amp * math.Sin(turn*float64(j)/4096)
		work += .5 * 1.2 * diameter * length * math.Abs(v) * v * v / 4096
	}
	if !(math.Abs(b*amp-work/(mass*w*w*amp*amp)) < 1e-12) {
		t.Fatal(b, work)
	}
	// Reversing the motion leaves drag power unchanged.
	m.shape[0] *= -1
	if math.Abs(airDrag(m, m.Tip, w, func(float64) float64 { return diameter }, 128)/b-1) > 1e-12 {
		t.Fatal("signed drag")
	}
}

func TestHarpAirRotation(t *testing.T) {
	// With the tip stationary at one screw, concentrating all loss
	// there should remove all first-order mount dissipation.
	if screwFloor(3, -3) != 0 || screwFloor(0, 2) != 4 || screwFloor(3, 1) != 4 {
		t.Fatal("contact projection")
	}
}

// The assembly normally retains just the tonebar tip. Recover the bar's
// bending coordinates by prescribing the coupled eigenmode's root motion
// and solving (K - omega² M)cc c = omega² Mcr r at its natural frequency.
func airBar(a forkAssembly, m assemblyMode, n int) assemblyMode {
	h := a.Bar.Length / float64(n)
	w2 := math.Pow(turn*m.Hz, 2)
	d := mat.NewDense(2*n, 2*n, nil)
	f := mat.NewVecDense(2*n, nil)
	for i := range n {
		ei, _ := a.BarSection((float64(i) + .5) / float64(n))
		d.Set(2*i, 2*i, ei*h)
		d.Set(2*i+1, 2*i+1, ei*h)
	}
	for i := range n {
		_, rho := a.BarSection((float64(i) + .5) / float64(n))
		for j, node := range []float64{-.8611363115940526, -.3399810435848563, .3399810435848563, .8611363115940526} {
			weight := [4]float64{.3478548451374539, .6521451548625461, .6521451548625461, .3478548451374539}[j]
			x := (float64(i) + .5*(1+node)) / float64(n)
			row := assemblyShape(a.Bar.Length, n, x)[2 : 2+2*(i+1)]
			g := .5 * h * rho * w2 * weight
			for r, v := range row {
				f.SetVec(r, f.AtVec(r)+g*v*(m.Root+x*a.Bar.Length*m.Slope))
				for c, u := range row {
					d.Set(r, c, d.At(r, c)-g*v*u)
				}
			}
		}
	}
	var v mat.VecDense
	kit.Check(v.SolveVec(d, f))
	shape := append([]float64{m.Root, m.Slope}, v.RawVector().Data...)
	return assemblyMode{length: a.Bar.Length, shape: shape}
}

// Coefficient b for d(log A)/dt = -Cd*b*A, A the peak tine tip
// excursion in metres. Integrate |velocity|³ along the actual mode.
// Both mode shapes have the same unit generalized mass.
func airDrag(m assemblyMode, tip, w float64, width func(float64) float64, n int) float64 {
	var sum float64
	for j := range n {
		x := (float64(j) + .5) / float64(n)
		u := math.Abs(m.at(x))
		sum += width(x) * u * u * u
	}
	return (2 * 1.20 / (3 * math.Pi)) * w * sum * m.length / (float64(n) * math.Abs(tip))
}

func airWidths(a forkAssembly, k int) (tine, bar func(float64) float64) {
	tine = func(x float64) float64 {
		_, mass := a.TineSection(x)
		return math.Sqrt(4 * mass / (math.Pi * rhodesDensity))
	}
	bar = func(x float64) float64 {
		// Match the delayed and early twist in pilotFrame. Ignore the
		// opening in the slotted end for the outer projected width.
		u := x * a.Bar.Length / rhodesInch
		if k < 53 {
			u -= 1.55
		}
		s, c := math.Sincos(.5 * math.Pi * min(1., max(0., u/.5)))
		return (.490*c + .125*s) * rhodesInch
	}
	return tine, bar
}

// Two equal elastic contacts. With fixed total loss stiffness and
// nonnegative losses the minimum work is all at the quieter screw.
func screwFloor(u, r float64) float64 {
	return min((u-r)*(u-r), (u+r)*(u+r))
}

type airKey struct {
	shape                                         restoringShape
	tine, bar, diameter, w, small                 float64
	intrinsic, full, translation, rotation, floor float64
}

func airStudy(p tunedParams, law modeLoss, k int) airKey {
	v, _, _, pos := p.voice(k, 48)
	_, a := p.tuneFrame(k)
	a.SpringPosition = pos
	m := v.modes[0]
	w := turn * kit.PitchHz(k)
	bar := airBar(a, m.assemblyMode, 48)
	kit.Assert(math.Abs(bar.at(1)-m.BarTip) < 1e-7, "bar recovery")
	tw, bw := airWidths(a, k)
	tine := airDrag(m.assemblyMode, m.Tip, w, tw, 768)
	tone := airDrag(bar, m.Tip, w, bw, 768)
	coarse := airDrag(m.assemblyMode, m.Tip, w, tw, 384) + airDrag(bar, m.Tip, w, bw, 384)
	kit.Assert(math.Abs(coarse/(tine+tone)-1) < 1e-4, "air quadrature")
	modes, target := supportBasis(a, m, 48)
	b := modes[target]
	rate := func(u, r float64) float64 {
		return imag(supportPole(modes, target, u, r)) * w / b.w
	}
	bare := law
	bare.Translation, bare.Rotation = 0, 0
	base, _ := bare.rates(w, m.strain)
	return airKey{
		shape: restoringBeam(a, m.assemblyMode), w: w, diameter: tw(1),
		tine: tine, bar: tone, small: tineAir(a, m.assemblyMode, w),
		intrinsic: base, full: rate(law.Translation, law.Rotation),
		translation: rate(law.Translation, 0), rotation: rate(0, law.Rotation),
		floor: .5 * w * law.Translation * screwFloor(b.u, b.r),
	}
}

// Return log attenuation in dB and the integral of the inferred
// physical tip amplitude, in metre seconds. No cross-take level.
func airMotion(points []restoringPoint) (db, area float64, ok bool) {
	for i, v := range points {
		if !v.clear || !(v.excursion > 0 && v.hz > 0) {
			return 0, 0, false
		}
		dt := .2
		if i == 0 || i == len(points)-1 {
			dt *= .5
		}
		area += dt * v.excursion * rhodesInch
	}
	return kit.DB20(points[0].excursion / points[len(points)-1].excursion), area, true
}

func TestHarpAirMotion(t *testing.T) {
	p := []restoringPoint{{hz: 55, excursion: .4, clear: true}, {hz: 55, excursion: .3, clear: true}, {hz: 55, excursion: .2, clear: true}}
	db, area, ok := airMotion(p)
	if !ok || math.Abs(db-kit.DB20(2)) > 1e-12 || math.Abs(area-.12*rhodesInch) > 1e-12 {
		t.Fatal(db, area, ok)
	}
	p[1].clear = false
	if _, _, ok := airMotion(p); ok {
		t.Fatal("missing center")
	}
}

func reportAir(t *testing.T, data *restoringPanel, keys []airKey, lo, end int, ranks [2]int) {
	var obs, drag, required, errors, tip, bar, re, kc, small, hard, linear []float64
	var improve, over, order int
	for i := lo; i < lo+12; i++ {
		k := keys[i]
		a, b := data[i][ranks[0]].points[:end+1], data[i][ranks[1]].points[:end+1]
		weak, x, ok := airMotion(a)
		strong, y, valid := airMotion(b)
		if !ok || !valid || b[0].excursion <= a[0].excursion || weak <= 0 {
			continue
		}
		if y <= x {
			order++
			continue
		}
		A := b[0].excursion * rhodesInch
		const db = 20 / math.Ln10
		dt := .2 * float64(end)
		g := db * (k.tine + k.bar)
		pred := g * (y - x)
		d := strong - weak
		obs = append(obs, d)
		drag = append(drag, pred)
		required = append(required, d/pred)
		errors = append(errors, math.Abs(pred-d))
		tip = append(tip, A*1000)
		bar = append(bar, 100*k.bar/(k.tine+k.bar))
		re = append(re, 1.20*k.w*A*k.diameter/1.81e-5)
		kc = append(kc, turn*A/k.diameter)
		small = append(small, db*dt*k.small)
		hard = append(hard, g*y)
		linear = append(linear, strong-db*dt*(k.intrinsic+k.full))
		if math.Abs(pred-d) < math.Abs(d) {
			improve++
		}
		if pred > d {
			over++
		}
		if lo == 0 && end == 8 && ranks[0] == 32 {
			t.Logf("air MIDI %d tip %.3f mm b tine %.4f bar %.6f dB observed %.3f predicted %.3f required Cd %.3f", i+28, 1000*A, k.tine, k.bar, d, pred, d/pred)
		}
	}
	t.Logf("air MIDI %d end %.2f ranks %v n %d crossed %d [observed, unit drag, required Cd, absolute err] %.4f improves %d over %d", lo+28, .55+.2*float64(end), ranks, len(obs), order, []float64{kit.Median(obs), kit.Median(drag), kit.Median(required), kit.Median(errors)}, improve, over)
	t.Logf("strong [mm Re KC barPercent smallAirDB dragDB afterLinearDB] %.5f", []float64{kit.Median(tip), kit.Median(re), kit.Median(kc), kit.Median(bar), kit.Median(small), kit.Median(hard), kit.Median(linear)})
}

// Use rank contrast to infer an amplitude-independent loss rate
// without assuming a drag coefficient or absolute displacement.
// Compare p=1 (quadratic drag) and p=2 (original energy law).
func reportRotation(t *testing.T, data *restoringPanel, keys []airKey, lo, end int, power float64) {
	var inferred, bare, full, noR, noU, floor, fullErr, noRErr, missing, room []float64
	var improve, impossible, below, clear int
	dt := .2 * float64(end)
	f := 20 * dt / math.Ln10
	for i := lo; i < lo+12; i++ {
		k := keys[i]
		w, s := data[i][32].points, data[i][41].points
		step, ok := rootTransition(w[0].excursion, w[end].excursion, s[0].excursion, s[end].excursion, power)
		if !ok {
			continue
		}
		if w[0].clear && w[end].clear && s[0].clear && s[end].clear {
			clear++
		}
		d := step.linearDB()
		inferred = append(inferred, d)
		bare = append(bare, f*k.intrinsic)
		full = append(full, f*k.full)
		noR = append(noR, f*k.translation)
		noU = append(noU, f*k.rotation)
		floor = append(floor, f*k.floor)
		x := d - f*(k.intrinsic+k.full)
		y := d - f*(k.intrinsic+k.translation)
		missing = append(missing, x)
		room = append(room, y)
		fullErr = append(fullErr, math.Abs(x))
		noRErr = append(noRErr, math.Abs(y))
		if math.Abs(y) < math.Abs(x) {
			improve++
		}
		if d < f*(k.intrinsic+k.floor) {
			impossible++
		}
		if y < 0 {
			below++
		}
		if power == 1 && end == 8 && i >= 22 {
			t.Logf("rotation MIDI %d clear %t inferred %.3f bare %.3f coupled %.3f noR %.3f noU %.3f screwMin %.3f", i+28, w[0].clear && w[end].clear && s[0].clear && s[end].clear, d, f*k.intrinsic, f*k.full, f*k.translation, f*k.rotation, f*k.floor)
		}
	}
	t.Logf("rotation MIDI %d p %.0f end %.2f n %d clear %d [inferred bare coupled noR noU screwMin] %.3f [missing orig/noR abs orig/noR] %.3f improved %d stillOver %d belowFloor %d", lo+28, power, .55+dt, len(inferred), clear, []float64{kit.Median(inferred), kit.Median(bare), kit.Median(full), kit.Median(noR), kit.Median(noU), kit.Median(floor)}, []float64{kit.Median(missing), kit.Median(room), kit.Median(fullErr), kit.Median(noRErr)}, improve, below, impossible)
}

func TestLowHarpAir(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" || os.Getenv("HARP_AIR") != "1" {
		t.Skip()
	}
	p, law := circuitParams(root)
	var keys [36]airKey
	var shapes [36]restoringShape
	kit.Parallel(len(keys), 4, func(i int) {
		keys[i] = airStudy(p, law, i+28)
		shapes[i] = keys[i].shape
	})
	frames := correctCyclePanel(readCyclePanel(t), cycleChain{lowCircuit: lowCircuit{l: harpL, hp: true}})
	for _, gap := range []float64{.0625, .02} {
		t.Logf("minimum clearance %.4f", gap)
		data, _ := restoringData(frames, shapes[:], gap)
		for _, end := range []int{8, 17} {
			for lo := 0; lo < 36; lo += 12 {
				for _, ranks := range [][2]int{{32, 41}, {35, 38}} {
					reportAir(t, data, keys[:], lo, end, ranks)
				}
				for _, power := range []float64{1, 2} {
					reportRotation(t, data, keys[:], lo, end, power)
				}
			}
		}
	}
}
