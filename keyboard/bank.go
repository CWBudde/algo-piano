// Package keyboard prepares the web demo's fitted keyboard voices for native hosts.
package keyboard

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"

	"github.com/cwbudde/algo-piano/internal/compact"
	"github.com/cwbudde/algo-piano/internal/measured"
	"github.com/cwbudde/algo-piano/internal/physicalfit"

	"github.com/cwbudde/algo-piano/internal/hybrid"
	"github.com/cwbudde/algo-piano/internal/studyvoice"
)

type Engine interface {
	Reset()
	NoteOn(int, int)
	NoteOff(int)
	Sustain(float64)
	Render([]float32)
}

// Bank creates independent voices sharing immutable fitted data.
type Bank struct{ New func(int) Engine }

type response struct {
	Delay, Count int
	Poles        [][4]float64
}

func (r response) render(y []float64) error {
	poles := make([]hybrid.Pole, len(r.Poles))
	for i, p := range r.Poles {
		poles[i] = hybrid.Pole{Hz: p[0], Loss: p[1], X: p[2], Y: p[3]}
	}
	return hybrid.Render(y, r.Delay, r.Count, poles)
}

type row struct {
	response
	Key, Velocity, N int
	Attack           []byte
	Mod2             []byte
	Loop             *physicalfit.Note
	Level            []float64
	Sustain          *struct {
		response
		Start, Fade int
		Scale       float64
	}
}

func pcm(data []byte) ([]float32, error) {
	if len(data) == 0 || len(data)%4 != 0 {
		return nil, fmt.Errorf("invalid PCM length")
	}
	y := make([]float32, len(data)/4)
	for i := range y {
		y[i] = math.Float32frombits(binary.LittleEndian.Uint32(data[4*i:]))
		if !(y[i] > -1e4 && y[i] < 1e4) {
			return nil, fmt.Errorf("invalid PCM value")
		}
	}
	return y, nil
}

func (r row) synth() ([]float32, error) {
	if r.N < 9600 || r.N > 6*hybrid.Rate || (len(r.Attack) != 0 && len(r.Attack) != 6144*4) {
		return nil, fmt.Errorf("invalid strike length")
	}
	y := make([]float64, r.N)
	end := len(y)
	if s := r.Sustain; s != nil {
		if s.Start != 16800 || s.Fade != 7200 || s.Start+s.Fade > len(y) || s.Scale <= 0 {
			return nil, fmt.Errorf("invalid sustain transition")
		}
		end = s.Start + s.Fade
	}
	switch {
	case r.Delay > 0:
		if err := r.render(y[:end]); err != nil {
			return nil, err
		}
	case len(r.Mod2) > 0:
		if err := renderModal(y, r.Mod2); err != nil {
			return nil, err
		}
	default:
		if err := r.electric(y); err != nil {
			return nil, err
		}
	}
	if s := r.Sustain; s != nil {
		tail := make([]float64, len(y)-s.Start)
		if err := s.render(tail); err != nil {
			return nil, err
		}
		for i, t := range tail {
			mix := 1.
			if i < s.Fade {
				mix = .5 - .5*math.Cos(math.Pi*float64(i)/float64(s.Fade))
			}
			j := s.Start + i
			y[j] += mix * (t*s.Scale - y[j])
		}
	}
	if len(r.Attack) > 0 {
		attack, err := pcm(r.Attack)
		if err != nil {
			return nil, err
		}
		for i, v := range attack {
			y[i] = float64(v)
		}
	}
	for j, db := range r.Level {
		gain := math.Pow(10, db/80)
		step := math.Pow(10, (r.Level[min(j+1, len(r.Level)-1)]-db)/(80*4800))
		for i := j * 4800; i < min(len(y), (j+1)*4800); i++ {
			y[i] *= gain
			gain *= step
		}
	}
	for i := 0; i < 2400; i++ {
		y[len(y)-1-i] *= float64(i) / 2399
	}
	out := make([]float32, len(y))
	for i, v := range y {
		if !(v > -1e4 && v < 1e4) {
			return nil, fmt.Errorf("invalid fitted strike")
		}
		out[i] = float32(v)
	}

	return out, nil
}

// Decode prepares immutable strikes and key releases shared across instances.
func Decode(raw []byte, model, sound string) (*Bank, error) {
	if sound == "rhodes-mk2" && model == "modal" {
		b, err := measured.DecodeBank(raw)
		if err != nil {
			return nil, err
		}
		return &Bank{func(rate int) Engine { return measured.NewLive(b, rate) }}, nil
	}
	if sound == "wurlitzer" {
		if model == "modal" {
			b, err := measured.DecodeWurlitzer(raw)
			if err != nil {
				return nil, err
			}
			return &Bank{func(rate int) Engine { return b.NewLive(rate) }}, nil
		}
		if model == "compact" {
			return compactBank(sound, raw, nil)
		}
	}
	z, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	defer z.Close()
	var data struct {
		Sound, Model string
		Rows         []row
		Compact      []byte
		Actions      map[string][]byte
	}
	dec := json.NewDecoder(io.LimitReader(z, 64<<20))
	if err = dec.Decode(&data); err != nil {
		return nil, err
	}
	if dec.Decode(new(any)) != io.EOF || data.Sound != sound || data.Model != model || (model != "compact" && len(data.Rows) == 0) || len(data.Rows) > 128 {
		return nil, fmt.Errorf("invalid keyboard bank %q", sound)
	}
	b := &studyvoice.Bank{Sound: sound, Model: data.Model}
	for _, r := range data.Rows {
		if r.Key < 0 || r.Key > 127 || r.Velocity < 1 || r.Velocity > 127 {
			return nil, fmt.Errorf("invalid fitted key")
		}
		y, err := r.synth()
		if err != nil {
			return nil, fmt.Errorf("%s key %d: %w", sound, r.Key, err)
		}
		b.Strikes = append(b.Strikes, studyvoice.Strike{Key: r.Key, Velocity: r.Velocity, Samples: y})
	}
	for key, data := range data.Actions {
		k, e := strconv.Atoi(key)
		if e != nil || k < 0 || k > 127 {
			return nil, fmt.Errorf("invalid release key")
		}
		b.Actions[k], err = pcm(data)
		if err != nil {
			return nil, err
		}
	}
	if model == "compact" {
		return compactBank(sound, data.Compact, b)
	}
	return &Bank{func(rate int) Engine { return b.NewNative(rate) }}, nil
}

func compactBank(sound string, data []byte, actions *studyvoice.Bank) (*Bank, error) {
	b, err := compact.DecodeKeyboard(sound, data)
	if err != nil {
		return nil, err
	}
	return &Bank{func(rate int) Engine {
		e := b.New(rate)
		if actions == nil {
			return e
		}
		return &studyvoice.Compact{Live: actions.NewNative(rate), Engine: e, Harp: strings.HasPrefix(sound, "harpsi-"), Pedal: sound == "cp80"}
	}}, nil
}
