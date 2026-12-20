package calreport

import (
	"math"
	"strconv"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Count the bin boundaries required on disjoint open intervals. The
// optimum partition of each suffix is independent of preceding bins.
func minSteps(grid []samples) []int {
	n := len(grid)
	kit.Assert(n > 0 && len(grid[0]) > 0, "empty grid")
	need := make([]int, n)
	need[n-1] = 1
	for i := n - 2; i >= 0; i-- {
		kit.Assert(len(grid[i]) == len(grid[i+1]), "unequal columns")
		for j := i + 1; j < n; j++ {
			var d float64
			for k, x := range grid[i] {
				d = max(d, abs(x-grid[j][k]))
			}
			need[i] = max(need[i], need[j]+max(0, int(math.Ceil(d/3))-1))
		}
	}
	return need
}

func (s sweeps) bounds() []byte {
	t := newTable("Trial Held Channel Start Stop MinSteps")
	for _, trial := range fields("grid gravity") {
		for _, h := range []int{32, 80, 127, 0} {
			var ps []pair
			last := math.Inf(1)
			for _, p := range pairs {
				if h == 0 || p.h == h {
					ps = append(ps, p)
					last = min(last, s["original"][p][31].f("Speed"))
				}
			}
			for _, ch := range fields("Wide PitchBand Both") {
				var grid []samples
				var speeds samples
				for i, r := range s[trial][ps[0]] {
					v := r.f("Speed")
					if v > last {
						break
					}
					speeds = append(speeds, v)
					var vals samples
					for _, p := range ps {
						x := s[trial][p][i]
						if ch == "Both" {
							vals = append(vals, x.f("Wide"), x.f("PitchBand"))
						} else {
							vals = append(vals, x.f(ch))
						}
					}
					grid = append(grid, vals)
				}
				for j, n := range minSteps(grid) {
					t.add(trial, h, ch, speeds[j], speeds[len(speeds)-1], n)
				}
			}
		}
	}
	return t.bytes()
}

// Interpolate log release speed, requiring positive derivative throughout.
func curve(anchor float64, h int, minimum, initial float64) samples {
	const barrier = 19.62 * .0012
	high := math.Sqrt(square(anchor) + barrier)
	exp := 1.
	if h == 127 {
		exp = 1.25
	}
	end := 31 * exp / 32 * square(anchor/high)
	rise := math.Log(high / minimum)
	if min(initial*rise, end, (3-initial)*rise-end) <= 0 {
		return nil
	}
	out := make(samples, 32)
	for i := range out {
		t := float64(i) / 31
		ratio := t*rise + t*t*(t-1)*(end-rise) + (initial-1)*rise*t*square(1-t)
		out[i] = math.Sqrt(square(minimum*math.Exp(ratio)) - barrier)
	}
	return out
}

type controller struct {
	mm      int
	initial float64
}

type fit struct {
	controller
	levels      map[int][2]float64
	wide, pitch float64
}

type gridChannels map[pair][2]samples

func (s sweeps) interpolate(grid gridChannels, c controller, d float64) fit {
	idx := map[int]samples{}
	for _, h := range dynamics {
		pts := curve(s["original"][pair{25, h}][31].f("Speed"), h, float64(c.mm)/1000, c.initial)
		if pts == nil {
			return fit{}
		}
		for i, u := range pts {
			pts[i] = math.Sqrt(u*u+19.62*(.0012-d))*200 - 2
		}
		idx[h] = pts
	}
	f := fit{controller: c, levels: map[int][2]float64{}}
	for p, cols := range grid {
		worst := f.levels[p.k]
		for col, xs := range cols {
			lo := 0
			last := 0.
			for j, y := range idx[p.h] {
				i := int(math.Floor(y))
				z := xs[i] + (y-float64(i))*(xs[i+1]-xs[i])
				if j > 0 {
					a, b := min(last, z), max(last, z)
					for k := lo; k <= i; k++ {
						a = min(a, xs[k])
						b = max(b, xs[k])
					}
					worst[col] = max(worst[col], b-a)
				}
				last, lo = z, i+1
			}
		}
		f.levels[p.k] = worst
		f.wide = max(f.wide, worst[0])
		f.pitch = max(f.pitch, worst[1])
	}
	return f
}

func round(x float64, n int) float64 {
	return kit.Must(strconv.ParseFloat(strconv.FormatFloat(x, 'f', n, 64), 64))
}

func (s sweeps) screen(f files, extra curves) {
	grid := gridChannels{}
	for p, rs := range s["gravity"] {
		grid[p] = [2]samples{rs.col("Wide"), rs.col("PitchBand")}
	}
	var fits []fit
	var passing []controller
	t := newTable("ReleaseMM Initial Wide PitchBand")
	for m := 180; m <= 450; m += 5 {
		for j := 1; j <= 15; j++ {
			c := controller{m, float64(j) / 10}
			x := s.interpolate(grid, c, .0012)
			if x.levels == nil {
				continue
			}
			t.add(m, c.initial, round(x.wide, 8), round(x.pitch, 8))
			fits = append(fits, x)
			if max(x.wide, x.pitch) <= 2.75 {
				passing = append(passing, c)
			}
		}
	}
	f["screen"] = t.bytes()
	reg := newTable("ReleaseMM Initial GapMM Predicted")
	worst := map[controller]float64{}
	for i := range 9 {
		for _, c := range passing {
			x := s.interpolate(grid, c, gap(i))
			w := round(max(x.wide, x.pitch), 8)
			reg.add(c.mm, c.initial, round(1000*gap(i), 8), w)
			worst[c] = max(worst[c], w)
		}
	}
	best := controller{1000, 0}
	for _, c := range passing {
		if worst[c] <= 2.75 && (c.mm < best.mm || c.mm == best.mm && worst[c] < worst[best]) {
			best = c
		}
	}
	kit.Assert(best == (controller{445, .3}), "regulation selection")
	f["regulation"] = reg.bytes()
	f["omissions"] = s.omissions(fits, extra)
}

func (s sweeps) omissions(fits []fit, extra curves) []byte {
	t := newTable("Test Key ReleaseMM Initial Training MaxOmitted DirectStep")
	for j, test := range fields("wide both") {
		target := []controller{{220, .6}, {435, .2}}[j]
		for _, omit := range append([]int{0}, keys...) {
			best := controller{1000, 0}
			var top, miss float64
			for _, x := range fits {
				var score, held float64
				for k, v := range x.levels {
					a := max(v[0], v[j])
					if k == omit {
						held = a
					} else {
						score = max(score, a)
					}
				}
				if score <= 2.75 && (x.mm < best.mm || x.mm == best.mm && score < top) {
					best, top, miss = x.controller, score, held
				}
			}
			if omit == 0 {
				kit.Assert(best == target, "screen selection")
				t.add(test, omit, best.mm, best.initial, round(top, 8), "", "")
				continue
			}
			replay := extra
			if best == target {
				replay = s[test]
			}
			var direct float64
			for _, h := range dynamics {
				p := pair{omit, h}
				seq := replay[p]
				pts := curve(s["original"][p][31].f("Speed"), h, float64(best.mm)/1000, best.initial)
				kit.Assert(len(seq) == 32, "missing replay")
				for i, r := range seq {
					kit.Assert(relative(r.f("Speed"), pts[i], 1e-12), "wrong controller replay")
				}
				for _, ch := range []string{"Wide", "PitchBand"}[:j+1] {
					direct = max(direct, seq.col(ch).steps().max())
				}
			}
			t.add(test, omit, best.mm, best.initial, round(top, 8), round(miss, 8), direct)
		}
	}
	return t.bytes()
}
