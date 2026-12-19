package struck

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// The trace samples mass-normalized coordinates at the transition from
// the contact solver to free response. Units are fractions of initial
// hammer kinetic energy. omega in forkTransition is the damped frequency.
type mountHandoff struct {
	state          []forkCoordinate
	TimeMS, Hammer float64
	Modes          []float64
}

func (h *mountHandoff) capture(coords []forkCoordinate, n int, speed, velocity, mass float64) {
	h.state = slices.Clone(coords)
	h.TimeMS = 1000 * float64(n) / sr
	h.Hammer = velocity * velocity / (speed * speed)
	h.Modes = make([]float64, len(coords))
	for i, m := range coords {
		h.Modes[i] = (m.v*m.v + (m.omega*m.omega+m.decay*m.decay)*m.q*m.q) / (mass * speed * speed)
	}
}

type mountTrace struct {
	Handoff mountHandoff
	x, z    []float64
}
type mountReadout struct {
	strain  []float64
	loss    float64
	elastic bool
}

// At the tip, rigid motion is translation plus length times root slope.
// Change only the observation operator. The hammer always sees the full
// displacement at its own position.
func (v geometryContact) mountWeights(q mountReadout) ([]float64, []float64) {
	if !q.elastic {
		return v.primary, v.other
	}
	primary, cross := slices.Clone(v.primary), slices.Clone(v.other)
	s, c := math.Sincos(v.angle * math.Pi / 180)
	ref := v.modes[0].Tip
	for i, m := range v.modes {
		bend := m.Tip - (m.Root + m.length*m.Slope)
		if s != 0 && i >= v.lateralStart {
			cross[i] = bend / (s * ref)
		} else {
			primary[i] = bend / (c * ref)
		}
	}
	return primary, cross
}

type mountedFork struct {
	geometryContact
	strain []float64
}

func mountBasis(key int, pos, k float64) mountedFork {
	build := func(lateral bool) forkAssembly {
		a := bassDimensions[key].assembly(lateral)
		a.Rotation *= k / a.Translation
		a.Translation = k
		return a
	}
	a, b := build(false), build(true)
	basis := geometryBasis{a.geometryModes(96, pos), b.geometryModes(96, pos)}
	v := basis.contact(1.5, pos)
	strain := make([]float64, len(v.modes))
	for j, m := range v.modes {
		// Both planes have identical screw spacing and elastic constants.
		u := m.Root + a.SupportOffset*m.Slope
		strain[j] = (a.Translation*u*u + a.Rotation*m.Slope*m.Slope) / math.Pow(2*math.Pi*m.Hz, 2)
		kit.Assert(strain[j] >= 0 && strain[j] <= 1.000001, "invalid support energy")
	}
	return mountedFork{v, strain}
}

// Combine two solutions of the identical contact problem. A share of
// one cancels the entire projected root motion. The harp's true transfer
// function is unknown and may have frequency-dependent phase.
func (v mountedFork) pickup(m impactPatch, full, bend mountTrace, share float64) []float64 {
	f := m.Tine.Base.Orbit
	p := f.Fields["both"]
	p.Angle = v.angle
	x, z := slices.Clone(full.x), slices.Clone(full.z)
	if share != 0 {
		for j := range x {
			x[j] = (1-share)*x[j] + share*bend.x[j]
			z[j] = (1-share)*z[j] + share*bend.z[j]
		}
	}
	p.pickup(x, x, z, f.Fork.Gap, 4)
	return x
}

type mountFit struct {
	Stiffness, Loss float64
	KeyErrors       [3]float64
	Mean            float64
}
type mountTrial struct {
	Key, Rank                                                                  int
	Model                                                                      string
	Stiffness, Loss, Share, Spectral, Attack, Envelope, RippleError, BellError float64
}
type mountEnergy struct {
	Key, Rank                                                       int
	Model                                                           string
	Handoff                                                         mountHandoff
	Fundamental, FirstOvertone, Higher, Other, ElasticRMS, RigidRMS float64
}

func (v mountedFork) energy(k, rank int, name string, full, bend mountTrace) mountEnergy {
	e := mountEnergy{Key: k, Rank: rank, Model: name, Handoff: full.Handoff}
	for i, m := range v.modes {
		value := full.Handoff.Modes[i]
		switch m.Order {
		case -1:
			e.Other += value
		case 0:
			e.Fundamental += value
		case 1:
			e.FirstOvertone += value
		default:
			e.Higher += value
		}
	}
	s, c := math.Sincos(v.angle * math.Pi / 180)
	for i, x := range full.x[:opening] {
		e.ElasticRMS += math.Pow(c*bend.x[i], 2) + math.Pow(s*bend.z[i], 2)
		e.RigidRMS += math.Pow(c*(x-bend.x[i]), 2) + math.Pow(s*(full.z[i]-bend.z[i]), 2)
	}
	e.ElasticRMS = math.Sqrt(e.ElasticRMS / opening)
	e.RigidRMS = math.Sqrt(e.RigidRMS / opening)
	return e
}

