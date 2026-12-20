package calreport

import (
	"math"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const traceFields = "VsMono VsPower Interference SeparateDB LevelDB"
const traceHeader = "Frame " + traceFields

type selection struct {
	points rows
	chosen map[pair]int
	cases  int
}

func (s selection) point(c, h int) row { return s.points[s.chosen[pair{c, h}]] }

func unisonSelection(src string) selection {
	s := selection{read(src, "selection", "Id Held Mask Round Index Train Peak Rise"), map[pair]int{}, 12}
	refs := map[int]float64{}
	for i, r := range s.points {
		h, m, n := r.i("Held"), r.i("Mask"), r.i("Round")
		kit.Assert(r.i("Id") == i &&
			dynamic(h) &&
			m >= 0 &&
			m < 8 &&
			n >= -1 &&
			n < 8 &&
			r.i("Index") >= 0 &&
			r.f("Train") >= 0 &&
			r.f("Train") < 100 &&
			r.f("Peak") >= 0 &&
			r.f("Peak") <= 2.85, "trial")
		z, ok := refs[h]
		if m == 0 {
			kit.Assert(!ok && n == -1, "duplicate control")
			refs[h] = r.f("Rise")
		} else {
			kit.Assert(ok && abs(z-r.f("Rise")) <= 1.5, "range")
		}
		for c := range s.cases {
			p := pair{c, h}
			j, found := s.chosen[p]
			if m&^min(c, 7) == 0 && (!found || r.f("Train") < s.points[j].f("Train")) {
				s.chosen[p] = i
			}
		}
	}
	kit.Assert(len(refs) == 3, "control")
	return s
}

func (s selection) scores(src string) scores {
	prior := predictions(root("combined-study"))["contact"]
	out := scores{}
	for _, r := range read(src, "scores", "Case Id Held Velocity "+metrics+" Error") {
		c, h, v := r.i("Case"), r.i("Held"), r.i("Velocity")
		x := strike{c, h, v}
		i, ok := s.chosen[pair{c, h}]
		kit.Assert(ok && i == r.i("Id") && dynamic(v) && out[x] == nil, "selection mismatch")
		checkScore(r)
		kit.Assert(r.f("Error") >= 0 && r.f("Error") < 1e-8, "error")
		if c == 0 {
			r.compare(prior[strike{84, h, v}], metrics, 1e-10)
		}
		out[x] = r
	}
	kit.Assert(len(out) == len(s.chosen)*3, "missing replay")
	for p, i := range s.chosen {
		if p.k < 8 {
			kit.Assert(abs(out.train(p)-s.points[i].f("Train")) < 1e-7, "training replay")
		}
	}
	return out
}

type frames map[pair]row

func (s selection) traces(src string, data scores) (frames, frames) {
	fixed := map[int]row{}
	for _, r := range read(root("matched-study"), "c6-time", "Stage "+traceHeader) {
		if r["Stage"] == "contact" {
			fixed[r.i("Frame")] = r
		}
	}
	soft := map[int]bool{}
	for i, r := range s.points {
		if r.i("Held") == 32 {
			soft[i] = true
		}
	}
	history, replay := frames{}, frames{}
	for _, name := range fields("time sensitivity") {
		out, header, id, n := history, "Case ", "Case", s.cases
		if name == "sensitivity" {
			out, header, id, n = replay, "Id Soft ", "Id", len(soft)
		}
		for _, r := range read(src, name, header+traceHeader) {
			i, j := r.i(id), r.i("Frame")
			p := pair{i, j}
			kit.Assert(j >= 0 && j < 22 && out[p] == nil, "bad frame")
			r.values(traceFields)
			kit.Assert(r.f("Interference") <= 10*math.Log10(3)+1e-9, "wire powers")
			for _, k := range fields("VsPower VsMono") {
				kit.Assert(abs(r.f(k)-r.f("LevelDB")-fixed[j].f(k)+fixed[j].f("LevelDB")) < 1e-8, "reference changed")
			}
			if name == "time" {
				kit.Assert(i >= 0 && i < n, "case")
				if i == 0 {
					r.compare(fixed[j], traceFields, 1e-8)
				}
			} else {
				kit.Assert(soft[i] && r.f("Soft") >= 0 && (j == 0 || r.f("Soft") == out[pair{i, 0}].f("Soft")), "soft replay")
			}
			out[p] = r
		}
		kit.Assert(len(out) == 22*n, "missing frames")
	}
	for c := range min(8, s.cases) {
		i := s.chosen[pair{c, 32}]
		kit.Assert(abs(replay[pair{i, 0}].f("Soft")-data[strike{c, 32, 32}].f("Score")) < 1e-8, "soft score")
		for j := range 22 {
			history[pair{c, j}].compare(replay[pair{i, j}], traceFields, 1e-8)
		}
	}
	return history, replay
}

type peaks struct {
	quiet, full float64
	over        int
}

func (s selection) touch(src string, f files) []peaks {
	seq := touches(src, "touch", s.cases)
	steps := newTable("Case Held Gap Channel Region Count Peak From Over3 Rise")
	out := make([]peaks, s.cases)
	for c := range s.cases {
		for _, h := range dynamics {
			var peak, rise float64
			for g := range 9 {
				for _, ch := range channels {
					q, full, z := changes(seq[probe{c, h, g}].col(ch), g)
					if g == 4 {
						peak = max(peak, full.max())
						if ch == "Wide" {
							rise = z
						}
						out[c].full = max(out[c].full, full.max())
					} else if g == 0 || g == 8 {
						peak = max(peak, q.max())
					}
					out[c].quiet = max(out[c].quiet, q.max())
					for i, v := range []samples{q, full} {
						if len(v) > 0 {
							steps.add(c, h, g, ch, []string{"quiet", "full"}[i], len(v), v.max(), slices.Index(v, v.max())+1, v.over(3), z)
							out[c].over += v.over(3)
						}
					}
				}
			}
			if c < 8 {
				r := s.point(c, h)
				kit.Assert(abs(peak-r.f("Peak")) < 1e-7 && abs(rise-r.f("Rise")) < 1e-7, "screen replay")
			}
		}
	}
	f["steps"] = steps.bytes()
	return out
}

func (s selection) bounds(replay frames) []byte {
	t := newTable("Group Count Both MinDB MedianDB MaxDB MinSoft")
	base := replay[pair{s.chosen[pair{0, 32}], 9}]
	best := s.point(7, 32).f("Train")
	for j, name := range fields("retained control within1pct within0.1pct") {
		limit := []float64{100, s.point(0, 32).f("Train"), 1.01 * best, 1.001 * best}[j]
		var dips, soft samples
		both := 0
		for i, r := range s.points {
			if r.i("Held") == 32 && r.f("Train") <= limit {
				x := replay[pair{i, 9}]
				dips = append(dips, x.f("VsPower"))
				soft = append(soft, x.f("Soft"))
				both += flag(x.f("VsPower") > base.f("VsPower") && x.f("Soft") < base.f("Soft"))
			}
		}
		t.add(name, len(dips), both, dips.min(), dips.median(), dips.max(), soft.min())
	}
	return t.bytes()
}

func (f frames) curve(i int, spacing bool) []any {
	r := f[pair{i, 9}]
	args := []any{r.f("VsPower"), r.f("Interference")}
	if spacing {
		var v samples
		for j := range 22 {
			v = append(v, f[pair{i, j}].f("VsPower"))
		}
		args = append(args, v.min(), slices.Index(v, v.min()), v.rms())
	}
	return args
}

func unison(src string, spacing bool) files {
	var s selection
	cols := "H1DB Interference"
	names := "selection scores time touch sensitivity"
	if spacing {
		s = spacingSelection(src)
		cols += " Minimum Frame RMSDB"
		names += " source simulation"
	} else {
		s = unisonSelection(src)
	}
	f := raw(src, names)
	data := s.scores(src)
	history, replay := s.traces(src, data)
	steps := s.touch(src, f)
	t := newTable("Case Train Held Soft Medium Loud " + cols + " Quiet Full Over3")
	for c, x := range steps {
		var held, train samples
		for _, h := range dynamics {
			for _, v := range dynamics {
				score := data[strike{c, h, v}].f("Score")
				if h == v {
					held = append(held, score)
				} else {
					train = append(train, score)
				}
			}
		}
		args := append([]any{c, train.mean(), held.mean(), held}, history.curve(c, spacing)...)
		t.add(append(args, x.quiet, x.full, x.over)...)
	}
	f["summary"] = t.bytes()
	if spacing {
		scan := newTable("Id Pass Train Soft " + cols)
		for i, r := range s.points {
			if r.i("Held") == 32 {
				scan.add(append([]any{i, flag(feasible(r, s.point(0, 32))), r.f("Train"), replay[pair{i, 0}].f("Soft")}, replay.curve(i, true)...)...)
			}
		}
		f["scan"] = scan.bytes()
		f["spans"] = s.spacingSpans(src)
	} else {
		f["bounds"] = s.bounds(replay)
	}
	return f
}
