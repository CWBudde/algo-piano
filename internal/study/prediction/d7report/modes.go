package d7report

import (
	"cmp"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math"
	"math/cmplx"
	"os"
	"path/filepath"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/summary/audio"
)

type take struct{ k, v int }

var layers = map[int]string{32: "pp", 80: "mf", 127: "ff"}

func (t take) file() string { return "Piano." + layers[t.v] + "." + names[t.k-95] + ".aiff" }

func recording(dir string, t take, filtered bool) ([][]float64, int, string) {
	path := filepath.Join(dir, t.file())
	x := audio.TrebleAudio(path, true)
	start := audio.TrebleStart(x)
	if !filtered {
		x = audio.TrebleAudio(path, false)
	}
	for j := range x {
		x[j] = x[j][start:]
		require(len(x[j]) >= 3*rate && kit.Finite(x[j]), path)
	}
	return x[:], start, fmt.Sprintf("%x", sha256.Sum256(kit.Must(os.ReadFile(path))))
}

func mono(x [][]float64) []float64 { return kit.Scaled(kit.Added(x...), 1/float64(len(x))) }

func opening(x []float64) []complex128 {
	return kit.RFFT(kit.Windowed(x[:19200], kit.Hann(19200)), 480000)
}

func spectrum(x [][]float64, start int) ([]float64, []float64) {
	p := make([]float64, 49002)
	var peaks []float64
	for _, ch := range x {
		z := opening(ch[start:])
		peak := 23510
		for j := range p {
			p[j] += power(z[j])
			if j >= 23510 && j < 23991 && power(z[j]) > power(z[peak]) {
				peak = j
			}
		}
		peaks = append(peaks, float64(peak)/10)
	}
	return p, peaks
}

func strongest(p []float64, lo, hi, n int) []int {
	var peaks []int
	for j := lo * 10; j <= hi*10; j++ {
		if p[j] > p[j-1] && p[j] > p[j+1] {
			peaks = append(peaks, j)
		}
	}
	slices.SortFunc(peaks, func(i, j int) int { return cmp.Compare(p[j], p[i]) })
	return peaks[:min(len(peaks), n)]
}

func features(x [][]float64, main bool) (row, []float64, float64) {
	p, peaks := spectrum(x, 0)
	late, _ := spectrum(x, 19200)
	band := p[23510:23991]
	sum := kit.Sum(band)
	peak := 12000 + kit.ArgMax(p[12000:34000])
	r := row{"Level": db(slices.Max(band) / p[peak]), "Peak": 2351 + float64(kit.ArgMax(band))/10, "Decay": db(kit.Sum(late[23510:23991]) / sum)}
	if main {
		r["MainHz"] = float64(peak) / 10
		r["MainDecay"] = db(kit.Sum(late[peak-500:peak+501]) / kit.Sum(p[peak-500:peak+501]))
	}
	if len(peaks) == 2 && len(x[0]) >= 139200 {
		tail, _ := spectrum(x, 120000)
		r["Left"], r["Right"] = peaks[0], peaks[1]
		r["Margin"] = db(sum / kit.Sum(tail[23510:23991]))
	}
	return r, kit.Map(band, func(v float64) float64 { return math.Sqrt(v / sum) }), p[peak]
}

func centers(z []complex128) []float64 {
	f := frequencies(z, center)
	var c []float64
	for i := 0; i < 6; i += 2 {
		c = append(c, math.Sqrt(f[i]*f[i+1]))
	}
	return c
}

func split(z []complex128) []complex128 {
	f := frequencies(z, center)
	var step float64
	for i := 0; i < 6; i += 2 {
		step += math.Log(f[i+1]/f[i]) / 3
	}
	out := slices.Clone(z)
	for i, c := range centers(z) {
		for j := range 2 {
			k := 2*i + j
			out[k] = complex(real(z[k]), tau*(c*math.Exp((float64(j)-.5)*step)-center))
		}
	}
	return out
}

type object map[string]any

func describe(z []complex128, y signal) object {
	v, frac := response(z, y)
	var level, phase []float64
	for _, p := range v {
		r := p[1] / p[0]
		level = append(level, db(power(r)))
		phase = append(phase, cmplx.Phase(r)*180/math.Pi)
	}
	return object{"hz": frequencies(z, center), "decay_per_s": decay(z), "right_over_left_db": level, "right_minus_left_degrees": phase, "stereo_fraction": frac}
}

