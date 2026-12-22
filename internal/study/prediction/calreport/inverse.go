package calreport

import (
	"math"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const caseHeader = "Case Held Velocity "

func caseStrike(r row) strike { return strike{r.i("Case"), r.i("Held"), r.i("Velocity")} }

func ledger(src, name, cols string) scores {
	data := scores{}
	for _, r := range read(src, name, caseHeader+cols) {
		x := caseStrike(r)
		kit.Assert(x.k >= 0 && x.k < 3 && dynamic(x.h) && dynamic(x.v) && data[x] == nil, "unexpected strike")
		r.values(cols)
		data[x] = r
	}
	kit.Assert(len(data) == 27, "missing strike")
	return data
}

const mechanicalFields = "Samples Return Mass Speed Impulse Departure Coast Input Rebound Potential Felt Work Kernel Residual Momentum ForceError Peak FirstL FirstM FirstR ShareL ShareM ShareR"

func mechanics(src string) {
	data := ledger(src, "mechanics", mechanicalFields)
	for x, r := range data {
		base := data[strike{0, x.h, x.v}]
		n, end, m, v, i := r.f("Samples"), r.f("Return"), r.f("Mass"), r.f("Speed"), r.f("Impulse")
		kit.Assert(m == base.f("Mass") &&
			m > 0 &&
			v == base.f("Speed") &&
			v > 0 &&
			n > 0 &&
			n < end &&
			end <= 48000 &&
			math.Trunc(n) == n &&
			math.Trunc(end) == end, "fixed launch")
		d, c := r.f("Departure"), r.f("Coast")
		kit.Assert(i > 0 &&
			i < 2*m*v &&
			c < d &&
			d < 0 &&
			abs(v-i/m-9.81*n/48000-d) < 1e-10 &&
			abs(v-i/m-9.81*end/48000-c) < 1e-10 &&
			r.f("Momentum") >= 0 &&
			r.f("Momentum") < 1e-11 &&
			r.f("ForceError") >= 0 &&
			r.f("ForceError") < 1e-8, "momentum")
		kit.Assert(abs(.5*m*v*v-r.f("Input")) < 1e-11 &&
			abs(.5*m*c*c-r.f("Rebound")) < 1e-11 &&
			r.f("Potential") <= -m*9.81*.0012 &&
			r.f("Felt") >= 0 &&
			r.f("Work") > 0 &&
			abs(r.f("Kernel")/r.f("Work")-1) < 1e-9 &&
			r.f("Residual") >= 0 &&
			r.f("Residual") < 1e-10 &&
			abs(r.f("Input")-r.f("Rebound")-r.f("Potential")-r.f("Felt")-r.f("Work")) < 1e-10, "energy")
		first, share := r.values("FirstL FirstM FirstR"), r.values("ShareL ShareM ShareR")
		kit.Assert(first.min() == 0 &&
			first.max() < n &&
			share.min() > 0 &&
			abs(share.sum()-1) < 1e-10 &&
			r.f("Peak") >= i*48000/n, "contact")
	}
}

func inverseCurves(src string, data scores) map[strike]samples {
	prior := frames{}
	for _, r := range read(root("c6-response-study"), "levels", responseLevels) {
		if r["View"] == "stereo" {
			prior[pair{r.i("Held"), r.i("Frame")}] = r
		}
	}
	out := map[strike]samples{}
	seen := map[[4]int]bool{}
	for _, r := range read(src, "curve", caseHeader+"Frame ErrorDB") {
		x, j := caseStrike(r), r.i("Frame")
		tag := [4]int{x.k, x.h, x.v, j}
		kit.Assert(data[x] != nil && j >= 0 && j < 22 && !seen[tag], "invalid frame")
		seen[tag] = true
		if out[x] == nil {
			out[x] = make(samples, 22)
		}
		out[x][j] = r.f("ErrorDB")
		if x.k == 0 && x.h == x.v && j >= 5 {
			kit.Assert(abs(out[x][j]-prior[pair{x.h, j}].f("HammerDB")) < 1e-8, "control drift")
		}
	}
	kit.Assert(len(seen) == 27*22, "frame coverage")
	trace := frames{}
	for _, r := range read(src, "time", "Case "+traceHeader) {
		p := pair{r.i("Case"), r.i("Frame")}
		r.values(traceFields)
		x := strike{p.k, 32, 32}
		kit.Assert(trace[p] == nil &&
			p.h >= 0 &&
			p.h < 22 &&
			data[x] != nil &&
			abs(r.f("VsPower")-out[x][p.h]) < 1e-8 &&
			r.f("Interference") <= 10*math.Log10(3)+1e-8, "wire trace")
		kit.Assert(abs(r.f("SeparateDB")+r.f("Interference")-data[x].f("Level")-r.f("LevelDB")) < 1e-8, "wire decomposition")
		trace[p] = r
	}
	kit.Assert(len(trace) == 66, "missing trace")
	return out
}

func objective(data scores, mode, c, h int) float64 {
	var v samples
	for _, d := range dynamics {
		if (h == d) == (mode == 2) {
			v = append(v, data[strike{c, h, d}].f("Tail"))
		}
	}
	return v.rms()
}

func inverseSelection(src string, data scores) selection {
	prior := unisonSelection(root("unison-study"))
	s := selection{make(rows, 3), map[pair]int{}, 3}
	for _, h := range dynamics {
		p := pair{0, h}
		i := prior.chosen[p]
		s.chosen[p] = i
		s.points[i] = prior.points[i]
	}
	for _, r := range read(src, "search", "Case Held Start Tried Passed Improved Objective Peak Rise") {
		c, h, j := r.i("Case"), r.i("Held"), r.i("Start")
		i := len(s.points)
		kit.Assert((c == 1 || c == 2) &&
			dynamic(h) &&
			j >= 0 &&
			j < 10 &&
			i == 3+30*(c-1)+3*j+slices.Index(dynamics, h) &&
			r.i("Improved") >= 0 &&
			r.i("Improved") <= r.i("Passed") &&
			r.i("Passed") <= r.i("Tried") &&
			r.i("Tried") <= 4096, "search order or count")
		kit.Assert(r.f("Peak") >= 0 &&
			feasible(r, s.point(0, h)) &&
			r.f("Objective") >= 0 &&
			r.f("Objective") <= objective(data, c, 0, h)+1e-7, "feasibility")
		p := pair{c, h}
		if idx, ok := s.chosen[p]; !ok || r.f("Objective") < s.points[idx].f("Objective") {
			s.chosen[p] = i
		}
		s.points = append(s.points, r)
	}
	kit.Assert(len(s.points) == 63, "incomplete search")
	for p, i := range s.chosen {
		if p.k > 0 {
			r := s.points[i]
			kit.Assert(abs(r.f("Objective")-objective(data, p.k, p.k, p.h)) < 1e-7, "selection objective")
			r["Train"] = str(data.train(p))
		}
	}
	return s
}

func inverse(src string) files {
	data := ledger(src, "measure", contactFields)
	return contactReport(src, data, inverseSelection(src, data), true)
}

func contactReport(src string, data scores, s selection, hindsight bool) files {
	mechanics(src)
	frames := inverseCurves(src, data)
	scores := s.scores(src)
	f := raw(src, "mechanics measure scores curve time search touch")
	s.touch(src, f)
	t := newTable("Case Held Id TailDB At427DB MinDB Frame LevelChangeDB AttackBoth Upper Score")
	for c := range 3 {
		for _, h := range dynamics {
			for _, v := range dynamics {
				x := strike{c, h, v}
				r, b := data[x], data[strike{0, h, v}]
				d := r.f("Level") - b.f("Level")
				curve := frames[x][5:]
				kit.Assert(abs(r.f("Score")-scores[x].f("Score")) < 1e-8 &&
					abs(r.f("Tail")-curve.rms()) < 1e-8 &&
					min(r.f("AttackBoth"), r.f("Upper")) >= 0 &&
					r.f("Upper") <= r.f("Score")+1e-8, "score or tail")
				if !hindsight || c == 1 || h == v {
					kit.Assert(abs(d) <= 1+1e-8, "level guard")
				}
				if c > 0 && (h == v) == (hindsight && c == 2) {
					for _, k := range fields("Score AttackBoth Upper") {
						kit.Assert(r.f(k) <= b.f(k)+.00500001, "spectral guard")
					}
				}
				if h == v {
					t.add(c, h, s.chosen[pair{c, h}], r.f("Tail"), curve[4], curve.min(), minimumFrame(curve), d, r.f("AttackBoth"), r.f("Upper"), r.f("Score"))
				}
			}
		}
	}
	f["summary"] = t.bytes()
	return f
}
