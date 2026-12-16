//go:build kawai_study

package main

import (
	"compress/gzip"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"sync"
	"time"

	fft "github.com/cwbudde/algo-fft"
	"github.com/cwbudde/algo-piano/internal/physicalfit"
	"github.com/cwbudde/algo-piano/piano"
)

type note = physicalfit.Note

var velocities = []int{32, 80, 127}
var levels = []float64{.26 * 3000 / 32768, .55 * 3000 / 32768, 3000. / 32768}

func must(e error) {
	if e != nil {
		panic(e)
	}
}
func read(s string) []byte { b, e := os.ReadFile(s); must(e); return b }
func save(s string, x any) { b, e := json.Marshal(x); must(e); must(os.WriteFile(s, b, 0644)) }

var src, out string

func raw(n, l int) []float32 {
	b := read(filepath.Join(src, fmt.Sprintf("I%d-%d.wav", n, l)))
	if string(b[:4]) != "RIFF" || string(b[36:40]) != "data" || binary.LittleEndian.Uint32(b[24:]) != 48000 || binary.LittleEndian.Uint16(b[34:]) != 16 || binary.LittleEndian.Uint16(b[22:]) != 1 {
		panic("expected canonical mono 48k PCM16")
	}
	b = b[44:]
	x := make([]float32, min(240000, len(b)/2))
	for i := range x {
		x[i] = float32(int16(binary.LittleEndian.Uint16(b[2*i:])))
	}
	return x
}
func db(x float64) float64 { return 20 * math.Log10(max(x, 1e-10)) }
func rms(a []float32) float64 {
	var s float64
	for _, x := range a {
		s += float64(x) * float64(x)
	}
	return math.Sqrt(s / float64(len(a)))
}
func params(n int, v *note) *piano.Params {
	p := piano.NewDefaultParams()
	p.StringModel = piano.StringModelDWG
	piano.StudyFit(p, n, v)
	p.MinNote, p.MaxNote = n, n
	p.ModalPartials = 12
	p.ModalGainExponent = .5
	p.UnisonCrossfeed = .0001
	p.BridgeCoupling = .004
	p.BodyDryMix = 1
	p.RoomWetMix = 0
	p.ResonanceEnabled = true
	p.ResonanceGain = .00003
	p.PerNote[n] = &piano.NoteParams{StrikePosition: .119}
	return p
}
func strike(p *piano.Piano, n, vel, samples int) []float32 {
	p.NoteOn(n, vel)
	x := make([]float32, samples)
	for i := 0; i < samples; i += 128 {
		a := p.Process(128)
		for j := range min(128, samples-i) {
			x[i+j] = a[2*j]
		}
	}
	return x
}

type spectrum struct {
	a   []float64
	lev float64
}
type analyzer struct {
	plan       *fft.PlanReal[float64, complex128]
	window, in []float64
	spec       []complex128
	starts     []int
}

func analysis(size int, starts []int) *analyzer {
	p, e := fft.NewPlanReal64(size)
	must(e)
	a := &analyzer{p, make([]float64, size), make([]float64, size), make([]complex128, size/2+1), starts}
	for i := range size {
		a.window[i] = (1 - math.Cos(2*math.Pi*float64(i)/float64(size))) / float64(size)
	}
	return a
}
func (a *analyzer) frames(x []float32) []spectrum {
	gain := 1 / max(1e-12, rms(x[:9600]))
	out := make([]spectrum, len(a.starts))
	for i, start := range a.starts {
		frame := x[start : start+len(a.in)]
		for j, y := range frame {
			a.in[j] = gain * float64(y) * a.window[j]
		}
		must(a.plan.Forward(a.spec, a.in))
		f := spectrum{make([]float64, len(a.in)/4), gain * rms(frame)}
		for j := range f.a {
			z := a.spec[j]
			f.a[j] = math.Sqrt(real(z)*real(z) + imag(z)*imag(z))
		}
		out[i] = f
	}
	return out
}
func distance(t, y []spectrum) (score, linear, env float64) {
	for i, f := range t {
		var d1, d2, e1, e2 float64
		for k, u := range f.a {
			v := y[i].a[k]
			delta := math.Sqrt(u+.0004) - math.Sqrt(v+.0004)
			d1 += delta * delta
			e1 += u
			d2 += (u - v) * (u - v)
			e2 += u * u
		}
		score += math.Sqrt(d1 / max(.15, e1))
		linear += math.Sqrt(d2 / max(.003, e2))
		env += math.Abs(db(f.lev+.002) - db(y[i].lev+.002))
	}
	z := float64(len(t))
	return score / z, linear / z, env / z
}

