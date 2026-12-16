// Package globalfit compares keyboard-wide trends with independent note fits of
// the physical models on the Meta Upright. See
// scripts/steinway-physical/globalfit.
package globalfit

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"math"
	"math/cmplx"
	"os"
	"path/filepath"
	"strconv"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const (
	// Low and KeyCount span the keyboard, A0 to C8.
	Low, KeyCount = 21, 88
	// held is the number of keys with an own recording of the withheld layer.
	// The source changes its quiet layer at C7.
	held = 75
)

var (
	models   = []string{"dwg", "modal"}
	recorded = []int{32, 56, 80, 127} // velocities of the four source layers
	rates    = []int{48000, 44100}
	allVel   = kit.Range(1, 128)
)

// Headroom is the RMS level of the loudest strike in all calibrated banks.
const Headroom = 3000. / 32768

// BankPath is the shipped bank of a model, "dwg" or "modal", for a sound.
func BankPath(model, sound string) string {
	name := model
	if sound != "steinway" {
		name += "-" + sound
	}
	return kit.Root("scripts/steinway-physical/full-range/banks", name+".json.gz")
}

// Bank returns the notes of a shipped bank from A0 upwards.
func Bank(model, sound string) []*kit.Object { return notesOf(kit.ReadObject(BankPath(model, sound))) }

func notesOf(bank *kit.Object) []*kit.Object {
	return kit.Map(kit.Range(Low, Low+KeyCount), func(n int) *kit.Object { return bank.Object(strconv.Itoa(n)) })
}

// Decompress unpacks gzip data.
func Decompress(data []byte) []byte {
	return kit.Must(io.ReadAll(kit.Must(gzip.NewReader(bytes.NewReader(data)))))
}

// PackNotes encodes notes from A0 upwards as a bank.
func PackNotes(notes []*kit.Object) *kit.Object {
	out := kit.NewObject()
	for i, n := range notes {
		out.Set(strconv.Itoa(Low+i), n)
	}
	return out
}

// Render plays a batch and rejects silent strikes.
func Render(dir string, jobs []kit.Job) [][][]float64 {
	y := kit.Render(filepath.Join(dir, "render"), jobs)
	for i, job := range y {
		for j, x := range job {
			kit.Assert(kit.Peak(x) > 0, "silent render of key %d at velocity %d", jobs[i].Note, jobs[i].Vel[j])
		}
	}
	return y
}

// strikes renders the opening second, or with rms the mean power and peak of
// the first 200 ms, of notes from A0 upwards.
func strikes(dir, model string, notes []*kit.Object, rate int, vel []int, rms bool) [][][]float64 {
	size := rate
	if rms {
		size = rate / 5
	}
	jobs := make([]kit.Job, len(notes))
	for i, n := range notes {
		jobs[i] = kit.Job{Note: Low + i, Rate: rate, Samples: size, Vel: vel, Model: model, Key: n, RMS: rms}
	}
	return Render(dir, jobs)
}

// sweep measures all velocities at both rates: rate, key, velocity, and mean
// power and peak.
func sweep(dir, model string, notes []*kit.Object) [][][][]float64 {
	return kit.Map(rates, func(r int) [][][]float64 { return strikes(dir, model, notes, r, allVel, true) })
}

// flat stores nested measurements as float32, as they were rendered.
func flat(x [][][]float64) kit.Array {
	a := kit.Array{Shape: []int{len(x), len(x[0]), len(x[0][0])}, Type: "<f4"}
	for _, rows := range x {
		for _, r := range rows {
			a.Data = append(a.Data, r...)
		}
	}
	return a
}

func flatSweep(x [][][][]float64) kit.Array {
	a := kit.Array{Type: "<f4"}
	for _, r := range x {
		b := flat(r)
		a.Shape, a.Data = append([]int{len(x)}, b.Shape...), append(a.Data, b.Data...)
	}
	return a
}

// nested is the inverse of flat.
func nested(a kit.Array) [][][]float64 {
	return kit.Map(kit.Range(0, a.Len()), func(i int) [][]float64 { return a.At(i).Rows() })
}

// Rotation returns the phase steps between adjacent velocity layers of complex
// strike forces, given as interleaved values per layer for three strings. Each
// partial gets the angle that best aligns it on all strings.
func Rotation(force [][]float64) [][]float64 {
	orders := len(force[0]) / 6
	out := kit.Matrix(len(force)-1, orders)
	for l, row := range out {
		for o := range row {
			var sum complex128
			for s := range 3 {
				i := 2 * (s*orders + o)
				a, b := force[l][i:], force[l+1][i:]
				sum += complex(a[0], -a[1]) * complex(b[0], b[1])
			}
			row[o] = cmplx.Phase(sum)
		}
	}
	return out
}

// refreshed returns the note with interpolation phases matching its forces.
func refreshed(n *kit.Object) *kit.Object { return n.With("Rotate", Rotation(n.Rows("Force"))) }

