package d7report

import (
	"fmt"
	"math"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

var edges = []int{0, 1850, 2050, 2170, 2300, 2351, 2400, 3000, 12000}

func bin(f int) int { return (f*4096 + rate - 1) / rate }

func c7Frames(x [][]float64) [][]float64 {
	gain := 0.
	for _, ch := range x {
		gain += kit.Power(ch[:9600])
	}
	out := kit.Matrix(22, 1024)
	win := kit.Hann(4096)
	for i, frame := range out {
		for _, ch := range x {
			p := kit.Spectrum(ch[i*2048:i*2048+4096], win)
			for j := range frame {
				frame[j] += p[j]
			}
		}
		for j := range frame {
			frame[j] = math.Sqrt(frame[j] / gain)
		}
	}
	return out
}

func c7Refs(iowa string) [][][]float64 {
	x, _, _ := recording(iowa, take{96, 127}, true)
	return [][][]float64{c7Frames([][]float64{mono(x)}), c7Frames(x)}
}

func mainLevel(x []float64) float64 { return db(kit.Energy(x[bin(2050):bin(2170)]) / sq(4096)) }

// Difference of squared errors divided by the sum of norms is additive across bands.

func breakdown(ref, before, after []float64) row {
	a, b := kit.Sub(before, ref), kit.Sub(after, ref)
	scale := max(1, kit.Norm(ref))
	den := scale * (kit.Norm(a) + kit.Norm(b))
	r := row{"Before": kit.Norm(a) / scale, "After": kit.Norm(b) / scale, "SourceDB": mainLevel(ref), "BeforeDB": mainLevel(before), "AfterDB": mainLevel(after)}
	for j, lo := range edges[:len(edges)-1] {
		hi := edges[j+1]
		v := 0.
		if den > 0 {
			for k := bin(lo); k < bin(hi); k++ {
				v += (sq(b[k]) - sq(a[k])) / den
			}
		}
		r[fmt.Sprintf("Hz%d_%d", lo, hi)] = v
	}
	return r
}

func splitMain(r row, ref []float64) float64 {
	require(math.Abs(mainLevel(ref)-r["SourceDB"]) < 1e-10, "C7 source")
	den := max(1, kit.Energy(ref)) * (r["Before"] + r["After"])
	if den == 0 {
		return 0
	}
	level := func(f string) float64 { return 4096 * math.Pow(10, r[f]/20) }
	return (sq(level("AfterDB")-level("SourceDB")) - sq(level("BeforeDB")-level("SourceDB"))) / den
}

func measureC7(folder, iowa string) {
	refs := c7Refs(iowa)
	models := map[id][][]float64{}
	stream(folder, false, func(r row, x [][]float64, _ extras) {
		i := r.index()
		if i.h == 127 && i.v == 127 && i.k == 96 && i.a >= 4 && i.a <= 6 {
			models[i] = c7Frames(x[:1])
		}
	})
	var rows group
	for _, s := range solvers {
		for _, a := range []int{5, 6} {
			i := id{127, 96, 127, s, a}
			for c, ref := range refs {
				for j, x := range ref {
					r := breakdown(x, models[i.at(a-1)][j], models[i][j])
					r["Solver"], r["Stage"], r["Channel"], r["Frame"] = float64(s), float64(a), float64(c), float64(j)
					rows = append(rows, r)
				}
			}
		}
	}
	c7Report(rows, validate("level", read(folder, "level")), iowa)
	write(folder, "level-c7", rows)
}

func c7Report(rows group, d data, iowa string) {
	var refs [][][]float64
	if iowa != "" {
		refs = c7Refs(iowa)
	}
	bands := strings.Join(header("level-c7")[9:], " ")
	frames := map[[4]int]row{}
	for _, r := range rows {
		k := [4]int{int(r["Stage"]), int(r["Solver"]), int(r["Channel"]), int(r["Frame"])}
		require(frames[k] == nil && math.Abs(kit.Sum(r.values(bands))-r["After"]+r["Before"]) < 1e-12, k)
		frames[k] = r
	}
	require(len(rows) == 176, len(rows))
	err := 0.
	for _, a := range []int{5, 6} {
		var all group
		level := 0.
		for _, s := range solvers {
			for c, ch := range channels {
				var block group
				for j := range 22 {
					r := frames[[4]int{a, s, c, j}]
					require(r != nil, j)
					block = append(block, r)
					if refs != nil {
						level += splitMain(r, refs[c][j]) / 88
					}
				}
				all = append(all, block...)
				for j, f := range []string{"Before", "After"} {
					err = max(err, math.Abs(block.mean(f)-d[id{127, 96, 127, s, a + j - 1}][ch]))
				}
			}
		}
		delta := func(g group) float64 { return g.avg(func(r row) float64 { return r["After"] - r["Before"] }) }
		line(stages["level"][a-1], "to", stages["level"][a], "whole distance change", delta(all))
		line("band contributions", bands)
		line(rounded(7, all.means(bands)...))
		if refs != nil {
			line("main band level and shape contributions", level, all.mean("Hz2050_2170")-level)
		}
		line("frame start/end, contribution to whole, main band dB source/before/after, contributions by band")
		lo := 0
		for _, hi := range []int{5, 10, 15, 22} {
			var part group
			for _, r := range all {
				if int(r["Frame"]) >= lo && int(r["Frame"]) < hi {
					part = append(part, r)
				}
			}
			w := float64(hi-lo) / 22
			line(lo, hi-1, rounded(7, delta(part)*w), rounded(3, part.means("SourceDB BeforeDB AfterDB")...), rounded(7, kit.Scaled(part.means(bands), w)...))
			lo = hi
		}
	}
	line("Maximum disagreement with Go", err)
	require(err < 1e-9, err)
}
