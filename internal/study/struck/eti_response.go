package struck

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"math"
	"math/cmplx"
	"os"
	"path/filepath"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"gonum.org/v1/gonum/mat"
)

// Harmonics use a common clock, a two-stage decay and a rotating beat.
// Log amplitudes interpolate in dB. Phase is relative to the fundamental.
type responsePartial struct {
	Log    [6]float64
	Phase  float64
	Strike [5]float64
}
type responseAnchor struct {
	Rank     int
	Pitch    [6]float64
	Partials []responsePartial
}
type responseKey struct {
	Hz, Beat float64
	Anchors  []responseAnchor
}

func responseBasis(t, beat float64) [6]float64 {
	s, c := math.Sincos(2 * math.Pi * t * beat)
	return [6]float64{1, t, math.Exp(-t / .075), math.Exp(-t / .75), s, c}
}
func responseDot(a, b [6]float64) float64 {
	y := 0.
	for i, v := range a {
		y += v * b[i]
	}
	return y
}

const responseFrames = 237

type responseCurve [responseFrames]float64

func responseTime(i int) float64 { return float64(i+2) / 40 }

// Reuse the same damped least-squares projector across ranks and harmonics.
func responseProjector(beat float64) func(responseCurve) [6]float64 {
	a := mat.NewDense(responseFrames+6, 6, nil)
	for i := range responseFrames {
		b := responseBasis(responseTime(i), beat)
		a.SetRow(i, b[:])
	}
	for i := range 6 {
		a.Set(responseFrames+i, i, .12)
	}
	var inv mat.Dense
	kit.Check(inv.Solve(a, mat.NewDiagDense(responseFrames+6, responseOnes(responseFrames+6))))
	return func(y responseCurve) (v [6]float64) {
		for j := range v {
			v[j] = kit.Dot(inv.RawRowView(j)[:responseFrames], y[:])
		}
		return
	}
}
func responseOnes(n int) []float64 {
	v := make([]float64, n)
	for i := range v {
		v[i] = 1
	}
	return v
}

type responseObservation struct {
	pitch   responseCurve
	levels  []responseCurve
	phases  []float64
	strikes [][5]float64
}

func observeResponse(raw []float64, hz float64) responseObservation {
	x := kit.Scaled(raw, 1/kit.RMS(raw[:opening]))
	pitch := etiHarmonicPitch(x, hz)
	fundamental := etiHarmonicCarrier(pitch)
	var obs responseObservation
	for i := range obs.pitch {
		j := i/2 + 1
		obs.pitch[i] = pitch[j] - hz
		if i%2 != 0 {
			obs.pitch[i] = (pitch[j]+pitch[j+1])*.5 - hz
		}
	}
	// Hann demodulation with a 100 ms window. Decimate the inner product
	// to 24 kHz, retaining headroom for the highest partial at 4.2 kHz.
	w := kit.Hann(sr / 20)
	c := slices.Clone(fundamental)
	first := 0.
	for h := 1; h <= min(72, int(4200/hz)); h++ {
		var levels responseCurve
		var phase complex128
		for i := range levels {
			var a complex128
			for j, v := range w {
				k := i*sr/40 + 2*j
				a += complex(v*x[k], 0) * cmplx.Conj(c[k])
			}
			a *= complex(4./float64(len(w)), 0)
			levels[i] = math.Log(max(1e-6, cmplx.Abs(a)))
			if i < 6 {
				phase += a
			}
		}
		if h == 1 {
			first = cmplx.Phase(phase)
		}
		obs.phases = append(obs.phases, math.Remainder(cmplx.Phase(phase)-float64(h)*first, 2*math.Pi))
		// Excitation levels from short windows one nominal period long.
		var strike [5]float64
		period := int(math.Round(sr / hz))
		for j := range strike {
			var z complex128
			start := (2*j+1)*sr/80 - period/2
			for k := start; k < start+period; k++ {
				z += complex(x[k], 0) * cmplx.Conj(c[k])
			}
			strike[j] = math.Log(max(1e-6, 2*cmplx.Abs(z)/float64(period)))
		}
		obs.strikes = append(obs.strikes, strike)
		obs.levels = append(obs.levels, levels)
		for i := range c {
			c[i] *= fundamental[i]
		}
	}
	return obs
}

func learnResponse(hz float64, obs []responseObservation, ranks []int) responseKey {
	m := responseKey{Hz: hz}
	// A shared beat rate is selected by the fundamental's log-level error.
	best := math.Inf(1)
	for j := 4; j <= 80; j++ {
		beat := float64(j) / 20
		project := responseProjector(beat)
		cost := 0.
		for _, o := range obs {
			a := project(o.levels[0])
			for i, v := range o.levels[0] {
				d := v - responseDot(a, responseBasis(responseTime(i), beat))
				cost += d * d
			}
		}
		if cost < best {
			best, m.Beat = cost, beat
		}
	}
	project := responseProjector(m.Beat)
	for i, o := range obs {
		a := responseAnchor{Rank: ranks[i], Pitch: project(o.pitch)}
		for j, v := range o.levels {
			a.Partials = append(a.Partials, responsePartial{project(v), o.phases[j], o.strikes[j]})
		}
		m.Anchors = append(m.Anchors, a)
	}
	return m
}

