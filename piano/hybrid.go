package piano

import (
	"fmt"
	"io"
	"math"

	"github.com/cwbudde/algo-piano/dynamics"
	"github.com/cwbudde/algo-piano/internal/hybrid"
	"github.com/cwbudde/algo-piano/internal/physicalfit"
)

// HybridBank holds immutable hybrid coefficients shared by live engines.
type HybridBank struct{ data *hybrid.Bank }

// LoadHybridBank prepares the requested range of a gzip-compressed hybrid
// fit. Run this off the audio thread. No full-length samples are retained.
func LoadHybridBank(src io.Reader, first, last int) (*HybridBank, error) {
	return LoadHybridSustainBank(src, nil, first, last)
}

// LoadHybridSustainBank uses the original bank for the strike and a second
// bank for phase-coherent sustain. A nil refit selects the original engine.
func LoadHybridSustainBank(src, refit io.Reader, first, last int) (*HybridBank, error) {
	data, err := hybrid.DecodeSustain(src, refit, first, last)
	if err != nil {
		return nil, err
	}
	return &HybridBank{data}, nil
}

// NewHybridPiano uses the measured strike instead of a felt/contact model.
// Parallel sympathetic receivers and the ordinary piano output chain remain
// live. The fitted feedback already includes the bridge and unison losses.
func NewHybridPiano(rate, voices int, p *Params, bank *HybridBank) (*Piano, error) {
	return NewHybridPianoForSound("steinway", rate, voices, p, bank)
}

// NewHybridPianoForSound applies the dynamics calibration of the fitted instrument.
func NewHybridPianoForSound(sound string, rate, voices int, p *Params, bank *HybridBank) (*Piano, error) {
	if bank == nil || bank.data == nil || p == nil || p.MinNote < 21 || p.MaxNote > 108 || p.MaxNote < p.MinNote || rate < 44100 {
		return nil, fmt.Errorf("hybrid requires an A0–C8 fit and at least 44100 Hz")
	}
	if p.BridgeMode != "" && p.BridgeMode != BridgeParallel && p.BridgeMode != BridgeUncoupled {
		return nil, fmt.Errorf("unsupported hybrid bridge %q", p.BridgeMode)
	}
	for n := p.MinNote; n <= p.MaxNote; n++ {
		if bank.data[n] == nil {
			return nil, fmt.Errorf("missing hybrid key %d", n)
		}
	}
	cfg := *p
	cfg.StringModel, cfg.hybrid = StringModelHybrid, bank.data
	cfg.CouplingEnabled, cfg.CouplingMode = false, CouplingModeOff
	if cfg.BridgeMode == BridgeUncoupled {
		cfg.ResonanceEnabled = false
	}
	engine := NewPiano(rate, voices, &cfg)
	engine.Response = dynamics.New(sound, string(StringModelHybrid))
	return engine, nil
}

func (p *Params) fitted() bool { return p.fit != nil || p.hybrid != nil }

type hybridKey struct {
	voices               [2]hybrid.Voice
	current              int
	level, tail, release float32
	quiet                int
}

func (k *hybridKey) strike(key *hybrid.Key, v, rate int, gain float64) {
	k.current = 1 - k.current
	k.tail, k.level = k.level, 1
	k.quiet = 0
	k.voices[k.current].Start(key, v, rate, gain)
}

func (sb *StringBank) initHybrid(p *Params) {
	sb.stringModel = StringModelHybrid
	sb.calibrated, sb.isolated = true, true
	sb.hybrid = new([128]hybridKey)
	if p.ResonanceEnabled {
		sb.receivers = new([128]fittedReceiver)
	}
	for n := sb.minNote; n <= sb.maxNote; n++ {
		// Reuse key and continuous damper state without allocating delay lines.
		g := &RingingStringGroup{note: n, f0: midiNoteToFreq(n)}
		sb.groups[n] = g
		if sb.receivers == nil {
			continue
		}
		var fit physicalfit.Note
		for _, v := range p.hybrid[n].Poles {
			pole := physicalfit.Pole{Hz: v.Hz, Rate: v.Loss}
			pole.X[0], pole.Y[0] = v.X, v.Y
			fit.Poles = append(fit.Poles, pole)
		}
		sb.receivers[n].tune(&fit, StringModelHybrid, float64(sb.sampleRate), float64(g.f0))
	}
}

func (sb *StringBank) renderHybrid(out []float32) {
	receiving, gain := sb.prepareReceivers()
	tailLoss := float32(math.Exp(-33 / float64(sb.sampleRate)))
	for _, n := range sb.activeNotes {
		sb.hybrid[n].release = float32(math.Exp(-33 * float64(sb.groups[n].damperAmount()) / float64(sb.sampleRate)))
	}
	for i := range out {
		var mix float32
		for _, n := range sb.activeNotes {
			k := &sb.hybrid[n]
			var x float32
			if k.level > 1e-7 {
				x = k.voices[k.current].Sample() * k.level
				k.level *= k.release
			}
			if k.tail > 1e-7 {
				x += k.voices[1-k.current].Sample() * k.tail
				k.tail *= tailLoss
			}
			if x > 1e-10 || x < -1e-10 {
				k.quiet = 0
			} else {
				k.quiet++
			}
			sb.sampleOut[n] = x
			mix += x
		}
		var response float32
		for _, n := range receiving {
			response += sb.receivers[n].sample(mix - sb.sampleOut[n])
		}
		out[i] = mix + gain*response
	}
	next := sb.activeNotes[:0]
	for _, n := range sb.activeNotes {
		k := &sb.hybrid[n]
		if k.level > 1e-7 && k.quiet < sb.sampleRate/4 {
			next = append(next, n)
		} else {
			k.level, k.tail = 0, 0
			sb.active[n], sb.sampleOut[n] = false, 0
		}
	}
	sb.activeNotes = next
}
