package summary

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"math"
	"math/cmplx"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/summary/audio"
)

const rate = 48000

func framePower(x []float64) []float64 { return kit.Spectrum(x[:4096], kit.Hann(4096))[:1024] }

func attackPower(x []float64) []float64 { return kit.Added(framePower(x), framePower(x[2048:])) }

func peaks(x []float64, lo, hi, n int, strict bool) []int {
	var out []int
	for i := lo; i <= hi; i++ {
		if x[i] > x[i-1] && (x[i] > x[i+1] || !strict && x[i] == x[i+1]) {
			out = append(out, i)
		}
	}
	slices.SortStableFunc(out, func(a, b int) int {
		if x[a] > x[b] {
			return -1
		}
		if x[a] < x[b] {
			return 1
		}
		return 0
	})
	return out[:min(n, len(out))]
}

// Keep the decimal points and line breaks aligned in the archived reports.
func vector(x []float64, digits int) string {
	cells := make([]string, len(x))
	maxWhole, maxFraction := 0, 0
	for i, v := range x {
		cells[i] = strings.TrimRight(fixed(v, digits), "0")
		whole, fraction, _ := strings.Cut(cells[i], ".")
		maxWhole = max(maxWhole, len(whole))
		maxFraction = max(maxFraction, len(fraction))
	}
	width := maxWhole + 1 + maxFraction
	perLine := max(1, 73/(width+1))
	var out strings.Builder
	out.WriteString("[")
	for i, v := range cells {
		if i > 0 {
			if i%perLine == 0 {
				out.WriteByte('\n')
			}
			out.WriteByte(' ')
		}
		whole, fraction, _ := strings.Cut(v, ".")
		digits := maxFraction
		if (i+1)%perLine == 0 && i+1 < len(cells) {
			digits = 0
		}
		fmt.Fprintf(&out, "%*s.%-*s", maxWhole, whole, digits, fraction)
	}
	out.WriteByte(']')
	return out.String()
}

func inspectD7(dir string, mechanisms bool) {
	for _, layer := range words("pp mf ff") {
		x := audio.TrebleAudio(filepath.Join(dir, "Piano."+layer+".D7.aiff"), true)
		start := audio.TrebleStart(x)
		if mechanisms {
			for _, ms := range []int{400, 600, 800} {
				n := ms * 48
				w := kit.Hann(n)
				spectrum := func(ch []float64) []float64 { return kit.PaddedSpectrum(ch[start:start+n], w, 480000) }
				l, r := spectrum(x[0]), spectrum(x[1])
				for j, p := range [][]float64{l, r, kit.Added(l, r)} {
					pk := peaks(p, 23350, 24050, 3, false)
					fmt.Println(layer, ms, []string{"L", "R", "both"}[j], vector(kit.Map(pk, func(i int) float64 { return float64(i) / 10 }), 2), vector(kit.Map(pk, func(i int) float64 { return kit.DB10(p[i] / p[pk[0]]) }), 2))
				}
			}
			continue
		}
		var attack [2][]float64
		var low, total [2]float64
		for i, ch := range x {
			attack[i] = attackPower(ch[start:])
			low[i] = kit.Sum(attack[i][:161])
			total[i] = kit.Sum(attack[i])
		}
		fmt.Println(layer, "crop ms", kit.Repr(float64(start)/48), "peak bin Hz", kit.Repr(float64(kit.ArgMax(kit.Added(attack[0], attack[1])))*rate/4096), "below 1880 Hz L/R/pooled", rounded(low[0]/total[0], 5), rounded(low[1]/total[1], 5), rounded(kit.Sum(low[:])/kit.Sum(total[:]), 5))
		var levels, h1, tail []float64
		for i := range 22 {
			frame := func(offset int) []float64 {
				j := offset + i*2048
				return kit.Added(framePower(x[0][j:]), framePower(x[1][j:]))
			}
			p := frame(start)
			levels = append(levels, kit.Sum(p))
			h1 = append(h1, kit.Sum(p[198:208])/kit.Sum(p))
			tail = append(tail, kit.Sum(frame(120000)))
		}
		floor := kit.Mean(tail)
		fmt.Println("frame dB above 2.5 s tail", vector(kit.Map(levels, func(v float64) float64 { return kit.DB10(v / floor) }), 1))
		fmt.Println("H1 fraction", vector(h1, 3))
	}
}

func db10(v float64) float64 { return kit.DB10(max(1e-30, v)) }

func stretched(f, b float64, n int) float64 {
	return f * float64(n) * math.Sqrt((1+b*float64(n*n))/(1+b))
}

func bassPitch(layers [][]float64, midi int) (float64, float64) {
	spectrum := make([]float64, rate*4+1)
	for _, x := range layers {
		p := kit.PaddedSpectrum(x[:rate], kit.Hann(rate), 8*rate)
		total := kit.Sum(p) * float64(len(layers))
		for i, v := range p {
			spectrum[i] += v / total
		}
	}
	var best, freq, stretch float64
	grid := kit.Geomspace(.000005, .005, 181)
	for j := -180; j <= 180; j++ {
		f := 440 * math.Exp2(float64(midi-69)/12+float64(j)/4800)
		for _, b := range grid {
			var score float64
			for n := 1; n <= 12; n++ {
				score += math.Sqrt(spectrum[kit.Round(8*stretched(f, b, n))])
			}
			if score > best {
				best, freq, stretch = score, f, b
			}
		}
	}
	return freq, stretch
}

