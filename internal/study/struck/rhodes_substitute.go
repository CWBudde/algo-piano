package struck

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Fixed carriers after hammer separation. Quadratures use the original
// handoff amplitude and free envelope, including the energy term.
type subCarrier struct {
	Before, Hz, Loss  float64
	Matched           bool
	Real, Imag, Extra float64
	a, b              []float64
}

func subFrequencies(ref []float64, key int, state []forkCoordinate) []subCarrier {
	pitch := gapPitch(ref[:pilotLength], key)
	const n = 65536
	step := float64(sr) / n
	spec := etiPowerWindow(opening, n)(ref[:opening])
	floor := kit.Peak(spec) * 1e-5
	modes := make([]subCarrier, len(state))
	taken := map[int]bool{int(math.Round(pitch / step)): true}
	for j, m := range state {
		hz := m.omega / (2 * math.Pi)
		c := subCarrier{Before: hz, Hz: hz, Loss: m.decay, Real: 1}
		if j == 0 {
			c.Hz, c.Matched = pitch, true
		} else {
			// A local output peak may be a pickup harmonic, so this is a
			// frequency hypothesis only. Never add modes to match extra lines.
			radius := min(.04*hz, 35.)
			best := floor
			bin := 0
			for i := max(2, int(math.Ceil((hz-radius)/step))); float64(i)*step <= hz+radius; i++ {
				if spec[i] <= best || spec[i] <= spec[i-1] || spec[i] <= spec[i+1] {
					continue
				}
				duplicate := false
				for b := range taken {
					if math.Abs(float64(b-i))*step < 5 {
						duplicate = true
					}
				}
				if !duplicate {
					best, bin = spec[i], i
				}
			}
			if bin != 0 {
				off, flag := etiPeakHz(spec[bin-1:bin+2], step)
				if flag == "" {
					c.Hz, c.Matched = float64(bin-1)*step+off, true
					taken[bin] = true
				}
			}
		}
		modes[j] = c
	}
	return modes
}

// Keep motion during contact. A short raised cosine joins inferred
// free motion without a displacement step at the pickup.
func subBasis(trace mountTrace, v geometryContact, gap float64, modes []subCarrier) ([]float64, int) {
	start := int(math.Round(trace.Handoff.TimeMS * sr / 1000))
	fixed := kit.Scaled(trace.x, 1/gap)
	n := len(fixed) - start
	scale := trace.Handoff.state[0].omega / (.5 * forkParticipation(0, .18) * gap)
	for i, m := range trace.Handoff.state {
		c := &modes[i]
		if !c.Matched {
			continue
		}
		gain := scale * v.primary[i]
		orig := make([]float64, n)
		ringImpact(orig, m, gain, resonatorParams{}, i == 0)
		u, b := m.q, (m.v+m.decay*m.q)/m.omega
		// Preserve the energy-dependent baseline envelope when changing
		// only frequency. Rotate the state by a quarter cycle for quadrature.
		w := 2 * math.Pi * c.Hz
		m.energyLoss *= math.Pow(m.omega/w, 2)
		m.omega = w
		m.v = b*w - m.decay*u
		c.a, c.b = make([]float64, n), make([]float64, n)
		ringImpact(c.a, m, gain, resonatorParams{}, i == 0)
		m.q, m.v = -b, u*w+m.decay*b
		ringImpact(c.b, m, gain, resonatorParams{}, i == 0)
		for j := range n {
			t := 1.
			if j < sr/250 {
				t = .5 - .5*math.Cos(math.Pi*float64(j)/(sr/250))
			}
			fixed[start+j] -= t * orig[j]
			c.a[j] *= t
			c.b[j] *= t
		}
	}
	return fixed, start
}

type subMotion struct {
	fixed  []float64
	start  int
	modes  []subCarrier
	offset float64
}

func (s subMotion) render() ([]float64, []float64) {
	x := slices.Clone(s.fixed)
	for _, c := range s.modes {
		if !c.Matched {
			continue
		}
		weight, step := 1., math.Exp(-c.Extra/sr)
		for i, a := range c.a {
			x[s.start+i] += weight * (c.Real*a + c.Imag*c.b[i])
			weight *= step
		}
	}
	y := make([]float64, len(x))
	orbitField{Offset: s.offset, Gap: 1}.pickup(y, x, x, 1, 4)
	return x, y
}

