package calreport

import (
	"cmp"
	"math"
	"math/rand/v2"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const (
	unevenDraws = 10000
	unevenBeats = .95
)

// ranks gives equal values their mean rank.
func (s samples) ranks() samples {
	order := make([]int, len(s))
	for i := range order {
		order[i] = i
	}
	slices.SortFunc(order, func(a, b int) int { return cmp.Compare(s[a], s[b]) })
	out := make(samples, len(s))
	for a := 0; a < len(s); {
		b := a
		for b < len(s) && s[order[b]] == s[order[a]] {
			b++
		}
		for _, i := range order[a:b] {
			out[i] = float64(a+b-1) / 2
		}
		a = b
	}
	return out
}

func correlation(a, b samples) float64 {
	var ab, aa, bb float64
	for i := range a {
		x, y := a[i]-a.mean(), b[i]-b.mean()
		ab, aa, bb = ab+x*y, aa+x*x, bb+y*y
	}
	return ab / math.Sqrt(aa*bb)
}

// uneven asks whether wire heights predict the glide of loudPitch.
func uneven(src string) files {
	f := raw(src, "uneven")
	plain := []int{43, 46, 50, 53, 57, 60, 62, 64, 67, 70, 73, 76, 81, 84, 88, 93, 98, 101}
	type at struct{ key, velocity, partial, level int }
	glide, limit := map[at]float64{}, 0
	for _, r := range decode(f["uneven"], "Key Velocity Partial Level GapLeft GapRight Glide") {
		id := at{r.i("Key"), r.i("Velocity"), r.i("Partial"), r.i("Level")}
		_, twice := glide[id]
		kit.Assert(!twice && slices.Contains(plain, id.key) && slices.Contains(heightsSplits, id.velocity) && id.partial >= 1 && id.partial <= 3 && (id.level == 0 || id.level == 1), "uneven fit")
		kit.Assert(math.Abs(r.f("GapLeft")) <= .00015 && math.Abs(r.f("GapRight")) <= .00015 && (id.level == 0) == (r.f("GapLeft") != 0 || r.f("GapRight") != 0), "uneven heights")
		glide[id] = r.f("Glide")
		if id.partial == 1 && id.level == 0 {
			limit += flag(max(math.Abs(r.f("GapLeft")), math.Abs(r.f("GapRight"))) == .00015)
		}
	}
	kit.Assert(len(glide) == 216, "uneven coverage")
	measured := map[at]float64{}
	for _, r := range decode(raw(root("loud-pitch-study"), "pitch-partials")["pitch-partials"], "Key Partial Side Middle Loud") {
		if r["Side"] == "both" && r.i("Partial") <= 3 {
			measured[at{r.i("Key"), 80, r.i("Partial"), 0}] = r.f("Middle")
			measured[at{r.i("Key"), 127, r.i("Partial"), 0}] = r.f("Loud")
		}
	}
	kit.Assert(len(measured) == 108, "uneven coverage")

	result, scores, verdict := newTable("Velocity Key Partial Recording Heights Level"), newTable("Velocity Wires Correlation Beaten Size RecordedSize"), newTable("Test Value Needed Passes")
	rng := rand.New(rand.NewPCG(28, 12))
	passed := 1
	for _, v := range heightsSplits {
		list := func(from map[at]float64, level int, order []int) (x samples) {
			for _, i := range order {
				for h := 1; h <= 3; h++ {
					x = append(x, from[at{plain[i], v, h, level}])
				}
			}
			return
		}
		order := make([]int, len(plain))
		for i := range order {
			order[i] = i
			for h := 1; h <= 3; h++ {
				id := at{plain[i], v, h, 0}
				result.add(v, plain[i], h, measured[id], glide[id], glide[at{plain[i], v, h, 1}])
			}
		}
		want := list(measured, 0, order).ranks()
		size := func(x samples) float64 {
			y := make(samples, len(x))
			for i := range x {
				y[i] = math.Abs(x[i])
			}
			return y.median()
		}
		var r, beaten [2]float64
		for level := range r {
			got := list(glide, level, order)
			r[level] = correlation(want, got.ranks())
			for range unevenDraws {
				rng.Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] })
				if correlation(want, list(glide, level, order).ranks()) < r[level] {
					beaten[level] += 1. / unevenDraws
				}
			}
			slices.Sort(order)
			scores.add(v, []string{"heights", "level"}[level], r[level], beaten[level], size(got), size(list(measured, 0, order)))
		}
		name := map[int]string{80: "mf", 127: "ff"}[v]
		verdict.add("random assignments beaten at "+name, beaten[0], unevenBeats, flag(beaten[0] > unevenBeats))
		verdict.add("lead over level wires at "+name, r[0]-r[1], 0, flag(r[0] > r[1]))
		passed *= flag(beaten[0] > unevenBeats && r[0] > r[1])
	}
	verdict.add("uneven contact predicts the change", "", "", passed)
	verdict.add("fits with a height at its limit", limit, "", "")
	f["result"], f["scores"], f["verdict"] = result.bytes(), scores.bytes(), verdict.bytes()
	return f
}
