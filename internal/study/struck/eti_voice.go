package struck

import (
	"cmp"
	_ "embed"
	"encoding/json"
	"fmt"
	"math"
	"math/cmplx"
	"os"
	"path/filepath"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// One pitch clock drives both the partials and the residual packets.
// Each address packs a harmonic number (zero based) and spline index.
type voiceKnot struct {
	Address int
	X, Y    float64
}
type etiVoicePatch struct {
	Hz    float64
	Clock etiClockModel
	Knots []voiceKnot
}

const voiceHop = sr / 40
const voiceCount = 6*sr/voiceHop + 3

func (m etiVoicePatch) carrier() []complex128 {
	pos := etiClockPositions(6*sr, m.Clock.Speeds)
	z := make([]complex128, len(pos))
	for i, t := range pos {
		z[i] = cmplx.Rect(1, 2*math.Pi*m.Hz*t/sr)
	}
	return z
}

func fitVoice(x []float64, key int, sparse bool) etiVoicePatch {
	m := etiVoicePatch{Hz: kit.PitchHz(key)}
	pitch := etiHarmonicPitch(x, m.Hz)
	for i := 0; i < len(x); i += etiClockHop {
		j := i / (sr / 20)
		t := float64(i%(sr/20)) / (sr / 20)
		m.Clock.Speeds = append(m.Clock.Speeds, ((1-t)*pitch[j]+t*pitch[j+1])/m.Hz)
	}
	z := m.carrier()
	grid := etiNewHarmonicGrid(len(x), voiceHop, false)
	residual := slices.Clone(x)
	buf := make([]float64, len(x))
	c := make([]complex128, len(x))
	coeff := make([]float64, 2*voiceCount*min(72, int(4200/m.Hz)))
	for range 2 {
		copy(c, z)
		for k := 0; k < len(coeff); k += 2 * voiceCount {
			grid.accumulate(residual, c, buf, 0, coeff[k:k+2*voiceCount])
			for i := range c {
				c[i] *= z[i]
			}
		}
	}
	for j := 0; j < len(coeff); j += 2 {
		m.Knots = append(m.Knots, voiceKnot{j / 2, coeff[j], coeff[j+1]})
	}
	if sparse {
		// Prune before fitting packets so they can recover omitted detail.
		power := func(k voiceKnot) float64 { return k.X*k.X + k.Y*k.Y }
		slices.SortStableFunc(m.Knots, func(a, b voiceKnot) int { return cmp.Compare(power(b), power(a)) })
		m.Knots = m.Knots[:min(3200, len(m.Knots))]
	}
	y, _ := m.harmonics()
	m.Clock = etiFitClockAt(kit.Sub(x, y.mix()), m.Clock.Speeds)
	return m
}

// Stems allow instantaneous linear edits without refitting. Attack and
// tail partition the packet layer with a complementary raised cosine.
type voiceStems [5][]float64

func (s voiceStems) mix() []float64 {
	y := make([]float64, len(s[0]))
	for _, v := range s {
		for i, a := range v {
			y[i] += a
		}
	}
	return y
}

func (m etiVoicePatch) harmonics() (voiceStems, int) {
	z := m.carrier()
	grid := etiNewHarmonicGrid(len(z), voiceHop, false)
	var s voiceStems
	for j := range s {
		s[j] = make([]float64, len(z))
	}
	var lanes [72][]complex128
	for _, k := range m.Knots {
		h := k.Address / voiceCount
		if lanes[h] == nil {
			lanes[h] = make([]complex128, voiceCount)
		}
		lanes[h][k.Address%voiceCount] = complex(k.X, k.Y)
	}
	c := slices.Clone(z)
	updates := len(z)
	for h, l := range lanes {
		if h > 0 {
			for i := range c {
				c[i] *= z[i]
			}
		}
		if l == nil {
			continue
		}
		updates += len(z)
		group := 0
		if h > 0 {
			group = 2 - h%2
		}
		for i, w := range grid.weights {
			var a complex128
			for j, v := range w {
				a += complex(v, 0) * l[i/voiceHop+j]
			}
			s[group][i] += real(c[i] * a)
		}
	}
	return s, updates
}

func (m etiVoicePatch) render() (voiceStems, int, int) {
	s, u := m.harmonics()
	r, p, v := m.Clock.render()
	for i, a := range r {
		t := min(1., max(0., (float64(i)/sr-.10)/.10))
		s[3][i] = a * (.5 + .5*math.Cos(math.Pi*t))
		s[4][i] = a - s[3][i]
	}
	return s, p + 1 + 3*len(m.Knots), u + v
}

//go:embed eti_voice.html
var etiVoicePage []byte

type voiceResult struct {
	etiNovelRow
	HarmonicResidual, TailResidual float64
}

func etiVoiceStudy(args []string) {
	kit.Args(args, 2, 3, "eti-voice NOVEL NEWDIR [sparse]")
	sparse := len(args) == 3
	kit.Assert(!sparse || args[2] == "sparse", "expected sparse")
	root := workspace(args[1])
	web := filepath.Join(root, "listening")
	kit.Check(os.Mkdir(root, 0700))
	kit.Check(os.Mkdir(web, 0700))
	rows := make([]voiceResult, 9)
	kit.Parallel(len(rows), 2, func(i int) {
		key, rank := etiDiagnosisKeys[i%3], etiCapacityRanks[2-i/3]
		id := fmt.Sprintf("%d-%d-", key, rank)
		for _, file := range []string{"0.wav", "H.wav"} {
			data := kit.Must(os.ReadFile(filepath.Join(args[0], "listening", id+file)))
			kit.Check(os.WriteFile(filepath.Join(web, id+file), data, 0600))
		}
		raw := etiAdaptiveAudio(kit.Must(os.ReadFile(filepath.Join(web, id+"0.wav"))))
		gain := kit.RMS(raw[:opening])
		x := kit.Scaled(raw, 1/gain)
		path := filepath.Join(root, id+"voice.json")
		kit.Check(os.WriteFile(path, kit.Must(json.Marshal(fitVoice(x, key, sparse))), 0600))
		var m etiVoicePatch
		kit.Check(json.Unmarshal(kit.Must(os.ReadFile(path)), &m))
		row := &rows[i]
		s, p, u := m.render()
		y := s.mix()
		kit.Assert(kit.Finite(y) && kit.Peak(y)*gain < 1, "invalid output")
		for j, v := range s {
			kit.Check(os.WriteFile(filepath.Join(web, fmt.Sprintf("%s%d.wav", id, j+1)), etiFloatWAV(v, gain), 0600))
		}
		row.Params, row.Updates, row.Model = p, u, "Voice"
		if sparse {
			row.Model = "Sparse"
		}
		etiDynamicMeasure(x, key, rank)(&row.etiDynamicRow, y, 0)
		row.Attack = gapMeasure(x).compare(gapMeasure(y)).attack
		row.Coverage, row.Middle = etiCompareTones(x, y)
		s[3], s[4] = nil, nil
		e := kit.Sub(x, s.mix())
		row.HarmonicResidual = 20 * math.Log10(kit.RMS(e)/kit.RMS(x))
		row.TailResidual = 20 * math.Log10(kit.RMS(e[sr/5:])/kit.RMS(x[sr/5:]))
		fmt.Printf("%s spectrum %.4f attack %.3f mid %.2f weak %d excess %d harmonic residual %.2f tail %.2f\n", id, row.Spectrum, row.Attack, row.Mid, row.Middle.Weak, row.Middle.Extra, row.HarmonicResidual, row.TailResidual)
	})
	kit.Check(os.WriteFile(filepath.Join(root, "results.json"), kit.Must(json.Marshal(rows)), 0600))
	kit.Check(os.WriteFile(filepath.Join(web, "index.html"), etiVoicePage, 0600))
}