// Two real quadratures per matched mode on the first 200 ms. The
// next step freezes them and permits one bounded exponential change
// per mode. No frame-by-frame coefficients or phase trajectories.
func (s subMotion) fit(ref []float64, decay bool) {
	n := opening
	if decay {
		n = pilotLength
	}
	obj := subObjective(ref[:n], !decay)
	x, y, g := make([]float64, n), make([]float64, n), make([]float64, n)
	left, right := make([]float64, n), make([]float64, n)
	cols := make([][]float64, len(s.modes))
	for j, c := range s.modes {
		if c.Matched {
			cols[j] = make([]float64, n-s.start)
		}
	}
	eval := func(p, grad []float64) float64 {
		copy(x, s.fixed)
		for j, c := range s.modes {
			if !c.Matched {
				continue
			}
			u, b := c.Real, c.Imag
			d := 0.
			if decay {
				d = max(-40., c.Loss*math.Expm1(p[j]))
			} else {
				u += p[2*j]
				b += p[2*j+1]
			}
			weight, step := 1., math.Exp(-d/sr)
			for i := range cols[j] {
				val := weight * (u*c.a[i] + b*c.b[i])
				x[s.start+i] += val
				cols[j][i] = val
				weight *= step
			}
		}
		subFlux(x, y, left, right, s.offset)
		loss := obj(y, g)
		subAdjoint(g, left, right)
		for j, c := range s.modes {
			if !c.Matched {
				continue
			}
			if decay {
				for i, val := range cols[j] {
					grad[j] -= float64(i) * val * g[s.start+i]
				}
				grad[j] *= c.Loss * math.Exp(p[j]) / sr
				if c.Loss*math.Expm1(p[j]) <= -40 {
					grad[j] = 0
				}
			} else {
				grad[2*j] = kit.Dot(g[s.start:], c.a)
				grad[2*j+1] = kit.Dot(g[s.start:], c.b)
			}
		}
		return loss
	}
	size := 2 * len(s.modes)
	if decay {
		size /= 2
	}
	p := subSearch(size, 28, .085, eval)
	for j := range s.modes {
		c := &s.modes[j]
		if decay {
			c.Extra = max(-40., c.Loss*math.Expm1(p[j]))
		} else {
			c.Real += p[2*j]
			c.Imag += p[2*j+1]
		}
	}
}

func subStrike(k, r int, ref []float64, v geometryContact, m impactPatch, q mountReadout, loss modeLoss) ([][]float64, []subCarrier, orbitField) {
	var tr mountTrace
	v.renderLoss(m, r, len(ref), q, &tr, &loss)
	orbit := m.Tine.Base.Orbit
	gap := orbit.Fork.Gap
	field := orbit.Fields["both"]
	base := make([]float64, len(ref))
	field.pickup(base, tr.x, tr.z, gap, 4)
	modes := subFrequencies(ref, k, tr.Handoff.state)
	fixed, start := subBasis(tr, v, gap, modes)
	motion := subMotion{fixed, start, modes, field.Offset}
	_, freq := motion.render()
	motion.fit(ref, false)
	_, phase := motion.render()
	motion.fit(ref, true)
	x, decay := motion.render()
	pickup, fit := subPickup(x, ref, field.Offset)
	return [][]float64{ref, base, freq, phase, decay, pickup}, modes, fit
}

var subNames = []string{"recording", "physical", "frequencies", "excitation", "decay", "pickup", "1152"}

func subKeys() []int {
	var keys []int
	for k := 28; k <= 100; k++ {
		if rhodesPanelHold(k) || slices.Contains(etiDiagnosisKeys, k) {
			keys = append(keys, k)
		}
	}
	return keys
}

func subRead(path string) []float64 {
	b := kit.Must(os.ReadFile(path))
	kit.Assert(len(b) > 56 && string(b[:4]) == "RIFF" && string(b[48:52]) == "data", "invalid diagnostic audio")
	return kit.Float32s(b[56:])
}