type metrics struct{ Score, Spectrum, Attack, Short, Late, Tail float64 }
type target struct {
	samples     []float32
	short, long []spectrum
	late, tail  float64
	end         int
}

func level(x []float32, start, end int) float64 { return db(rms(x[start:end]) / rms(x[:9600])) }
func frames(x []float32) ([]spectrum, []spectrum) {
	var starts []int
	for i := 0; i+4096 <= 96000; i += 2048 {
		starts = append(starts, i)
	}
	return analysis(512, []int{0, 256}).frames(x), analysis(4096, starts).frames(x)
}
func reference(n, l int) target {
	x := raw(n, l)
	a, b := frames(x)
	t := target{samples: x, short: a, long: b, late: level(x, 48000, 96000), end: 96000}
	for end := 120000; end <= len(x); end += 24000 {
		if level(x, end-24000, end) < -48 {
			break
		}
		t.end = end
	}
	if t.end > 96000 {
		t.tail = level(x, 96000, t.end)
	}
	return t
}
func (t target) compare(x []float32) metrics {
	a, b := frames(x)
	_, short, _ := distance(t.short, a)
	s, q, e := distance(t.long, b)
	u, r, _ := distance(t.long[:2], b[:2])
	late := math.Abs(level(x, 48000, 96000) - t.late)
	tail := 0.
	if t.end > 96000 {
		tail = math.Abs(level(x, 96000, t.end) - t.tail)
	}
	return metrics{s + .7*q + .02*e + .18*u + .12*r + .15*short + .025*min(15., late) + .014*min(18., tail), q, r, short, late, tail}
}
func render(n, vel, rate, count int, v *note) []float32 {
	return strike(piano.NewPiano(rate, 16, params(n, v)), n, vel, count)
}
func main() {
	if len(os.Args) < 4 {
		panic("usage: fit source-directory output-directory keys...")
	}
	if len(os.Args) > 91 {
		panic("expected at most 88 keys")
	}
	src, out = os.Args[1], os.Args[2]
	must(os.MkdirAll(out, 0755))
	sound := os.Getenv("SOUND")
	if sound == "" {
		sound = "kawai-grand"
	}
	var bank, modal map[int]*note
	if os.Getenv("STAGE") != "rhodes" {
		var e error
		bank, e = physicalfit.Bank("dwg", sound, 144, true)
		must(e)
		modal, e = physicalfit.Bank("modal", sound, 144, true)
		must(e)
	}
	verify := os.Getenv("VERIFY_BANK")
	if verify != "" {
		f, err := os.Open(verify)
		must(err)
		defer f.Close()
		z, err := gzip.NewReader(f)
		must(err)
		defer z.Close()
		bank = nil
		must(json.NewDecoder(z).Decode(&bank))
		if len(bank) != 88 {
			panic("incomplete bank")
		}
	}
	jobs := make(chan int, 88)
	for _, arg := range os.Args[3:] {
		n, e := strconv.Atoi(arg)
		must(e)
		if n < 21 || n > 108 {
			panic("invalid MIDI key")
		}
		jobs <- n
	}
	close(jobs)
	var wg sync.WaitGroup
	for range runtime.GOMAXPROCS(0) {
		wg.Go(func() {
			for n := range jobs {
				start := time.Now()

				var t [3]target
				for l := range t {
					t[l] = reference(n, l)
				}
				if verify != "" {
					save(filepath.Join(out, fmt.Sprint(n, ".json")), evaluate(n, *bank[n], t).Measures)
				} else if bank == nil {
					fitRhodes(n, t)
				} else {
					study(n, *bank[n], modal[n], t)
				}
				fmt.Println(n, time.Since(start))
			}
		})
	}
	wg.Wait()
}
