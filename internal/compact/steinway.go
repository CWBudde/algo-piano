package compact

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/json"
	"math"
	"math/rand/v2"
	"sync"

	"github.com/cwbudde/algo-piano/internal/modalnoise"
)

//go:embed steinway.json.gz
var steinwayData []byte

type bank [MaxNote - MinNote + 1][3]voice

var steinway = sync.OnceValue(func() *bank {
	var b bank
	r, err := gzip.NewReader(bytes.NewReader(steinwayData))
	if err != nil {
		panic(err)
	}
	defer func() { _ = r.Close() }()
	if err := json.NewDecoder(r).Decode(&b); err != nil {
		panic(err)
	}
	return &b
})

// Preload decodes the fitted bank before the first user gesture.
func Preload() { steinway(); fitted() }

// UseSteinway switches between per-key velocity layers and the original C4.
func (e *Engine) UseSteinway(enabled bool) {
	if enabled == (e.bank != nil) {
		return
	}
	e.Reset()
	if enabled {
		e.bank = steinway()
		if e.synth == nil {
			for i := range e.streams {
				e.streams[i].rng = rand.New(&e.streams[i].pcg)
			}
			var err error
			e.synth, err = modalnoise.NewSynth()
			if err != nil {
				panic(err)
			}
		}
	} else {
		e.bank = nil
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
		// 128 fitted bands at 48 kHz, with the first 11 centered below 2 kHz.
		if err := e.synth.Frame(e.full[:], low, 88, s.rng, v.Knots, v.Noise, s.frame, v.Gain); err != nil {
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

func (s *stream) sample(t, onset float64) float64 {
	i := int(t)
	a, b := i&(2*size-1), (i+1)&(2*size-1)
	u := t - float64(i)
	y := s.full[a] + u*(s.full[b]-s.full[a])
	if onset != 1 && t < 8640 {
		y += (onset - 1) * min(1., (8640-t)/4800) * (s.low[a] + u*(s.low[b]-s.low[a]))
	}
	return y
}
