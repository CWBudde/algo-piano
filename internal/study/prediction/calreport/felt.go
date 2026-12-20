package calreport

import (
	"bytes"
	"encoding/json"
	"maps"
	"math"
	"os"
	"path/filepath"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const replayHeader = "Arm Key Held Cost Peak Range Budget Scored"
const statsHeader = "MaxPitch MaxWide OverPitch OverWide DropsPitch DropsWide MedianRise MaxResidual"

var feltArms = fields("base geometry material joint long repeat depth final guard refine")

func feltReplay(src string) []byte {
	if exists(filepath.Join(src, "replay.csv")) {
		return load(src, "replay")
	}
	t := newTable(replayHeader)
	for _, arm := range feltArms {
		var records []struct {
			X             struct{ K struct{ Key, Held int } }
			Cost          float64
			Step          struct{ Peak, Range float64 }
			Tries, Scored int
		}
		kit.Check(json.Unmarshal(kit.Must(os.ReadFile(filepath.Join(src, "felt-"+arm+".json"))), &records))
		for _, x := range records {
			t.add(arm, x.X.K.Key, x.X.K.Held, x.Cost, x.Step.Peak, x.Step.Range, x.Tries, x.Scored)
		}
	}
	return t.bytes()
}

func (c curves) stats() []any {
	var peak [2]float64
	var over, drops [2]int
	var rises samples
	var residual float64
	for _, rs := range c {
		for j, k := range channels {
			v := rs.col(k)
			for i := 1; i < len(v); i++ {
				d := v[i] - v[i-1]
				peak[j] = max(peak[j], abs(d))
				over[j] += flag(abs(d) > 3)
				drops[j] += flag(d < -1)
			}
			if k == "Wide" {
				rises = append(rises, v[31]-v[0])
			}
		}
		residual = max(residual, rs.col("Residual").max())
	}
	return []any{peak[0], peak[1], over[0], over[1], drops[0], drops[1], rises.median(), residual}
}

func regulation(src, name string, ref curves, gap int, t *table) {
	series := map[probe]rows{}
	for _, r := range read(src, name, "Key Held Gap Velocity PitchBand Wide") {
		p, g := r.pair(), r.i("Gap")
		x := probe{p.k, p.h, g}
		div := 1 + 3*flag(g == 4)
		kit.Assert(valid(p) && g >= 0 && g < 9 && r.f("Velocity") == 1+float64(len(series[x]))/float64(div), "wrong regulation probe")
		series[x] = append(series[x], r)
	}
	for g := range 9 {
		for _, ch := range channels {
			var m maximum
			var rises samples
			div := 1 + 3*flag(g == 4)
			for _, p := range pairs {
				v := series[probe{p.k, p.h, g}].col(ch)
				kit.Assert(len(v) == 31*div+1, "wrong length")
				if ref != nil && g == gap {
					for i := range 32 {
						kit.Assert(abs(v[i*div]-ref[p][i].f(ch)) < 1e-6, "feedback mismatch")
					}
				}
				rises = append(rises, v[len(v)-1]-v[0])
				m.add(p, spans(v, div))
			}
			t.add(name, g, ch, m.peak, m.k, m.h, m.i, m.over, rises.median())
		}
	}
}

func felt(src string) files {
	f := raw(src, "stress regulation untuned retuned refined travel")
	f["replay"] = feltReplay(src)
	replay := map[string]map[pair]row{}
	for _, a := range feltArms {
		replay[a] = map[pair]row{}
	}
	for _, r := range decode(f["replay"], replayHeader) {
		a, p := r["Arm"], r.pair()
		kit.Assert(replay[a] != nil && valid(p) && p.k >= 73 && replay[a][p] == nil, "wrong replay")
		replay[a][p] = r
	}
	dir := root("launch-study")
	wide, _ := attacks(dir, "launch-wide", 32, true)
	upper, _ := attacks(dir, "launch-upper", 95, true)
	controls := newTable("Arm " + statsHeader)
	controls.add(append([]any{"wide"}, wide.stats()...)...)
	for _, name := range fields("height000 height010 height050 height125 linear100 linear250 linear500 round250 round500 relax080 relax248 rate100 loss050 loss030 loss010 loss100") {
		k := "launch-" + name
		f[k] = load(src, k)
		c, _ := attacks(src, k, 32, false)
		for p, rs := range c {
			for i, r := range rs {
				r.compare(wide[p][i], "Speed Input", math.SmallestNonzeroFloat64)
			}
		}
		controls.add(append([]any{name}, c.stats()...)...)
	}
	kit.Assert(bytes.Equal(f["launch-rate100"], f["launch-loss100"]), "loss replay")
	f["controls"] = controls.bytes()
	base := curves{}
	for p, rs := range wide {
		base[p] = slices.Concat(rs, upper[p])
	}
	original := feltScores(src, "base")
	for _, r := range read(dir, "launch-scores", "Trial Key Held "+metrics) {
		if r["Trial"] == "contact" {
			p := r.pair()
			r.compare(original[strike{p.k, p.h, p.h}], "Score", 1e-12)
		}
	}
	summary := newTable("Arm Train Held Soft Medium Loud Cents Decay ScoreResidual " + statsHeader)
	gaps := newTable("Run Gap Channel Span Key Held From Over3 MedianRise")
	for _, a := range feltArms {
		for _, prefix := range []string{"direct-", "score-"} {
			f[prefix+a] = load(src, prefix+a)
		}
		direct, _ := attacks(src, "direct-"+a, 127, false)
		c := maps.Clone(base)
		maps.Copy(c, direct)
		data := maps.Clone(original)
		if a != "base" {
			maps.Copy(data, feltScores(src, a))
		}
		for p, rs := range direct {
			r, b := replay[a][p], replay["base"][p]
			v := rs.col("Wide")
			peak := max(v.steps().max(), rs.col("PitchBand").steps().max())
			kit.Assert(abs(data.train(p)-r.f("Cost")) < 1e-7 &&
				abs(peak-r.f("Peak")) < 1e-6 &&
				abs(v[31]-v[0]-r.f("Range")) < 1e-6, "training or sweep drift")
			kit.Assert(r.f("Cost") <= b.f("Cost")+.01000001 && r.f("Range") >= b.f("Range")-3.000001, "budget exceeded")
			cols := "Speed Input"
			if a == "base" {
				cols += " PitchBand Wide"
			}
			for i, x := range rs {
				x.compare(base[p][i], cols, math.SmallestNonzeroFloat64)
			}
		}
		if a == "final" {
			regulation(src, "stress", c, 4, &gaps)
		}
		data.summary(&summary, a, true, c.stats()...)
	}
	for _, n := range fields("untuned retuned refined") {
		regulation(src, n, nil, 0, &gaps)
	}
	travel, _ := attacks(src, "travel", 32, false)
	regulation(src, "regulation", travel, 8, &gaps)
	f["summary"] = summary.bytes()
	f["gaps"] = gaps.bytes()
	return f
}
