package struck

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Fraction of elastic energy in each part of a mass-normalized mode.
type modeStrain struct{ Tine, Bar, Translation, Rotation float64 }
type modeLoss struct{ Tine110, Slope, Bar, Translation, Rotation, Energy float64 }

func (p modeLoss) rates(w float64, s modeStrain) (float64, float64) {
	tine := p.Tine110 * math.Pow(w/(2*math.Pi*110), p.Slope) * s.Tine
	mount := w * .5 * (p.Translation*s.Translation + p.Rotation*s.Rotation)
	return tine + p.Bar*s.Bar + mount, p.Energy * tine * s.Tine
}

// Free amplitude A satisfies dA/dt = -(d + b*A²)*A. Here A is
// angular frequency times modal displacement amplitude. The extra
// dissipation uses actual handoff amplitude, not recording level.
// Integrate the nonlinear envelope exactly at 5 ms boundaries and
// use exponential interpolation inside each block.
func ringEnergyLoss(out []float64, m forkCoordinate, gain float64) {
	u, v := m.q, (m.v+m.decay*m.q)/m.omega
	for len(out) > 0 {
		n := min(sr/200, len(out))
		dt := float64(n) / sr
		integral := 2 * dt
		if m.decay > 0 {
			integral = -math.Expm1(-2*m.decay*dt) / m.decay
		}
		extra := m.energyLoss * m.omega * m.omega * (u*u + v*v)
		loss := m.decay + .5*math.Log1p(extra*integral)/dt
		r := math.Exp(-loss / sr)
		s, c := math.Sincos(m.omega / sr)
		q, next := gain*u, gain*r*(u*c+v*s)
		for i := range out[:n] {
			out[i] += q
			q, next = next, 2*r*c*next-r*r*q
		}
		s, c = math.Sincos(m.omega * dt)
		g := math.Exp(-loss * dt)
		u, v = g*(c*u+s*v), g*(c*v-s*u)
		out = out[n:]
	}
}

func lossPanel(keys []stagedVoice, targets []pilotTarget, p *modeLoss, validate bool) []decayScore {
	ranks := etiTrain[2]
	scores := make([]decayScore, len(targets))
	kit.Parallel(73, 9, func(i int) {
		if !validate && rhodesPanelHold(i+28) {
			return
		}
		s := keys[i]
		analyze := panelAnalyzer(decayStarts...)
		for j, r := range ranks {
			y, _ := s.v.renderLoss(s.m, r, decayLength, s.q, nil, p)
			idx := i*len(ranks) + j
			c := decayMetric(targets[idx].Target, analyze(y))
			c.Key, c.Rank = i+28, r
			scores[idx] = c
		}
	})
	return scores
}

func fitModeLoss(keys []stagedVoice, targets []pilotTarget, start modeLoss) modeLoss {
	eval := func(p modeLoss) float64 {
		var sum float64
		count := 0
		for _, s := range lossPanel(keys, targets, &p, false) {
			if s.Key == 0 {
				continue
			}
			sum += stageSpectral(s)
			count++
		}
		kit.Assert(count == 49*9 && !math.IsNaN(sum) && !math.IsInf(sum, 0), "invalid training panel")
		return sum / float64(count)
	}
	best := start
	score := eval(best)
	fmt.Println("start", best, score)
	t := time.Now()
	for _, step := range []float64{.7, .4, .22, .12, .06, .03} {
		for i := range 5 {
			center := best
			for _, d := range []float64{-step, step} {
				p := center
				switch i {
				case 0:
					p.Tine110 *= math.Exp(d)
				case 1:
					p.Slope = min(1.5, max(0., p.Slope+.5*d))
				case 2:
					p.Bar *= math.Exp(d)
				case 3:
					p.Translation = min(1., p.Translation*math.Exp(d))
				case 4:
					p.Rotation = min(1., p.Rotation*math.Exp(d))
				}
				if v := eval(p); v < score {
					best, score = p, v
				}
			}
		}
		fmt.Println("linear", step, best, score, time.Since(t))
	}
	return best
}

