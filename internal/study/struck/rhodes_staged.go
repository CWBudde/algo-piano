package struck

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

type stagedLoss struct{ Decay, Slope, MountLoss float64 }

func (p stagedLoss) rates(k int, strain float64) (float64, float64) {
	hz := kit.PitchHz(k)
	const dbScale = 20 / math.Ln10
	return dbScale * p.Decay * math.Pow(hz/110, p.Slope), dbScale * math.Pi * hz * p.MountLoss * strain
}

type stagedVoice struct {
	v   geometryContact
	m   impactPatch
	q   mountReadout
	ref map[int]float64
}

func (s stagedVoice) soft() float64 {
	return kit.NaNMedian([]float64{s.ref[6], s.ref[11], s.ref[16]})
}

// Fit low-level decay in log space to give bass and treble comparable
// influence. Use the actual support strain of the tracked fundamental.
func stageMechanics(keys []stagedVoice, base stagedLoss) stagedLoss {
	score := func(p stagedLoss) float64 {
		var err float64
		for i, key := range keys {
			k := i + 28
			if rhodesPanelHold(k) {
				continue
			}
			y := key.soft()
			if !(y > 0) {
				continue
			}
			a, b := p.rates(k, key.q.strain[0])
			err += math.Abs(math.Log((a + b) / y))
		}
		return err
	}
	best := base
	loss := score(best)
	for step := .4; step > .0005; step *= .5 {
		for range 8 {
			prev := best
			for _, sign := range []float64{-1, 1} {
				d := sign * step
				for j := range 3 {
					p := best
					switch j {
					case 0:
						p.Decay *= math.Exp(d)
					case 1:
						p.Slope = min(1.5, max(0., p.Slope+d))
					case 2:
						p.MountLoss = min(1., max(0., p.MountLoss+d))
					}
					if v := score(p); v < loss {
						best, loss = p, v
					}
				}
			}
			if best == prev {
				break
			}
		}
	}
	return best
}

func (s stagedVoice) motion(k, rank int, p stagedLoss) []float64 {
	m, q := s.m, s.q
	m.Tine.Base.Orbit.Fork.Damping = p.Decay * math.Pow(kit.PitchHz(k)/110, p.Slope)
	q.loss = p.MountLoss
	var t mountTrace
	s.v.renderMount(m, rank, decayLength, q, &t)
	return t.x
}

type stagedField struct{ Scale, Slope, Offset float64 }

func (p stagedField) read(k int, dst, x []float64, flux orbitFlux) {
	field := orbitField{Gap: 1, Offset: p.Offset}
	field.readFlux(dst, x, x, p.Scale*math.Pow(kit.PitchHz(k)/110, p.Slope), 4, flux)
}

// Include two preceding samples per disjoint frame so interpolation
// and differentiation give exactly the same samples as full replay.
const stageHead = 14400 + 4096

func stageExcerpt(x []float64) []float64 {
	y := make([]float64, stageHead, stageHead+len(decayStarts)*4098)
	copy(y, x[:stageHead])
	for _, i := range decayStarts {
		y = append(y, x[i-2:i+4096]...)
	}
	return y
}

func stageSpectral(s decayScore) float64 { return (3*s.Error + s.Late) / 4 }

func stagePickup(rows []pilotTarget, motion [][]float64, start stagedField, flux orbitFlux) (stagedField, float64) {
	starts := make([]int, len(decayStarts))
	for i := range starts {
		starts[i] = stageHead + 4098*i + 2
	}
	ranks := etiTrain[2]
	score := func(p stagedField) float64 {
		var costs [73]float64
		kit.Parallel(73, 8, func(i int) {
			if rhodesPanelHold(i + 28) {
				return
			}
			analyze := panelAnalyzer(starts...)
			y := make([]float64, stageHead+4098*len(starts))
			for j := range ranks {
				idx := i*len(ranks) + j
				p.read(i+28, y, motion[idx], flux)
				costs[i] += stageSpectral(decayMetric(rows[idx].Target, analyze(y)))
			}
		})
		return kit.Sum(costs[:]) / float64(49*len(ranks))
	}
	best, loss := start, score(start)
	for _, step := range []float64{.48, .32, .20, .12, .06, .03, .015} {
		for j := range 3 {
			center := best
			for _, d := range []float64{-step, step} {
				p := center
				switch j {
				case 0:
					p.Scale = min(4., max(.35, p.Scale*math.Exp(d)))
				case 1:
					p.Slope = min(1.2, max(0., p.Slope+d*.55))
				case 2:
					p.Offset = min(1.3, max(-.8, p.Offset+d))
				}
				if v := score(p); v < loss {
					best, loss = p, v
				}
			}
		}
		fmt.Println("field", step, best, loss)
	}
	return best, loss
}

