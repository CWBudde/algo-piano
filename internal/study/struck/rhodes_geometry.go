package struck

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const (
	rhodesInch    = .0254
	rhodesYoung   = 200e9
	rhodesDensity = 7850.
)

// Nominal lengths in metres, not measurements of the recorded piano.
// See the struck study notes for the cut chart and patent drawing scales.
type forkDimensions struct{ Tine, Bar float64 }

var bassDimensions = map[int]forkDimensions{
	28: {.1564, .238}, 29: {.1534, .232}, 45: {.0992, .154},
}

func (d forkDimensions) assembly(lateral bool) forkAssembly {
	const inch = rhodesInch
	const w = .490 * inch
	const t = .125 * inch
	const rear = 1.75 * inch
	// Rear mounting arm lumped into the block, including its first moment.
	arm := rear * w * t * rhodesDensity
	const block = .025
	const half = .5 * inch
	// Two equal springs 0.5 and 1.5 inches behind the joining screw.
	const support = 1000.
	a := forkAssembly{
		Tine: assemblyBeam{Length: d.Tine}, Bar: assemblyBeam{Length: d.Bar},
		BlockMass: block + arm, BlockFirstMoment: -arm * rear / 2,
		Inertia:     arm*rear*rear/3 + block*inch*inch/6,
		Translation: support, Rotation: support * half * half, SupportOffset: -inch,
		SpringMass: .00017, SpringPosition: .88,
	}
	// Service manual Fig. 7-6. Linearize the swaged transition.
	a.TineSection = func(x float64) (float64, float64) {
		diameter := inch * (.060 + .040*max(0., 1-x*d.Tine/(.5*inch)))
		area := math.Pi * diameter * diameter / 4
		return rhodesYoung * area * diameter * diameter / 16, rhodesDensity * area
	}
	// US3644656A. Remove the slot from the weak and strong moments
	// separately. Model the quarter twist with projected compliance,
	// neglecting torsion and cross-plane moments in the transition.
	a.BarSection = func(x float64) (float64, float64) {
		u := x * d.Bar / inch
		slot := 0.
		if u >= .2 && u < 1.2 {
			slot = .25 * inch
		}
		weak := (w - slot) * t * t * t / 12
		strong := t * (w*w*w - slot*slot*slot) / 12
		if lateral {
			weak, strong = strong, weak
		}
		s, c := math.Sincos(math.Pi / 2 * min(1., max(0., (u-1.55)/.5)))
		return rhodesYoung / (c*c/weak + s*s/strong), rhodesDensity * (w - slot) * t
	}
	return a
}

type geometryMode struct {
	assemblyMode
	TineFraction float64
	Order        int
}

// Fraction of generalized mass moving in the tine and its tuning weight.
// Classify by kinetic participation, never by closeness to a target peak.
func (a forkAssembly) geometryModes(n int, strike float64) []geometryMode {
	var modes []geometryMode
	order := 0
	for _, m := range a.modes(n, strike) {
		if m.Hz > 6000 {
			break
		}
		mass := a.SpringMass * math.Pow(m.at(a.SpringPosition), 2)
		if a.SpringInertia > 0 {
			mass += a.SpringInertia * math.Pow(m.slopeAt(a.SpringPosition), 2)
		}
		for i := range n {
			_, rho := a.TineSection((float64(i) + .5) / float64(n))
			for j := range 4 {
				x := (float64(i) + (float64(j)+.5)/4) / float64(n)
				v := m.at(x)
				mass += v * v * rho * a.Tine.Length / float64(4*n)
			}
		}
		mode := geometryMode{m, mass, -1}
		if mass > .5 {
			mode.Order = order
			order++
		}
		modes = append(modes, mode)
	}
	return modes
}

func geometryFund(modes []geometryMode) geometryMode {
	for _, m := range modes {
		if m.Order == 0 {
			return m
		}
	}
	panic("no tine-dominated fundamental")
}