// renderBaselines stores the shipped notes, and the waveguide with refreshed
// phases and with its dispersion fallback.
func renderBaselines(args []string) {
	kit.Args(args, 1, 1, "global render DIR")
	save := func(name, model string, notes []*kit.Object) {
		kit.SaveNPY(filepath.Join(args[0], name+".npy"), flat(strikes(args[0], model, notes, 48000, recorded, false)))
	}
	for _, m := range models {
		notes := Bank(m, "meta-upright")
		save(m+"-original", m, notes)
		if m == "dwg" {
			notes = kit.Map(notes, refreshed)
			save("rotated", m, notes)
			save("fallback", m, kit.Map(notes, func(n *kit.Object) *kit.Object { return n.With("Dispersive", true) }))
		}
	}
}

// readRecordings prepares the original Meta layers, preserving their common
// gain.
func readRecordings(args []string) {
	kit.Args(args, 2, 2, "global recordings META_DIR OUT.npy")
	out := make([][][]float64, KeyCount)
	kit.Parallel(KeyCount, 3, func(i int) {
		for layer := 1; layer <= 4; layer++ {
			out[i] = append(out[i], recording(args[0], Low+i, layer))
		}
	})
	kit.SaveNPY(args[1], flat(out))
}

func recording(dir string, n, layer int) []float64 {
	name := [...]string{"C", "Cs", "D", "Ds", "E", "F", "Fs", "G", "Gs", "A", "As", "B"}[n%12]
	path := filepath.Join(dir, fmt.Sprintf("INSPiano_Vel0%d_%s%d_01.wav", layer, name, n/12-1))
	kit.Assert(kit.Exists(path), "missing recording %s", path)
	x := kit.Float32s(kit.FFmpeg(nil, "-threads", "1", "-filter_threads", "1", "-i", path, "-t", "4",
		"-af", Rumble(n), "-ar", "48000", "-ac", "1", "-f", "f32le", "-"))
	start := max(0, Onset(x[:min(96000, len(x))])-4) * 96
	out := make([]float64, 96000)
	copy(out, x[start:])
	return out
}

// Rumble is the ffmpeg high-pass below a key, at 155 Hz from C4.
func Rumble(n int) string {
	c := strconv.FormatFloat(min(155, 155*kit.Exp2(float64(n/12-5))), 'f', -1, 64)
	return "highpass=f=" + c + ",highpass=f=" + c
}

// Onset is the index of the first of three successive 2 ms blocks above
// -12.8 dB of the loudest one.
func Onset(x []float64) int {
	power := make([]float64, len(x)/96)
	peak := 0.
	for i := range power {
		power[i] = kit.Power(x[96*i : 96*(i+1)])
		peak = max(peak, power[i])
	}
	for i := 2; i < len(power); i++ {
		if min(power[i-2], power[i-1], power[i]) >= .23*.23*peak {
			return i - 2
		}
	}
	kit.Assert(false, "no onset found")
	return 0
}

// listen matches whole passages with one constant gain each. Individual notes
// are never normalized.
func listen(args []string) {
	kit.Args(args, 2, 2, "global listen DIR OUT")
	kit.MakeDir(args[1])
	var names []string
	var signals [][]float64
	gain := .08
	for _, m := range []string{"modal", "dwg"} {
		for _, variant := range []string{"original", "study"} {
			name := m + "-" + variant
			x := kit.ReadF32(filepath.Join(args[0], name+".f32"))
			kit.Assert(len(x) == 1833600 && kit.Finite(x), "%s: invalid passage", name)
			x = kit.Scaled(x, 1/kit.RMS(x))
			gain = min(gain, .94/kit.Peak(x))
			names, signals = append(names, name), append(signals, x)
		}
	}
	for i, x := range signals {
		pcm := kit.PCM16(kit.Scaled(x, gain*32767))
		path := filepath.Join(args[1], names[i]+".wav")
		kit.WriteFile(path, kit.EncodeWAV(pcm, 48000, 1))
		y, _, _ := kit.DecodeWAV(kit.Must(os.ReadFile(path)))
		y = kit.Scaled(y, 1/32767.)
		kit.Assert(len(y) == len(x) && kit.Peak(y) < .95 && math.Abs(kit.RMS(y)-gain) < 1e-6, "%s: wrong level", path)
		fmt.Println(names[i], float64(len(y))/48000, kit.DB20(gain), kit.Peak(y))
	}
}

// Steps are the commands of this study.
var Steps = map[string]func(args []string){
	"adopt":      adopt,
	"crosscheck": crosscheck,
	"evaluate":   evaluate,
	"heldout":    heldout,
	"levels":     fitLevels,
	"listen":     listen,
	"overlay":    writeOverlay,
	"recordings": readRecordings,
	"render":     renderBaselines,
	"verify":     verify,
}
