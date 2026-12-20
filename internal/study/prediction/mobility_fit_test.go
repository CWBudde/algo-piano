package main

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/coupling"
)

// One physical support per fold. Fixed controls share it across folds.
// Only the unison under the hammer is active in mechanical proposals.
type mobilityBoard struct {
	Name   string
	Modes  []coupling.Mode
	Shapes map[int][]float64
	Gauge  bool                  `json:",omitempty"`
	Port   bool                  `json:",omitempty"`
	Split  map[int]mobilityBoard `json:",omitempty"`
}

func pilotBoard(mass float64) mobilityBoard {
	if mass == 0 {
		return mobilityBoard{Name: "fixed"}
	}
	b := mobilityBoard{Name: "pilot", Modes: coupling.Pilot(mass), Shapes: map[int][]float64{}}
	for key := 25; key <= 101; key++ {
		b.Shapes[key] = bodyShape(key, len(b.Modes))
	}
	return b
}

func (b mobilityBoard) motion(keys []calibration, i, v int, loss float64, bank bridgeBody) bodyTrace {
	shape := make([][]float64, len(keys))
	k := keys[i]
	if b.Split != nil {
		var ok bool
		b, ok = b.Split[k.Held]
		if !ok {
			panic("missing fold")
		}
	}
	for j, x := range keys {
		if x.Held != k.Held {
			panic("dynamic split")
		}
		shape[j] = b.Shapes[x.Key]
	}
	var h, f []float64
	var a coupling.Audit
	var mass []float64
	if b.Gauge {
		mass = make([]float64, len(keys))
		for j, x := range keys {
			mass[j] = coupling.ScaleMass(x.Key)
		}
	}
	if b.Port {
		h, f, a = coupling.StrikePort(keys, i, v, b.Modes, shape, loss, mass)
	} else if b.Gauge {
		h, f, a = coupling.StrikeMass(keys, i, v, b.Modes, shape, loss, mass)
	} else {
		h, f, a = coupling.StrikeSupport(keys, i, v, b.Modes, shape, loss)
	}
	if !(a.MaxResidual < 1e-10 && a.Input > 0 && a.Work > 0 && a.FeltStored == 0 && a.Lost >= 0 && a.FeltLoss >= 0) {
		panic(fmt.Sprintf("work balance %+v", a))
	}
	if bank.Impact != nil {
		bank.Impact.apply(k, v, h, f)
	}
	return bodyTrace{force: f, impact: h, audit: a}
}

type mobilityStage struct {
	Steps, Paths int
	Arm          string
	NoLoad       bool
}

type mobilityFit struct {
	Parent  string
	State   fieldState
	Train   []float64
	MaxWork float64
	Runs    int
}

type mobilityTrial struct {
	k                     calibration
	cost, work, objective float64
	runs                  int
}

