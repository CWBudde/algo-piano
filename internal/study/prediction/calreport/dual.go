package calreport

import (
	"cmp"
	"math"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Reconstruct each training population, starting with the previous
// joint winner. Case 0 remains the original control for every guard.
func dualSelection(src string, data scores) (selection, table) {
	prior := root("c6-joint-study")
	ref := ledger(prior, "measure", contactFields)
	base, _ := jointSelection(prior, ref)
	s := selection{slices.Clone(base.points[:3]), map[pair]int{}, 3}
	for x, r := range data {
		switch x.k {
		case 0:
			r.compare(ref[x], contactFields, 1e-8)
			s.chosen[pair{0, x.h}] = base.chosen[pair{0, x.h}]
		case 1:
			r.compare(ref[strike{2, x.h, x.v}], contactFields, 1e-8)
		}
	}
	search := read(src, "search", "Id Held Round Parent Tried Passed Screened Feasible Objective Peak Rise SlopeChange")
	kit.Assert(len(search) == 3+16*18, "dual coverage")
	progress := newTable("Round Held Id TrainRMS SlopeChange")
	eligible := map[int][]int{}
	for round := -1; round < 16; round++ {
		lo, hi := max(0, 3+18*round), 3+18*(round+1)
		for j, r := range search[lo:hi] {
			id, h := len(s.points), dynamics[j%3]
			kit.Assert(r.i("Id") == id && r.i("Held") == h && r.i("Round") == round && abs(r.f("SlopeChange")) <= 2, "dual order")
			n, p, q := r.i("Tried"), r.i("Passed"), r.i("Screened")
			if round < 0 {
				kit.Assert(r.i("Parent") == -1 && n == 0 && p == 0 && q == 0 && r["Feasible"] == "true" && r.f("SlopeChange") == 0, "dual seed")
				r.compare(base.point(2, h), "Peak Rise", 1e-10)
				s.chosen[pair{1, h}] = id
			} else {
				// Do not admit a point as a parent until its batch completes.
				rank := min(max(0, j/3-3), len(eligible[h])-1)
				kit.Assert(r.i("Parent") == eligible[h][rank], "dual parent")
				kit.Assert(n >= 1 && n <= 96 && p >= 0 && p <= n && q >= 0 && q <= min(4, p) && (p == 0) == (q == 0), "dual counts")
			}
			s.points = append(s.points, r)
			switch r["Feasible"] {
			case "true":
				kit.Assert((round < 0 || q > 0) && r.f("Peak") >= 0 && feasible(r, s.point(0, h)) && r.f("Objective") >= 0 && r.f("Objective") < 100, "dual feasibility")
			case "false":
				kit.Assert(r.f("Objective") == 0 && r.f("Peak") == 0 && r.f("Rise") == 0, "dual rejection")
			default:
				kit.Assert(false, "invalid feasibility flag")
			}
		}
		for _, r := range search[lo:hi] {
			if r["Feasible"] == "true" {
				h := r.i("Held")
				eligible[h] = append(eligible[h], r.i("Id"))
			}
		}
		for _, h := range dynamics {
			slices.SortStableFunc(eligible[h], func(i, j int) int { return cmp.Compare(s.points[i].f("Objective"), s.points[j].f("Objective")) })
			id := eligible[h][0]
			s.chosen[pair{2, h}] = id
			progress.add(round, h, id, s.points[id].f("Objective"), s.points[id].f("SlopeChange"))
		}
	}
	for p, id := range s.chosen {
		if p.k != 0 {
			s.points[id]["Train"] = str(data.train(p))
		}
	}
	return s, progress
}

// Check the old observations against the previous study and recompute
// the two-partial RMS from the independently integrated direct strikes.
func dual(src string) files {
	data := ledger(src, "measure", contactFields)
	s, progress := dualSelection(src, data)
	f := contactReport(src, data, s, false)
	f["progress"] = progress.bytes()
	ref := root("c6-partial-study")
	traces := raw(src, "launch bands")
	traces["channels"] = load(ref, "channels")
	partialTables(traces, src, f["summary"])
	for _, name := range fields("launch bands balance") {
		f[name] = traces[name]
	}
	f["partials"] = traces["summary"]
	// Form the medium-to-loud change on each single, frozen piano.
	// Never compare the medium and loud holdouts across different fits.
	contrast := newTable("Case Held " + balanceFields)
	ratios := decode(f["balance"], caseHeader+balanceFields)
	for i := 0; i < len(ratios); i += 3 {
		m, l := ratios[i+1], ratios[i+2]
		contrast.add(l.i("Case"), l.i("Held"), samples(kit.Sub(l.values(balanceFields), m.values(balanceFields))))
	}
	f["contrast"] = contrast.bytes()
	prior := read(ref, "bands", bandHeader)
	start := decode(f["launch"], launchHeader)
	// Same mass, strike patch and partial number. Ideal/ForcePower
	// changes only through the weighted cos² midpoint factor. At
	// most 4*(1+.32) cents either side of the nominal frequency puts
	// all contributing wires within 11 cents of the old centre wire.
	seed := read(ref, "launch", launchHeader)
	for i, a := range start {
		b := seed[18+i%18]
		omega := math.Pi * b.f("Hz") / 48000
		span := math.Exp2(11. / 1200)
		bound := kit.DB20(math.Cos(omega/span) / math.Cos(omega*span))
		ratio := a.f("Ideal") / a.f("ForcePower")
		kit.Assert(abs(kit.DB10(ratio*b.f("ForcePower")/b.f("Ideal"))) <= bound+1e-10, "fixed strike geometry")
	}
	type observation struct{ first, second samples }
	errors := map[strike]*observation{}
	for j, r := range decode(f["bands"], bandHeader) {
		x := caseStrike(r)
		b := prior[18*22+j%(18*22)]
		r.compare(b, "Reference", 1e-8)
		if x.k == 1 {
			r.compare(b, "Energy Intrinsic Slope Endpoint Load Separate Bridge Radiated Output CommonError AlignedBound", 1e-8)
		}
		if errors[x] == nil {
			errors[x] = &observation{}
		}
		e := kit.DB10(r.f("Output")/r.f("Reference")) - start[j/22].f("Level")
		o := errors[x]
		if r.i("Partial") == 1 {
			o.first = append(o.first, e)
		} else {
			o.second = append(o.second, e)
		}
	}
	result := newTable("Case Held Id TrainRMS HeldRMS H1Late H2Late H2Mean H2First Score SlopeChange")
	for _, c := range []int{1, 2} {
		for _, h := range dynamics {
			var train, held samples
			for _, v := range dynamics {
				o := errors[strike{c, h, v}]
				if v == h {
					held = append(held, o.first...)
					held = append(held, o.second...)
				} else {
					train = append(train, o.first...)
					train = append(train, o.second...)
				}
			}
			r := s.point(c, h)
			kit.Assert(len(train) == 88 && len(held) == 44 && abs(train.rms()-r.f("Objective")) < 1e-7, "dual objective")
			x := strike{c, h, h}
			o := errors[x]
			result.add(c, h, r.i("Id"), train.rms(), held.rms(), o.first[5:].rms(), o.second[5:].rms(), o.second[5:].mean(), o.second[0], data[x].f("Score"), r.f("SlopeChange"))
		}
	}
	f["result"] = result.bytes()
	return f
}
