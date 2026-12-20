package calreport

import (
	"math"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

type pole struct {
	held                int
	source              string
	partial, start, end int
}

func poles(src string, simulation bool) map[pole]samples {
	want := map[pole]bool{}
	name := "source"
	for _, h := range dynamics {
		if simulation {
			name = "simulation"
			for c := range 3 {
				want[pole{h, str(c), 1, 40, 980}] = true
			}
			continue
		}
		for _, ch := range fields("left right mid") {
			want[pole{h, ch, 1, 40, 980}] = true
		}
		for j, v := range dynamics {
			if v != h {
				want[pole{h, str(v), 1, 40, 980}] = true
			}
			want[pole{h, "stereo", j + 1, 40, 980}] = true
		}
		want[pole{h, "mid", 1, 100, 980}] = true
		want[pole{h, "mid", 1, 40, 800}] = true
	}
	out := map[pole]samples{}
	for _, r := range read(src, name, "Held Source Partial StartMS EndMS Hz1 Hz2 Hz3 Loss1 Loss2 Loss3 Relative") {
		p := pole{r.i("Held"), r["Source"], r.i("Partial"), r.i("StartMS"), r.i("EndMS")}
		v := r.values("Hz1 Hz2 Hz3")
		loss := r.values("Loss1 Loss2 Loss3")
		kit.Assert(want[p] &&
			1040*float64(p.partial) < v[0] &&
			v[0] < v[1] &&
			v[1] < v[2] &&
			v[2] < 1070*float64(p.partial) &&
			loss.min() >= .1 &&
			loss.max() <= 20 &&
			r.f("Relative") >= 0 &&
			r.f("Relative") <= 1, "pole set")
		delete(want, p)
		out[p] = v
	}
	kit.Assert(len(want) == 0, "missing poles")
	return out
}

func feasible(r, base row) bool { return r.f("Peak") <= 2.85 && abs(r.f("Rise")-base.f("Rise")) <= 1.5 }

func spacingGrid(n int, best row) [][2]float64 {
	var out [][2]float64
	if n == 0 {
		for i := 1; i <= 40; i++ {
			for j := -8; j <= 8; j++ {
				out = append(out, [2]float64{float64(i) / 10, float64(j) / 25})
			}
		}
		return out
	}
	c, d := best.f("Cents"), math.Ldexp(1, -2*n)
	for i := -3; i <= 3; i++ {
		for j := -3; j <= 3; j++ {
			x, y := c+.1*d*float64(i), best.f("Skew")/c+.04*d*float64(j)
			if (i != 0 || j != 0) && x >= .1 && x <= 4 && abs(y) <= .32 {
				out = append(out, [2]float64{x, y})
			}
		}
	}
	return out
}

func spacingSelection(src string) selection {
	source := poles(src, false)
	s := selection{read(src, "selection", "Id Held Round Center Cents Skew Train Peak Rise"), map[pair]int{}, 3}
	for i, r := range s.points {
		kit.Assert(i == r.i("Id") &&
			dynamic(r.i("Held")) &&
			r.i("Round") >= -2 &&
			r.i("Round") < 4 &&
			r.f("Train") >= 0 &&
			r.f("Train") < 100 &&
			r.f("Peak") >= 0 &&
			r.f("Peak") < 100 &&
			r.f("Cents") >= .1 &&
			r.f("Cents") <= 4 &&
			abs(r.f("Skew")) <= .32*r.f("Cents") &&
			r.f("Center") > 1040 &&
			r.f("Center") < 1060, "spacing trial")
		r.f("Rise")
	}
	for _, h := range dynamics {
		group := map[int][]int{}
		var order []int
		for i, r := range s.points {
			if r.i("Held") == h {
				n := r.i("Round")
				group[n] = append(group[n], i)
				order = append(order, i)
				kit.Assert(r.f("Center") == s.points[order[0]].f("Center"), "center")
			}
		}
		kit.Assert(len(group[-2]) == 1 && len(group[-1]) == 1 && order[0] == group[-2][0] && order[1] == group[-1][0], "reference")
		ref, m := s.points[order[0]], s.points[order[1]]
		v := source[pole{h, "mid", 1, 40, 980}]
		kit.Assert(feasible(ref, ref) &&
			abs(600*math.Log2(v[2]/v[0])-m.f("Cents")) < 1e-9 &&
			abs(200*math.Log2(v[2]*v[0]/square(v[1]))-m.f("Skew")) < 1e-9, "wrong measured spacing")
		best := order[0]
		for n := -1; n < 4; n++ {
			if n >= 0 {
				grid := spacingGrid(n, s.points[best])
				kit.Assert(len(grid) == len(group[n]), "missing grid")
				for j, i := range group[n] {
					r := s.points[i]
					kit.Assert(abs(r.f("Cents")-grid[j][0]) < 1e-12 && abs(r.f("Skew")-grid[j][0]*grid[j][1]) < 1e-12, "grid mismatch")
				}
			}
			for _, i := range group[n] {
				r := s.points[i]
				if feasible(r, ref) && r.f("Train") < s.points[best].f("Train") {
					best = i
				}
			}
		}
		for c, i := range []int{order[0], order[1], best} {
			s.chosen[pair{c, h}] = i
		}
	}
	return s
}

func (s selection) spacingSpans(src string) []byte {
	sim := poles(src, true)
	t := newTable("Case Held Id Pass Low Middle High WiresHz OutputHz Gap1 Gap2")
	for c := range 3 {
		for _, h := range dynamics {
			r := s.point(c, h)
			w, z := r.f("Cents"), r.f("Skew")
			hz := func(x float64) float64 { return r.f("Center") * math.Exp2(x/1200) }
			a, b, d := hz(z-w), hz(-2*z), hz(z+w)
			v := sim[pole{h, str(c), 1, 40, 980}]
			t.add(c, h, s.chosen[pair{c, h}], flag(feasible(r, s.point(0, h))), a, b, d, d-a, v[2]-v[0], v[1]-v[0], v[2]-v[1])
		}
	}
	return t.bytes()
}