// Each proposal sees the two training observations for just its own
// key and omitted dynamic. Paths keep independent filters and RNGs.
func (b mobilityBoard) searchTrial(r *mobilityTrial, seed calibration, parent fieldState, pairs []trainingPair, spec mobilityStage, stage, j int) {
	i := j % 72

	best := parent.Keys[i]
	if spec.NoLoad {
		best.Strength = 0
	}
	bank := parent.Bodies[i]
	filter := bank.filter(best)
	defer filter.plan.Close()

	cost := func(x calibration) float64 {
		var score float64
		for _, p := range pairs {
			if p.velocity == x.Held {
				panic("held dynamic in search")
			}
			tr := b.motion([]calibration{x}, 0, p.velocity, 0, bank)
			r.work = max(r.work, tr.audit.MaxResidual)
			y := filter.apply(tr.force, tr.impact)
			score += .5 * (actionLoss{}).score(actionTake{trainingPair: p}, y)
			r.runs++
		}
		if !(score >= 0 && score < math.Inf(1)) {
			panic("invalid objective")
		}
		return score
	}
	if spec.Arm == "simplex" {
		r.k, r.cost, r.objective = b.simplex(best, seed, j/72, spec.Steps, parent.Training[i]+.02, cost, &r.work)
		return
	}
	if spec.Arm == "valley" || spec.Arm == "level" {
		r.k, r.cost, r.objective = b.valley(best, seed, j, spec.Steps, parent.Training[i]+.02, cost, &r.work, spec.Arm == "level")
		return
	}
	arm := spec.Arm
	steps := spec.Steps
	fine := arm == "fine"
	retry := arm == "retry" || fine
	repair := (arm == "repair" || retry) && best.Key >= 81
	treble := arm == "plain" || arm == "smooth" || arm == "repair" || retry
	if treble {
		arm = "strike"
		if retry {
			arm = "locked"
		}
		if best.Key < 81 {
			steps = 0
		}
	}
	penalize := func(x calibration, score float64) float64 {
		if spec.Arm == "smooth" && x.Key >= 81 {
			rough, work := b.roughness(x)
			r.work = max(r.work, work)
			score += .02 * rough
		}
		return score
	}
	score := cost(best)
	objective := penalize(best, score)
	limit := score + .02
	if repair {
		objective = b.jump(best, math.Inf(1), &r.work)
		if retry {
			limit = parent.Training[i] + .02
			if score > limit+1e-12 {
				panic("retry budget")
			}
			if objective > 2.75 && j >= 72 {
				// Leave enough margin for a change of excitation to be
				// followed by a compensating change of the string losses.
				objective += 100 * max(0, score-limit+.012)
			}
		}
	}
	rng := rand.New(rand.NewPCG(uint64(j), uint64(57273+stage)))
	for n := range steps {
		if repair && objective <= 2.75 {
			break
		}
		scale := math.Exp2(-4 * float64(n) / float64(spec.Steps))
		x := best
		switch {
		case fine && n%2 == 0:
			x = contactMove(best, rng, scale)
		case stage == 0 && n < 8:
			x = fundamentalShift(seed, []float64{-2, 2, -5, 5, -10, 10, -.75, .75}[n])
		case n%5 == 3:
			offset := 1200 * math.Log2(best.Hz/seed.Hz)
			next := kit.Clip(offset+(2*rng.Float64()-1)*4*scale, -12, 12)
			x = fundamentalShift(best, next-offset)
		default:
			x = bridgeMutate(best, rng, arm, scale)
		}
		if spec.NoLoad {
			x.Strength = 0
		}
		x = nominalMass(x, seed)
		if x == best {
			continue
		}
		c := cost(x)
		if repair {
			if c <= limit {
				peak := b.jump(x, objective, &r.work)
				if retry && j >= 72 && peak > 2.75 {
					peak += 100 * max(0, c-limit+.012)
				}
				if peak < objective {
					best, score, objective = x, c, peak
				}
			}
		} else if q := penalize(x, c); q < objective {
			best, score, objective = x, c, q
		}
	}
	if retry && repair && j >= 72 && objective > 2.75 {
		objective = b.jump(best, math.Inf(1), &r.work)
	}
	r.k, r.cost, r.objective = best, score, objective
}

func (b mobilityBoard) fit(t *testing.T, dir, label string, original, parent fieldState, train [][]trainingPair, spec mobilityStage, stage int) mobilityFit {
	t.Helper()
	checkIdentificationSplit(parent.Keys, train)
	hash := campaignHash([]any{"mobility-1", b, original, parent, spec, stage})
	path := filepath.Join(dir, "mobility-"+label+".json")
	start := time.Now()
	fit := mobilityFit{Parent: hash, State: parent.fork(), Train: make([]float64, 72)}
	if file, err := os.ReadFile(path); err == nil {
		var f struct {
			Fit    mobilityFit
			Digest string
		}
		kit.Check(json.Unmarshal(file, &f))
		if f.Digest != campaignHash(f.Fit) || f.Fit.Parent != hash {
			t.Fatal("stale fit", label)
		}
		fit = f.Fit
	} else {
		if !os.IsNotExist(err) || os.Getenv("MOBILITY_REPLAY") == "1" {
			t.Fatal(err)
		}
		trials := make([]mobilityTrial, 72*spec.Paths)
		kit.Parallel(len(trials), runtime.GOMAXPROCS(0), func(j int) {
			i := j % 72
			b.searchTrial(&trials[j], original.Keys[i], parent, train[i], spec, stage, j)
		})
		minima := make([]float64, 72)
		for j, r := range trials {
			i := j % 72
			fit.MaxWork = max(fit.MaxWork, r.work)
			fit.Runs += r.runs
			if j < 72 || r.objective < minima[i] {
				minima[i] = r.objective
				fit.Train[i], fit.State.Keys[i] = r.cost, r.k
			}
		}
	}
	if !fit.State.coherent("arc", 12) || len(fit.State.Keys) != 72 || len(fit.Train) != 72 || !kit.Finite(fit.Train) || !(fit.MaxWork < 1e-10) {
		t.Fatal("invalid calibration")
	}
	for i, x := range fit.State.Keys {
		seed := original.Keys[i]
		if x.Count != seed.Count || math.Abs(1200*math.Log2(x.Hz/seed.Hz)) > 12+1e-8 || math.Abs(x.B*x.Hz*x.Hz/(1+x.B)-seed.B*seed.Hz*seed.Hz/(1+seed.B)) > 1e-8 || spec.NoLoad && x.Strength != 0 {
			t.Fatal("mobility drift")
		}
		x.Hz, x.B = seed.Hz, seed.B
		if !multiBounds(x, seed) {
			t.Fatal("out of bounds", i, x)
		}
	}
	if _, err := os.Stat(path); os.IsNotExist(err) {
		kit.Check(os.WriteFile(path+".tmp", kit.Must(json.Marshal(struct {
			Fit    mobilityFit
			Digest string
		}{fit, campaignHash(fit)})), 0600))
		kit.Check(os.Rename(path+".tmp", path))
	}
	t.Log("fit", label, kit.Mean(fit.Train), fit.MaxWork, fit.Runs, time.Since(start))
	return fit
}

