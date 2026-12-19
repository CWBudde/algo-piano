package struck

import (
	"fmt"
	"math"
	"math/cmplx"
	"slices"
	"testing"
	"time"
	"unsafe"
)

// Synthetic playback only. Coefficients and excitation are prepared before
// timing. Use the real second-order recurrence for each damped sinusoid.
type etiRTOsc struct{ now, next, a, b float64 }

func etiRTPole(m gapMode) etiRTOsc {
	step := cmplx.Rect(math.Exp(-m.rate/sr), 2*math.Pi*m.hz/sr)
	return etiRTOsc{real(m.z), real(m.z * step), 2 * real(step), -math.Exp(-2 * m.rate / sr)}
}

func etiRTSum(buf []float64, osc []etiRTOsc) {
	for i, o := range osc {
		x, y := o.now, o.next
		for j := range buf {
			buf[j] += x
			x, y = y, o.a*y+o.b*x
		}
		osc[i].now, osc[i].next = x, y
	}
}

const etiRTKnots = (6*sr-opening+etiTrackHop-1)/etiTrackHop + 3

type etiRTTrack struct {
	z, step complex128
	knots   [etiRTKnots]complex128
}

type etiRTVoice struct {
	base, attack []etiRTOsc
	tracks       []etiRTTrack
	pos          int
}

func (v *etiRTVoice) mix(dst []float64) {
	var main, burst [128]float64
	buf := main[:len(dst)]
	etiRTSum(buf, v.base)
	n := min(len(dst), max(0, 768-v.pos))
	if n > 0 {
		etiRTSum(burst[:n], v.attack)
	}
	for i := range n {
		j := v.pos + i
		t := float64(j+1) / 768
		rise := t * t * t * (4 - 3*t + 14*t*t*(1-t)*(1-t))
		attack := (1 - rise) * (.5 - .5*math.Cos(math.Pi*min(1, float64(j)/12)))
		buf[i] = buf[i]*rise + burst[i]*attack
	}
	if len(v.tracks) > 0 {
		for i := max(0, opening-v.pos); i < len(buf); i++ {
			j := v.pos + i - opening
			w := etiTrackBasis(j)
			for k := range v.tracks {
				tr := &v.tracks[k]
				var env complex128
				for p, a := range w {
					env += complex(a, 0) * tr.knots[j/etiTrackHop+p]
				}
				buf[i] += real(tr.z * env)
				tr.z *= tr.step
			}
		}
	}
	for i, x := range buf {
		dst[i] += x
	}
	v.pos += len(buf)
}

func etiRTSeed(count, voice int, dynamic bool) (v etiRTVoice, modes []gapMode) {
	for i := range count {
		hz := 40 + float64((137*i+voice)%14400)
		m := gapMode{hz: hz, rate: .1 + float64(i%97)/4, z: cmplx.Rect(1/float64(1+i), float64(i+voice))}
		modes = append(modes, m)
		v.base = append(v.base, etiRTPole(m))
		if dynamic && i < 96 {
			m.z *= -.3
			v.attack = append(v.attack, etiRTPole(m))
		}
	}
	if dynamic {
		v.tracks = make([]etiRTTrack, 12)
		for i := range v.tracks {
			tr := &v.tracks[i]
			tr.z, tr.step = 1, cmplx.Rect(1, 2*math.Pi*float64(355+103*i+voice)/sr)
			for k := range tr.knots {
				tr.knots[k] = cmplx.Rect(.005*math.Exp(-.02*float64(k)), float64(k+i)*.1)
			}
		}
	}
	return v, modes
}

func TestETIRealtimeBlocks(t *testing.T) {
	const n = opening + 3*etiTrackHop
	v, modes := etiRTSeed(144, 0, true)
	want := gapRender(modes, n, false)
	rise := gapRender([]gapMode{{z: 1}}, 768, false)
	for _, m := range modes[:96] {
		for i, w := range rise {
			sec := float64(i) / sr
			y := real(m.z * cmplx.Rect(math.Exp(-m.rate*sec), 2*math.Pi*m.hz*sec))
			want[i] -= .3 * y * (1 - w) * (.5 - .5*math.Cos(math.Pi*min(1, float64(i)/12)))
		}
	}
	for i, tr := range v.tracks {
		tmp := make([]float64, n-opening)
		etiTrackRender(tmp, float64(355+103*i), tr.knots[:])
		for j, x := range tmp {
			want[opening+j] += x
		}
	}
	got := make([]float64, n)
	// Odd block lengths also exercise crossing onset and knot boundaries.
	for i := 0; i < n; i += 117 {
		v.mix(got[i:min(i+117, n)])
	}
	for i, x := range want {
		if !(math.Abs(x-got[i]) < 1e-8) {
			t.Fatalf("frame %d got %g want %g", i, got[i], x)
		}
	}
}

// Native mono block budget, measured on one goroutine. Attack retriggers
// all voices every 768 frames. Sustain starts at the spline entry point.
// B/voice counts the state payload including the knots, excluding seed
// copies and allocator padding. P99 uses the latest 4096 blocks at most.
func BenchmarkETIRealtime(b *testing.B) {
	for _, count := range []int{144, 288, 576, 1152} {
		for _, phase := range []string{"base", "attack", "sustain"} {
			for _, voices := range []int{1, 8, 16} {
				b.Run(fmt.Sprintf("%d/%s/%d", count, phase, voices), func(b *testing.B) {
					counts := make([]int, voices)
					for i := range counts {
						counts[i] = count
					}
					etiBenchmarkMix(b, phase, counts)
				})
			}
		}
	}
}

func etiBenchmarkMix(b *testing.B, phase string, counts []int) {
	voices := len(counts)
	v := make([]etiRTVoice, voices)
	seeds := make([]etiRTVoice, voices)
	for i := range v {
		seeds[i], _ = etiRTSeed(counts[i], i, phase != "base")
		v[i] = seeds[i]
		v[i].base = slices.Clone(seeds[i].base)
		v[i].attack = slices.Clone(seeds[i].attack)
	}
	start, end := opening, 6*sr
	if phase == "attack" {
		start, end = 0, 768
	}
	var state uintptr
	for _, voice := range v {
		state += unsafe.Sizeof(voice) + uintptr(len(voice.base)+len(voice.attack))*unsafe.Sizeof(etiRTOsc{}) + uintptr(len(voice.tracks))*unsafe.Sizeof(etiRTTrack{})
	}
	var block [128]float64
	const budget = float64(len(block)) * 1e9 / sr
	var times [4096]int64
	samples, late := 0, 0
	pos := start
	b.ReportAllocs()
	for b.Loop() {
		begin := time.Now()
		clear(block[:])
		for i := range v {
			if pos == start {
				copy(v[i].base, seeds[i].base)
				copy(v[i].attack, seeds[i].attack)
				for j := range v[i].tracks {
					v[i].tracks[j].z = 1
				}
				v[i].pos = start
			}
			v[i].mix(block[:])
		}
		dt := time.Since(begin).Nanoseconds()
		times[samples%len(times)] = dt
		samples++
		if float64(dt) > budget {
			late++
		}
		pos += len(block)
		if pos >= end {
			pos = start
		}
	}
	tail := times[:min(samples, len(times))]
	slices.Sort(tail)
	b.ReportMetric(float64(state)/float64(voices), "B/voice")
	b.ReportMetric(float64(tail[(99*len(tail)-1)/100])/1e3, "us/p99")
	b.ReportMetric(100*float64(late)/float64(samples), "late-%")
	b.ReportMetric(100*float64(b.Elapsed().Nanoseconds())/float64(samples)/budget, "budget-%")
}