func rhodesStaged(args []string) {
	kit.Args(args, 4, 4, "rhodes-staged REGISTER.json DECAY.json RATES.csv NEWDIR")
	var base registerParams
	kit.Check(json.Unmarshal(kit.Must(os.ReadFile(args[0])), &base))
	kit.Assert(base.Mount > 0 && base.SpringGrams[3] > 0, "invalid register parameters")
	targets := readPanelTargets(args[1], 228)
	keys := stageKeys(args[2], base)
	ranks := etiTrain[2]
	root := workspace(args[3])
	kit.Check(os.Mkdir(root, 0700))
	save := func(name string, v any) {
		kit.Check(os.WriteFile(filepath.Join(root, name+".json"), kit.Must(json.MarshalIndent(v, "", "  ")), 0600))
	}
	old := stagedLoss{base.Decay, .75, base.Loss}
	mech := stageMechanics(keys, old)
	save("mechanics", mech)
	fmt.Println("mechanics", old, mech)
	motions := make([][]float64, len(targets))
	kit.Parallel(73, 8, func(i int) {
		if rhodesPanelHold(i + 28) {
			return
		}
		for j, r := range ranks {
			motions[i*len(ranks)+j] = stageExcerpt(keys[i].motion(i+28, r, mech))
		}
	})
	initial := stagedField{base.Clearance, base.GapSlope, base.Offset}
	surface := surfaceField()
	legacy, lc := stagePickup(targets, motions, initial, orbitField.flux)
	spatial, sc := stagePickup(targets, motions, initial, surface)
	save("fields", struct {
		Inverse, Grooved           stagedField
		InverseScore, GroovedScore float64
	}{legacy, spatial, lc, sc})
	stageValidation(root, keys, targets, old, mech, initial, legacy, spatial, surface)
}

func stageValidation(root string, keys []stagedVoice, targets []pilotTarget, old, mech stagedLoss, initial, legacy, spatial stagedField, surface orbitFlux) {
	ranks := etiTrain[2]
	data := make([][]string, 1+len(targets)*3)
	data[0] = strings.Fields("key rank held field intrinsic_db_s support_db_s measured_db_s predicted_db_s spectral attack body tail late")
	kit.Parallel(73, 8, func(i int) {
		k := i + 28
		key := keys[i]
		analyze := panelAnalyzer(decayStarts...)
		fft := etiPowerWindow(4*etiHopSamples, etiResFFT)
		y := make([]float64, decayLength)
		for j, r := range ranks {
			idx := i*len(ranks) + j
			x := key.motion(k, r, mech)
			for h, spec := range []struct {
				name string
				p    stagedField
				flux orbitFlux
			}{{"original", initial, orbitField.flux}, {"inverse", legacy, orbitField.flux}, {"grooved", spatial, surface}} {
				loss := mech
				if h == 0 {
					loss = old
					spec.p.read(k, y, key.motion(k, r, old), spec.flux)
				} else {
					spec.p.read(k, y, x, spec.flux)
				}
				a, b := loss.rates(k, key.q.strain[0])
				cost := decayMetric(targets[idx].Target, analyze(y))
				z := kit.Scaled(y[:opening+12*etiHopSamples], 1/kit.RMS(y[:opening]))
				var levels [9]float64
				for j := range levels {
					levels[j] = dampingBand(fft(z[opening+j*etiHopSamples:]), kit.PitchHz(k))
				}
				row := []string{fmt.Sprint(k), fmt.Sprint(r), fmt.Sprint(rhodesPanelHold(k)), spec.name}
				for _, v := range []float64{a, b, key.ref[r], dampingRate(levels[:], -45), stageSpectral(cost), cost.Attack, cost.Body, cost.Tail, cost.Late} {
					row = append(row, fmt.Sprintf("%.9f", v))
				}
				data[1+idx*3+h] = row
			}
		}
	})
	writeGapCSV(filepath.Join(root, "comparison.csv"), data)
}

func stageKeys(path string, base registerParams) []stagedVoice {
	f := kit.Must(os.Open(path))
	rates := kit.Must(csv.NewReader(f).ReadAll())
	kit.Check(f.Close())
	kit.Assert(len(rates) > 1 && len(rates[0]) >= 6 && rates[0][5] == "early", "expected damping rates")
	keys := make([]stagedVoice, 73)
	for i := range keys {
		keys[i].ref = map[int]float64{}
	}
	for _, r := range rates[1:] {
		if r[3] != "H1" {
			continue
		}
		i := kit.Must(strconv.Atoi(r[0])) - 28
		keys[i].ref[kit.Must(strconv.Atoi(r[1]))] = kit.Must(strconv.ParseFloat(r[5], 64))
	}
	ranks := etiTrain[2]
	for _, s := range keys {
		for _, r := range ranks {
			_, ok := s.ref[r]
			kit.Assert(ok, "incomplete damping panel")
		}
	}
	control := tunedDecode(base, make([]float64, tunedDim))
	kit.Parallel(73, 8, func(i int) {
		keys[i].v, keys[i].m, keys[i].q, _ = control.voice(i+28, 48)
	})
	return keys
}