func (m responseKey) at(rank float64) responseAnchor {
	i := 0
	for i+2 < len(m.Anchors) && float64(m.Anchors[i+1].Rank) < rank {
		i++
	}
	a, b := m.Anchors[i], m.Anchors[i+1]
	t := min(1., max(0., (rank-float64(a.Rank))/float64(b.Rank-a.Rank)))
	blend := func(x, y [6]float64) [6]float64 {
		for j := range x {
			x[j] += t * (y[j] - x[j])
		}
		return x
	}
	a.Pitch = blend(a.Pitch, b.Pitch)
	a.Partials = slices.Clone(a.Partials)
	for j, p := range a.Partials {
		q := b.Partials[j]
		p.Log = blend(p.Log, q.Log)
		p.Phase += t * math.Remainder(q.Phase-p.Phase, 2*math.Pi)
		for n := range p.Strike {
			p.Strike[n] += t * (q.Strike[n] - p.Strike[n])
		}
		a.Partials[j] = p
	}
	return a
}

type responseEdit struct{ Rank, Drive, Rise, Decay, Depth, Rate, Glide, Strike float64 }

func neutralResponse(rank int) responseEdit { return responseEdit{float64(rank), 0, 3, 1, 1, 1, 1, 1} }

func (m responseKey) render(e responseEdit) []float64 {
	a := m.at(e.Rank)
	upper := m.at(e.Rank + e.Drive)
	copy(a.Partials[1:], upper.Partials[1:])
	const hop = sr / 200
	y := make([]float64, 6*sr)
	phase := 0.
	// Linear interpolation of oscillator gains at 200 Hz.
	amps := make([]float64, len(a.Partials))
	for start := 0; start < len(y); start += hop {
		t := float64(start+hop) / sr
		b := responseBasis(t, m.Beat*e.Rate)
		b[4] *= e.Depth
		b[5] *= e.Depth
		d := b
		d[1] = min(6., t*e.Decay)
		d[3] = math.Exp(-t * e.Decay / .75)
		hz := m.Hz + a.Pitch[0] + e.Glide*(responseDot(a.Pitch, b)-a.Pitch[0])
		omega := 2 * math.Pi * hz / sr
		for j, p := range a.Partials {
			h := float64(j + 1)
			level := responseDot(p.Log, d)
			if t < .1375 {
				pos := max(0., t*40-.5)
				k := int(pos)
				next := level
				if k+1 < len(p.Strike) {
					next = p.Strike[k+1]
				}
				attack := p.Strike[k] + (pos-float64(k))*(next-p.Strike[k])
				level += e.Strike * (attack - level)
			}
			end := math.Exp(min(1., level))
			amp := amps[j]
			if start == 0 {
				amp = end
			}
			delta := (end - amp) / hop
			amps[j] = end
			if max(amp, end) < 1e-5 {
				continue
			}
			z := cmplx.Rect(1, h*phase+p.Phase)
			step := cmplx.Rect(1, h*omega)
			for i := range y[start : start+hop] {
				y[start+i] += amp * real(z)
				amp += delta
				z *= step
			}
		}
		phase += omega * hop
	}
	for i := range y {
		y[i] *= 1 - math.Exp(-1000*float64(i)/(e.Rise*sr))
	}
	return y
}

type responseScore struct {
	Key, Rank                  int
	Spectrum, Attack, Envelope float64
}

func etiResponse(args []string) {
	kit.Args(args, 2, 2, "eti-response ZIP NEWDIR")
	z := kit.Must(zip.OpenReader(args[0]))
	defer z.Close()
	ix := etiCatalog(&z.Reader)
	root := workspace(args[1])
	kit.Check(os.Mkdir(root, 0700))
	save := func(name string, v any) {
		kit.Check(os.WriteFile(filepath.Join(root, name), kit.Must(json.Marshal(v)), 0600))
	}
	kit.Parallel(3, 3, func(i int) {
		k := etiDiagnosisKeys[i]
		ranks := etiTrain[2]
		read := func(rank int) []float64 {
			x := ix[k][rank-1].decode(root, sr)
			kit.Assert(len(x) >= 6*sr, "short strike")
			return x[:6*sr]
		}
		var obs []responseObservation
		for _, rank := range ranks {
			obs = append(obs, observeResponse(read(rank), kit.PitchHz(k)))
		}
		m := learnResponse(kit.PitchHz(k), obs, ranks)
		save(fmt.Sprintf("%d.json", k), m)
		fmt.Println(k, "beat", m.Beat)
		var rows, withoutStrike []responseScore
		for _, r := range etiHeldRanks(etiFullJob(k)) {
			x := read(r)
			y := m.render(neutralResponse(r))
			ref := gapMeasure(x)
			plain := neutralResponse(r)
			plain.Strike = 0
			base := ref.compare(gapMeasure(m.render(plain)))
			withoutStrike = append(withoutStrike, responseScore{k, r, base.spectral, base.attack, base.envelope})
			v := ref.compare(gapMeasure(y))
			rows = append(rows, responseScore{k, r, v.spectral, v.attack, v.envelope})
			if slices.Contains(etiCapacityRanks, r) {
				fmt.Println(k, r, v)
			}
		}
		save(fmt.Sprintf("%d-scores.json", k), rows)
		save(fmt.Sprintf("%d-no-strike.json", k), withoutStrike)
	})
}
