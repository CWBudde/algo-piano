package compact

// FullBank stores the oscillator and diffuse fits once per recorded strike.
// A transposed note needs its own gain and polarity for each layer.
type FullBank [88][3]voice

// DecodeFull combines the 52 native outer keys with the same shared
// middle octaves used by the web player.
func DecodeFull(data []byte, sound string) *FullBank {
	outer, err := decodeForPlayback(data, sound)
	if err != nil {
		panic(err)
	}
	middle := webBanks[sound]()
	var b FullBank
	for i := range b {
		note := 21 + i
		if note >= MinNote && note <= MaxNote {
			b[i] = middle[note-MinNote]
			continue
		}
		row, ok := outer[note]
		if !ok {
			panic("incomplete native Compact bank: " + sound)
		}
		b[i] = row
	}
	return &b
}

// New gives each instance its own oscillator, pedal and noise state.
func (b *FullBank) New(rate int) *Engine {
	e := newEngine(rate, 21, 108)
	e.useBank(b[:])
	return e
}
