package calreport

import "github.com/cwbudde/algo-piano/internal/study/kit"

const partialHeader = caseHeader + "Partial "
const partialFields = "ForceDB IdealDB ReleaseDB IntrinsicDB SlopeDB EndpointDB LoadDB ConversionDB InterferenceDB RadiationDB ActionDB NormalizeDB OutputDB ReferenceDB ErrorDB"
const launchHeader = partialHeader + "Id Samples Work Residual ForcePower Ideal Release Level Hz"
const bandHeader = partialHeader + "Frame Energy Intrinsic Slope Endpoint Load Separate Bridge Radiated Output Reference CommonError AlignedBound"
const balanceFields = "FirstModelDB FirstSourceDB " + partialFields + " PooledModelDB PooledSourceDB"

// Keep the powers in bands.csv. The following ratios telescope from
// release energy to attack-normalized band level. SlopeDB is a subset
// of IntrinsicDB. ForceDB and IdealDB are checks on the launch.
func partialTerms(a, r row) samples {
	db := kit.DB10
	e, sum, bridge, rad, y, ref := r.f("Energy"), r.f("Separate"), r.f("Bridge"), r.f("Radiated"), r.f("Output"), r.f("Reference")
	release, level := a.f("Release"), a.f("Level")
	intrinsic, slope, endpoint, load := r.f("Intrinsic"), r.f("Slope"), r.f("Endpoint"), r.f("Load")
	kit.Assert(min(e, sum, bridge, rad, y, ref) > 0 && bridge <= 3*sum*(1+1e-10) && y <= r.f("AlignedBound")*(1+1e-10), "wire power bound")
	kit.Assert(intrinsic <= slope+1e-10 && slope <= 0 && abs(db(e/release)-intrinsic-endpoint-load) < 1e-8, "partial work")
	err := db(y/ref) - level
	kit.Assert(abs(err-r.f("CommonError")) < .02, "partial masks")
	return samples{
		db(a.f("ForcePower")), db(a.f("Ideal")), db(release),
		intrinsic, slope, endpoint, load, db(sum / e), db(bridge / sum),
		db(rad / bridge), db(y / rad), -level, db(y) - level, db(ref), err,
	}
}

func partialChannels(channels rows) []byte {
	out := newTable("Velocity LeftDB RightDB StereoDB")
	for l, v := range dynamics {
		var left, right, stereo samples
		for j := 5; j < 22; j++ {
			i := 44*l + 2*j
			a, b := channels[i], channels[i+1]
			left = append(left, kit.DB10(b.f("Left")/a.f("Left")))
			right = append(right, kit.DB10(b.f("Right")/a.f("Right")))
			stereo = append(stereo, kit.DB10((b.f("Left")+b.f("Right"))/(a.f("Left")+a.f("Right"))))
		}
		out.add(v, left.mean(), right.mean(), stereo.mean())
	}
	return out.bytes()
}

func partial(src string) files {
	f := raw(src, "launch bands channels")
	prior := root("c6-joint-study")
	// This bound describes the previous fits. A coupled release is
	// not required to match the rigid, lossless estimate in general.
	for _, a := range decode(f["launch"], launchHeader) {
		kit.Assert(abs(kit.DB10(a.f("Ideal")/a.f("Release"))) < .2, "partial release")
	}
	partialTables(f, prior, load(prior, "summary"))
	return f
}

func partialTables(f files, prior string, selected []byte) {
	data := ledger(prior, "measure", contactFields)
	mech := ledger(prior, "mechanics", mechanicalFields)
	curves := inverseCurves(prior, data)
	ids := map[pair]int{}
	for _, r := range decode(selected, "Case Held Id TailDB At427DB MinDB Frame LevelChangeDB AttackBoth Upper Score") {
		ids[pair{r.i("Case"), r.i("Held")}] = r.i("Id")
	}
	start := decode(f["launch"], launchHeader)
	bands := decode(f["bands"], bandHeader)
	channels := decode(f["channels"], "Velocity Frame Partial Left Right")
	kit.Assert(len(start) == 36 && len(bands) == 36*22 && len(channels) == 3*44, "partial coverage")
	summary := newTable(partialHeader + partialFields + " RMSDB BoundMeanDB BoundMaxDB Below")
	balance := newTable(caseHeader + balanceFields)
	var previous, first samples
	var output, reference float64
	for i, a := range start {
		x := strike{1 + i/18, dynamics[i/6%3], dynamics[i/2%3]}
		n := 1 + i%2
		kit.Assert(caseStrike(a) == x && a.i("Partial") == n && a.i("Id") == ids[pair{x.k, x.h}], "partial selection")
		a.compare(data[x], "Level", 1e-8)
		a.compare(mech[x], "Samples Work", 1e-11)
		kit.Assert(a.f("Residual") >= 0 && a.f("Residual") < 1e-14 && a.f("ForcePower") > 0 && a.f("Release") > 0 && a.f("Ideal") > 0 && abs(a.f("Hz")-1050*float64(n)) < 30, "partial release")
		rs := bands[i*22 : (i+1)*22]
		var bounds samples
		cols := make([]samples, len(fields(partialFields)))
		below := 0
		for j, r := range rs {
			kit.Assert(caseStrike(r) == x && r.i("Partial") == n && r.i("Frame") == j, "partial order")
			terms := partialTerms(a, r)
			if n == 1 {
				kit.Assert(abs(terms[len(terms)-1]-curves[x][j]) < 1e-8, "fundamental replay")
			}
			if x.h == 127 {
				c := channels[(i/2%3)*44+2*j+n-1]
				left, right := c.f("Left"), c.f("Right")
				kit.Assert(c.i("Velocity") == x.v && c.i("Frame") == j && c.i("Partial") == n && min(left, right) > 0 && equal((left+right)/2, r.f("Reference")), "stereo power")
			}
			if j < 5 {
				continue
			}
			for k, v := range terms {
				cols[k] = append(cols[k], v)
			}
			bound := kit.DB10(r.f("AlignedBound")/r.f("Reference")) - a.f("Level")
			bounds = append(bounds, bound)
			below += flag(bound < 0)
		}
		avg := make(samples, len(cols))
		for j, c := range cols {
			avg[j] = c.mean()
		}
		summary.add(x.k, x.h, x.v, n, avg, cols[len(cols)-1].rms(), bounds.mean(), bounds.max(), below)
		y, ref := rs[5:].col("Output").sum(), rs[5:].col("Reference").sum()
		if n == 1 {
			previous, first = avg, partialTerms(a, rs[0])
			output, reference = y, ref
			continue
		}
		a.compare(start[i-1], "Samples Work Level Residual", 1e-12)
		diff := kit.Sub(avg, previous)
		attack := kit.Sub(partialTerms(a, rs[0]), first)
		balance.add(x.k, x.h, x.v, attack[len(attack)-3], attack[len(attack)-2], samples(diff), kit.DB10(y/output), kit.DB10(ref/reference))
	}
	f["summary"], f["balance"] = summary.bytes(), balance.bytes()
	f["source"] = partialChannels(channels)
}
