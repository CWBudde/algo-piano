package coupling

import (
	"math"

	"github.com/cwbudde/algo-piano/internal/study/prediction/physical"
)

// Wires translates a campaign key to a fixed 1/2/3 wire geometry. On
// changing count use equal spacing about the nominal tuning, retaining
// the outer span when available. Group mass follows the study's estimate.
// The bridge here replaces the old one-pole feedback. The calibrated
// microphone gains, clearance, and coupling tilt never enter this load.
func Wires(k physical.CampaignKey, shape []float64) []Wire {
	n := wireCount(k.Key)
	if k.Count != n {
		k.Skew = 0
		if k.Count == 1 {
			k.Cents = .85
		}
	}
	mass := .012 * math.Pow(260/k.Hz, .65) / float64(n)
	width := [...]float64{0, 0, .008, .008, .024}[k.Hammer]
	wires := make([]Wire, n)
	for i := range n {
		x := 0.
		if n > 1 {
			x = 2*float64(i)/float64(n-1) - 1
		}
		cents := k.Cents * x
		if n == 3 {
			cents += [3]float64{k.Skew, -2 * k.Skew, k.Skew}[i]
		}
		hz := k.Hz * math.Exp2(cents/1200)
		w := Wire{Mass: mass, B: k.B, Position: k.Position, Width: width, Shape: shape}
		for j := 1.; j <= 128; j++ {
			f := hz * j * math.Sqrt((1+k.B*j*j)/(1+k.B))
			if f > 18000 {
				break
			}
			loss := k.Base*math.Exp(k.LossTilt*x) + k.Slope*f*f/1e6
			loss -= hz * math.Log1p((k.Weight*math.Cos(2*math.Pi*f*float64(k.Lag)/48000)-math.Abs(k.Weight))/hz)
			w.Partials = append(w.Partials, Partial{f, loss})
		}
		wires[i] = w
	}
	return wires
}

// Pilot returns the eight nominal study board resonances at a common
// assumed effective modal mass in kg. These are illustrative values.
func Pilot(mass float64) []Mode {
	// Use the existing eight resonances and nominal decay times as test
	// values. No microphone weights enter the vibrating body.
	hz := [...]float64{91, 149, 263, 387, 529, 796, 1054, 1589}
	t60 := [...]float64{.75, .64, .55, .42, .39, .32, .24, .18}
	bank := make([]Mode, len(hz))
	for i, f := range hz {
		bank[i] = Mode{f, mass, math.Log(1000) / t60[i]}
	}
	return bank
}

// Impulse renders one second of body velocities in m/s at 48 kHz, indexed
// by mode then sample. The excitation is 1 N total for one sample, divided
// equally over the source unison. Source is a zero-based index into keys.
// Shape has one row per key and a column per mode. ReceiverLoss (1/s) adds
// modal damping only to the non-source wires. Pass just the source key to
// omit sympathetic loading. Use linear convolution with total hammer force
// in N, with no extra sample-period factor. This assumes a prescribed
// external force, ignoring any change in hammer motion due to loading.
func Impulse(keys []physical.CampaignKey, source int, modes []Mode, shape [][]float64, receiverLoss float64) [][]float64 {
	if len(modes) == 0 {
		panic("empty impulse response")
	}
	s, start, count := newPanel(keys, source, modes, shape, receiverLoss, true, nil)
	f, v := make([]float64, len(s.wires)), make([]float64, len(s.wires))
	out := make([][]float64, len(modes))
	for j := range out {
		out[j] = make([]float64, 48000)
	}
	for j := range count {
		f[start+j] = 1 / float64(count)
	}
	for i := range 48000 {
		s.Step(f, v)
		if i == 0 {
			clear(f)
		}
		for j := range out {
			out[j][i] = s.BodyVelocity(j)
		}
	}
	return out
}

func newPanel(keys []physical.CampaignKey, source int, modes []Mode, shape [][]float64, receiverLoss float64, reduce bool, groupMass []float64) (system *System, start, count int) {
	return WireLoss{}.panel(keys, source, modes, shape, receiverLoss, reduce, groupMass)
}

// WireLoss multiplies each struck wire's intrinsic modal decay rates.
// The zero array preserves the original instrument. The common load
// and the losses of unstruck neighbours are independent of these factors.
type WireLoss [3]float64

func (loss WireLoss) panel(keys []physical.CampaignKey, source int, modes []Mode, shape [][]float64, receiverLoss float64, reduce bool, groupMass []float64) (system *System, start, count int) {
	if source < 0 || source >= len(keys) || len(shape) != len(keys) || !(receiverLoss >= 0 && receiverLoss < math.Inf(1)) {
		panic("invalid panel configuration")
	}
	var wires []Wire

	for i, k := range keys {
		group := Wires(k, shape[i])
		if groupMass != nil {
			if !(groupMass[i] > 0 && groupMass[i] < math.Inf(1)) {
				panic("invalid unison mass")
			}
			for j := range group {
				group[j].Mass = groupMass[i] / float64(len(group))
			}
		}
		if i == source {
			start, count = len(wires), len(group)
			if loss != (WireLoss{}) {
				for j, w := range group {
					if !(loss[j] > 0 && loss[j] < math.Inf(1)) {
						panic("invalid wire loss")
					}
					for l := range w.Partials {
						w.Partials[l].Loss *= loss[j]
					}
				}
			}
		} else {
			for _, w := range group {
				for j := range w.Partials {
					w.Partials[j].Loss += receiverLoss
				}
			}
		}
		wires = append(wires, group...)
	}
	return newSystem(48000, wires, modes, reduce), start, count
}

func wireCount(key int) int {
	if key < 29 {
		return 1
	}
	if key < 41 {
		return 2
	}
	return 3
}
