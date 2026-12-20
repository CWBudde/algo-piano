package calreport

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const probeHeader = "Index Key Held Pulses Speed Input Transfer LastMS ForceDB Normalized PitchBand Wide Residual"
const attackHeader = "Trial Key Held Speed Input Reaction Fundamental Wide Residual"
const mobilityScoreHeader = "Trial Pass Key Held Solver Train Score Mono Power Attack Sustain Cents Decay Excess"

var trials = fields("original contact grid gravity release180 release250 release400 log25 log71 wide both upper near far quarter gap0 gap1 gap2 gap3 gap4 gap5 gap6 gap7 gap8")

type curves map[pair]rows
type sweeps map[string]curves

func launchReport(args []string) {
	count := 3 * 32 * len(dynamics) // omitted keys
	for _, trial := range trials {
		count += trialSize(trial) * len(pairs)
	}
	archive(launch, fmt.Sprintf("verified %d attacks and %d held predictions", count, 3*len(pairs)))(args)
}

func trialSize(name string) int {
	switch name {
	case "grid", "gravity":
		return 203
	case "near", "far":
		return 127
	case "quarter":
		return 125
	case "upper":
		return 95
	}
	return 32
}

func attacks(src, name string, n int, launch bool) (curves, []pair) {
	data := curves{}
	var order []pair
	for _, r := range read(src, name, probeHeader) {
		p := r.pair()
		i := r.i("Index")
		seq := data[p]
		kit.Assert(valid(p) && i == len(seq)+1, "wrong or unordered sweep")
		if name == "launch-omitted" {
			kit.Assert(p.k == 67 || p.k == 76 || p.k == 101, "wrong omitted key")
		}
		if strings.HasPrefix(name, "direct-") {
			kit.Assert(p.k >= 73, "wrong target")
		}
		r.values(probeHeader)
		kit.Assert(r.f("Input") > 0 &&
			r.f("LastMS") > 0 &&
			r.f("LastMS") <= 100 &&
			r.f("Transfer") > 0 &&
			r.f("Transfer") <= 1 &&
			r.f("Residual") >= 0 &&
			r.f("Residual") < 1e-10, "invalid contact")
		if launch {
			kit.Assert(r.i("Pulses") >= 1 && r.f("ForceDB") <= 1e-8, "bad pulse")
		}
		kit.Assert(r.f("Speed") > 0 && (i == 1 || r.f("Speed") > seq[i-2].f("Speed")), "nonmonotone speed")
		if n == 203 {
			kit.Assert(r.f("Speed") == float64(i+1)/200, "wrong physical grid")
		}
		if i == 1 {
			order = append(order, p)
		}
		data[p] = append(seq, r)
	}
	count := 72
	if name == "launch-omitted" {
		count = 9
	} else if strings.HasPrefix(name, "direct-") {
		count = 24
	}
	kit.Assert(len(data) == count, "missing sweep")
	for _, rs := range data {
		kit.Assert(len(rs) == n, "missing attack")
	}
	return data, order
}

func baseline(raw sweeps) curves {
	upper := curves{}
	seen := map[strike]bool{}
	for _, r := range read(root("mobility-diagnostics"), "keyboard-level", attackHeader) {
		p, v := r.pair(), r.i("Speed")
		x := strike{p.k, p.h, v}
		kit.Assert(valid(p) && v >= 1 && v <= 127 && !seen[x], "wrong Level row")
		seen[x] = true
		r["Normalized"], r["PitchBand"] = r["Reaction"], r["Fundamental"]
		if v <= 32 {
			r.compare(raw["original"][p][v-1], "Normalized PitchBand Wide Input", math.SmallestNonzeroFloat64)
		} else {
			kit.Assert(v == 33+len(upper[p]), "wrong upper range")
			upper[p] = append(upper[p], r)
		}
	}
	kit.Assert(len(seen) == 127*72, "missing Level")
	return upper
}

func gap(i int) float64 {
	if i == 4 {
		return .0012
	}
	return .0254 / 32 * (1 + float64(i)/8)
}

func relative(a, b, tol float64) bool { return abs(a-b) <= tol*max(abs(a), abs(b)) }

func (s sweeps) validate() {
	for _, p := range pairs {
		contact := s["contact"][p]
		for i, r := range contact {
			kit.Assert(r.f("Speed") == s["original"][p][i].f("Speed"), "gravity changed impact")
		}
		mass := 2 * contact[0].f("Input") / square(contact[0].f("Speed"))
		for _, trial := range trials {
			seq := s[trial][p]
			if strings.HasPrefix(trial, "gap") {
				g := gap(int(trial[3] - '0'))
				points := curve(contact[31].f("Speed"), p.h, .445, .3)
				for i, r := range seq {
					kit.Assert(relative(square(r.f("Speed"))+19.62*g, square(points[i])+19.62*.0012, 1e-12), "wrong regulation curve")
				}
			} else if len(seq) == 32 && trial != "original" {
				seq[31].compare(contact[31], probeHeader, math.SmallestNonzeroFloat64)
			}
			for _, r := range seq {
				kit.Assert(relative(.5*mass*square(r.f("Speed")), r.f("Input"), 2e-11), "launch energy")
			}
		}
		seq := slices.Concat(s["both"][p], s["upper"][p])
		for i, r := range seq {
			if i < 32 {
				r.compare(s["quarter"][p][4*i], strings.TrimPrefix(probeHeader, "Index "), math.SmallestNonzeroFloat64)
			}
			for j, k := range []string{"near", "far"} {
				kit.Assert(relative(square(s[k][p][i].f("Speed"))+19.62*gap(j*8), square(r.f("Speed"))+19.62*.0012, 1e-12), "changed release speed")
			}
		}
	}
}