// Predict only after the stage completes. The remainder of the run does
// not read these scores, including when a stage resumes from a checkpoint.
func (b mobilityBoard) run(t *testing.T, dir string, d actionInput, stages []mobilityStage) {
	seed := loadField(dir, "loop-07-strike")
	r := seed
	train := d.Data.training()
	for j, s := range stages {
		name := fmt.Sprintf("%s-%02d", b.Name, j)
		fit := b.fit(t, dir, name, seed, r, train, s, j)
		r = fit.State
		b.check(t, dir, name, d, fit)
	}
}

func longSchedule() []mobilityStage {
	return []mobilityStage{{64, 1, "locked", false}, {128, 1, "locked", false}, {256, 1, "locked", false}}
}

func TestMobilityReference(t *testing.T) {
	dir, d, _ := fieldInput(t)
	for _, m := range []float64{0, 40.96} {
		pilotBoard(m).run(t, dir, d, longSchedule())
	}
}

func (b mobilityBoard) check(t *testing.T, dir, name string, d actionInput, fit mobilityFit) {
	r := fit.State
	rows := make([]observation, 72)
	train := d.Data.training()
	kit.Parallel(len(rows), runtime.GOMAXPROCS(0), func(i int) {
		k, bank := r.Keys[i], r.Bodies[i]
		tr := b.motion([]calibration{k}, 0, k.Held, 0, bank)
		y := bank.mix(k, tr.force, tr.impact)
		ref := d.Data.Targets[k.Key][slices.Index(grandGrid, k.Held)]
		spectra := decaySpectra(y)
		m, a, s := distance(ref.Mono, spectra)
		p, _, _ := distance(ref.Power, spectra)
		rows[i] = observation{Key: k.Key, Held: k.Held, Solver: "solo", Score: .5 * (m + p), Mono: m, Power: p, Attack: a, Sustain: s, Cents: math.Abs(campaignPitch(y, k.Key) - d.Held[i].Pitch), Decay: math.Abs(campaignDecay(y) - d.Held[i].Decay), Excess: tr.audit.MaxResidual}
		var direct float64
		for _, x := range train[i] {
			z := b.motion([]calibration{k}, 0, x.velocity, 0, bank)
			direct += .5 * (actionLoss{}).score(actionTake{trainingPair: x}, bank.mix(k, z.force, z.impact))
		}
		if !(math.Abs(direct-fit.Train[i]) < 1e-9) {
			panic(fmt.Sprintf("training replay %d %.14g vs %.14g", i, direct, fit.Train[i]))
		}
	})
	t.Log(name, summarize(rows))
	path := filepath.Join(dir, "solo-"+name+".json")
	data := kit.Must(json.Marshal(rows))
	if old, err := os.ReadFile(path); err == nil {
		if !slices.Equal(old, data) {
			t.Fatal("solo replay drift", name)
		}
		return
	} else if !os.IsNotExist(err) || os.Getenv("MOBILITY_REPLAY") == "1" {
		t.Fatal(err)
	}
	kit.Check(os.WriteFile(path+".tmp", data, 0600))
	kit.Check(os.Rename(path+".tmp", path))
}
