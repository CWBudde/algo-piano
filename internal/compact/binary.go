package compact

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"strings"
)

// CPB1 is written by internal/study/compactbank. A key references three measured
// strikes, which can be shared across keys. Each strike has its own grid.
type keyBank map[int][3]voice
type bankReader struct {
	*bufio.Reader
	err    error
	packed *packedControls
}

// Retain the first read error. Counts are bounded before allocation.
func (r *bankReader) read(dst any) {
	if r.err == nil {
		r.err = binary.Read(r.Reader, binary.LittleEndian, dst)
	}
}

func decodeBinary(data []byte) (keyBank, error) {
	return decodeForPlayback(data, "")
}

// Apply instrument-specific processing once per strike before keys share its slices.
func decodeForPlayback(data []byte, sound string) (keyBank, error) {
	z, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer z.Close()
	r := bankReader{Reader: bufio.NewReader(z)}
	var h struct {
		Magic        [4]byte
		Voices, Rows uint16
	}
	r.read(&h)
	version := string(h.Magic[:])
	if (version != "CPB1" && version != "CPB2") || h.Rows == 0 || h.Rows > 88 || h.Voices == 0 || h.Voices > 3*h.Rows {
		return nil, fmt.Errorf("invalid Compact header")
	}
	type ref struct {
		Index              uint16
		Scale, Correlation float64
	}
	type row struct {
		Key    uint8
		Layers [3]ref
	}
	rows := make([]row, h.Rows)
	r.read(rows)
	if r.err != nil {
		return nil, r.err
	}
	if version == "CPB2" {
		if err := r.readPacked(); err != nil {
			return nil, err
		}
	}
	voices := make([]voice, h.Voices)
	for i := range voices {
		v, err := r.strike()
		if err != nil {
			return nil, fmt.Errorf("Compact strike %d: %w", i, err)
		}
		if sound == "meta-upright" {
			rollOffMetaNoise(&v)
		}
		voices[i] = v
	}
	if p := r.packed; p != nil && (p.deltas.Len() != 0 || p.pos != len(p.low)) {
		return nil, fmt.Errorf("unused CPB2 data")
	}
	if _, err := r.ReadByte(); err != io.EOF {
		if err == nil {
			return nil, fmt.Errorf("trailing Compact data")
		}
		return nil, err
	}
	b := make(keyBank, len(rows))
	for _, row := range rows {
		n := int(row.Key)
		if _, ok := b[n]; ok || n < 21 || n > 108 {
			return nil, fmt.Errorf("invalid Compact key %d", n)
		}
		var layers [3]voice
		for i, ref := range row.Layers {
			if ref.Index >= h.Voices || !(ref.Correlation >= 0 && ref.Correlation <= 1.000001) ||
				math.IsNaN(ref.Scale) || math.IsInf(ref.Scale, 0) {
				return nil, fmt.Errorf("invalid layer on key %d", n)
			}
			layers[i] = voices[ref.Index]
			layers[i].Scale, layers[i].Correlation = ref.Scale, ref.Correlation
		}
		b[n] = layers
	}
	return b, nil
}

func (r *bankReader) strike() (voice, error) {
	var h struct {
		Note                     uint8
		Rate, Samples            uint32
		Hop, Modes, Knots, Bands uint16
		Gain                     float64
		Seed                     uint64
	}
	r.read(&h)
	if r.err != nil {
		return voice{}, r.err
	}
	if h.Note < 21 || h.Note > 108 ||
		h.Rate < 8000 || h.Rate > 192000 || h.Samples == 0 || h.Samples > 60*h.Rate ||
		h.Hop == 0 || h.Modes == 0 || h.Modes > 128 ||
		h.Bands == 0 || h.Bands > 256 || h.Knots < 2 || !(h.Gain >= 0 && h.Gain <= 100) {
		return voice{}, fmt.Errorf("invalid voice dimensions or gain")
	}
	v := voice{
		Rate: int(h.Rate), Hop: int(h.Hop), Samples: int(h.Samples), Note: int(h.Note),
		Seed: h.Seed, Gain: h.Gain, Modes: make([]mode, h.Modes),
		Knots: make([]int, h.Knots), Noise: make([][]float32, h.Knots),
	}
	for i := range v.Knots {
		var k uint32
		r.read(&k)
		v.Knots[i] = int(k)
		if i > 0 && v.Knots[i] <= v.Knots[i-1] {
			return voice{}, fmt.Errorf("unordered noise knots")
		}
	}
	if v.Knots[0] != 0 || v.Knots[len(v.Knots)-1] != (v.Samples+size/2-1)/(size/2) {
		return voice{}, fmt.Errorf("incomplete noise envelope")
	}
	for j := range v.Modes {
		m, err := r.trajectory((v.Samples+v.Hop-1)/v.Hop, v.Rate)
		if err != nil {
			return voice{}, err
		}
		v.Modes[j] = m
	}
	var peak float32
	r.read(&peak)
	if !(peak >= -601 && peak <= 300) {
		return voice{}, fmt.Errorf("invalid noise peak")
	}
	var levels [256]float32
	levels[0] = 1e-30
	for q := 1; q < len(levels); q++ {
		levels[q] = float32(math.Pow(10, (float64(peak)+.75*float64(q-255))/20))
	}
	codes := make([]byte, int(h.Knots)*int(h.Bands))
	r.read(codes)
	if r.err != nil {
		return voice{}, r.err
	}
	noise := make([]float32, len(codes))
	for i, q := range codes {
		noise[i] = levels[q]
	}
	for i := range v.Noise {
		v.Noise[i] = noise[i*int(h.Bands) : (i+1)*int(h.Bands)]
	}
	return v, nil
}