func longestZero(x []float64) int {
	run, longest := 0, 0
	for _, v := range x {
		if v == 0 {
			run++
			longest = max(longest, run)
		} else {
			run = 0
		}
	}
	return longest
}

func bassRow(path string, ref []float64, k, v int, f, b float64) []string {
	read := func(filters ...string) []float64 {
		args := append([]string{"-threads", "1", "-filter_threads", "1", "-i", path, "-t", "4"}, filters...)
		return kit.Float32s(kit.FFmpeg(nil, append(args, "-f", "f32le", "-")...))
	}
	stereo := read()
	ch := audio.Stereo(stereo)
	cut := min(155, 155*math.Exp2(float64(k/12-5)))
	filtered := read("-af", fmt.Sprintf("highpass=f=%g,highpass=f=%g", cut, cut), "-ac", "1")
	start := audio.Onset(filtered)
	require(kit.Peak(kit.Sub(ref, filtered[start:start+96000])) < 1e-6, path)
	l, r := ch[0][start:start+96000], ch[1][start:start+96000]
	mid := kit.Scaled(kit.Added(l, r), .5)
	peak := kit.Peak(stereo)
	level := db10(kit.Power(ref[:9600]))
	values := []float64{f, b, float64(start) / 48, db10(peak * peak), level}
	var high []float64
	for _, x := range [][]float64{l, r, mid, ref, ref[384:], ref[1536:], ref[12000:], ref[36000:]} {
		p := attackPower(x)
		h := kit.Sum(p[171:])
		high = append(high, h)
		values = append(values, db10(h/kit.Sum(p)))
	}
	values = append(values, db10(2*high[2]/(high[0]+high[1])), float64(171+kit.ArgMax(attackPower(ref)[171:]))*rate/4096)
	for _, i := range []int{3, 0, 1} {
		values = append(values, db10(high[i]/(4096*kit.Energy(kit.Hann(4096)))))
	}
	fft := func(x []float64) []complex128 { return kit.RFFT(kit.Windowed(x[:rate], kit.Hann(rate)), rate) }
	a, left, right := fft(ref), fft(l), fft(r)
	power := func(z complex128) float64 { return real(z)*real(z) + imag(z)*imag(z) }
	partial := func(x []complex128, n int) float64 {
		i := kit.Round(stretched(f, b, n))
		p := kit.Map(x[:12000], power)
		return db10(kit.Sum(p[i-4:i+5]) / kit.Sum(p))
	}
	values = append(values, partial(a, 1), partial(a, 2), partial(a, 3), partial(left, 2), partial(right, 2))
	for n := 1; n <= 3; n++ {
		i := kit.Round(stretched(f, b, n))
		var mono, both float64
		for j := i - 4; j <= i+4; j++ {
			mono += power(left[j] + right[j])
			both += power(left[j]) + power(right[j])
		}
		values = append(values, db10(mono/(2*both)))
	}
	out := []string{strconv.Itoa(k), strconv.Itoa(v)}
	for _, x := range values {
		out = append(out, rounded(x, 8))
	}
	line := cmplx.Abs(a[10413]) * 4 / rate
	return append(out, strconv.Itoa(max(longestZero(l[960:]), longestZero(r[960:]))), rounded(db10(line*line), 8), rounded(db10(kit.Power(ref[36000:45600]))-level, 8))
}

func bassAudit(args []string) {
	kit.Args(args, 3, 3, "bass-audit directory prepared.npy archive.zip")
	file := kit.Must(os.Open(args[2]))
	hash := sha256.New()
	kit.Must(io.Copy(hash, file))
	kit.Check(file.Close())
	require(fmt.Sprintf("%x", hash.Sum(nil)) == "0536f29ea2342fe63571d3031e9c8edde2558f6abf7f31ebc866dee3a635bf60", args[2])
	data := kit.LoadNPY(args[1])
	wavs := kit.Must(zip.OpenReader(args[2]))
	defer wavs.Close()
	names := words("C Cs D Ds E F Fs G Gs A As B")
	fmt.Print("midi,velocity,hz,B,start_ms,peak_dbfs,level_dbfs,left,right,mono,prepared,delay_8ms,delay_32ms,sustain,late,stereo_high_loss,strongest_high_hz,high_dbfs,left_high,right_high,h1,h2,h3,h2_left,h2_right,mono_loss_h1,mono_loss_h2,mono_loss_h3,zeros,line_10413,decay_db\n")
	for k := 31; k <= 52; k++ {
		if k == 36 {
			continue
		}
		layers := data.At(k - 21).Rows()
		f, b := bassPitch(layers, k)
		for i, v := range []int{32, 56, 80, 127} {
			name := fmt.Sprintf("INSPiano_Vel0%d_%s%d_01.wav", i+1, names[k%12], k/12-1)
			path := filepath.Join(args[0], name)
			z := kit.Must(wavs.Open(name))
			require(bytes.Equal(kit.Must(io.ReadAll(z)), kit.Must(os.ReadFile(path))), path)
			kit.Check(z.Close())
			fmt.Print(strings.Join(bassRow(path, layers[i], k, v, f, b), ","), "\n")
		}
	}
}
