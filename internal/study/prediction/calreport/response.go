package calreport

import (
	"math"
	"math/big"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func responseBounds(src string) []byte {
	data := map[segment]row{}
	const cols = "Whole Tail Lower Support Push Pull Norm Replay"
	for _, r := range read(src, "errors", "Held Channel Region Input "+cols) {
		x := segment{r.i("Held"), r["Input"], r["Channel"], r["Region"]}
		kit.Assert(data[x] == nil && r.values(cols).min() >= 0 && r.f("Replay") < 1e-8, "response")
		kit.Assert(r.f("Norm") <= min(1, r.f("Push")+r.f("Pull"))+1e-9, "norm")
		if x.basis != "signed" {
			kit.Assert(r.f("Pull") == 0 && r.f("Push") <= 1+1e-9, "push budget")
		}
		if x.basis == "hammer" {
			kit.Assert(equal(r.f("Push"), 1), "reference impulse")
		} else {
			k := "Whole"
			if x.region == "tail" {
				k = "Tail"
			}
			kit.Assert(abs(r.f(k)-r.f("Lower")) < 1e-8 && r.f(k) <= 1+1e-8, "projection certificate")
		}
		data[x] = r
	}
	kit.Assert(len(data) == 54, "missing fits")
	_, prior := energies(root("c6-forecast-study"))
	t := newTable("Held Channel RecordedPct SimulatedPct PushPct SignedPct DoublePushLowerPct DoubleSignedLowerPct")
	for _, h := range dynamics {
		for _, ch := range outputs {
			for i, k := range fields("Whole Tail") {
				regions := fields("whole tail")
				last := math.Inf(1)
				for _, input := range fields("hammer push signed") {
					score := data[segment{h, input, ch, regions[i]}].f(k)
					kit.Assert(score <= last+1e-8 && score <= data[segment{h, input, ch, regions[1-i]}].f(k)+1e-8, "nested fits")
					last = score
				}
			}
			var pct, lower samples
			for _, input := range fields("push signed") {
				r := data[segment{h, input, ch, "tail"}]
				pct = append(pct, 100*square(r.f("Tail")))
				lower = append(lower, 100*square(max(0, r.f("Lower")-r.f("Support"))))
			}
			t.add(h, ch, prior[projection{h, "recording", ch}], prior[projection{h, "control", ch}], pct, lower)
		}
	}
	return t.bytes()
}

func response(src string) files {
	f := raw(src, "errors checks levels curve")
	f["bounds"] = responseBounds(src)
	ref, data := map[level]row{}, map[level]row{}
	for _, r := range read(root("c6-forecast-study"), "levels", forecastLevels) {
		if r["Basis"] == "recording" {
			x := levelKey(r)
			x.basis = ""
			ref[x] = r
		}
	}
	soft := softTrace()
	for _, r := range read(src, "levels", responseLevels) {
		x := levelKey(r)
		kit.Assert(data[x] == nil && equal(ref[x].f("RecordedDB"), r.f("RecordedDB")), "source")
		if x.h == 32 {
			kit.Assert(equal(r.f("HammerDB"), soft[x.j].f(viewField(x.view))), "hammer drift")
		}
		data[x] = r
	}
	kit.Assert(len(data) == len(ref), "missing frame")
	const fit = "RMSDB Score AttackDB PeakShare Sum Replay"
	curve := frames{}
	for _, r := range read(src, "curve", "Held Frame ErrorDB "+fit) {
		p := pair{r.i("Held"), r.i("Frame")}
		kit.Assert(curve[p] == nil &&
			r.f("Replay") >= 0 &&
			r.f("Replay") < 1e-8 &&
			equal(r.f("Sum"), 1) &&
			r.f("PeakShare") > 0 &&
			r.f("PeakShare") <= 1 &&
			r.f("Score") >= 0, "curve")
		curve[p] = r
	}
	kit.Assert(len(curve) == 51, "missing curve")
	t := newTable("Held View Input RMSDB At299DB At427DB At811DB MinimumDB Frame")
	for _, h := range dynamics {
		for _, view := range views {
			direct := 0.
			for i, k := range fields("hammer push signed level") {
				if k == "level" && view != "stereo" {
					continue
				}
				var v samples
				for j := 5; j < 22; j++ {
					if k == "level" {
						r := curve[pair{h, j}]
						r.compare(curve[pair{h, 5}], fit, math.SmallestNonzeroFloat64)
						v = append(v, r.f("ErrorDB"))
					} else {
						v = append(v, data[level{h, "", view, j}].f([]string{"HammerDB", "PushDB", "SignedDB"}[i]))
					}
				}
				rms := v.rms()
				if k == "hammer" {
					direct = rms
				}
				if k == "level" {
					kit.Assert(rms <= direct+1e-8 && equal(rms, curve[pair{h, 5}].f("RMSDB")), "level objective")
				}
				t.add(h, view, k, rms, v[1], v[4], v[13], v.min(), minimumFrame(v))
			}
		}
	}
	f["envelope"] = t.bytes()
	work := newTable("Held DurationMS HammerJ FitJ LimitJ Ratio AttackDB MatchScale StopScale MaxScale Score")
	const cols = "Keys Modes Samples Impulse Residual Direct Replay Input HammerWork FitWork WorkError StopImpulse Speed"
	seen := map[int]bool{}
	for _, r := range read(src, "checks", "Held "+cols) {
		h := r.i("Held")
		kit.Assert(!seen[h] &&
			dynamic(h) &&
			r.f("Keys") == 24 &&
			r.f("Modes") == 104 &&
			r.i("Samples") >= 1 &&
			r.i("Samples") <= 1152, "wrong panel")
		seen[h] = true
		kit.Assert(r.values(cols).min() >= 0 &&
			max(r.f("Residual"), r.f("WorkError")) < 1e-10 &&
			max(r.f("Replay"), r.f("Direct")) < 1e-8, "mechanical audit")
		v, impulse, e := r.f("Speed"), r.f("Impulse"), r.f("FitWork")
		kit.Assert(min(v, impulse, e, r.f("Input")) > 0, "invalid strike")
		mass := 2 * r.f("Input") / square(v)
		stop := mass * (v - 9.81*r.f("Samples")/48000)
		cost := square(impulse) / (2 * mass)
		cap := v*impulse - cost
		kit.Assert(r.f("HammerWork") > 0 &&
			r.f("HammerWork") <= cap &&
			equal(stop, r.f("StopImpulse")) &&
			stop > 0 &&
			stop < impulse, "hammer budget")
		attack := curve[pair{h, 5}].f("AttackDB")
		work.add(h, r.f("Samples")/48, r.f("HammerWork"), e, cap, e/cap, attack, power10(-attack/20), stop/impulse, v*impulse/(e+cost), curve[pair{h, 5}].f("Score"))
	}
	kit.Assert(len(seen) == 3, "missing strike")
	f["work"] = work.bytes()
	return f
}

// Round the dB conversion once so the serialized scale is reproducible
// even on platforms whose Pow implementations differ by a last bit.
func power10(x float64) float64 {
	ln10, _, err := big.ParseFloat("2.30258509299404568401799145468436420760110148862877", 10, 160, big.ToNearestEven)
	kit.Check(err)
	kit.Assert(abs(x) < 300, "invalid level")
	z := ln10.Mul(ln10, big.NewFloat(x/1024))
	result := big.NewFloat(1).SetPrec(160)
	for n := 48; n > 0; n-- {
		result.Mul(result, z)
		result.Quo(result, big.NewFloat(float64(n)))
		result.Add(result, big.NewFloat(1))
	}
	for range 10 {
		result.Mul(result, result)
	}
	v, _ := result.Float64()
	return v
}
