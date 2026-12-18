package hybrid

import (
	"compress/gzip"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math"

	"gonum.org/v1/gonum/dsp/fourier"
)

type Key struct {
	layers [3]layer
	blends [2]blend
	Poles  []Pole
}
type Bank [128]*Key

type record struct {
	D, Count             int
	Coeff, Atoms, Treble string
}

func Decode(src io.Reader, first, last int) (*Bank, error) {
	return DecodeSustain(src, nil, first, last)
}

func recordsFrom(src io.Reader) (map[string]record, error) {
	z, err := gzip.NewReader(src)
	if err != nil {
		return nil, err
	}
	defer z.Close()
	var records map[string]record
	dec := json.NewDecoder(io.LimitReader(z, 8<<20))
	if err = dec.Decode(&records); err != nil {
		return nil, err
	}
	if dec.Decode(new(any)) != io.EOF {
		return nil, fmt.Errorf("invalid hybrid bank or range")
	}
	return records, nil
}

// DecodeSustain retains the original attack and prepares an optional second fit for ringing.
func DecodeSustain(src, sustain io.Reader, first, last int) (*Bank, error) {
	if first < 21 || last > 108 || last < first {
		return nil, fmt.Errorf("invalid hybrid range")
	}
	records, err := recordsFrom(src)
	if err != nil {
		return nil, err
	}
	var refit map[string]record
	if sustain != nil {
		refit, err = recordsFrom(sustain)
		if err != nil {
			return nil, err
		}
		if refit == nil {
			return nil, fmt.Errorf("empty sustain bank")
		}
	}
	bank := new(Bank)
	phases := noisePhases()
	fft := fourier.NewFFT(phaseFFT)
	for n := first; n <= last; n++ {
		key := new(Key)
		bank[n] = key
		f0 := 440 * math.Exp2(float64(n-69)/12)
		var prev []float64
		var prior []Pole
		for i := range key.layers {
			id := fmt.Sprintf("I%d-%d", n, i)
			rec := records[id]
			poles, signal, err := key.layers[i].load(rec, phases)
			if err != nil {
				return nil, fmt.Errorf("hybrid %s: %w", id, err)
			}
			key.Poles = append(key.Poles, poles[:rec.Count]...)
			var current []Pole
			if refit != nil {
				var tail layer
				current, _, err = tail.load(refit[id], phases)
				if err != nil {
					return nil, fmt.Errorf("sustain %s: %w", id, err)
				}
				for j := range current {
					current[j].X *= tail.scale
					current[j].Y *= tail.scale
				}
			}
			if i > 0 {
				var dot float64
				for j, x := range signal[:Rate/5] {
					dot += x * prev[j]
				}
				// Retain the original cumulative layer polarity at all anchors.
				if dot < 0 {
					key.layers[i].scale *= -1
					for j := range signal {
						signal[j] *= -1
					}
				}
				signals := key.blends[i-1].prepare(fft, f0, &key.layers[i-1], &key.layers[i], prev, signal)
				if refit != nil {
					key.blends[i-1].groups = prepareGroups(fft, f0, prior, current, signals)
				}
			}
			prior = current
			prev = signal
		}
		// Only the prepared oscillator states are needed on the audio thread.
		for i := range key.layers {
			key.layers[i].poles = nil
		}
	}
	return bank, nil
}

func (r record) decodePoles() ([]Pole, error) {
	coeff, err := hex.DecodeString(r.Coeff)
	if err != nil || r.D < 8 || r.D > 2048 || r.Count < 1 || r.Count > maxBins || len(coeff) != (r.Count+corrections)*16 {
		return nil, fmt.Errorf("missing or malformed layer")
	}
	poles := make([]Pole, r.Count+corrections)
	read := func() float64 {
		v := math.Float32frombits(binary.LittleEndian.Uint32(coeff))
		coeff = coeff[4:]
		return float64(v)
	}
	for i := range poles {
		p := Pole{read(), read(), read(), read()}
		if !(p.Hz > 0 && p.Hz < Rate/2 && p.Loss > 0 && p.Loss < 10000 && math.Abs(p.X)+math.Abs(p.Y) < 1e4) {
			return nil, fmt.Errorf("invalid pole")
		}
		poles[i] = p
	}
	return poles, nil
}

func (l *layer) load(r record, phases []complex128) ([]Pole, []float64, error) {
	poles, err := r.decodePoles()
	if err != nil {
		return nil, nil, err
	}
	atoms, e2 := hex.DecodeString(r.Atoms)
	colors, e3 := hex.DecodeString(r.Treble)
	if e2 != nil || e3 != nil || len(atoms)%10 != 0 || len(atoms) > 640 || len(colors) != 49*6 {
		return nil, nil, fmt.Errorf("missing or malformed layer")
	}
	l.delay = r.D
	l.prepare(poles, r.Count)
	// Measure the first 200 ms once for level and adjacent-layer correlation.
	signal := make([]float64, probeSamples)
	var s stream
	s.start(l, 1)
	for i := 0; i < len(signal); i += quantum {
		s.add(signal[i : i+quantum])
	}
	if err := l.transient(atoms, colors, phases, append([]float64(nil), signal[:attackSize]...)); err != nil {
		return nil, nil, err
	}
	for i, v := range l.attack {
		signal[i] += float64(v)
	}
	var power float64
	for _, x := range signal[:Rate/5] {
		power += x * x
	}
	if !(power > 1e-12 && power < 1e16) {
		return nil, nil, fmt.Errorf("invalid strike power")
	}
	l.scale = math.Sqrt(float64(Rate/5) / power)
	for i := range signal {
		signal[i] *= l.scale
	}
	return poles, signal, nil
}