func rhodesMount(args []string) {
	kit.Args(args, 3, 3, "rhodes-mount ZIP JOINT NEWDIR")
	root := workspace(args[2])
	kit.Check(os.Mkdir(root, 0700))
	z := kit.Must(zip.OpenReader(args[0]))
	defer z.Close()
	ix := etiCatalog(&z.Reader)
	keys := []int{28, 29, 45}
	save := func(name string, v any) {
		kit.Check(os.WriteFile(filepath.Join(root, name+".json"), kit.Must(json.Marshal(v)), 0600))
	}
	const length = sr * 6 / 5
	var patches [3]impactPatch
	var train [3][]gapFeatures
	kit.Parallel(3, 3, func(i int) {
		k := keys[i]
		var patch jointPatch
		kit.Check(json.Unmarshal(kit.Must(os.ReadFile(filepath.Join(args[1], fmt.Sprintf("%d.json", k)))), &patch))
		patches[i] = patch.Base
		for _, rank := range etiTrain[2] {
			train[i] = append(train[i], gapMeasure(ix[k][rank-1].decode(root, sr)[:length]))
		}
	})
	stiffness := []float64{1000, 3000, 10000, 30000, 100000, 300000, 1000000}
	losses := []float64{0, .04, .16, .4}
	grid := make([]mountFit, 0, len(stiffness)*len(losses))
	for _, k := range stiffness {
		for _, loss := range losses {
			grid = append(grid, mountFit{Stiffness: k, Loss: loss})
		}
	}
	kit.Parallel(len(stiffness)*3, 4, func(job int) {
		i, j := job%3, job/3
		m := patches[i]
		v := mountBasis(keys[i], m.Tine.Base.Orbit.Fork.Position, stiffness[j])
		for l, loss := range losses {
			var sum float64
			for h, rank := range etiTrain[2] {
				y, _ := v.renderMount(m, rank, length, mountReadout{v.strain, loss, false}, nil)
				sum += gapRelative(train[i][h].spectrum, gapMeasure(y).spectrum)
			}
			grid[j*len(losses)+l].KeyErrors[i] = sum / float64(len(train[i]))
		}
	})
	best := mountFit{Mean: math.Inf(1)}
	for i := range grid {
		g := &grid[i]
		g.Mean = kit.Mean(g.KeyErrors[:])
		if g.Mean < best.Mean {
			best = *g
		}
	}
	save("grid", grid)
	fmt.Println("training", best)
	kit.Parallel(3, 3, func(i int) {
		k, m := keys[i], patches[i]
		f := m.Tine.Base.Orbit.Fork
		fft := etiPowerWindow(4096, 8192)
		var trials []mountTrial
		var energy []mountEnergy
		var phase []rhodesDrift
		analyze := rhodesPhaseAnalyzer()
		original := mountBasis(k, f.Position, 1000)
		fit := original
		if best.Stiffness != 1000 {
			fit = mountBasis(k, f.Position, best.Stiffness)
		}
		save(fmt.Sprintf("%d-modes", k), map[string][]geometryMode{"original": original.modes, "fit": fit.modes})
		for _, rank := range etiHeldRanks(etiJob{key: k, ranks: jointDense}) {
			x := ix[k][rank-1].decode(root, sr)[:6*sr]
			ref := gapMeasure(x)
			bell := tineBands(x, f.Modes, fft)[0]
			target := supportRipple(x)
			phase = append(phase, analyze(x, k, "eti", rank)...)
			for j, v := range []mountedFork{original, fit} {
				name := []string{"original", "fit"}[j]
				setting := []mountFit{grid[0], best}[j]
				var full, bend mountTrace
				v.renderMount(m, rank, len(x), mountReadout{v.strain, setting.Loss, false}, &full)
				v.renderMount(m, rank, len(x), mountReadout{v.strain, setting.Loss, true}, &bend)
				kit.Assert(slices.Equal(full.Handoff.Modes, bend.Handoff.Modes), "observation changed modal energy")
				energy = append(energy, v.energy(k, rank, name, full, bend))
				for _, share := range []float64{0, .5, 1} {
					y := v.pickup(m, full, bend, share)
					kit.Assert(kit.Finite(y), "invalid mount output")
					err := ref.compare(gapMeasure(y))
					ripple := supportRipple(y)
					for idx := range ripple {
						ripple[idx] -= target[idx]
					}
					trials = append(trials, mountTrial{k, rank, name, setting.Stiffness, setting.Loss, share, err.spectral, err.attack, err.envelope, kit.RMS(ripple), math.Abs(tineBands(y, f.Modes, fft)[0] - bell)})
					phase = append(phase, analyze(y, k, fmt.Sprintf("%s-%.1f", name, share), rank)...)
				}
			}
		}
		save(fmt.Sprintf("%d-scores", k), trials)
		save(fmt.Sprintf("%d-energy", k), energy)
		save(fmt.Sprintf("%d-phase", k), phase)
	})
}
