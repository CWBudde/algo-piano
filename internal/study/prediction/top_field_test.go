package main

import (
	"encoding/csv"
	"fmt"
	"math"
	"os"
	"runtime"
	"slices"
	"strconv"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/radiation"
)

// Is another fit of the acoustic field worth it, now that the top keys have
// better strings? The present field was fitted with strings that had hardly
// been searched there.
//
// A shared field can never fit the heard strikes of a key better than gains
// that serve this key alone. So keep the strings and hammers of arm two and
// give each key such gains, for the same resonances and with the same limit.
//
// Refit the shared field only if the mean distance on the heard strikes of
// 93, 98 and 101 falls by at least topGain, averaged over streams and
// splits. This was fixed before the first run. Nothing here reads an omitted
// strike.
//
// The rest explains the result and decides nothing: key 88, the existing
// strings, a limit ten times as wide, and gains fitted to one heard strike
// and scored on the other.
const (
	topGain  = .03
	topSteps = 1536
)

// topStrike solves a heard strike with unit gains.
func (f *secondFit) topStrike(in lawInput, p jointPoint, q trainingPair) radiation.Strike {
	kit.Assert(q.velocity != f.run.Held, "top omitted strike")
	k := p.X.K
	i := keyIndices(in.s, k.Key)[slices.Index(grandGrid, f.run.Held)]
	panel, n := feltPanel(in.s, in.s.Keys[i], p.X)
	h, z, a := p.Loss.Impact(p.X.S, panel.keys, n, oldSpeed(k, q.velocity), launchG, letOff, panel.b.Modes, panel.shape, 120, panel.mass, false)
	if f.arm == "two" {
		h, z, a = p.Second.Impact(p.Loss, p.X.S, panel.keys, n, oldSpeed(k, q.velocity), launchG, letOff, panel.b.Modes, panel.shape, 120, panel.mass)
	}
	kit.Assert(a.MaxResidual < 1e-10 && a.Work > 0 && a.FeltLoss >= 0 && a.FeltStored == 0 && slices.Min(h) >= 0, "top energy")
	bank := in.s.Bodies[i]
	bank.Impact.apply(k, q.velocity, h, z)
	s := radiation.Strike{Base: k.Radiate(z), Mono: q.ref.mono, Power: q.ref.power}
	for _, pole := range bank.Poles {
		s.Modes = append(s.Modes, pole.response(k, z, h))
	}
	return s
}

func TestTopFieldBound(t *testing.T) {
	in, d := lawData(t)
	var fits []*secondFit
	for _, f := range secondLoad(in, d, secondKeys, []string{"two"}, func(int) bool { return true }) {
		old := *f
		old.arm = "old"
		fits = append(fits, &old, f)
	}
	rows, change := make([]string, len(fits)), make([]float64, len(fits))
	kit.Parallel(len(fits), runtime.GOMAXPROCS(0), func(n int) {
		f := fits[n]
		c := f.start()
		if f.arm == "two" {
			state := limitsRead[secondState](f.path(in.dir))
			kit.Assert(state.Stage == len(secondStages), "top stage")
			c = &state.Chains[omitBest(state.Chains)[0]]
			f.check(c)
		}
		p := c.Keys[0]
		row := in.pairs[keyIndices(in.s, f.run.Key)[slices.Index(grandGrid, f.run.Held)]]
		kit.Assert(len(row) == 2, "top training")
		strikes := make([]radiation.Strike, len(row))
		for j, q := range row {
			strikes[j] = f.topStrike(in, p, q)
		}
		m := newInverseMeter(p.X.K)
		defer m.fft.plan.Close()
		score := func(j int, g []float64) float64 {
			return m.measure(bodyPrediction(strikes[j], g), row[j].ref).Score
		}
		both := func(g []float64) float64 { return (score(0, g) + score(1, g)) / 2 }
		start := f.board.gains(f.board.old, f.run.Key)
		shared := both(start)
		kit.Assert(math.Abs(shared-c.objective()) < 1e-6, "top start")
		own := both(radiation.Fit(strikes, start, 3, 0, topSteps))
		wide := both(radiation.Fit(strikes, start, 30, 0, topSteps))
		change[n] = own - shared
		line := fmt.Sprintf("%s,%d,%d,%d,%.12g,%.12g,%.12g", f.arm, f.run.Key, f.run.Held, f.run.Stream, shared, own, wide)
		for _, penalty := range limitsPenalty {
			var cross float64
			for j := range row {
				cross += score(j, radiation.Fit(strikes[1-j:2-j], start, 3, penalty, topSteps)) / 2
			}
			line += fmt.Sprintf(",%.12g", cross)
		}
		rows[n] = line + "\n"
	})
	feltWrite(in.dir, "bound", "Arm,Key,Held,Stream,Shared,Own,Wide,Cross0,Cross1,Cross2,Cross3", rows)
	for _, arm := range []string{"old", "two"} {
		var sum float64
		count := 0
		for n, f := range fits {
			if f.arm == arm && slices.Contains(limitsTop, f.run.Key) {
				sum, count = sum+change[n], count+1
			}
		}
		t.Logf("%s: heard distance of 93, 98 and 101 changes by %.5f, needed for a refit %.2f", arm, sum/float64(count), -topGain)
	}
}

// The gains start from the same fits that the string search archive lists.
func TestTopField(t *testing.T) {
	column := func(path, name string) map[string]float64 {
		f := kit.Must(os.Open(path))
		defer f.Close()
		data := kit.Must(csv.NewReader(f).ReadAll())
		at, out := slices.Index(data[0], name), map[string]float64{}
		for _, r := range data[1:] {
			out[fmt.Sprint(r[:4])] = kit.Must(strconv.ParseFloat(r[at], 64))
		}
		return out
	}
	want := column("string-search-study/settings.csv", "Objective")
	got := column("top-field-study/bound.csv", "Shared")
	if len(got) != 48 {
		t.Fatal(len(got))
	}
	for p, v := range got {
		if w, ok := want[p]; !ok || math.Abs(v-w) > 1e-6 {
			t.Fatal(p, v, w)
		}
	}
}
