package calreport

import (
	"cmp"
	"math"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const (
	contrastMargin  = .2
	contrastSearch  = "Set Key Stream Stage Id Held Round Parent Tried Passed Screened Feasible Objective Peak Rise"
	contrastScores  = "Set Key Stream Held Velocity Id Level Score Attack Upper Speed Samples SourceFirstDB SourceLateDB ModelLateDB Touch Residual Error"
	contrastCurves  = "Set Key Stream Held Velocity Frame H1 H2"
	contrastOutcome = "Set Key Stream Held Id Objective TrainH1 Limit HeldH1 HeldH2 HeldFirst HeldLate Score SourceStep ModelStep"
)

// contrastID identifies one frozen population. Held selects a split in it.
type contrastID struct {
	set         string
	key, stream int
}

type contrastPoint struct {
	contrastID
	held int
}

func (r row) contrast() contrastID { return contrastID{r["Set"], r.i("Key"), r.i("Stream")} }

// Strikes of one split in dynamics order, with 22 errors per partial.
type contrastSplit struct {
	score  [3]row
	h1, h2 [3]samples
}

// Pooled late H1 RMS on the two training strikes.
func (c *contrastSplit) tail(held int) float64 {
	var v samples
	for l, x := range dynamics {
		if x != held {
			v = append(v, c.h1[l][5:]...)
		}
	}
	return v.rms()
}

func (c *contrastSplit) objective(held int, ratio bool) float64 {
	var sum float64
	for l, v := range dynamics {
		if v == held {
			continue
		}
		both := square(append(slices.Clone(c.h1[l]), c.h2[l]...).rms())
		if ratio {
			both = .5*both + .5*square(c.h2[l][0]-c.h1[l][0])
		}
		sum += .5 * both
	}
	return math.Sqrt(sum)
}

// Walk through completed batches. Selection only sees training objectives.
func contrastWinners(search rows) map[contrastPoint]int {
	best := map[contrastPoint]int{}
	groups := map[contrastID]rows{}
	var order []contrastID
	for _, r := range search {
		id := r.contrast()
		if groups[id] == nil {
			order = append(order, id)
		}
		groups[id] = append(groups[id], r)
	}
	kit.Assert(len(order) == 7, "contrast populations")
	for _, id := range order {
		rs := groups[id]
		stages := []int{16, 0}
		if id.set == "transfer" {
			stages = []int{8, 8}
		} else {
			kit.Assert(id.key == 84 && (id.set == "margin" || id.set == "contrast"), "contrast set")
		}
		at := 0
		for stage, rounds := range stages {
			if rounds == 0 {
				continue
			}
			batch, name := 6, id.set
			if id.set == "transfer" && stage == 0 {
				batch, name = 8, "fundamental"
			}
			eligible := map[int][]int{}
			for round := -1; round < rounds; round++ {
				n := 3 * batch
				if round < 0 {
					n = 3
				}
				kit.Assert(at+n <= len(rs), "contrast coverage")
				for j, r := range rs[at : at+n] {
					h := dynamics[j%3]
					kit.Assert(r.i("Id") == at+j && r.i("Held") == h && r.i("Round") == round && r.i("Stage") == stage+1, "contrast order")
					tried, passed, screened := r.i("Tried"), r.i("Passed"), r.i("Screened")
					if round < 0 {
						kit.Assert(r.i("Parent") == -1 && r["Feasible"] == "true" && tried == 0 && passed == 0 && screened == 0, "contrast seed")
						continue
					}
					kit.Assert(r.i("Parent") == eligible[h][min(max(0, j/3-3), len(eligible[h])-1)], "contrast parent")
					kit.Assert(tried >= 1 && tried <= 96 && passed >= 0 && passed <= tried && screened >= 0 && screened <= min(4, passed) && (passed == 0) == (screened == 0), "contrast counts")
					switch r["Feasible"] {
					case "true":
						kit.Assert(screened > 0 && r.f("Peak") >= 0 && r.f("Peak") <= 2.85 && r.f("Objective") >= 0 && r.f("Objective") < 100, "contrast feasibility")
					case "false":
						kit.Assert(r.f("Objective") == 0 && r.f("Peak") == 0 && r.f("Rise") == 0, "contrast rejection")
					default:
						kit.Assert(false, "invalid feasibility flag")
					}
				}
				for _, r := range rs[at : at+n] {
					if r["Feasible"] == "true" {
						eligible[r.i("Held")] = append(eligible[r.i("Held")], r.i("Id"))
					}
				}
				for _, ids := range eligible {
					slices.SortStableFunc(ids, func(a, b int) int { return cmp.Compare(rs[a].f("Objective"), rs[b].f("Objective")) })
				}
				at += n
			}
			for h, ids := range eligible {
				best[contrastPoint{contrastID{name, id.key, id.stream}, h}] = ids[0]
			}
		}
		kit.Assert(at == len(rs), "contrast coverage")
	}
	return best
}

func contrastSplits(src string) ([]contrastPoint, map[contrastPoint]*contrastSplit) {
	splits := map[contrastPoint]*contrastSplit{}
	var order []contrastPoint
	rs := read(src, "scores", contrastScores)
	for i, r := range rs {
		p := contrastPoint{r.contrast(), r.i("Held")}
		if i%3 == 0 {
			kit.Assert(splits[p] == nil && p.held == dynamics[i/3%3], "contrast strike")
			splits[p] = &contrastSplit{}
			order = append(order, p)
		}
		kit.Assert(p == order[i/3] && r.i("Velocity") == dynamics[i%3] && r.i("Id") == rs[i-i%3].i("Id"), "contrast strike")
		kit.Assert(r.f("Residual") >= 0 && r.f("Residual") < 1e-10 && r.f("Error") >= 0 && r.f("Error") < 1e-8 && r.f("Touch") > 0, "contrast replay")
		splits[p].score[i%3] = r
	}
	kit.Assert(len(order) == 3*15, "contrast settings")
	curves := read(src, "curves", contrastCurves)
	kit.Assert(len(curves) == 22*len(rs), "contrast frames")
	for i, r := range curves {
		p, l := order[i/66], i/22%3
		kit.Assert(contrastPoint{r.contrast(), r.i("Held")} == p && r.i("Velocity") == dynamics[l] && r.i("Frame") == i%22, "contrast frame")
		splits[p].h1[l] = append(splits[p].h1[l], r.f("H1"))
		splits[p].h2[l] = append(splits[p].h2[l], r.f("H2"))
	}
	return order, splits
}

// Recompute every objective, limit and choice from the direct strikes.
// The step columns hold the change in first-window H2/H1 from command 32
// to 80 and need both recordings, so they are only ever an outcome.
func contrast(src string) files {
	f := raw(src, "search scores curves sweep source")
	search := decode(f["search"], contrastSearch)
	winners := contrastWinners(search)
	order, splits := contrastSplits(src)
	prior := ledger(root("c6-dual-study"), "measure", contactFields)
	first := func(p contrastPoint, l int) float64 {
		c := splits[p]
		return c.score[l].f("SourceFirstDB") + c.h2[l][0] - c.h1[l][0]
	}
	out := newTable(contrastOutcome)
	mean := newTable("Set Key Stream Score H1Late H2Late FirstRatio LateRatio WorstTouch")
	var score, h1, h2, ratio, late, touch samples
	for i, p := range order {
		c := splits[p]
		held := slices.Index(dynamics, p.held)
		id := c.score[0].i("Id")
		if want, ok := winners[p]; ok {
			kit.Assert(want == id, "contrast selection")
		}
		if p.key == 84 && (p.set == "joint" || p.set == "dual") {
			k := 1 + flag(p.set == "dual")
			for l, v := range dynamics {
				kit.Assert(abs(c.score[l].f("Score")-prior[strike{k, p.held, v}].f("Score")) < 1e-8 && abs(c.score[l].f("Level")-prior[strike{k, p.held, v}].f("Level")) < 1e-8, "previous fit changed")
			}
		}
		limit := 0.
		switch p.set {
		case "margin", "contrast":
			limit = splits[contrastPoint{contrastID{"joint", 84, 0}, p.held}].tail(p.held) + contrastMargin
		case "transfer":
			limit = splits[contrastPoint{contrastID{"fundamental", p.key, 0}, p.held}].tail(p.held) + contrastMargin
		}
		tail := c.tail(p.held)
		kit.Assert(limit == 0 || tail <= limit+1e-7, "fundamental limit")
		objective := c.objective(p.held, p.set == "contrast" || p.set == "transfer")
		if p.set == "fundamental" || p.set == "contact" || p.set == "joint" {
			objective = tail
		}
		for _, r := range search {
			if r.i("Id") == id && r.i("Held") == p.held && r.i("Key") == p.key && r.i("Stream") == p.stream && (r["Set"] == p.set || r["Set"] == "transfer" && (p.set == "fundamental" || p.set == "contact")) {
				kit.Assert(abs(r.f("Objective")-objective) < 1e-7, "contrast objective")
			}
		}
		e := c.h2[held][0] - c.h1[held][0]
		lateError := c.score[held].f("ModelLateDB") - c.score[held].f("SourceLateDB")
		source := c.score[1].f("SourceFirstDB") - c.score[0].f("SourceFirstDB")
		a, b, s := c.h1[held][5:].rms(), c.h2[held][5:].rms(), c.score[held].f("Score")
		out.add(p.set, p.key, p.stream, p.held, id, objective, tail, limit, a, b, e, lateError, s, source, first(p, 1)-first(p, 0))
		score, h1, h2, ratio, late, touch = append(score, s), append(h1, a), append(h2, b), append(ratio, e), append(late, lateError), append(touch, c.score[0].f("Touch"))
		if i%3 == 2 {
			mean.add(p.set, p.key, p.stream, score.mean(), h1.rms(), h2.rms(), ratio.rms(), late.rms(), touch.max())
			score, h1, h2, ratio, late, touch = nil, nil, nil, nil, nil, nil
		}
	}
	f["result"], f["mean"] = out.bytes(), mean.bytes()
	sweep := read(src, "sweep", "Set Key Stream Held Velocity Samples FirstDB LateDB")
	kit.Assert(len(sweep) == 127*3*7, "contrast sweep")
	dips := newTable("Set Key Stream Held FirstVelocity FirstDB FirstDepth LateVelocity LateDB")
	for i := 0; i < len(sweep); i += 127 {
		rs := sweep[i : i+127]
		p := contrastPoint{rs[0].contrast(), rs[0].i("Held")}
		for v, r := range rs {
			kit.Assert(r.i("Velocity") == v+1 && contrastPoint{r.contrast(), r.i("Held")} == p && r.i("Samples") > 0 && r.i("Samples") <= 1152, "contrast sweep order")
			if l := slices.Index(dynamics, v+1); l >= 0 {
				kit.Assert(splits[p] != nil && abs(r.f("FirstDB")-first(p, l)) < 1e-6 && abs(r.f("LateDB")-splits[p].score[l].f("ModelLateDB")) < 1e-6, "contrast sweep sound")
			}
		}
		// Look above the regulated range and relative to the two outer anchors.
		a, b := rs.col("FirstDB"), rs.col("LateDB")
		m, n := 31, 31
		for v := 31; v < 127; v++ {
			if a[v] < a[m] {
				m = v
			}
			if b[v] < b[n] {
				n = v
			}
		}
		dips.add(p.set, p.key, p.stream, p.held, m+1, a[m], min(a[31], a[126])-a[m], n+1, b[n])
	}
	f["dips"] = dips.bytes()
	source := read(src, "source", "Key Velocity FirstDB LateDB")
	var above []int
	for _, k := range keys {
		if k >= 60 {
			above = append(above, k)
		}
	}
	kit.Assert(len(source) == 3*len(above), "source coverage")
	steps := newTable("Key FirstRise32 FirstRise80 LateRise32 LateRise80")
	for i := 0; i < len(source); i += 3 {
		for l, v := range dynamics {
			kit.Assert(source[i+l].i("Key") == above[i/3] && source[i+l].i("Velocity") == v, "source order")
		}
		a, b := source[i:i+3].col("FirstDB"), source[i:i+3].col("LateDB")
		steps.add(above[i/3], a[1]-a[0], a[2]-a[1], b[1]-b[0], b[2]-b[1])
	}
	f["steps"] = steps.bytes()
	return f
}
