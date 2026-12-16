// Package compactbank refits and encodes the banks of the Compact piano. See
// scripts/compact.
package compactbank

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"maps"
	"math"
	"os"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// half converts to IEEE 754 binary16, rounding half to even.
func half(v float64) uint16 {
	sign := uint16(0)
	if math.Signbit(v) {
		sign, v = 0x8000, -v
	}
	switch {
	case v >= 65520:
		return sign | 0x7c00
	case v < 0x1p-14:
		return sign | uint16(math.RoundToEven(v*0x1p24))
	}
	_, e := math.Frexp(v)
	// A mantissa rounded up to 1024 carries into the exponent.
	return sign | uint16((e+14)<<10+int(math.RoundToEven(math.Ldexp(v, 11-e)))-1024)
}

// encodeVoice writes a fitted strike as the body of a CPB1 bank.
func encodeVoice(v *kit.Object, noise [][]float64) []byte {
	modes, knots := v.List("Modes"), v.Floats("Knots")
	rate, hop, samples, gain := v.Int("Rate"), v.Int("Hop"), v.Int("Samples"), v.Float("Gain")
	note := v.Int("Note")
	rising := func(x []float64) bool {
		return !slices.ContainsFunc(kit.Range(1, len(x)), func(i int) bool { return x[i] <= x[i-1] })
	}
	kit.Assert(note >= 21 && note <= 108 && rate >= 8000 && rate <= 192000 && samples >= 1 && samples <= 60*rate &&
		hop >= 1 && hop <= 65535 && gain >= 0 && gain <= 100 && len(modes) >= 1 && len(modes) <= 128 &&
		len(knots) >= 2 && len(knots) <= 65535 && knots[0] == 0 && int(knots[len(knots)-1]) == (samples+1023)/1024 && rising(knots),
		"invalid Compact dimensions")
	bands := len(noise[0])
	flat := slices.Concat(noise...)
	kit.Assert(len(noise) == len(knots) && bands >= 1 && bands <= 256 && len(flat) == bands*len(knots) &&
		kit.Finite(flat) && slices.Min(flat) >= 0, "invalid Compact noise envelope")

	var b bytes.Buffer
	put := func(values ...any) {
		for _, v := range values {
			kit.Check(binary.Write(&b, binary.LittleEndian, v))
		}
	}
	put(uint8(note), uint32(rate), uint32(samples), uint16(hop), uint16(len(modes)), uint16(len(knots)), uint16(bands), gain, seed(v))
	for _, k := range knots {
		put(uint32(k))
	}
	for _, value := range modes {
		m := value.(*kit.Object)
		hz, index, controls := m.Float("Hz"), m.Floats("Index"), m.Rows("Controls")
		kit.Assert(hz > 0 && hz < float64(rate)/2 && len(index) >= 2 && len(index) <= 65535 && index[0] == 0 &&
			int(index[len(index)-1]) == (samples+hop-1)/hop && len(controls) == len(index) && rising(index),
			"invalid Compact trajectory")
		peak := 0.
		for _, c := range controls {
			kit.Assert(len(c) == 2 && kit.Finite(c), "invalid Compact trajectory")
			peak = max(peak, kit.Peak(c))
		}
		put(hz, uint16(len(index)))
		for i := 1; i < len(index); i++ {
			b.Write(binary.AppendUvarint(nil, uint64(index[i]-index[i-1])))
		}
		scale := float32(peak / 32768)
		if scale == 0 {
			scale = 1
		}
		put(scale)
		for _, c := range controls {
			put(half(c[0]/float64(scale)), half(c[1]/float64(scale)))
		}
	}
	peak := float32(kit.DB20(max(1e-30, slices.Max(flat))))
	put(peak)
	for _, v := range flat {
		code := 0.
		if v > 1e-30 {
			code = kit.Clip(math.RoundToEven(255+(kit.DB20(v)-float64(peak))/.75), 0, 255)
		}
		b.WriteByte(byte(code))
	}
	return b.Bytes()
}

func seed(v *kit.Object) uint64 {
	n, ok := v.Get("Seed").(int64)
	kit.Assert(ok && n >= 0, "invalid Compact seed")
	return uint64(n)
}

// reference points to a voice of a bank, with its level and the correlation of
// its noise between the channels.
type reference struct {
	voice              int
	scale, correlation float64
}

// encodeBank writes voices once. Each row maps a MIDI key to three of them.
func encodeBank(voices [][]byte, rows map[int][]reference) []byte {
	kit.Assert(len(voices) >= 1 && len(voices) <= 3*len(rows) && 3*len(rows) <= 264, "invalid Compact table size")
	var b bytes.Buffer
	b.WriteString("CPB1")
	put := func(values ...any) {
		for _, v := range values {
			kit.Check(binary.Write(&b, binary.LittleEndian, v))
		}
	}
	put(uint16(len(voices)), uint16(len(rows)))
	for _, note := range slices.Sorted(maps.Keys(rows)) {
		kit.Assert(len(rows[note]) == 3 && note >= 21 && note <= 108, "invalid Compact row")
		put(uint8(note))
		for _, r := range rows[note] {
			kit.Assert(r.voice >= 0 && r.voice < len(voices) && kit.Finite([]float64{r.scale}) && r.correlation >= 0 && r.correlation <= 1.000001,
				"invalid Compact voice reference")
			put(uint16(r.voice), r.scale, r.correlation)
		}
	}
	for _, v := range voices {
		b.Write(v)
	}
	var out bytes.Buffer
	z := kit.Must(gzip.NewWriterLevel(&out, gzip.BestCompression))
	kit.Must(z.Write(b.Bytes()))
	kit.Check(z.Close())
	return out.Bytes()
}

// create writes a file that must not exist yet.
func create(path string, data []byte) {
	f := kit.Must(os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644))
	kit.Must(f.Write(data))
	kit.Check(f.Close())
}