func investigate(dir string) {
	neighbors := []int{97, 99, 96, 100, 95, 101}
	inputs, controls, orders, local, partial := object{}, object{}, object{}, object{}, object{}
	bands := map[int]map[take]signal{center: {}, 2310: {}, 2445: {}}
	for _, k := range keys {
		for _, v := range vel {
			if k != 98 && v == 32 {
				continue
			}
			t := take{k, v}
			x, start, hash := recording(dir, t, false)
			p, _ := spectrum(x, 0)
			tail, _ := spectrum(x, 120000)
			band := p[23510:23991]
			hz := func(i int) float64 { return float64(i) / 10 }
			inputs[t.file()] = object{"sha256": hash, "start_ms": float64(start) / 48, "peak_hz": kit.Map(strongest(p, 2335, 2405, 3), hz), "d7_over_tail_db": db(kit.Sum(band) / kit.Sum(tail[23510:23991])), "d7_over_main_db": db(slices.Max(band) / slices.Max(p[12000:34000]))}
			if k == 98 {
				peaks := strongest(p, 4720, 4900, 5)
				maxTail := slices.Max(tail[47200:49001])
				partial[layers[v]] = object{"hz": kit.Map(peaks, hz), "rel_db": kit.Map(peaks, func(j int) float64 { return db(p[j] / p[peaks[0]]) }), "over_max_tail_db": kit.Map(peaks, func(j int) float64 { return db(p[j] / maxTail) })}
			}
			for c, b := range bands {
				b[t] = signal{baseband(x[0], float64(c)), baseband(x[1], float64(c))}
			}
		}
	}
	training := func(c, exclude int) signal {
		var takes []signal
		for _, k := range neighbors {
			if k != exclude {
				for _, v := range loud {
					takes = append(takes, bands[c][take{k, v}])
				}
			}
		}
		return stack(takes...)
	}
	for c, b := range bands {
		m := object{}
		controls[fmt.Sprint(c)] = m
		space := delays(training(c, 0), 64)
		for _, n := range []int{3, 6} {
			z := space.poles(n)
			var errors []float64
			for _, k := range neighbors {
				trial := delays(training(c, k), 64).poles(n)
				errors = append(errors, projection(trial, b[take{k, 127}], nil)["projection"])
			}
			m[fmt.Sprint(n)] = object{"hz": frequencies(z, float64(c)), "decay_per_s": decay(z), "ff_projection": errors, "median": kit.Median(errors)}
		}
	}
	evaluate := func(z []complex128, v signal) object {
		result := object{}
		for h, l := range layers {
			result[l] = projection(z, bands[center][take{98, h}], v)
		}
		return result
	}
	y := training(center, 0)
	space := delays(y, 64)
	for n := 1; n <= 10; n++ {
		z := space.poles(n)
		orders[fmt.Sprint(n)] = object{"hz": frequencies(z, center), "decay_per_s": decay(z), "D7": evaluate(z, nil)}
	}
	for _, layer := range []string{"pp", "mf", "ff", "all"} {
		var takes []signal
		for _, v := range vel {
			if layer == "all" || layer == layers[v] {
				takes = append(takes, bands[center][take{98, v}])
			}
		}
		d := stack(takes...)
		s := delays(d, 64)
		z := s.poles(6)
		m := describe(z, d)
		m["projection"] = projection(z, d, nil)["projection"]
		bounds := row{}
		for n := 1; n <= 6; n++ {
			bounds[fmt.Sprint(n)] = s.tail(n) / (8 * norm(d))
		}
		m["lower_bounds"] = bounds
		local[layer] = m
	}
	z := space.poles(6)
	v, _ := response(z, y)
	common, _ := stereoPair(y)
	paired := split(z)
	c := centers(z)
	target := slices.Clone(partial["mf"].(object)["hz"].([]float64)[:3])
	slices.Sort(target)
	ratio := kit.Dot(c, target) / kit.Energy(c)
	pred := kit.Scaled(c, ratio)
	u := sq(ratio / 2)
	for _, item := range partial {
		m := item.(object)
		hz := m["hz"].([]float64)[:3]
		var errors []float64
		for _, p := range pred {
			best := math.Inf(1)
			for _, f := range hz {
				if math.Abs(f-p) < math.Abs(best) {
					best = f - p
				}
			}
			errors = append(errors, best)
		}
		m["nearest_of_three_hz_error"] = errors
	}
	result := object{
		"inputs": inputs, "controls": controls, "order": orders, "neighbors": describe(z, y), "D7_only": local,
		"sensitivity": object{"48": frequencies(delays(y, 48).poles(6), center), "80": frequencies(delays(y, 80).poles(6), center)},
		"stereo":      object{"single_ratio": evaluate(z, signal{common, common, common, common, common, common}), "per_mode": evaluate(z, v)},
		"equal_split": object{"hz": frequencies(paired, center), "D7": evaluate(paired, nil)},
		"H2":          object{"centers": c, "ratio": ratio, "B": (u - 1) / (4 - u), "predicted_hz": pred, "strikes": partial},
	}
	var generic any
	kit.Check(json.Unmarshal(kit.Must(json.Marshal(result)), &generic))
	line(string(kit.Must(json.MarshalIndent(roundJSON(generic), "", "  "))))
}

func roundJSON(v any) any {
	switch x := v.(type) {
	case map[string]any:
		for k, item := range x {
			x[k] = roundJSON(item)
		}
	case []any:
		for j, item := range x {
			x[j] = roundJSON(item)
		}
	case float64:
		return kit.Decimals(x, 6)
	}
	return v
}