func (r *bankReader) trajectory(last, rate int) (mode, error) {
	var m mode
	var n uint16
	r.read(&m.Hz)
	r.read(&n)
	if n < 2 || int(n) > last+1 || !(m.Hz > 0 && m.Hz < float64(rate)/2) {
		return mode{}, fmt.Errorf("invalid trajectory")
	}
	m.Index = make([]int, n)
	var deltas io.ByteReader = r.Reader
	if r.packed != nil {
		deltas = r.packed.deltas
	}
	for k := 1; k < int(n); k++ {
		delta, err := binary.ReadUvarint(deltas)
		if err != nil {
			return mode{}, err
		}
		if delta == 0 || delta > uint64(last-m.Index[k-1]) {
			return mode{}, fmt.Errorf("invalid control delta")
		}
		m.Index[k] = m.Index[k-1] + int(delta)
	}
	if m.Index[n-1] != last {
		return mode{}, fmt.Errorf("incomplete control envelope")
	}
	var scale float32
	r.read(&scale)
	if r.packed != nil {
		if r.err != nil {
			return mode{}, r.err
		}
		m.Controls = make([][2]float32, n)
		return m, r.packed.decode(m.Controls, scale)
	}
	encoded := make([]uint16, 2*int(n))
	r.read(encoded)
	if r.err != nil {
		return mode{}, r.err
	}
	if !(scale > 0 && scale <= math.MaxFloat32/65504) {
		return mode{}, fmt.Errorf("invalid control scale")
	}
	m.Controls = make([][2]float32, n)
	for k, h := range encoded {
		if h&0x7c00 == 0x7c00 {
			return mode{}, fmt.Errorf("non-finite control")
		}
		m.Controls[k/2][k%2] = scale * expandHalf(h)
	}
	return m, nil
}

// expandHalf converts one IEEE 754 binary16 coefficient to binary32.
func expandHalf(h uint16) float32 {
	sign := uint32(h&0x8000) << 16
	exp := uint32(h>>10) & 31
	frac := uint32(h & 1023)
	switch exp {
	case 0:
		return math.Float32frombits(sign | math.Float32bits(float32(frac)*0x1p-24))
	case 31:
		exp = 255
	default:
		exp += 127 - 15
	}
	return math.Float32frombits(sign | exp<<23 | frac<<13)
}

// The Meta recordings have a broad noise peak near 20 kHz, especially
// on soft strikes. Keep bands touching the passband and suppress bands
// reaching 19 kHz. A positive floor keeps log interpolation well-defined.
func rollOffMetaNoise(v *voice) {
	width := float64(v.Rate) / (2 * float64(len(v.Noise[0])))
	for i := range v.Noise[0] {
		low := float64(i) * width
		if low < 16000 {
			continue
		}
		gain := 0.0
		if low+width < 19000 {
			t := (low + width/2 - 16000) / 3000
			gain = .5 * (1 + math.Cos(math.Pi*t))
		}
		for _, row := range v.Noise {
			row[i] = max(1e-30, row[i]*float32(gain))
		}
	}
}

func decodeWebBank(sound string, data []byte) (*bank, error) {
	rows, err := decodeForPlayback(data, sound)
	if err != nil {
		return nil, err
	}
	var b bank
	for i := range b {
		row, ok := rows[MinNote+i]
		if !ok {
			return nil, fmt.Errorf("missing Compact key %d", MinNote+i)
		}
		// The study stores unit RMS. Web Compact banks target 3000/32768.
		switch {
		case sound == "wurlitzer" || sound == "cp80" || sound == "pianet":
			for j := range row {
				row[j].Scale *= 3000. / 32768
			}
		case strings.HasPrefix(sound, "harpsi-"):
			// The harpsichord uses a single fixed pluck at the middle anchor.
			for j := range row {
				row[j].Scale *= .045 / .55
			}
		}
		b[i] = row
	}
	return &b, nil
}
