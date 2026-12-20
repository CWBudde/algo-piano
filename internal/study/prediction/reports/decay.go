package reports

import (
	"fmt"
	"github.com/cwbudde/algo-piano/internal/study/kit"
	"math"
	"strings"
)

func verifyBody(strikes, pairs, shares rows) {
	ids := pairings()
	check(len(strikes) == 18 && len(pairs) == len(ids) && len(shares) == 180, "body panel")
	for i, r := range strikes {
		check(r.Int("key") == trebleKeys[i/3] && r.Text("level") == levels[i%3] && r.Int("peak_hz") >= 150 && r.Int("peak_hz") < 700 && r.Int("start") >= size, i)
		v := kit.Map([]string{"low_h1_db", "pre_db", "after_db"}, r.Float)
		for j := range 22 {
			v = append(v, r.Float(lowField(j)))
		}
		check(kit.Finite(v) && max(v[1], v[2]) < 0 && closeTo(kit.FromDB(2*v[3])+kit.FromDB(2*v[4]), 2, 1e-9), i)
	}
	for i, r := range pairs {
		for j, k := range ids[i] {
			suffix := []string{"1", "2"}[j]
			check(r.Int("key"+suffix) == trebleKeys[k/3] && r.Text("level"+suffix) == levels[k%3], i)
		}
		for _, mode := range modes {
			check(math.Abs(float64(r.Int(mode+"_lag"))) <= shift, i)
			for _, p := range phases[:4] {
				check(math.Abs(r.Float(mode+"_"+p)) <= 1, i)
			}
		}
	}
	for i, r := range shares {
		check(r.Int("key") == trebleKeys[i/30] && r.Text("level") == levels[i/10%3] && r.Text("mode") == modes[i/5%2] && r.Text("window") == phases[i%5], i)
		var sum float64
		for j := range 4 {
			v := r.Float(bandField(j))
			check(v >= 0, i)
			sum += v
		}
		check(closeTo(sum, 1, 1e-10), i)
	}
}

// Score each candidate once, accumulating per-key losses for all six folds.
func fitDecay(db [][]float64, floor []float64, cap int) (params []float64, loss float64, held []float64) {
	n := len(db[0])
	loss = math.Inf(1)
	best := kit.Fill(6, loss)
	held = make([]float64, 6)
	curve := func(t int) []float64 {
		v := make([]float64, n)
		for i := range v {
			v[i] = math.Pow(10, -6.*float64(i)*hop/rate*100/float64(t))
		}
		return kit.Scaled(v, 2/(v[0]+v[1]))
	}
	score := func(fast, slow, g int, a, b []float64) {
		w := 0.
		if slow > 0 {
			w = kit.FromDB(2 * float64(g))
		}
		var errors [6]float64
		for j, u := range a {
			pred := (1-w)*u + w*b[j]
			for i, y := range db {
				errors[i/3] += math.Abs(kit.DB10(pred*(1-floor[i])+floor[i]) - y[j])
			}
		}
		for i := range errors {
			errors[i] /= float64(n * 3)
		}
		sum := kit.Sum(errors[:])
		if sum/6 < loss {
			loss = sum / 6
			params = []float64{float64(fast) / 100, float64(slow) / 100, float64(g)}
		}
		for i, e := range errors {
			if sum-e < best[i] {
				best[i] = sum - e
				held[i] = e
			}
		}
	}
	if cap == 0 {
		for t := 10; t <= 600; t++ {
			a := curve(t)
			score(t, 0, 0, a, a)
		}
	} else {
		for f := 20; f <= 65; f++ {
			a := curve(f)
			for s := 70; s <= cap; s += 5 {
				b := curve(s)
				for g := -40; g < 0; g++ {
					score(f, s, g, a, b)
				}
			}
		}
	}
	return
}
func vector(x []float64, digits int) string {
	return "[" + strings.Join(kit.Map(x, func(v float64) string { return rounded(v, digits) }), " ") + "]"
}
func bodyReport(strikes, pairs, shares rows) {
	verifyBody(strikes, pairs, shares)
	db := kit.Matrix(18, 22)
	floor := make([]float64, 18)
	for i, r := range strikes {
		fmt.Print(r.Text("key"), " ", r.Text("level"), " ", r.Text("peak_hz"), " Hz, low/H1, pre, after, transition, middle, late dB")
		for _, k := range []string{"low_h1_db", "pre_db", "after_db"} {
			fmt.Print(" ", rounded(r.Float(k), 2))
		}
		floor[i] = kit.FromDB(2 * r.Float("after_db"))
		for j := range db[i] {
			db[i][j] = r.Float(lowField(j))
		}
		for _, x := range [][]float64{db[i][2:5], db[i][5:12], db[i][12:]} {
			fmt.Print(" ", rounded(kit.DB10(kit.Mean(kit.Map(x, func(v float64) float64 { return kit.FromDB(2 * v) }))), 2))
		}
		fmt.Println()
	}
	for _, m := range modes {
		for _, l := range append(levels, "all") {
			part := shares.where("mode", m)
			if l != "all" {
				part = part.where("level", l)
			}
			fmt.Println(m, l, "band shares per window through after (%)")
			for i, w := range phases {
				var v []float64
				rs := part.where("window", w)
				for b := range 4 {
					v = append(v, 100*rs.mean(bandField(b)))
				}
				if i == 0 {
					fmt.Print("[")
				} else {
					fmt.Print(" ")
				}
				fmt.Print(vector(v, 1))
				if i == 4 {
					fmt.Print("]")
				}
				fmt.Println()
			}
		}
		for i, g := range []string{"same", "near", "far"} {
			var rs rows
			for _, r := range pairs {
				d := r.Int("key2") - r.Int("key1")
				if [3]bool{d == 0, d > 0 && d <= 5, d > 5}[i] {
					rs = append(rs, r)
				}
			}
			var v []float64
			for _, p := range phases[:4] {
				v = append(v, kit.Median(rs.values(m+"_"+p)))
			}
			fmt.Println(m, g, len(rs), "pairs, median r", vector(v, 3))
		}
	}
	for i, n := range []int{12, 12, 22} {
		f := floor
		if i == 1 {
			f = make([]float64, 18)
		}
		for _, cap := range []int{0, 85, 600} {
			p, loss, held := fitDecay(kit.Map(db, func(v []float64) []float64 { return v[:n] }), f, cap)
			fmt.Println(n, "frames, floor", boolText(i != 1), "cap", float64(cap)/100, "fit", vector(p, 2), "dB MAE all, held mean and each", rounded(loss, 3), rounded(kit.Mean(held), 3), vector(held, 3))
		}
	}
}
