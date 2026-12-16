package compact

import (
	_ "embed"
	"math"
	"math/rand/v2"

	"github.com/cwbudde/algo-piano/internal/modalnoise"
)

type bank [MaxNote - MinNote + 1][3]voice

// Web banks cover MIDI 48–83. Native builds share these same rows.
// See web/README.md for recording credits.
var (
	//go:embed steinway.bin.gz
	steinwayData []byte
	//go:embed salamander.bin.gz
	salamanderData []byte
	//go:embed kawai-grand.bin.gz
	kawaiData []byte
	//go:embed meta-upright.bin.gz
	metaData []byte
	//go:embed yamaha-c3.bin.gz
	headroomData []byte
	//go:embed rhodes.bin.gz
	rhodesData []byte

	steinway   = binaryWebBank("steinway", steinwayData)
	salamander = binaryWebBank("salamander", salamanderData)
	rhodes     = binaryWebBank("rhodes", rhodesData)
)

var webBanks = map[string]func() *bank{
	"steinway":     steinway,
	"salamander":   salamander,
	"rhodes":       rhodes,
	"kawai-grand":  binaryWebBank("kawai-grand", kawaiData),
	"meta-upright": binaryWebBank("meta-upright", metaData),
	"yamaha-c3":    binaryWebBank("yamaha-c3", headroomData),
}

// Preload decodes the fitted banks before the first user gesture.
func Preload() { steinway(); salamander(); fitted() }

// Select switches fitted voices and returns false for other model names.
func (e *Engine) Select(name string) bool {
	var next [][3]voice
	if name != "compact" {
		load, ok := webBanks[name]
		if !ok {
			return false
		}
		next = load()[:]
	}
	if e.first != MinNote {
		return false
	}
	if (e.bank == nil && next == nil) || (next != nil && e.bank != nil && &e.bank[0] == &next[0]) {
		return true
	}
	e.useBank(next)
	return true
}

func (e *Engine) useBank(next [][3]voice) {
	e.Reset()
	e.bank = next
	widest := count
	for i := range next {
		for j := range next[i] {
			widest = max(widest, len(next[i][j].Modes))
		}
	}
	e.reserve(widest)
	if next != nil && e.synth == nil {
		for i := range e.streams {
			e.streams[i].rng = rand.New(&e.streams[i].pcg)
		}
		var err error
		e.synth, err = modalnoise.NewSynth()
		if err != nil {
			panic(err)
		}
	}
}

// The audition used 26%, 55% and 100% levels. Interpolate power using
// measured signed-polarity alignment and correlation over the first 200 ms.
func layers(row *[3]voice, vel int) (int, float64, float64) {
	if vel <= 32 {
		return 0, .26 * float64(vel) / 32, 0
	}
	i, t := 0, float64(vel-32)/48
	level := .26 + .29*t
	if vel > 80 {
		i, t = 1, float64(vel-80)/47
		level = .55 + .45*t
	}
	a, b := 1-t, t
	gain := level / math.Sqrt(a*a+b*b+2*a*b*row[i+1].Correlation)
	return i, a * gain, b * gain
}

const size = modalnoise.Size

// Stream overlapping frames so 72 six-second residuals need neither
// pre-rendering at startup nor permanent audio buffers.
type stream struct {
	rng       *rand.Rand
	pcg       rand.PCG
	frame     int
	full, low [2 * size]float64
}

func (s *stream) reset(seed uint64) {
	s.pcg.Seed(seed, 29)
	s.frame = 0
	clear(s.full[:])
	clear(s.low[:])
}

func (s *stream) fill(e *Engine, v *voice, end int) {
	const hop = size / 2
	for s.frame*hop <= end+hop {
		start := (s.frame - 1) * hop
		var low []float64
		if e.onset != 1 && start < v.Rate/5 {
			low = e.low[:]
		}
		// Keep the low attack cutoff near 2 kHz regardless of fitted band count.
		cutoff := (88*48000 + v.Rate/2) / v.Rate
		if err := e.synth.Frame(e.full[:], low, cutoff, s.rng, v.Knots, v.Noise, s.frame, v.Gain); err != nil {
			panic(err)
		}
		for i, x := range e.full {
			j := (start + i) & (2*size - 1)
			if i >= hop {
				s.full[j] = 0
				s.low[j] = 0
			}
			s.full[j] += x
			if low != nil {
				s.low[j] += low[i]
			}
		}
		s.frame++
	}
}

func (s *stream) sample(t, onset, rate float64) float64 {
	i := int(t)
	a, b := i&(2*size-1), (i+1)&(2*size-1)
	u := t - float64(i)
	y := s.full[a] + u*(s.full[b]-s.full[a])
	if onset != 1 && t < .18*rate {
		y += (onset - 1) * min(1., (.18*rate-t)/(.1*rate)) * (s.low[a] + u*(s.low[b]-s.low[a]))
	}
	return y
}
