// Package measured shares fitted struck-instrument voices between PianoLab and the web demo.
package measured

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"math/cmplx"
	"sort"

	"github.com/cwbudde/algo-piano/internal/lab/fit/modal"
)

const sr = 48000

// Zone stores the measured pitch and the inclusive highest MIDI key using it.
type Zone struct {
	Root    int          `json:"root"`
	High    int          `json:"high"`
	Release float64      `json:"release"`
	Poles   []modal.Pole `json:"poles"`
}

// Bank is the variable-layer bank format used by the struck instrument study.
// Each layer index addresses the same velocity across all zones.
type Bank struct {
	Name       string    `json:"name"`
	Credit     string    `json:"credit"`
	Velocities []float64 `json:"velocities"`
	Bark       float64   `json:"bark"`
	Zones      []Zone    `json:"zones"`
}

// DecodeBank reads a gzip-compressed measured bank, including its checksum.
func DecodeBank(data []byte) (*Bank, error) {
	gz, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer func() { _ = gz.Close() }()
	raw, err := io.ReadAll(gz)
	if err != nil {
		return nil, err
	}
	var b Bank
	if err = json.Unmarshal(raw, &b); err != nil {
		return nil, err
	}
	if err = b.Validate(); err != nil {
		return nil, err
	}
	return &b, nil
}

// Validate checks the pitch map, velocity anchors and complex excitations.
func (b Bank) Validate() error {
	v := b.Velocities
	if len(v) == 0 || b.Bark < 0 || b.Bark > 1 || len(b.Zones) == 0 {
		return fmt.Errorf("invalid instrument")
	}
	for i, x := range v {
		if x < 1 || x > 127 || i > 0 && x <= v[i-1] {
			return fmt.Errorf("invalid velocity %.2f", x)
		}
	}
	previous := 0
	for _, z := range b.Zones {
		if z.Root <= previous || z.Root > z.High || z.High > 127 || z.Release < 1./sr || z.Release > 40 || len(z.Poles) == 0 {
			return fmt.Errorf("invalid zone at key %d", z.Root)
		}
		for _, p := range z.Poles {
			if p.Hz <= 0 || p.Hz >= sr/2 || p.Rate <= 0 || len(p.X) != len(v) || len(p.Y) != len(v) {
				return fmt.Errorf("invalid pole at key %d", z.Root)
			}
		}
		previous = z.High
	}
	return nil
}

// Excite interpolates once per note. The bark curve changes rising upper partials.
func (b Bank) Excite(z Zone, key int, v float64) []modal.Pole {
	ps := make([]modal.Pole, 0, len(z.Poles))
	b.eachMode(z, key, v, sr, func(hz, rate float64, c complex128) {
		ps = append(ps, modal.Pole{Hz: hz, Rate: rate, X: []float64{real(c)}, Y: []float64{imag(c)}})
	})
	return ps
}

func (b Bank) eachMode(z Zone, key int, v float64, sampleRate int, emit func(float64, float64, complex128)) {
	knots := b.Velocities
	hi := min(sort.SearchFloat64s(knots, v), len(knots)-1)
	lo := max(0, hi-1)
	a := 0.
	if hi > lo {
		a = min(1., (v-knots[lo])/(knots[hi]-knots[lo]))
	}
	ratio := math.Exp2(float64(key-z.Root) / 12)
	for _, p := range z.Poles {
		if p.Hz*ratio >= float64(sampleRate)/2 {
			continue
		}
		x, y := complex(p.X[lo], p.Y[lo]), complex(p.X[hi], p.Y[hi])
		u, w := cmplx.Abs(x), cmplx.Abs(y)
		gain := (1-a)*u + a*w
		if b.Bark > 0 && w > u && p.Hz > 500 {
			gain += b.Bark * min(1., (p.Hz-500)/500) * (math.Pow(u, 1-a)*math.Pow(w, a) - gain)
		}
		c := cmplx.Rect(gain, cmplx.Phase(x)+a*cmplx.Phase(y*cmplx.Conj(x)))
		emit(p.Hz*ratio, p.Rate, c)
	}
}

// ZoneFor returns the source zone covering a MIDI key.
func (b Bank) ZoneFor(key int) (Zone, error) {
	i := sort.Search(len(b.Zones), func(i int) bool { return b.Zones[i].High >= key })
	if i == len(b.Zones) {
		return Zone{}, fmt.Errorf("no zone for key %d", key)
	}
	return b.Zones[i], nil
}

// RenderStrike evaluates a fractional velocity before level scaling and release.
func (b *Bank) RenderStrike(key int, velocity float64, frames int) ([]float64, error) {
	if key < 1 || key > 127 || !(velocity >= 1 && velocity <= 127) || frames < 1 {
		return nil, fmt.Errorf("invalid strike key %d velocity %g frames %d", key, velocity, frames)
	}
	if err := b.Validate(); err != nil {
		return nil, err
	}
	z, err := b.ZoneFor(key)
	if err != nil {
		return nil, err
	}
	return RenderLayer(b.Excite(z, key, velocity), 0, frames), nil
}

// RenderLayer reproduces the solver's untransposed mono excitation and 16 ms rise.
// The caller supplies a valid layer index for every pole and a nonnegative frame count.
func RenderLayer(poles []modal.Pole, l, length int) []float64 {
	x := make([]float64, length)
	for _, p := range poles {
		z := complex(p.X[l], p.Y[l])
		w := cmplx.Rect(math.Exp(-p.Rate/sr), 2*math.Pi*p.Hz/sr)
		for i := range min(len(x), int(18*sr/p.Rate)) {
			x[i] += real(z)
			z *= w
		}
	}
	for i := range min(len(x), sr*16/1000) {
		t := float64(i+1) / (sr * .016)
		x[i] *= rise(t)
	}
	return x
}

func rise(t float64) float64 { return t * t * t * (4 - 3*t + 14*t*t*(1-t)*(1-t)) }