type geometryBasis struct {
	Vertical, Lateral []geometryMode
}

func (d forkDimensions) basis(n int, strike float64) geometryBasis {
	return geometryBasis{d.assembly(false).geometryModes(n, strike), d.assembly(true).geometryModes(n, strike)}
}

// All modes below the cutoff participate, including block and bar modes.
// Preserve the hammer's old mass units by taking the vertical tine
// fundamental's effective tip mass as the reference mass.
type geometryContact struct {
	relax                 *relaxTip
	audit                 *contactAudit
	dissipation           *tineDissipation
	hammerMass            float64
	compliance            float64
	lateralStart          int
	modes                 []geometryMode
	shape, primary, other []float64
	pressure              [][]float64
	angle, baseHz         float64
}

func (b geometryBasis) contact(angle, position float64) geometryContact {
	ref := geometryFund(b.Vertical)
	v := geometryContact{angle: angle, baseHz: ref.Hz}
	s, c := math.Sincos(angle * math.Pi / 180)
	add := func(m geometryMode, lateral bool) {
		v.modes = append(v.modes, m)
		gain, x, z := c, m.Tip/c, 0.
		if lateral {
			gain, x, z = s, 0, m.Tip/s
		}
		v.shape = append(v.shape, gain/ref.Tip)
		v.primary = append(v.primary, x/ref.Tip)
		v.other = append(v.other, z/ref.Tip)
	}
	add(ref, false)
	for _, m := range b.Vertical {
		if m.Order != 0 {
			add(m, false)
		}
	}
	v.lateralStart = len(v.modes)
	if s != 0 {
		for _, m := range b.Lateral {
			if m.Order != 0 {
				add(m, true)
			}
		}
		add(geometryFund(b.Lateral), true)
	}
	for i := 0; i <= impactSteps; i++ {
		offset := impactLimit * float64(i) / impactSteps / math.Sqrt2
		row := make([]float64, len(v.modes))
		for j, m := range v.modes {
			row[j] = v.shape[j] * (.5*m.Contact + .25*(m.at(position-offset)+m.at(position+offset)))
		}
		v.pressure = append(v.pressure, row)
	}
	return v
}

func (v geometryContact) render(m impactPatch, rank, n int) ([]float64, impactStats) {
	return v.renderMount(m, rank, n, mountReadout{}, nil)
}
func (v geometryContact) renderMount(m impactPatch, rank, n int, mount mountReadout, trace *mountTrace) ([]float64, impactStats) {
	return v.renderLoss(m, rank, n, mount, trace, nil)
}
func (v geometryContact) renderLoss(m impactPatch, rank, n int, mount mountReadout, trace *mountTrace, law *modeLoss) ([]float64, impactStats) {
	base := m.Tine.Base
	f := base.Orbit.Fork
	a := f.at(rank)
	p := base.dynamicLoss(rank, base.Models["both"])
	tip := impactContact{relax: v.relax, audit: v.audit, Law: m.Models["both"], Shapes: v.pressure, compliance: v.compliance, hammerMass: v.hammerMass}
	if trace != nil {
		tip.handoff = &trace.Handoff
	}
	coords := make([]forkCoordinate, len(v.modes))
	for j, mode := range v.modes {
		loss := p.BarLoss
		if mode.Order == 0 {
			loss = f.Damping
		}
		if mode.Order > 0 {
			loss = f.Damping + 3 + float64(mode.Order)
			for i, hz := range f.Modes {
				if tineIndex(hz/f.Anchors[0].Hz) == mode.Order {
					loss = m.Tine.Profiles["both"][i].Decay
					break
				}
			}
		}
		// Report the unscaled eigenspectrum separately. A common time scaling
		// here prevents tuning error from dominating the entire audio score.
		w := 2 * math.Pi * mode.Hz * a.Hz / v.baseHz
		if mount.loss != 0 {
			loss += .5 * w * mount.loss * mount.strain[j]
		}
		energyLoss := 0.
		if law != nil {
			if v.dissipation != nil {
				loss, energyLoss = v.dissipation.rates(*law, mode, w)
			} else {
				loss, energyLoss = law.rates(w, mode.strain)
			}
		}
		coords[j] = forkCoordinate{energyLoss: energyLoss, shape: v.pressure[0][j], omega: w, decay: loss, free: forkTransition(w, loss, 1./(4*sr))}
	}
	var other []float64
	if v.angle != 0 {
		other = make([]float64, n)
	}
	primary, cross := v.mountWeights(mount)
	x := advanceImpact(coords, primary, other, cross, a.Speed, f.Hardness, p, nil, n, &tip)
	if other == nil {
		other = x
	}
	if trace != nil {
		trace.x = x
		trace.z = other
		return nil, tip.impactStats
	}
	field := base.Orbit.Fields["both"]
	field.Angle = v.angle
	field.pickup(x, x, other, f.Gap, 4)
	return x, tip.impactStats
}

