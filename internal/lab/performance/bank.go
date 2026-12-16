package performance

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

// Zone stores the measured pitch and the inclusive highest MIDI key using it.
type Zone struct {
	Root    int          `json:"root"`
	High    int          `json:"high"`
	Release float64      `json:"release"`
	Poles   []modal.Pole `json:"poles"`
}

// Bank is the variable-layer offline format used by the struck instrument study.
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

// Interpolate only once per note. The bark curve changes rising upper partials.
func (b Bank) excite(z Zone, key int, v float64) []modal.Pole {
	knots := b.Velocities
	hi := min(sort.SearchFloat64s(knots, v), len(knots)-1)
	lo := max(0, hi-1)
	a := 0.
	if hi > lo {
		a = min(1., (v-knots[lo])/(knots[hi]-knots[lo]))
	}
	ratio := math.Exp2(float64(key-z.Root) / 12)
	ps := make([]modal.Pole, 0, len(z.Poles))
	for _, p := range z.Poles {
		if p.Hz*ratio >= sr/2 {
			continue
		}
		x, y := complex(p.X[lo], p.Y[lo]), complex(p.X[hi], p.Y[hi])
		u, w := cmplx.Abs(x), cmplx.Abs(y)
		gain := (1-a)*u + a*w
		if b.Bark > 0 && w > u && p.Hz > 500 {
			gain += b.Bark * min(1., (p.Hz-500)/500) * (math.Pow(u, 1-a)*math.Pow(w, a) - gain)
		}
		c := cmplx.Rect(gain, cmplx.Phase(x)+a*cmplx.Phase(y*cmplx.Conj(x)))
		ps = append(ps, modal.Pole{Hz: p.Hz * ratio, Rate: p.Rate, X: []float64{real(c)}, Y: []float64{imag(c)}})
	}
	return ps
}

func (b Bank) zone(key int) (Zone, error) {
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
	z, err := b.zone(key)
	if err != nil {
		return nil, err
	}
	return RenderLayer(b.excite(z, key, velocity), 0, frames), nil
}

func (b Bank) mix(notes []note, frames int) ([]float32, error) {
	audio := make([]float64, frames)
	for _, n := range notes {
		z, err := b.zone(n.key)
		if err != nil {
			return nil, err
		}
		release := int(z.Release * sr)
		hold := n.end - n.start
		length := min(frames-n.start, hold+release)
		x := RenderLayer(b.excite(z, n.key, float64(n.velocity)), 0, max(sr/5, length))
		var power float64
		for _, s := range x[:sr/5] {
			power += s * s
		}
		if !(power > 0) || math.IsInf(power, 0) {
			return nil, fmt.Errorf("invalid output for key %d", n.key)
		}
		gain := math.Pow(float64(n.velocity)/127, 1.5) / math.Sqrt(power/(sr/5))
		for j, s := range x[:length] {
			if j >= hold {
				s *= math.Exp(-10 * float64(j-hold) / float64(max(1, release-1)))
			}
			audio[n.start+j] += s * gain
		}
	}
	stereo := make([]float32, 2*frames)
	for i, x := range audio {
		stereo[2*i], stereo[2*i+1] = float32(x*.08), float32(x*.08)
	}
	return stereo, nil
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
		x[i] *= t * t * t * (4 - 3*t + 14*t*t*(1-t)*(1-t))
	}
	return x
}
