package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

type spacing struct{ Cents, Skew float64 }

func (w spacing) apply(x feltSetting) feltSetting {
	x.K.Cents, x.K.Skew = w.Cents, w.Skew
	return x
}

// Discard the common pitch, retaining only the two observed intervals.
func spacingFromHz(lo, mid, hi float64) spacing {
	left, right := 1200*math.Log2(mid/lo), 1200*math.Log2(hi/mid)
	return spacing{(left + right) / 2, (right - left) / 6}
}

func measuredSpacing(dir string, held int) spacing {
	f := kit.Must(os.Open(filepath.Join(dir, "source.csv")))
	defer func() { kit.Check(f.Close()) }()
	for _, r := range kit.Must(csv.NewReader(f).ReadAll())[1:] {
		if r[0] == strconv.Itoa(held) && r[1] == "mid" && r[2] == "1" && r[3] == "40" && r[4] == "980" {
			hz := func(j int) float64 { return kit.Must(strconv.ParseFloat(r[j], 64)) }
			w := spacingFromHz(hz(5), hz(6), hz(7))
			if !(w.Cents >= .1 && w.Cents <= 4 && math.Abs(w.Skew) <= .32*w.Cents) {
				panic("outside campaign bounds")
			}
			return w
		}
	}
	panic("missing measured spacing")
}

type spacingRow struct {
	Held, Round      int
	Width            spacing
	Cost, Peak, Rise float64
}

func spacingBest(rows []spacingRow, h, arm int) int {
	best := -1
	var rise float64
	for j, r := range rows {
		if r.Held != h {
			continue
		}
		if r.Round == -2 {
			rise = r.Rise
		}
		if arm == 0 && r.Round == -2 || arm == 1 && r.Round == -1 {
			return j
		}
		if arm == 2 && r.Peak <= 2.85 && math.Abs(r.Rise-rise) <= 1.5 && (best < 0 || r.Cost < rows[best].Cost) {
			best = j
		}
	}
	if best < 0 {
		panic("missing spacing result")
	}
	return best
}

func spacingGrid(rows []spacingRow, h, round int) []spacingRow {
	var out []spacingRow
	add := func(c, s float64) {
		if c >= .1 && c <= 4 && math.Abs(s) <= .32 {
			out = append(out, spacingRow{Held: h, Round: round, Width: spacing{c, c * s}})
		}
	}
	if round == 0 {
		for i := 1; i <= 40; i++ {
			for j := -8; j <= 8; j++ {
				add(float64(i)/10, float64(j)/25)
			}
		}
		return out
	}
	best := rows[spacingBest(rows, h, 2)].Width
	step := math.Pow(4, -float64(round))
	for i := -3; i <= 3; i++ {
		for j := -3; j <= 3; j++ {
			if i != 0 || j != 0 {
				add(best.Cents+.1*step*float64(i), best.Skew/best.Cents+.04*step*float64(j))
			}
		}
	}
	return out
}

func TestSpacingFit(t *testing.T) {
	dir, r, x, idx := unisonReference(t)
	_, d, _ := fieldInput(t)
	pairs := d.Data.training()
	checkIdentificationSplit(r.Keys, pairs)
	keys := map[int]int{}
	var rows []spacingRow
	for _, i := range idx {
		k := x[i].K
		keys[k.Held] = i
		rows = append(rows, spacingRow{Held: k.Held, Round: -2, Width: spacing{k.Cents, k.Skew}},
			spacingRow{Held: k.Held, Round: -1, Width: measuredSpacing(dir, k.Held)})
	}
	start := 0
	for round := 0; round <= 3; round++ {
		for _, h := range grandGrid {
			rows = append(rows, spacingGrid(rows, h, round)...)
		}
		kit.Parallel(len(rows)-start, runtime.GOMAXPROCS(0), func(j int) {
			a := &rows[start+j]
			i := keys[a.Held]
			z := a.Width.apply(x[i])
			p, n := feltPanel(r, r.Keys[i], z)
			b := p.prepare(n)
			defer b.close()
			a.Cost = b.train(z, pairs[i])
			step := b.combinedStep(z, 100)
			a.Peak, a.Rise = step.Peak, step.Range
			if !(a.Peak < 100 && a.Cost < 100) {
				panic("invalid strike")
			}
		})
		for _, h := range grandGrid {
			t.Log(round, h, rows[spacingBest(rows, h, 2)])
		}
		start = len(rows)
	}
	kit.Check(os.WriteFile(filepath.Join(dir, "spacing.json"), kit.Must(json.Marshal(rows)), 0600))
	lines := make([]string, len(rows))
	for j, r := range rows {
		k := x[keys[r.Held]].K
		lines[j] = fmt.Sprintf("%d,%d,%d,%g,%g,%g,%g,%g,%g\n", j, r.Held, r.Round, k.Hz, r.Width.Cents, r.Width.Skew, r.Cost, r.Peak, r.Rise)
	}
	feltWrite(dir, "selection", "Id,Held,Round,Center,Cents,Skew,Train,Peak,Rise", lines)
}

func readSpacing(dir string) []spacingRow {
	var rows []spacingRow
	kit.Check(json.Unmarshal(kit.Must(os.ReadFile(filepath.Join(dir, "spacing.json"))), &rows))
	return rows
}

func TestSpacingIntervals(t *testing.T) {
	w := spacingFromHz(1000*math.Exp2(-1.3/1200), 1000*math.Exp2(-.4/1200), 1000*math.Exp2(1.7/1200))
	if math.Abs(w.Cents-1.5) > 1e-10 || math.Abs(w.Skew-.2) > 1e-10 {
		t.Fatal(w)
	}
	rows := []spacingRow{{32, -2, w, .3, 2.8, 20}, {32, -1, w, .21, 2.9, 19}, {32, 0, w, .22, 2.8, 18}, {32, 0, w, .25, 2.8, 19}, {80, 0, w, .1, 2.6, 20}}
	for arm, id := range []int{0, 1, 3} {
		if spacingBest(rows, 32, arm) != id {
			t.Fatal(arm)
		}
	}
	if len(spacingGrid(nil, 32, 0)) != 680 {
		t.Fatal("incomplete grid")
	}
}

func TestSpacingVerify(t *testing.T) {
	dir, s, x, idx := unisonReference(t)
	rows := readSpacing(dir)
	var trials []c6Trial
	for arm := range 3 {
		for _, i := range idx {
			id := spacingBest(rows, x[i].K.Held, arm)
			r := rows[id]
			trials = append(trials, c6Trial{key: i, id: id, setting: r.Width.apply(x[i]), cost: r.Cost, checkCost: true})
		}
	}
	signals := verifyC6(t, dir, s, trials)
	var jobs []spacingProbe
	for j, tr := range trials {
		k := tr.setting.K
		jobs = append(jobs, spacingProbe{k.Held, 1, 40, 980, strconv.Itoa(j / 3), k.Hz, signals[j]})
	}
	spacingProbes(dir, "simulation", jobs)
}

func TestSpacingSensitivity(t *testing.T) {
	dir, s, x, idx := unisonReference(t)
	i := idx[0]
	if x[i].K.Held != 32 {
		t.Fatal("expected soft split")
	}
	var trials []c6Trial
	for j, r := range readSpacing(dir) {
		if r.Held == 32 {
			trials = append(trials, c6Trial{key: i, id: j, setting: r.Width.apply(x[i])})
		}
	}
	sensitivityC6(t, dir, s, trials)
}