func (s sweeps) summary(order map[string][]pair) []byte {
	old := baseline(s)
	t := newTable("Trial Region Channel MaxStep Key Held From MaxDip Over3 Drops1 MedianRange MaxResidual")
	for _, trial := range trials {
		n := trialSize(trial)
		if n != 32 && n != 127 {
			continue
		}
		top := s["upper"]
		if trial == "original" {
			top = old
		}
		for _, region := range [][2]int{{1, 16}, {16, 32}, {1, 32}, {16, 127}, {1, 127}} {
			start, end := region[0], region[1]
			if end == 127 && strings.HasPrefix(trial, "gap") {
				continue
			}
			for _, ch := range fields("PitchBand Wide Normalized") {
				var ranges samples
				var m maximum
				var worst, dip float64
				drops := 0
				for _, p := range order[trial] {
					seq := s[trial][p]
					if len(seq) < end {
						seq = slices.Concat(seq, top[p])
					}
					seq = seq[start-1 : end]
					v := seq.col(ch)
					ranges = append(ranges, v[len(v)-1]-v[0])
					worst = max(worst, seq.col("Residual").max())
					for i := 1; i < len(v); i++ {
						d := v[i] - v[i-1]
						if abs(d) > m.peak || m.i == 0 {
							m.peak, m.k, m.h, m.i = abs(d), p.k, p.h, start+i-1
						}
						dip = max(dip, -d)
						drops += flag(d < -1)
						m.over += flag(abs(d) > 3)
					}
				}
				t.add(trial, fmt.Sprintf("%d-%d", start, end), ch, m.peak, m.k, m.h, m.i, dip, m.over, drops, ranges.median(), worst)
			}
		}
	}
	return t.bytes()
}

func launchScores(src string) []byte {
	ref := map[pair]row{}
	for _, r := range read(root("mobility-study"), "scores", mobilityScoreHeader) {
		if r["Trial"] == "balance-03" && r["Pass"] == "after" {
			ref[r.pair()] = r
		}
	}
	data := map[string]map[pair]row{"original": {}, "contact": {}, "release": {}}
	for _, r := range read(src, "launch-scores", "Trial Key Held "+metrics) {
		p, name := r.pair(), r["Trial"]
		kit.Assert(data[name] != nil && valid(p) && data[name][p] == nil, "wrong scores")
		checkScore(r)
		kit.Assert(relative(r.f("Score"), .5*(r.f("Mono")+r.f("Power")), 1e-13), "bad score")
		if name == "original" {
			for _, k := range fields("Score Mono Power Attack Sustain Cents Decay") {
				a, b := r.f(k), ref[p].f(k)
				kit.Assert(abs(a-b) <= 1e-12 || relative(a, b, 1e-9), "Level scores changed")
			}
		}
		data[name][p] = r
	}
	t := newTable("Trial Held " + metrics)
	for _, name := range fields("original contact release") {
		for _, h := range []int{0, 32, 80, 127} {
			var rs rows
			for _, p := range pairs {
				if h == 0 || h == p.h {
					rs = append(rs, data[name][p])
				}
			}
			var means samples
			for _, k := range fields("Score Mono Power Attack Sustain") {
				means = append(means, rs.col(k).mean())
			}
			t.add(name, h, means, rs.col("Cents").median(), rs.col("Decay").median(), rs.col("Residual").max())
		}
	}
	return t.bytes()
}

func launch(src string) files {
	f := raw(src, "launch-scores launch-omitted")
	s := sweeps{}
	order := map[string][]pair{}
	for _, trial := range trials {
		name := "launch-" + trial
		f[name] = load(src, name)
		s[trial], order[trial] = attacks(src, name, trialSize(trial), true)
	}
	s.validate()
	f["summary"] = s.summary(order)
	f["prediction"] = launchScores(src)
	t := newTable("Key Held Channel MaxSpan From MaxQuarter")
	for _, ch := range fields("Wide PitchBand Normalized") {
		for _, p := range order["quarter"] {
			v := s["quarter"][p].col(ch)
			q := spans(v, 4)
			t.add(p.k, p.h, ch, q.max(), slices.Index(q, q.max())+1, v.steps().max())
		}
	}
	f["fractional"] = t.bytes()
	f["bounds"] = s.bounds()
	extra, _ := attacks(src, "launch-omitted", 32, true)
	s.screen(f, extra)
	return f
}