// Compare observed and predicted early H1 contrasts using the same
// strong and soft groups as the damping audit. No mechanical or
// pickup parameters are re-estimated during this scalar sweep.
func lossContrasts(keys []stagedVoice, p *modeLoss, validate bool) [][2]float64 {
	rows := make([][2]float64, 73)
	kit.Parallel(73, 9, func(i int) {
		k := i + 28
		if !validate && (k < 64 || rhodesPanelHold(k)) {
			return
		}
		key := keys[i]
		var observed, predicted [2][]float64
		fft := etiPowerWindow(4*etiHopSamples, etiResFFT)
		for _, rank := range []int{1, 6, 11, 31, 36, 42} {
			side := 0
			if rank > 11 {
				side = 1
			}
			x, _ := key.v.renderLoss(key.m, rank, opening+12*etiHopSamples, key.q, nil, p)
			z := kit.Scaled(x, 1/kit.RMS(x[:opening]))
			var levels [9]float64
			for j := range levels {
				levels[j] = dampingBand(fft(z[opening+j*etiHopSamples:]), kit.PitchHz(k))
			}
			observed[side] = append(observed[side], key.ref[rank])
			predicted[side] = append(predicted[side], dampingRate(levels[:], -45))
		}
		rows[i] = [2]float64{dampingContrast(observed), dampingContrast(predicted)}
	})
	return rows
}

func rhodesModalLoss(args []string) {
	kit.Args(args, 4, 4, "rhodes-modal-loss REGISTER.json DECAY.json RATES.csv NEWDIR")
	var base registerParams
	kit.Check(json.Unmarshal(kit.Must(os.ReadFile(args[0])), &base))
	kit.Assert(base.Mount > 0 && base.Loss > 0 && base.Decay > 0, "invalid register parameters")
	targets := readPanelTargets(args[1], 228)
	root := workspace(args[3])
	kit.Check(os.Mkdir(root, 0700))
	save := func(name string, v any) {
		kit.Check(os.WriteFile(filepath.Join(root, name+".json"), kit.Must(json.MarshalIndent(v, "", "  ")), 0600))
	}
	keys := stageKeys(args[2], base)
	linear := fitModeLoss(keys, targets, modeLoss{base.Decay, .75, 2, base.Loss, base.Loss, 0})
	save("linear", linear)
	var sweep []struct{ Energy, MAE float64 }
	best := math.Inf(1)
	selected := linear
	for _, e := range []float64{0, .25, 1, 4, 16, 64, 256} {
		p := linear
		p.Energy = e
		sum := 0.
		for i, v := range lossContrasts(keys, &p, false) {
			if i+28 >= 64 && !rhodesPanelHold(i+28) {
				sum += math.Abs(v[1] - v[0])
			}
		}
		mae := sum / 25
		kit.Assert(!math.IsNaN(mae) && !math.IsInf(mae, 0), "missing upper-register contrast at energy %g", e)
		fmt.Println("energy", e, mae)
		sweep = append(sweep, struct{ Energy, MAE float64 }{e, mae})
		if mae < best {
			best, selected = mae, p
		}
	}
	save("sweep", sweep)
	save("selected", selected)
	data := [][]string{strings.Fields("key rank held model spectral attack body tail late")}
	contrasts := [][]string{strings.Fields("key held model measured predicted")}
	for _, spec := range []struct {
		name string
		law  *modeLoss
	}{{"original", nil}, {"linear", &linear}, {"energy", &selected}} {
		if spec.name == "energy" && selected.Energy == 0 {
			continue
		}
		for _, s := range lossPanel(keys, targets, spec.law, true) {
			row := []string{fmt.Sprint(s.Key), fmt.Sprint(s.Rank), fmt.Sprint(rhodesPanelHold(s.Key)), spec.name}
			for _, v := range []float64{stageSpectral(s), s.Attack, s.Body, s.Tail, s.Late} {
				row = append(row, fmt.Sprintf("%.9f", v))
			}
			data = append(data, row)
		}
		for i, v := range lossContrasts(keys, spec.law, true) {
			contrasts = append(contrasts, []string{fmt.Sprint(i + 28), fmt.Sprint(rhodesPanelHold(i + 28)), spec.name, fmt.Sprint(v[0]), fmt.Sprint(v[1])})
		}
	}
	writeGapCSV(filepath.Join(root, "comparison.csv"), data)
	writeGapCSV(filepath.Join(root, "contrasts.csv"), contrasts)
}

// Optional replacement for the linear tine term. A mass-proportional
// viscous load on the tine assembly weights kinetic participation.
// Constant material loss angle weights elastic participation and omega.
// Retain the original nonlinear term independently of these rates.
type tineDissipation struct{ viscous, structural110 float64 }

func (d tineDissipation) rates(p modeLoss, m geometryMode, w float64) (float64, float64) {
	_, extra := p.rates(w, m.strain)
	p.Tine110 = 0
	other, _ := p.rates(w, m.strain)
	return other + d.viscous*m.TineFraction + d.structural110*(w/(turn*110))*m.strain.Tine, extra
}
