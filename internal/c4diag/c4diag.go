// Package c4diag supplies the common offline experiment controls for the C4 gate.
package c4diag

import (
	"math"

	"github.com/cwbudde/algo-piano/analysis"
	"github.com/cwbudde/algo-piano/internal/render"
	"github.com/cwbudde/algo-piano/piano"
)

const (
	Rate    = 48000
	block   = 128
	release = (Rate*7/2 + block - 1) / block * block
)

// Render follows piano-distance's note timing, relative stop and float64 downmix.
// Retain the full path's duration in the dry control, so dropping the room
// cannot shorten the post-release observation interval.
func Render(params piano.Params, note, velocity int, dry bool, duration int) []float64 {
	p := piano.NewPiano(Rate, 16, &params)
	if dry {
		p.SetBodyIR([]float32{1})
		p.SetIRMix(1, 1, 0, 1)
	}
	p.NoteOn(note, velocity)
	detector := render.NewDecayDetector(-90, 6, true)
	var out []float64
	for len(out) < 30*Rate {
		if len(out) == release {
			p.NoteOff(note)
		}
		n := block
		if duration > 0 {
			n = min(n, duration-len(out))
		}
		st := p.Process(n)
		for i := 0; i < len(st); i += 2 {
			out = append(out, 0.5*(float64(st[i])+float64(st[i+1])))
		}
		if duration > 0 {
			if len(out) >= duration {
				break
			}
		} else if len(out) < 2*Rate {
			detector.Track(st)
		} else if detector.Update(st) {
			break
		}
	}
	return out
}

type Report struct {
	Preset  string   `json:"preset"`
	Route   string   `json:"route"`
	Lag     int      `json:"lag_samples"`
	Frames  int      `json:"aligned_frames"`
	RMSE    float64  `json:"spectral_rmse_db"`
	Below   float64  `json:"below_22050_db"`
	Above   float64  `json:"at_or_above_22050_db"`
	Windows []window `json:"windows"`
}

type window struct {
	Phase    string                 `json:"phase"`
	Center   float64                `json:"candidate_center_s"`
	Weight   float64                `json:"normalized_weight"`
	Cells    []cell                 `json:"bands"`
	Partials []analysis.PartialPair `json:"partials"`
}

type peak struct {
	Hz float64 `json:"hz"`
	DB float64 `json:"db"`
}

type cell struct {
	Lower         int     `json:"from_hz"`
	Upper         int     `json:"to_hz"`
	Bins          int     `json:"bins"`
	Contribution  float64 `json:"contribution_db"`
	ReferencePeak peak    `json:"reference_peak"`
	CandidatePeak peak    `json:"candidate_peak"`
	MeanDelta     float64 `json:"mean_candidate_minus_reference_db"`
}

// Summarize partitions the complete gate squared error by time and frequency.
func Summarize(t analysis.SpectralTrace) Report {
	var r Report
	var total float64
	for _, f := range t.Frames {
		total += f.Weight
	}
	for _, f := range t.Frames {
		center := t.CandidateStart + f.Offset + len(f.ReferenceDB) + 1
		w := window{Center: float64(center) / Rate, Phase: "sustain", Weight: f.Weight / total, Partials: f.Partials}
		if center < Rate/10 {
			w.Phase = "attack"
		} else if center >= release {
			w.Phase = "post-release"
		}
		lo, i := 0, 0
		for _, hi := range []int{500, 2000, 6000, 12000, 18000, 22050, 24000} {
			c := cell{Lower: lo, Upper: hi}
			var sum float64
			for i < len(f.ReferenceDB) && float64(i+1)*f.BinHz < float64(hi) {
				hz := float64(i+1) * f.BinHz
				if c.Bins == 0 || f.ReferenceDB[i] > c.ReferencePeak.DB {
					c.ReferencePeak = peak{hz, f.ReferenceDB[i]}
				}
				if c.Bins == 0 || f.CandidateDB[i] > c.CandidatePeak.DB {
					c.CandidatePeak = peak{hz, f.CandidateDB[i]}
				}
				d := f.CandidateDB[i] - f.ReferenceDB[i]
				sum += d * d
				c.MeanDelta += d
				c.Bins++
				i++
			}
			if c.Bins > 0 {
				c.MeanDelta /= float64(c.Bins)
				ms := sum * w.Weight / float64(len(f.ReferenceDB))
				c.Contribution = math.Sqrt(ms)
				if hi <= 22050 {
					r.Below += ms
				} else {
					r.Above += ms
				}
				w.Cells = append(w.Cells, c)
			}
			lo = hi
		}
		r.Windows = append(r.Windows, w)
	}
	r.Below, r.Above = math.Sqrt(r.Below), math.Sqrt(r.Above)
	return r
}
