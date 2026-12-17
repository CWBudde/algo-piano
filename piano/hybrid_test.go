package piano

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"

	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/dynamics"
)

// Analytic test tones, independent of any private fitted asset.
func syntheticHybrid(t *testing.T) *HybridBank {
	t.Helper()
	records := map[string]any{}
	for n := 60; n <= 61; n++ {
		f := midiNoteToFreq(n)
		for i := range 3 {
			var raw bytes.Buffer
			for j := 0; j < 33; j++ {
				x := float32(0)
				if j == 0 {
					x = 1
				}
				if j == 1 {
					x = .1 * float32(i)
				}
				if err := binary.Write(&raw, binary.LittleEndian, [4]float32{f * float32(j+1), 1, x, 0}); err != nil {
					t.Fatal(err)
				}
			}
			records[fmt.Sprintf("I%d-%d", n, i)] = map[string]any{"D": int(48000 / f), "count": 1, "coeff": hex.EncodeToString(raw.Bytes()), "treble": strings.Repeat("00", 294), "atoms": "00008000030000340000"}
		}
	}
	var buf bytes.Buffer
	z := gzip.NewWriter(&buf)
	if err := json.NewEncoder(z).Encode(records); err != nil {
		t.Fatal(err)
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadHybridBank(bytes.NewReader(buf.Bytes()), 60, 62); err == nil {
		t.Fatal("accepted missing key")
	}
	bank, err := LoadHybridBank(&buf, 60, 61)
	if err != nil {
		t.Fatal(err)
	}
	return bank
}

func TestHybridStreaming(t *testing.T) {
	bank := syntheticHybrid(t)
	cfg := NewDefaultParams()
	cfg.MinNote, cfg.MaxNote = 60, 61
	cfg.ResonanceEnabled = true
	cfg.ResonanceGain = .00003
	for _, rate := range []int{44100, 48000, 96000} {
		p, err := NewHybridPiano(rate, 16, cfg, bank)
		if err != nil {
			t.Fatal(err)
		}
		if p.SetStringModel(StringModelDWG) {
			t.Fatal("replaced a fitted core")
		}
		if err = p.SetDynamics(dynamics.Settings{Mode: "normalized"}); err != nil {
			t.Fatal(err)
		}
		render := func(v int, soft bool) []float32 {
			p.Reset()
			p.SetSoftPedal(soft)
			p.NoteOn(60, v)
			return p.Process(rate / 5)
		}
		rms := func(a []float32) float64 {
			var power float64
			for _, x := range a {
				power += float64(x) * float64(x)
			}
			return math.Sqrt(power / float64(len(a)))
		}
		for _, v := range []int{16, 32, 55, 80, 96, 127} {
			x := render(v, false)
			want := 3000. / 32768 * math.Pow(10, p.DynamicsDB(60, v)/20)
			if db := 20 * math.Log10(rms(x)/want); !(math.Abs(db) < .05) {
				t.Fatalf("%d Hz velocity %d: %g dB", rate, v, db)
			}
		}
		if rms(render(96, true)) >= rms(render(96, false)) {
			t.Fatal("soft pedal")
		}
		ref := render(96, false)
		p.Reset()
		p.NoteOn(60, 96)
		for i := 0; i < len(ref); {
			m := min(179, (len(ref)-i)/2)
			// The shared FFT body convolution has block-dependent roundoff.
			for j, x := range p.Process(m) {
				if !(math.Abs(float64(x-ref[i+j])) < 1e-6) {
					t.Fatalf("rate %d sample %d got %g want %g", rate, i+j, x, ref[i+j])
				}
			}
			i += 2 * m
		}
		tail := func(depth float32) float64 {
			render(96, false)
			p.SetSustainPedalAmount(depth)
			p.NoteOff(60)
			p.Process(rate / 10)
			return rms(p.Process(rate / 10))
		}
		a, b, c := tail(0), tail(.5), tail(1)
		if !(a < b && b < c) {
			t.Fatalf("pedal %g %g %g", a, b, c)
		}
		p.Reset()
		p.KeyDown(61)
		p.NoteOn(60, 80)
		p.Process(2048)
		if !p.ringing.bank.receivers[61].ringing() {
			t.Fatal("sympathetic receiver inactive")
		}
		var out [256]float32
		if allocs := testing.AllocsPerRun(10, func() { p.NoteOn(60, 96); p.ProcessInto(out[:]); p.NoteOff(60) }); allocs != 0 {
			t.Errorf("%g allocs", allocs)
		}
		p.Reset()
		if rms(p.Process(256)) != 0 {
			t.Fatal("reset left a tail")
		}
	}
}
