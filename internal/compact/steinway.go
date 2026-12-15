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

//go:embed salamander.json.gz
var salamanderData []byte

type bank [MaxNote - MinNote + 1][3]voice

func decodeBank(data []byte, dst any) {
	r, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		panic(err)
	}
	defer func() { _ = r.Close() }()
	if err := json.NewDecoder(r).Decode(dst); err != nil {
		panic(err)
	}
}

var steinway = sync.OnceValue(func() *bank {
	var b bank
	decodeBank(steinwayData, &b)
	return &b
})

var salamander = sync.OnceValue(func() *bank {
	// Alexander Holm's Salamander Grand Piano (CC BY 3.0). See web/README.md.
	var data struct {
		Anchors [13][3]voice
		Levels  [MaxNote - MinNote + 1][3][2]float64
	}
	decodeBank(salamanderData, &data)
	var b bank
	for i, row := range data.Levels {
		// Recorded every minor third from C3 through C6. Share the nearest
		// fit's slices, retaining its pitch for tune and the played key's gains.
		b[i] = data.Anchors[(i+1)/3]
		for j, level := range row {
			b[i][j].Scale, b[i][j].Correlation = level[0], level[1]
		}
	}
	return &b
})

// These banks contain only MIDI 48–83 and the anchors used by those keys.
//
//go:embed kawai-grand.json.gz
var kawaiData []byte

//go:embed meta-upright.json.gz
var metaData []byte

//go:embed yamaha-c3.json.gz
var headroomData []byte

func webBank(data []byte) func() *bank {
	return sync.OnceValue(func() *bank {
		var packed packedBank
		decodeBank(data, &packed)
		var b bank
		for i, row := range packed.Rows {
			b[i] = packed.layered(row)
		}
		return &b
	})
}

var kawai = webBank(kawaiData)
var meta = webBank(metaData)
var headroom = webBank(headroomData)

// Preload decodes the fitted banks before the first user gesture.
func Preload() { steinway(); salamander(); fitted() }

// Select switches fitted voices and returns false for other model names.
func (e *Engine) Select(name string) bool {
	var next [][3]voice
	switch name {
	case "compact":
	case "steinway":
		next = steinway()[:]
	case "salamander":
		next = salamander()[:]
	case "kawai-grand":
		next = kawai()[:]
	case "meta-upright":
		next = meta()[:]
	case "yamaha-c3":
		next = headroom()[:]
	default:
		return false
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
