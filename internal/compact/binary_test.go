package compact

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"math"
	"testing"
)

// Exercise dimensions outside the shipped banks, including a nonuniform
// envelope grid and a final audible carrier beyond the original 12.
func TestMixedBinaryDimensions(t *testing.T) {
	var data bytes.Buffer
	z := gzip.NewWriter(&data)
	write := func(values ...any) {
		for _, v := range values {
			if err := binary.Write(z, binary.LittleEndian, v); err != nil {
				t.Fatal(err)
			}
		}
	}
	write([]byte("CPB1"), uint16(2), uint16(1), uint8(60))
	for _, idx := range []uint16{0, 1, 0} {
		write(idx, 1., 0.)
	}
	for i, modes := range []uint16{24, 4} {
		bands := uint16(17 + 50*i)
		write(uint8(60), uint32(48000), uint32(2048), uint16(8), modes, uint16(2), bands, 0., uint64(1), []uint32{0, 2})
		for j := range modes {
			write(220. + float64(j))
			n := uint16(2 + j%2)
			if n == 2 {
				write(n, []byte{128, 2})
			} else {
				write(n, []byte{1, 255, 1})
			}
			write(float32(1))
			var realPart uint16
			if j == modes-1 {
				realPart = 0x3400
			}
			for range n {
				write(realPart, uint16(0))
			}
		}
		write(float32(0), make([]byte, 2*bands))
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	rows, err := decodeBinary(data.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	row := rows[60]
	if len(row[0].Modes) != 24 || len(row[1].Modes) != 4 || len(row[0].Noise[0]) != 17 || len(row[1].Noise[0]) != 67 || len(row[0].Modes[1].Controls) != 3 {
		t.Fatal("wrong dimensions")
	}
	b := NativeBank{first: 21, rows: make([][3]voice, 88)}
	b.rows[60-21] = row
	e := b.New(48000)
	var buf [512]float32
	for vel, want := range map[int]float64{32: .065, 80: .1375} {
		e.NoteOn(60, vel)
		e.Render(buf[:])
		if !(math.Abs(float64(buf[0])-want) < 1e-6) {
			t.Fatalf("velocity %d: got %g, want %g", vel, buf[0], want)
		}
	}
}

func TestMetaNoiseRollOff(t *testing.T) {
	raw, err := decodeBinary(metaData)
	if err != nil {
		t.Fatal(err)
	}
	loaded := webBanks["meta-upright"]()
	for note, layers := range raw {
		for layer, original := range layers {
			v := loaded[note-MinNote][layer]
			for k, row := range v.Noise {
				width := float64(v.Rate) / (2 * float64(len(row)))
				for i, got := range row {
					before := original.Noise[k][i]
					switch {
					case float64(i)*width < 16000:
						if got != before {
							t.Fatalf("note %d: changed passband %d", note, i)
						}
					case float64(i+1)*width >= 19000:
						if got != 1e-30 {
							t.Fatalf("note %d: noise above cutoff %g", note, got)
						}
					default:
						if before > 1e-30 && !(got > 0 && got < before) {
							t.Fatalf("note %d: invalid taper %g -> %g", note, before, got)
						}
					}
				}
			}
		}
	}
}
