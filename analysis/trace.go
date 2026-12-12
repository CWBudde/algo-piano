package analysis

// SpectralTrace retains the exact bins used by the gate for offline diagnosis.
// CandidateStart maps aligned offsets back to the original candidate clock.
type SpectralTrace struct {
	CandidateStart int
	f0             float64
	Frames         []SpectralFrame
}

// SpectralFrame describes one weighted FFT after the gate's trim, normalization
// and lag alignment. Index i is bin i+1. DC and Nyquist are both excluded.
type SpectralFrame struct {
	Offset                   int
	Weight, BinHz            float64
	ReferenceDB, CandidateDB []float64
	Partials                 []PartialPair
}

// PartialPair matches a harmonic in the reference and candidate FFT windows.
// Levels are raw Hann FFT magnitudes in dB after whole-signal RMS matching.
type PartialPair struct {
	Harmonic    int     `json:"harmonic"`
	ReferenceHz float64 `json:"reference_hz"`
	CandidateHz float64 `json:"candidate_hz"`
	ReferenceDB float64 `json:"reference_db"`
	CandidateDB float64 `json:"candidate_db"`
}

// CompareWithSpectralTrace also reports matched partials in each window
// when the comparison specifies a MIDI note or fundamental.
func CompareWithSpectralTrace(reference, candidate []float64, sampleRate int, opt Options) (Metrics, SpectralTrace) {
	var t SpectralTrace
	t.f0, _ = resolveF0(opt)
	m := compare(reference, candidate, sampleRate, opt, &t)
	return m, t
}

func (t *SpectralTrace) addFrame(offset int, weight float64, bins int, binHz float64, a, b []float64, rate int) *SpectralFrame {
	t.Frames = append(t.Frames, SpectralFrame{
		Offset: offset, Weight: weight, BinHz: binHz,
		ReferenceDB: make([]float64, bins-1), CandidateDB: make([]float64, bins-1),
	})
	f := &t.Frames[len(t.Frames)-1]
	// Exactly one FFT per input window, so the partial tracker starts at
	// sample zero even though it normally skips the first 50 ms.
	if t.f0 > 0 {
		r, rok := analyzePartials(a, rate, t.f0)
		c, cok := analyzePartials(b, rate, t.f0)
		if rok && cok {
			for k := 1; k <= maxPartials; k++ {
				if r.found[k] && c.found[k] {
					f.Partials = append(f.Partials, PartialPair{k, r.freq[k], c.freq[k], linToDB(r.amp[k]), linToDB(c.amp[k])})
				}
			}
		}
	}
	return f
}
