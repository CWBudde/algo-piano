package calreport

import (
	"maps"
	"slices"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const metrics = "Score Mono Power Attack Sustain Cents Decay Residual"
const touchHeader = "Key Held Gap Velocity PitchBand Wide ReplayResidual"
const searchHeader = "Key Held Before After Peak StartRise Rise Scored Screened Accepted"
const summaryHeader = "Arm Train Held Soft Medium Loud Attack Sustain Cents Decay MaxResidual"

var channels = fields("PitchBand Wide")
var combinedArms = fields("base guard control geometry hammer combined contact joint hammer-omit combined-omit")

type scores map[strike]row
type arms map[string]scores

func dynamic(v int) bool { return slices.Contains(dynamics, v) }

func valid(p pair) bool { return dynamic(p.h) && slices.Contains(keys, p.k) }

func (s scores) train(p pair) float64 {
	var vals samples
	for _, v := range dynamics {
		if p.h != v {
			vals = append(vals, s[strike{p.k, p.h, v}].f("Score"))
		}
	}
	return vals.mean()
}

func (s scores) add(r row, omitted bool) {
	p, v := r.pair(), r.i("Velocity")
	x := strike{p.k, p.h, v}
	kit.Assert(valid(p) && dynamic(v) && s[x] == nil && (!omitted || v == p.h), "unexpected strike")
	checkScore(r)
	s[x] = r
}

func checkScore(r row) {
	kit.Assert(r.values(metrics).min() >= 0 &&
		r.f("Residual") < 1e-10 &&
		abs(r.f("Score")-.5*(r.f("Mono")+r.f("Power"))) < 1e-12, "score or energy")
}

func feltScores(src, arm string) scores {
	s := scores{}
	for _, r := range read(src, "score-"+arm, "Key Held Velocity "+metrics) {
		kit.Assert(arm == "base" || r.i("Key") >= 73, "unexpected recording")
		s.add(r, false)
	}
	n := len(pairs)
	if arm != "base" {
		n = 24
	}
	kit.Assert(len(s) == 3*n, "missing recording")
	return s
}

func readScores(src, name string, names []string) arms {
	data := arms{}
	for _, a := range names {
		data[a] = scores{}
	}
	for _, r := range read(src, name, "Arm Key Held Velocity Fold "+metrics) {
		a := r["Arm"]
		kit.Assert(data[a] != nil && r.i("Fold") == slices.Index(keys, r.i("Key"))%3, "bad fold or arm")
		data[a].add(r, strings.HasSuffix(a, "-omit"))
	}
	for a, s := range data {
		n := 216
		if strings.HasSuffix(a, "-omit") {
			n = 72
		}
		kit.Assert(len(s) == n, "incomplete predictions")
	}
	return data
}

func predictions(src string) arms {
	data := readScores(src, "predictions", combinedArms)
	dir := root("felt-study")
	base := feltScores(dir, "base")
	guard := maps.Clone(base)
	maps.Copy(guard, feltScores(dir, "guard"))
	for a, s := range data {
		parent := "guard"
		switch a {
		case "base", "control", "geometry":
			parent = "base"
		case "contact", "joint":
			parent = "contact"
		}
		for x, r := range s {
			kit.Assert(r.f("Residual") == data[parent][x].f("Residual"), "changed motion")
			switch a {
			case "base":
				r.compare(base[x], metrics, 1e-10)
			case "guard":
				r.compare(guard[x], metrics, 1e-10)
			}
		}
	}
	return data
}

func (s scores) summary(t *table, a string, felt bool, extra ...any) {
	var held rows
	var trains, byDynamic samples
	var residual float64
	for _, r := range s {
		residual = max(residual, r.f("Residual"))
	}
	for _, h := range dynamics {
		var vals samples
		for _, k := range keys {
			r := s[strike{k, h, h}]
			held = append(held, r)
			vals = append(vals, r.f("Score"))
		}
		byDynamic = append(byDynamic, vals.mean())
	}
	var train any = ""
	if !strings.HasSuffix(a, "-omit") {
		if felt {
			for x, r := range s {
				if x.h != x.v {
					trains = append(trains, r.f("Score"))
				}
			}
		} else {
			for _, p := range pairs {
				trains = append(trains, s.train(p))
			}
		}
		train = trains.mean()
	}
	args := []any{a, train, held.col("Score").mean(), byDynamic}
	if !felt {
		args = append(args, held.col("Attack").mean(), held.col("Sustain").mean())
	}
	args = append(args, held.col("Cents").median(), held.col("Decay").median(), residual)
	t.add(append(args, extra...)...)
}

func counts(r row) bool {
	return 0 <= r.i("Accepted") && r.i("Accepted") <= r.i("Screened") && r.i("Screened") <= r.i("Scored") && r.i("Scored") <= 1536
}

func search(src, name string, before, after scores) map[pair]float64 {
	starts := map[pair]float64{}
	for _, r := range read(src, name, searchHeader) {
		p := r.pair()
		_, ok := starts[p]
		kit.Assert(valid(p) && !ok, "wrong search key")
		a, b, peak, start := r.f("Before"), r.f("After"), r.f("Peak"), r.f("StartRise")
		kit.Assert(counts(r) &&
			b >= 0 &&
			b <= a &&
			abs(r.f("Rise")-start) <= 1.5 &&
			peak >= 0 &&
			peak < 100 &&
			(r.i("Accepted") == 0 || peak <= 2.85), "invalid contact search")
		kit.Assert(abs(before.train(p)-a) < 1e-7 && abs(after.train(p)-b) < 1e-7, "direct replay")
		starts[p] = start
	}
	kit.Assert(len(starts) == 72, "missing search")
	return starts
}

type probe struct{ k, h, g int }

func touches(src, name string, cases int) map[probe]rows {
	header := touchHeader
	var prior map[probe]rows
	if cases > 0 {
		header = "Case " + header
		prior = touches(root("combined-study"), "touch-contact", 0)
	}
	out := map[probe]rows{}
	for _, r := range read(src, name, header) {
		p, g := r.pair(), r.i("Gap")
		kit.Assert(valid(p) && g >= 0 && g < 9, "wrong probe")
		k := p.k
		if cases > 0 {
			k = r.i("Case")
			kit.Assert(p.k == 84 && k >= 0 && k < cases, "wrong case")
		}
		x := probe{k, p.h, g}
		j := len(out[x])
		v, e := r.f("Velocity"), r.f("ReplayResidual")
		want := float64(j + 1)
		if g == 4 {
			want = 1 + float64(j)/4
			if j > 124 {
				want = float64(j - 92)
			}
		}
		direct := (g == 0 || g == 8) && v == 1 || g == 4 && (v == 1 || v == 32 || v == 80 || v == 127)
		kit.Assert(v == want && e >= 0 && e < 1e-10 && (e > 0) == direct, "invalid attack")
		if cases > 0 && k == 0 {
			r.compare(prior[probe{84, p.h, g}][j], "PitchBand Wide ReplayResidual", 1e-8)
		}
		out[x] = append(out[x], r)
	}
	n := 24
	if cases > 0 {
		n = cases
	}
	kit.Assert(len(out) == n*27, "incomplete sweep")
	for x, seq := range out {
		kit.Assert(len(seq) == 32+188*flag(x.g == 4), "missing command")
	}
	return out
}

func spans(s samples, div int) samples {
	var out samples
	for i := range 31 {
		v := s[i*div : (i+1)*div+1]
		out = append(out, v.max()-v.min())
	}
	return out
}

func changes(s samples, g int) (quiet, full samples, rise float64) {
	if g != 4 {
		return s.steps(), nil, s[31] - s[0]
	}
	var ints samples
	for i := 0; i < 124; i += 4 {
		ints = append(ints, s[i])
	}
	ints = append(ints, s[124:]...)
	return spans(s, 4), ints.steps(), ints[31] - ints[0]
}

type maximum struct {
	peak                 float64
	k, h, i, count, over int
}

func (m *maximum) add(p pair, v samples) {
	for i, x := range v {
		m.count++
		m.over += flag(x > 3)
		if x >= m.peak {
			m.peak, m.k, m.h, m.i = x, p.k, p.h, i+1
		}
	}
}

func intervals(src string, names []string, starts map[pair]float64) []byte {
	t := newTable("Arm Region Gap Channel Count Max Key Held From Over3 MedianRise MaxReplayResidual")
	for _, a := range names {
		seq := touches(src, "touch-"+a, 0)
		for g := range 9 {
			for _, ch := range channels {
				var quiet, full maximum
				var rises samples
				var energy float64
				for _, p := range pairs {
					rs := seq[probe{p.k, p.h, g}]
					energy = max(energy, rs.col("ReplayResidual").max())
					q, f, z := changes(rs.col(ch), g)
					quiet.add(p, q)
					full.add(p, f)
					rises = append(rises, z)
					if a == "combined" && g == 4 && ch == "Wide" {
						kit.Assert(abs(z-starts[p]) < 1e-6, "nominal range mismatch")
					}
				}
				for i, m := range []maximum{quiet, full} {
					if m.count > 0 {
						t.add(a, []string{"quiet", "full"}[i], g, ch, m.count, m.peak, m.k, m.h, m.i, m.over, rises.median(), energy)
					}
				}
			}
		}
	}
	return t.bytes()
}

func combined(src string) files {
	data := predictions(src)
	starts := search(src, "search", data["combined"], data["contact"])
	seen := map[strike]bool{}
	for _, r := range read(src, "bands", "Region Key Held Low High") {
		p := r.pair()
		s := ""
		if r["Region"] == "omitted" {
			s = "-omit"
		} else {
			kit.Assert(r["Region"] == "full", "region")
		}
		x := strike{p.k, p.h, p.h}
		tag := strike{p.k, p.h, len(s)}
		kit.Assert(valid(p) && !seen[tag], "bad band pair")
		seen[tag] = true
		delta := data["combined"+s][x].f("Score") - data["hammer"+s][x].f("Score")
		kit.Assert(abs(r.f("Low")+r.f("High")-delta) < 1e-10, "band attribution")
	}
	kit.Assert(len(seen) == 144, "missing bands")
	f := raw(src, "predictions search bands touch-hammer touch-combined touch-contact touch-joint")
	summary := newTable(summaryHeader)
	for _, a := range combinedArms {
		data[a].summary(&summary, a, false)
	}
	byKey := newTable("Key Fold " + strings.Join(combinedArms, " "))
	for i, k := range keys {
		var vals samples
		for _, a := range combinedArms {
			var held samples
			for _, h := range dynamics {
				held = append(held, data[a][strike{k, h, h}].f("Score"))
			}
			vals = append(vals, held.mean())
		}
		byKey.add(k, i%3, vals)
	}
	f["summary"] = summary.bytes()
	f["keys"] = byKey.bytes()
	f["steps"] = intervals(src, fields("hammer combined contact joint"), starts)
	return f
}
