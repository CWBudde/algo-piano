package compact

// FullBank stores the oscillator and diffuse fits once per recorded strike.
// A transposed note needs its own gain and polarity for each layer.
type FullBank [88][3]voice

type layerRef struct {
	Index              int
	Scale, Correlation float64
}

type packedBank struct {
	Voices []voice
	Rows   [][3]layerRef
}

func (p *packedBank) layered(row [3]layerRef) (out [3]voice) {
	for j, ref := range row {
		v := p.Voices[ref.Index]
		v.Scale, v.Correlation = ref.Scale, ref.Correlation
		out[j] = v
	}
	return out
}

// DecodeFull loads a trusted native bank and reuses the original web rows
// where available. Rows hold indices, so the synthesis data stays shared.
func DecodeFull(data []byte, sound string) *FullBank {
	var packed packedBank
	decodeBank(data, &packed)
	var b FullBank
	for i, row := range packed.Rows {
		n := 21 + i
		if n >= MinNote && n <= MaxNote {
			switch sound {
			case "steinway":
				b[i] = steinway()[n-MinNote]
				continue
			case "salamander":
				b[i] = salamander()[n-MinNote]
				continue
			}
		}
		b[i] = packed.layered(row)
	}
	return &b
}

// New gives each instance its own oscillator, pedal and noise state.
func (b *FullBank) New(rate int) *Engine {
	e := newEngine(rate, 21, 108)
	e.useBank(b[:])
	return e
}
