package summary

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func db(v float64) float64 { return kit.DB20(max(v, 1e-15)) }

func detrend(x []float64) (float64, []float64) {
	y := kit.Map(x, db)
	center := mean(y)
	t := make([]float64, len(y))
	for i := range y {
		y[i] -= center
		t[i] = (float64(i) - float64(len(y)-1)/2) * 2048 / rate
	}
	slope := kit.Dot(t, y) / kit.Energy(t)
	for i := range y {
		y[i] -= t[i] * slope
	}
	return slope, y
}

func dips(x []float64, lo, hi int) (out []int) {
	for i := lo; i < hi; i++ {
		if x[i-1] > x[i] && x[i] < x[i+1] {
			out = append(out, i)
		}
	}
	return
}

func dipMatches(src, model []int) int {
	rest := slices.Clone(model)
	for _, i := range src {
		for j, k := range rest {
			if k >= i-1 && k <= i+1 {
				rest = slices.Delete(rest, j, j+1)
				break
			}
		}
	}
	return len(model) - len(rest)
}

func sharedPoles(args []string) {
	kit.Args(args, 1, 1, "shared-poles-summary frames.csv")
	type group struct {
		params    *kit.Object
		src, pred []float64
	}
	data := map[take]*group{}
	for _, r := range kit.ReadCSV(args[0]) {
		t := record(r)
		j := r.Int("frame")
		a, b := r.Float("source_h1"), r.Float("predicted_h1")
		for _, k := range words("frame source_h1 predicted_h1") {
			r.Delete(k)
		}
		if data[t] == nil {
			data[t] = &group{params: r}
		}
		g := data[t]
		require(maps.Equal(cells(r), cells(g.params)) && j == 5+len(g.src) && min(a, b) > 0 && kit.Finite([]float64{a, b}), t, j)
		g.src = append(g.src, a)
		g.pred = append(g.pred, b)
	}
	require(len(data) == 21, args)
	prev := controls("beat-envelope", "mono")
	for i, t := range takes(top, vel) {
		g := lookup(data, t)
		p := numeric(g.params)
		src, pred := g.src, g.pred
		require(len(src) == 17 && p.get("projection_floor") >= 0 && p["projection_floor"] <= min(1, p.get("tail")+1e-5), t)
		for j := 1; j <= 3; j++ {
			loss := p.get(fmt.Sprint("loss", j))
			require(loss >= .1 && loss <= 20, t)
			if j > 1 {
				require(p.get(fmt.Sprint("hz", j))-p.get(fmt.Sprint("hz", j-1)) >= .24999, t)
			}
		}
		_, a := detrend(src)
		_, b := detrend(pred)
		source, model := dips(src, 1, 16), dips(pred, 1, 16)
		times := func(indices []int) string {
			return strings.Join(kit.Map(indices, func(j int) string { return strconv.Itoa(kit.Round(float64((j+6)*2048) / 48)) }), " ")
		}
		ripple, swell := kit.RMS(a), db(src[4]/src[1])
		old := lookup(prev, prediction{t, "recording"})
		require(math.Abs(old.Float("h1_ripple")-ripple) < .02 && math.Abs(old.Float("h1_swell_db")-swell) < .02, t)
		if i == 0 {
			csvLine(strings.Join(g.params.Keys(), ","), "rmse_db,ripple_db,envelope_rmse_db,source_swell_db,predicted_swell_db,source_dips_ms,predicted_dips_ms,matched")
		}
		out := kit.Map(g.params.Keys(), g.params.Text)
		err := kit.Map(kit.Range(0, 17), func(i int) float64 { return db(src[i] / pred[i]) })
		for _, x := range []float64{kit.RMS(err), ripple, kit.RMS(kit.Sub(a, b)), swell, db(pred[4] / pred[1])} {
			out = append(out, fixed(x, 6))
		}
		csvLine(append(out, times(source), times(model), strconv.Itoa(dipMatches(source, model)))...)
	}
}
