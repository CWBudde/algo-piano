package calreport

import (
	"cmp"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const contactFields = "Level Score AttackBoth Upper Tail"

// Reconstruct the parent populations and every round's incumbent
// using training objectives only. Cases 0 and 1 are archived controls.
func jointSelection(src string, data scores) (selection, map[pair]int) {
	prior := root("c6-inverse-study")
	ref := ledger(prior, "measure", contactFields)
	base := inverseSelection(prior, ref)
	s := selection{slices.Clone(base.points[:3]), map[pair]int{}, 3}
	for x, r := range data {
		if x.k < 2 {
			r.compare(ref[x], contactFields, 1e-8)
			s.chosen[pair{x.k, x.h}] = base.chosen[pair{x.k, x.h}]
		}
	}
	search := read(src, "search", "Id Held Round Parent Tried Passed Screened Feasible Objective Peak Rise")
	kit.Assert(len(search) == 30+20*60, "incomplete joint search")
	winners := map[pair]int{}
	eligible := map[int][]int{}
	for round := -1; round < 20; round++ {
		start, end := max(0, 30+60*round), 30+60*(round+1)
		for j, r := range search[start:end] {
			id, h := len(s.points), dynamics[j%3]
			kit.Assert(r.i("Id") == id && r.i("Held") == h && r.i("Round") == round, "joint order")
			if round < 0 {
				kit.Assert(r.i("Parent") == -1 && r["Feasible"] == "true" && r.i("Tried") == 0 && r.i("Passed") == 0 && r.i("Screened") == 0, "joint seed")
				r.compare(base.points[id], "Objective Peak Rise", 1e-10)
			} else {
				a := j / 3
				rank := 0
				if a >= 8 {
					rank = (a - 8) % 6
				}
				if round == 0 {
					rank = a % 10
				}
				kit.Assert(r.i("Parent") == eligible[h][rank], "joint parent")
				n, p, q := r.i("Tried"), r.i("Passed"), r.i("Screened")
				kit.Assert(n >= 1 && n <= 128 && p >= 0 && p <= n && q >= 0 && q <= min(4, p) && (p == 0) == (q == 0), "joint counts")
			}
			s.points = append(s.points, r)
			switch r["Feasible"] {
			case "true":
				kit.Assert((round < 0 || r.i("Screened") > 0) && r.f("Peak") >= 0 && feasible(r, s.point(0, h)) && r.f("Objective") >= 0 && r.f("Objective") < 100, "joint feasibility")
				eligible[h] = append(eligible[h], id)
			case "false":
				kit.Assert(r.f("Objective") == 0 && r.f("Peak") == 0 && r.f("Rise") == 0, "rejected search point")
			default:
				kit.Assert(false, "invalid feasibility flag")
			}
		}
		for _, h := range dynamics {
			slices.SortStableFunc(eligible[h], func(i, j int) int { return cmp.Compare(s.points[i].f("Objective"), s.points[j].f("Objective")) })
			id := eligible[h][0]
			winners[pair{round, h}] = id
			s.chosen[pair{2, h}] = id
		}
	}
	for p, id := range s.chosen {
		if p.k == 0 {
			continue
		}
		kit.Assert(abs(objective(data, 1, p.k, p.h)-s.points[id].f("Objective")) < 1e-7, "joint objective")
		s.points[id]["Train"] = str(data.train(p))
	}
	return s, winners
}

func joint(src string) files {
	data := ledger(src, "measure", contactFields)
	s, winners := jointSelection(src, data)
	f := contactReport(src, data, s, false)
	at427 := scores{}
	for _, r := range read(src, "curve", caseHeader+"Frame ErrorDB") {
		if r.i("Frame") == 9 {
			at427[caseStrike(r)] = r
		}
	}
	f["path"] = load(src, "path")
	measures := scores{}
	for _, r := range decode(f["path"], "Round Id Held Velocity "+contactFields+" At427DB") {
		n, h, v := r.i("Round"), r.i("Held"), r.i("Velocity")
		x := strike{n, h, v}
		kit.Assert(n >= -3 && n < 20 && dynamic(h) && dynamic(v) && measures[x] == nil, "joint path coverage")
		measures[x] = r
		r.values(contactFields + " At427DB")
		kit.Assert(r.f("Tail") >= 0 && r.f("Score") >= r.f("Upper") && r.f("Upper") >= 0 && r.f("AttackBoth") >= 0, "joint replay")
		if n < -1 {
			// Post-selection swaps use the final ID and no fit constraints.
			kit.Assert(r.i("Id") == s.chosen[pair{2, h}], "joint swap")
			continue
		}
		kit.Assert(r.i("Id") == winners[pair{n, h}], "joint path selection")
		b := data[strike{0, h, v}]
		kit.Assert(abs(r.f("Level")-b.f("Level")) <= 1+1e-8, "path level")
		if h != v {
			for _, k := range fields("Score AttackBoth Upper") {
				kit.Assert(r.f(k) <= b.f(k)+.00500001, "path spectral guard")
			}
		}
		if n == -1 || n == 19 {
			c := 1
			if n == 19 {
				c = 2
			}
			r.compare(data[strike{c, h, v}], contactFields, 1e-8)
			kit.Assert(abs(r.f("At427DB")-at427[strike{c, h, v}].f("ErrorDB")) < 1e-8, "path frame")
		}
	}
	kit.Assert(len(measures) == 23*9, "joint path coverage")
	t := newTable("Round Held Id TrainRMS HeldRMS At427DB Score")
	for n := -3; n < 20; n++ {
		for _, h := range dynamics {
			r := measures[strike{n, h, h}]
			train := objective(measures, 1, n, h)
			if n >= -1 {
				kit.Assert(abs(train-s.points[r.i("Id")].f("Objective")) < 1e-7, "path objective")
			}
			t.add(n, h, r.i("Id"), train, r.f("Tail"), r.f("At427DB"), r.f("Score"))
		}
	}
	f["progress"] = t.bytes()
	return f
}