type geometryScore struct {
	Key, Rank                                                      int
	Model                                                          string
	Spectral, Attack, Envelope, RippleError, DurationMS, BellError float64
}

func rhodesGeometry(args []string) {
	kit.Args(args, 3, 3, "rhodes-geometry ZIP JOINT NEWDIR")
	root := workspace(args[2])
	kit.Check(os.Mkdir(root, 0700))
	z := kit.Must(zip.OpenReader(args[0]))
	defer z.Close()
	ix := etiCatalog(&z.Reader)
	keys := []int{28, 29, 45}
	kit.Parallel(len(keys), 3, func(i int) {
		k := keys[i]
		var patch jointPatch
		kit.Check(json.Unmarshal(kit.Must(os.ReadFile(filepath.Join(args[1], fmt.Sprintf("%d.json", k)))), &patch))
		m := patch.Base
		f := m.Tine.Base.Orbit.Fork
		save := func(name string, v any) {
			kit.Check(os.WriteFile(filepath.Join(root, fmt.Sprintf("%d-%s.json", k, name)), kit.Must(json.Marshal(v)), 0600))
		}
		basis := bassDimensions[k].basis(96, f.Position)
		save("modes", basis)
		contact := basis.contact(1.5, f.Position)
		aligned := basis.contact(0, f.Position)
		var rows []geometryScore
		var drift []rhodesDrift
		phase := rhodesPhaseAnalyzer()
		fft := etiPowerWindow(4096, 8192)
		for _, rank := range etiHeldRanks(etiJob{key: k, ranks: jointDense}) {
			x := ix[k][rank-1].decode(root, sr)[:6*sr]
			ref := gapMeasure(x)
			bell := tineBands(x, f.Modes, fft)[0]
			target := supportRipple(x)
			drift = append(drift, phase(x, k, "eti", rank)...)
			score := func(name string, y []float64, stats impactStats) {
				kit.Assert(kit.Finite(y), "invalid assembly output")
				err := ref.compare(gapMeasure(y))
				ripple := supportRipple(y)
				for j := range ripple {
					ripple[j] -= target[j]
				}
				rows = append(rows, geometryScore{k, rank, name, err.spectral, err.attack, err.envelope, kit.RMS(ripple), stats.DurationMS, math.Abs(tineBands(y, f.Modes, fft)[0] - bell)})
				drift = append(drift, phase(y, k, name, rank)...)
			}
			y, stats := m.render(rank, m.Models["both"], len(x))
			score("original", y, stats)
			r := sharedRoot(f.at(rank).Hz, m.Tine.Base.Models["both"].BarHz, 300, 10, 1.5)
			y, stats = m.supportRender(rank, r, len(x))
			score("stiff", y, stats)
			y, stats = aligned.render(m, rank, len(x))
			score("vertical", y, stats)
			y, stats = contact.render(m, rank, len(x))
			score("assembly", y, stats)
		}
		save("scores", rows)
		save("phase", drift)
	})
}
