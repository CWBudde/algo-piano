package globalfit

import (
	"fmt"
	"math"
	"slices"

	"github.com/cwbudde/algo-dsp/stats/smooth"
	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// tuning is the offset from equal temperament in cents and log2 of the
// inharmonicity of one note.
type tuning [2]float64

// curve is a robust trend along the keyboard. Rows that are not present have
// no influence. No slope is shared across the breaks.
func curve(y []float64, scale float64, present []bool, breaks ...int) []float64 {
	if present == nil {
		present = slices.Repeat([]bool{true}, len(y))
	}
	return kit.Must(smooth.Huber(y, present, scale, smooth.Penalty{Order: 2, Strength: 32, Breaks: breaks}))
}

func without(n, skip int) []bool {
	keep := slices.Repeat([]bool{true}, n)
	keep[skip] = false
	return keep
}

func tunings(notes []*kit.Object) []tuning {
	out := make([]tuning, len(notes))
	for i, n := range notes {
		h := n.Floats("Hz")
		r := h[1] / (2 * h[0])
		out[i] = tuning{1200 * math.Log2(h[0]/kit.PitchHz(Low+i)), math.Log2((r*r - 1) / 3)}
	}
	return out
}

func smoothTunings(t []tuning, present []bool) []tuning {
	out := make([]tuning, len(t))
	for c, scale := range []float64{2, .25} {
		column := kit.Map(t, func(v tuning) float64 { return v[c] })
		for i, v := range curve(column, scale, present) {
			out[i][c] = v
		}
	}
	return out
}

// estimates predicts one row of y from all others: their median, the mean of
// the neighbors, and the trend.
func estimates(y []float64, i int, scale float64) [3]float64 {
	others := slices.Delete(slices.Clone(y), i, i+1)
	return [3]float64{kit.Median(others), (y[i-1] + y[i+1]) / 2, curve(y, scale, without(len(y), i))[i]}
}

// crosscheck predicts the tuning of each note in every waveguide bank.
func crosscheck(args []string) {
	kit.Args(args, 0, 0, "global crosscheck")
	for _, sound := range []string{"steinway", "salamander", "yamaha-c3", "kawai-grand", "meta-upright"} {
		all := tunings(Bank("dwg", sound))
		step := 1
		if sound == "salamander" || sound == "yamaha-c3" {
			step = 3
		}
		fmt.Print(sound, " flat, neighbors, global")
		for c, scale := range []float64{2, .25} {
			var y []float64
			for i := 0; i < len(all); i += step {
				y = append(y, all[i][c])
			}
			var errs [3][]float64
			for i := 1; i < len(y)-1; i++ {
				for e, v := range estimates(y, i, scale) {
					errs[e] = append(errs[e], math.Abs(v-y[i]))
				}
			}
			fmt.Printf("  %s %.4f %.4f %.4f", [...]string{"cents", "log2 B"}[c],
				kit.Median(errs[0]), kit.Median(errs[1]), kit.Median(errs[2]))
		}
		fmt.Println()
	}
}

// warp moves the shared pitch and stretch of notes, leaving the offsets between
// unisons and modal poles that are not harmonic alone.
func warp(model string, notes []*kit.Object, origin, goal []tuning) []*kit.Object {
	out := make([]*kit.Object, len(notes))
	for i, n := range notes {
		pitch := kit.Exp2((goal[i][0] - origin[i][0]) / 1200)
		f0 := kit.PitchHz(Low+i) * kit.Exp2(origin[i][0]/1200)
		before, after := kit.Exp2(origin[i][1]), kit.Exp2(goal[i][1])
		if model == "dwg" {
			loops := n.Rows("Loops")
			for _, l := range loops {
				l[0] *= pitch
				l[3] *= kit.Exp2(goal[i][1] - origin[i][1])
			}
			hz := make([]float64, 12)
			for k := range hz {
				o := float64(k + 1)
				hz[k] = f0 * pitch * o * math.Sqrt(1+after*(o*o-1))
			}
			out[i] = refreshed(n.With("Loops", loops, "Hz", hz))
			continue
		}
		poles := n.List("Poles")
		moved := make([]any, len(poles))
		for j, v := range poles {
			p := v.(*kit.Object)
			moved[j] = p
			// Solve r² = k²(1 + B(k²-1)) for the nearest partial k.
			r := p.Float("Hz") / f0
			k := math.RoundToEven(math.Sqrt(2 * r * r / (1 - before + math.Sqrt((1-before)*(1-before)+4*before*r*r))))
			if k < 1 {
				continue
			}
			q := k*k - 1
			if math.Abs(r/math.Sqrt(1+before*q)-k) < min(.2, .025*k) {
				moved[j] = p.With("Hz", p.Float("Hz")*pitch*math.Sqrt((1+after*q)/(1+before*q)))
			}
		}
		out[i] = n.With("Poles", moved)
	}
	return out
}
