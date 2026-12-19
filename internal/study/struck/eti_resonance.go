package struck

import (
	"cmp"
	"math"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// One resolved tonal peak, not necessarily a harmonic or a single pole.
// Track samples are centered at 0.4, 0.5, …, 5.8 s. A missing detection
// is nil, so neither the display nor a decay fit implies a measured zero.
type etiResonance struct {
	Hz                                            float64
	H                                             int
	Cents, LevelDB                                float64
	GlideCents, EarlySlope, LateSlope, Modulation *float64
	EarlyFrames, LateFrames                       int
	Flags                                         []string
	TrackHz, LevelsDB                             []*float64
}

const (
	etiResFFT    = 65536
	etiResBin    = float64(sr) / etiResFFT
	etiResFrames = (6*sr-opening-4*etiHopSamples)/etiHopSamples + 1
)

type etiTone struct{ hz, db float64 }

// Find local maxima without snapping to a harmonic grid. The Hann main
// lobe extends about 5 Hz each way. Reject peaks whose skirts 6–10 Hz
// away on either side are within 10 dB of the maximum. This suppresses
// noise, sidelobes and unresolved neighbors. Integrate the main lobe.
func etiTones(power []float64) []etiTone {
	var tones []etiTone
	for i := int(math.Floor(300 / etiResBin)); i <= int(math.Floor(12000/etiResBin))+1; i++ {
		v := power[i]
		if v <= power[i-1] || v < power[i+1] || v < 1e-6/13 {
			continue
		}
		if 10*max(kit.Mean(power[i-14:i-7]), kit.Mean(power[i+8:i+15])) > v {
			continue
		}
		if kit.Peak(power[i-7:i+8]) > v {
			continue
		}
		offset, flag := etiPeakHz(power[i-1:i+2], etiResBin)
		hz := float64(i-1)*etiResBin + offset
		if flag != "" || hz <= 300 || hz > 12000 {
			continue
		}
		level := etiPowerDB(kit.Sum(power[i-6 : i+7]))
		if level > etiFloorDB {
			tones = append(tones, etiTone{hz, level})
		}
	}
	slices.SortStableFunc(tones, func(a, b etiTone) int { return cmp.Compare(b.db, a.db) })
	return tones
}

type etiRidge struct {
	last   int
	points [etiResFrames]etiTone
}

// Assign strongest peaks first, at most once per track and frame.
// Allow one native FFT resolution element (2.5 Hz) per hop and bridge
// at most two missing detections. No new track can qualify after 0.6 s.
func etiFollow(tracks []*etiRidge, tones []etiTone, frame int) []*etiRidge {
	for _, tone := range tones {
		var nearest *etiRidge
		best := math.Inf(1)
		for _, r := range tracks {
			gap := frame - r.last
			if gap < 1 || gap > 3 {
				continue
			}
			d := math.Abs(r.points[r.last].hz - tone.hz)
			if d <= 2.5*float64(gap) && d < best {
				best, nearest = d, r
			}
		}
		if nearest == nil {
			if frame > 2 {
				continue
			}
			nearest = &etiRidge{}
			tracks = append(tracks, nearest)
		}
		nearest.points[frame] = tone
		nearest.last = frame
	}
	return tracks
}

// Early estimates use windows fully inside 0.2–1 s, late ones 1–6 s.
// Keep gaps in the regression time axis. Glide compares the medians of
// the two observed portions and does not extrapolate to the end of a note.
func (r *etiRidge) measure(f0 float64, weakFundamental bool) (etiResonance, bool) {
	var early, late, level []float64
	var dbs [etiResFrames]float64
	out := etiResonance{Flags: []string{}, TrackHz: make([]*float64, etiResFrames), LevelsDB: make([]*float64, etiResFrames)}
	for i, p := range r.points {
		dbs[i] = etiFloorDB
		if p.hz == 0 {
			continue
		}
		dbs[i] = p.db
		out.TrackHz[i], out.LevelsDB[i] = etiEstimate(p.hz), etiEstimate(p.db)
		if i < 5 {
			early = append(early, p.hz)
			level = append(level, p.db)
		}
		if i >= 8 {
			late = append(late, p.hz)
		}
	}
	if len(early) < 3 {
		return etiResonance{}, false
	}
	out.EarlyFrames, out.LateFrames = len(early), len(late)
	out.Hz, out.LevelDB = kit.Median(early), kit.Median(level)
	out.H = max(1, int(math.Round(out.Hz/f0)))
	out.Cents = 1200 * math.Log2(out.Hz/(float64(out.H)*f0))
	minDB := math.Nextafter(etiFloorDB, 0)
	slope, _ := etiSlope(dbs[:5], .1, minDB)
	out.EarlySlope = etiEstimate(slope)
	if len(late) >= 3 {
		slope, mod := etiSlope(dbs[8:], .1, minDB)
		out.LateSlope, out.Modulation = etiEstimate(slope), etiEstimate(mod)
		out.GlideCents = etiEstimate(1200 * math.Log2(kit.Median(late)/out.Hz))
	}
	if weakFundamental {
		out.Flags = append(out.Flags, "uncertain fundamental")
	}
	if len(early) < 5 {
		out.Flags = append(out.Flags, "partial early coverage")
	}
	if len(late) < 10 {
		out.Flags = append(out.Flags, "short late coverage")
	}
	return out, true
}

func etiResonances(x []float64, k int) []etiResonance {
	kit.Assert(len(x) == 6*sr && kit.Finite(x), "expected six seconds of finite samples")
	level := kit.RMS(x[:opening])
	kit.Assert(level > 0 && !math.IsInf(level, 0), "invalid strike opening")
	x = kit.Scaled(x, 1/level)
	f0 := gapPitch(x, k)
	fft := etiPowerWindow(4*etiHopSamples, etiResFFT)
	var tracks []*etiRidge
	lo, hi := etiHarmonicRange(1, f0, etiResBin)
	strong := 0
	for i := range etiResFrames {
		power := fft(x[opening+i*etiHopSamples:])
		if i < 5 {
			_, flag := etiPeakHz(power[lo:hi], etiResBin)
			if flag == "" && etiPowerDB(kit.Sum(power[lo:hi])) > etiFloorDB {
				strong++
			}
		}
		tracks = etiFollow(tracks, etiTones(power), i)
	}
	weak := strong < 3 || math.Abs(1200*math.Log2(f0/kit.PitchHz(k))) >= 49
	out := []etiResonance{}
	for _, r := range tracks {
		if item, ok := r.measure(f0, weak); ok {
			out = append(out, item)
		}
	}
	slices.SortStableFunc(out, func(a, b etiResonance) int { return cmp.Compare(b.LevelDB, a.LevelDB) })
	return out[:min(12, len(out))]
}