func subScores(signals [][]float64) [][]float64 {
	x := signals[0]
	ref := gapMeasure(x)
	early := gapSpectrum(kit.Scaled(x[:pilotLength], 1/kit.RMS(x[:opening])), 4096)
	late := gapSpectrum(kit.Scaled(x[pilotLength:], 1/kit.RMS(x[:opening])), 4096)
	var rows [][]float64
	for _, y := range signals[1:] {
		kit.Assert(kit.Finite(y) && len(y) == len(x), "invalid reconstruction")
		e := ref.compare(gapMeasure(y))
		pred := kit.Scaled(y, 1/kit.RMS(y[:opening]))
		rows = append(rows, []float64{e.spectral, e.attack, gapRelative(early, gapSpectrum(pred[:pilotLength], 4096)), gapRelative(late, gapSpectrum(pred[pilotLength:], 4096)), e.envelope, etiResidualDB(x, kit.Sub(x, kit.Scaled(pred, kit.RMS(x[:opening]))))})
	}
	return rows
}

func rhodesSubstitute(args []string) {
	kit.Args(args, 5, 5, "rhodes-substitute ZIP REGISTER.json SELECTED.json CAPACITY_LISTENING NEWDIR")
	z := kit.Must(zip.OpenReader(args[0]))
	defer z.Close()
	ix := etiCatalog(&z.Reader)
	var base registerParams
	var law modeLoss
	kit.Check(json.Unmarshal(kit.Must(os.ReadFile(args[1])), &base))
	kit.Check(json.Unmarshal(kit.Must(os.ReadFile(args[2])), &law))
	kit.Assert(law.Tine110 > 0 && base.Mount > 0, "invalid fits")
	p := tunedDecode(base, make([]float64, tunedDim))
	root := workspace(args[4])
	kit.Check(os.Mkdir(root, 0700))
	keys := subKeys()
	data := make([][][]string, len(keys))
	kit.Parallel(len(keys), 4, func(i int) {
		k := keys[i]
		v, m, q, _ := p.voice(k, 48)
		for _, rank := range etiCapacityRanks {
			id := fmt.Sprintf("%d-%d-", k, rank)
			ref := ix[k][rank-1].decode(os.TempDir(), sr)
			ref = ref[:min(len(ref), 6*sr)]
			signals, modes, field := subStrike(k, rank, ref, v, m, q, law)
			for j, y := range signals {
				kit.Assert(kit.Finite(y) && kit.Peak(y) > 0, "invalid signal")
				kit.Check(os.WriteFile(filepath.Join(root, id+subNames[j]+".wav"), etiFloatWAV(y, 1), 0600))
			}
			if slices.Contains(etiDiagnosisKeys, k) {
				old := etiAdaptiveAudio(kit.Must(os.ReadFile(filepath.Join(args[3], id+"0.wav"))))
				kit.Assert(len(old) == len(ref) && kit.Dot(old, ref)/(kit.Norm(old)*kit.Norm(ref)) > .999999, "mismatched recording")
				signals = append(signals, etiAdaptiveAudio(kit.Must(os.ReadFile(filepath.Join(args[3], id+"1152.wav")))))
			}
			kit.Check(os.WriteFile(filepath.Join(root, id+"settings.json"), kit.Must(json.MarshalIndent(struct {
				Modes  []subCarrier
				Pickup orbitField
			}{modes, field}, "", "  ")), 0600))
			for j, values := range subScores(signals) {
				row := []string{fmt.Sprint(k), fmt.Sprint(rank), subNames[j+1]}
				for _, x := range values {
					row = append(row, fmt.Sprintf("%.7f", x))
				}
				data[i] = append(data[i], row)
			}
			fmt.Println(id, len(modes))
		}
	})
	rows := [][]string{strings.Fields("key rank stage spectrum attack opening forecast envelope_db residual_db")}
	for _, group := range data {
		rows = append(rows, group...)
	}
	writeGapCSV(filepath.Join(root, "comparison.csv"), rows)
}
