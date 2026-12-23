package calreport

import (
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const (
	tonesFits   = "Key Held Count Starts Left Fifth Median"
	tonesTones  = "Key Held Count Tone Cents Decay"
	tonesScores = "Source Count Key Held Stream Velocity Around Near"
	tonesRandom = "Key Held Count Draws Learned Least Median Beaten"
	tonesFades  = "Key Velocity Early Late"
	tonesGain   = .03
	tonesShare  = .95
	tonesMost   = 8
)

var tonesKeys = []int{88, 93, 98, 101} // the first one as a control

type tonesPoint struct {
	source                 string
	count, key, held, take int
}

func tones(src string) files {
	f := raw(src, "fits tones scores random fades")
	scores := map[tonesPoint]samples{}
	for _, r := range decode(f["scores"], tonesScores) {
		p := tonesPoint{r["Source"], r.i("Count"), r.i("Key"), r.i("Held"), r.i("Velocity")}
		kit.Assert(slices.Contains(tonesKeys, p.key) && slices.Contains(heightsSplits, p.held) && slices.Contains(dynamics, p.take), "tones strike")
		kit.Assert(len(scores[p]) == r.i("Stream") && r.f("Around") > 0 && (p.source == "views" || r.f("Near") > 0 && r.f("Near") <= r.f("Around")+1e-12), "tones score")
		scores[p] = append(scores[p], r.f("Around"))
	}
	// The omitted strike, or the mean of the heard ones.
	mean := func(source string, count, key, held int, heard bool) float64 {
		if !heard {
			return scores[tonesPoint{source, count, key, held, held}].mean()
		}
		var v samples
		for _, d := range dynamics {
			if d != held {
				v = append(v, scores[tonesPoint{source, count, key, held, d}].mean())
			}
		}
		return v.mean()
	}

	fits, set := decode(f["fits"], tonesFits), decode(f["tones"], tonesTones)
	kit.Assert(len(fits) == 8*tonesMost && len(set) == 8*tonesMost*(tonesMost+1)/2, "tones coverage")
	for i, r := range fits {
		n := i%tonesMost + 1
		kit.Assert(r.i("Key") == tonesKeys[i/16] && r.i("Held") == heightsSplits[i/tonesMost%2] && r.i("Count") == n && r.i("Starts") >= 96, "tones order")
		kit.Assert(r.f("Left") > 0 && r.f("Left") <= r.f("Fifth") && r.f("Fifth") <= r.f("Median") && r.f("Median") <= 1, "tones search")
		// Another tone can never fit worse. If it does, the search failed.
		kit.Assert(n == 1 || r.f("Left") < fits[i-1].f("Left"), "tones search")
		for j, p := range set[:n] {
			kit.Assert(p.i("Key") == r.i("Key") && p.i("Held") == r.i("Held") && p.i("Count") == n && p.i("Tone") == j, "tones order")
			kit.Assert(abs(p.f("Cents")) <= 20.2 && p.f("Decay") > .299 && p.f("Decay") < 60.01, "tones range")
			kit.Assert(j == 0 || p.f("Cents") >= set[j-1].f("Cents"), "tones order")
		}
		set = set[n:]
	}
	beaten := map[[3]int]float64{}
	for i, r := range read(src, "random", tonesRandom) {
		k, h, n := r.i("Key"), r.i("Held"), r.i("Count")
		kit.Assert(i < 16 && k == tonesKeys[i/4] && h == heightsSplits[i/2%2] && n == 3+3*(i%2), "tones random")
		kit.Assert(abs(r.f("Learned")-mean("own", n, k, h, false)) < 1e-9 && r.f("Least") <= r.f("Median") && r.i("Beaten") <= r.i("Draws"), "tones random")
		beaten[[3]int{k, h, n}] = r.f("Beaten") / r.f("Draws")
	}
	kit.Assert(len(beaten) == 16, "tones coverage")

	fades := decode(f["fades"], tonesFades)
	kit.Assert(len(fades) == 12, "tones fades")
	for i, r := range fades {
		kit.Assert(r.i("Key") == tonesKeys[i/3] && r.i("Velocity") == dynamics[i%3] && r.f("Early") > r.f("Late"), "tones fades")
	}

	result := newTable("Key Held Views Recording Strings Wide Copied3 Copied6 Own3 Own6 Heard3 Heard6 Beaten3 Beaten6")
	order := newTable("Key Held Count Left Heard Own Copied")
	verdict := newTable("Key Gain80 Gain127 Beaten80 Beaten127 Limit Passes")
	all := true
	for i, k := range tonesKeys {
		var gain, share samples
		for j, h := range heightsSplits {
			var wide any = ""
			if k != 88 {
				wide = mean("wide", 0, k, h, false)
			}
			result.add(k, h, mean("views", 0, k, h, false), mean("recording", 0, k, h, false), mean("strings", 0, k, h, false), wide,
				mean("copied", 3, k, h, false), mean("copied", 6, k, h, false), mean("own", 3, k, h, false), mean("own", 6, k, h, false),
				mean("own", 3, k, h, true), mean("own", 6, k, h, true), beaten[[3]int{k, h, 3}], beaten[[3]int{k, h, 6}])
			for n := 1; n <= tonesMost; n++ {
				order.add(k, h, n, fits[(2*i+j)*tonesMost+n-1].f("Left"), mean("own", n, k, h, true), mean("own", n, k, h, false), mean("copied", n, k, h, false))
			}
			gain = append(gain, mean("copied", 3, k, h, false)-mean("copied", 6, k, h, false))
			share = append(share, beaten[[3]int{k, h, 6}])
		}
		passes := gain.min() > 0 && gain.mean() > tonesGain && share.min() >= tonesShare
		all = all && (passes || k == 88)
		verdict.add(k, gain, share, tonesGain, flag(passes))
	}
	verdict.add("six tones", "", "", "", "", "", flag(all))
	f["result"], f["order"], f["verdict"] = result.bytes(), order.bytes(), verdict.bytes()
	return f
}
