package calreport

import (
	"math"
	"math/bits"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const pulseMetrics = "SpreadMS Work DC H1 H2 IdealDB"

// The squared moduli are summed across wires. A nonnegative contact
// cannot exceed its DC magnitude at any frequency.
func excitationLevels(r row) samples {
	dc, a, b := r.f("DC"), r.f("H1"), r.f("H2")
	j2 := square(r.f("Impulse"))
	kit.Assert(r.i("Samples") > 0 && r.i("Samples") <= 1152 && r.f("Speed") > 0 && r.f("SpreadMS") > 0 && r.f("Work") > 0 && r.f("Impulse") > 0 && min(a, b) > 0 && max(a, b) <= dc && dc <= j2*(1+1e-10) && j2 <= 3*dc*(1+1e-10), "force spectrum")
	return samples{kit.DB10(a / dc), kit.DB10(b / dc), kit.DB10(b / a)}
}

func excitationSweep(raw []byte, prior string) (frames, table) {
	rs := decode(raw, "Held Id Velocity Speed Samples Peak Impulse Work SpreadMS DC H1 H2 IdealDB FirstDB LateDB")
	kit.Assert(len(rs) == 3*127, "velocity coverage")
	launch := read(prior, "launch", launchHeader)
	reference := read(prior, "balance", caseHeader+balanceFields)
	mech := ledger(prior, "mechanics", mechanicalFields)
	out := frames{}
	table := newTable("Held Velocity H1DB H2DB RatioDB FirstDB LateDB")
	for i, r := range rs {
		h, v := dynamics[i/127], 1+i%127
		z := pair{h, v}
		l := 9 + i/127*3
		kit.Assert(r.i("Held") == h && r.i("Velocity") == v && r.i("Id") == launch[2*l].i("Id"), "velocity order")
		if v > 1 {
			kit.Assert(r.f("Speed") > rs[i-1].f("Speed"), "launch order")
		}
		db := excitationLevels(r)
		kit.Assert(r.f("Peak") >= 48000*r.f("Impulse")/r.f("Samples"), "peak force")
		if j := slices.Index(dynamics, v); j >= 0 {
			r.compare(mech[strike{2, h, v}], "Samples Speed Work Impulse Peak", 1e-8)
			a, b := launch[2*(l+j)], launch[2*(l+j)+1]
			m := reference[l+j]
			kit.Assert(abs(r.f("H1")/a.f("ForcePower")-1) < 1e-8 && abs(r.f("H2")/b.f("ForcePower")-1) < 1e-8 && abs(r.f("IdealDB")-m.f("IdealDB")) < 1e-8, "frozen excitation")
			kit.Assert(abs(r.f("FirstDB")-m.f("FirstModelDB")) < 1e-8 && abs(r.f("LateDB")-m.f("OutputDB")) < 1e-8, "frozen sound")
		}
		out[z] = r
		table.add(h, v, db, r.f("FirstDB"), r.f("LateDB"))
	}
	return out, table
}

func excitationPulse(raw []byte, sweep frames) table {
	rs := decode(raw, "Held Velocity Partial Percent Early Late Cross Energy Residual Error")
	kit.Assert(len(rs) == 90, "pulse coverage")
	out := newTable("Held Velocity Partial Percent Cosine InterferenceDB")
	for i, r := range rs {
		h, v := dynamics[i/30], []int{32, 64, 65, 80, 127}[i/6%5]
		n, q := i/3%2+1, 40+10*(i%3)
		kit.Assert(r.i("Held") == h && r.i("Velocity") == v && r.i("Partial") == n && r.i("Percent") == q, "pulse order")
		a, b, c := r.f("Early"), r.f("Late"), r.f("Cross")
		p := sweep[pair{h, v}].f([]string{"H1", "H2"}[n-1])
		kit.Assert(min(a, b) > 0 && abs(c) <= 2*math.Sqrt(a*b)*(1+1e-10) && abs((a+b+c)/p-1) < 1e-7, "pulse closure")
		kit.Assert(r.f("Energy") > 0 && r.f("Residual") >= 0 && r.f("Residual") < 1e-10 && r.f("Error") >= 0 && r.f("Error") < 1e-8, "pulse replay")
		r.compare(rs[i-i%3], "Energy Residual Error", 1e-15)
		out.add(h, v, n, q, c/(2*math.Sqrt(a*b)), kit.DB10(p/(a+b)))
	}
	return out
}

// Weight each subset by the fraction of all possible orders in which
// exactly that subset precedes the factor. Include all interactions.
func excitationEffects(changes []samples) table {
	names := fields("Panel Mass Stiffness Surface Rate Gaps Face Speed")
	out := newTable("Factor Bit H1DB H2DB RatioDB First Last Minimum Maximum")
	total := make(samples, 3)
	for i, name := range names {
		bit := 1 << i
		var marginal samples
		avg := make(samples, 3)
		for m, a := range changes {
			if m&bit != 0 {
				continue
			}
			weight := 1. / (8 * [8]float64{1, 7, 21, 35, 35, 21, 7, 1}[bits.OnesCount(uint(m))])
			b := changes[m|bit]
			for j := range avg {
				avg[j] += weight * (b[j] - a[j])
			}
			marginal = append(marginal, b[2]-a[2])
		}
		for j, x := range avg {
			total[j] += x
		}
		out.add(name, bit, avg, marginal[0], marginal[len(marginal)-1], marginal.min(), marginal.max())
	}
	for j, v := range total {
		kit.Assert(abs(changes[255][j]-changes[0][j]-v) < 1e-10, "excitation attribution")
	}
	return out
}

func excitationProbes(f files, sweep frames) {
	rs := decode(f["probes"], "Mask Velocity Speed Samples "+pulseMetrics+" Impulse")
	kit.Assert(len(rs) == 512, "probe coverage")
	out := newTable("Mask H1DB H2DB RatioDB IdealDB")
	changes := make([]samples, 256)
	for m := range changes {
		a, b := rs[2*m], rs[2*m+1]
		for j, r := range []row{a, b} {
			h, v := []int{127, 80}[m>>7], []int{80, 127}[j]
			kit.Assert(r.i("Mask") == m && r.i("Velocity") == v, "probe order")
			s := sweep[pair{h, v}]
			r.compare(s, "Speed", 1e-12)
			if m == 0 || m == 255 {
				r.compare(s, "Samples Impulse "+pulseMetrics, 1e-15)
			}
		}
		d := samples(kit.Sub(excitationLevels(b), excitationLevels(a)))
		ideal := b.f("IdealDB") - a.f("IdealDB")
		kit.Assert(abs(ideal-d[2]) < .01, "patch projection")
		changes[m] = d
		out.add(m, d, ideal)
	}
	f["contrast"] = out.bytes()
	f["effects"] = excitationEffects(changes).bytes()
}

func excitationStudy(src string) files {
	f := raw(src, "sweep pulse probes")
	prior := root("c6-dual-study")
	sweep, levels := excitationSweep(f["sweep"], prior)
	f["levels"] = levels.bytes()
	f["cancellation"] = excitationPulse(f["pulse"], sweep).bytes()
	excitationProbes(f, sweep)
	// Retrospective check of the proposed training-only H1 constraint.
	data := ledger(prior, "measure", contactFields)
	guard := newTable("Held PreviousTail NewTail Pass")
	for _, h := range dynamics {
		old, next := objective(data, 1, 1, h), objective(data, 1, 2, h)
		guard.add(h, old, next, next <= old)
	}
	f["fundamental"] = guard.bytes()
	return f
}
