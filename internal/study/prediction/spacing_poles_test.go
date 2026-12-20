package main

import (
	"fmt"
	"math"
	"os"
	"runtime"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/globalfit"
	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/coupling"
)

// These are poles in the radiated sound. Only a simulation has known
// isolated wire frequencies to compare with these observations.
type spacingProbe struct {
	held, partial, start, end int
	channel                   string
	hz                        float64
	signals                   [][]float64
}

func (q spacingProbe) run() string {
	var bands [][]complex128
	for _, y := range q.signals {
		bands = append(bands, baseband(y, q.hz)[(q.start-40)/5:(q.end-40)/5+1])
	}
	p, err := sharedPoles(bands)
	return fmt.Sprintf("%d,%s,%d,%d,%d,%g,%g,%g,%g,%g,%g,%g\n", q.held, q.channel, q.partial, q.start, q.end,
		q.hz+p[0].offset, q.hz+p[1].offset, q.hz+p[2].offset, p[0].loss, p[1].loss, p[2].loss, err)
}

func spacingProbes(dir, name string, jobs []spacingProbe) {
	rows := make([]string, len(jobs))
	kit.Parallel(len(jobs), runtime.GOMAXPROCS(0), func(j int) { rows[j] = jobs[j].run() })
	feltWrite(dir, name, "Held,Source,Partial,StartMS,EndMS,Hz1,Hz2,Hz3,Loss1,Loss2,Loss3,Relative", rows)
}

func c6Recordings(t *testing.T) (mid, left, right [3][]float64) {
	t.Helper()
	_, d, _ := fieldInput(t)
	folder := os.Getenv("IOWA_DIR")
	if folder == "" {
		t.Skip("requires original Iowa C6 recordings")
	}
	for l := range grandGrid {
		raw, y, start := iowaStrike(iowaPath(folder, "", 84, l), 84, l)
		if max(0, globalfit.Onset(y[:start+poleCut])-4)*96 != start {
			t.Fatal("C6 alignment requires future data", l)
		}
		mid[l] = y[start : start+frames]
		for i := range frames {
			left[l] = append(left[l], raw[2*(start+i)])
			right[l] = append(right[l], raw[2*(start+i)+1])
		}
		ref := d.Data.Targets[84][l]
		if !slices.EqualFunc(decaySpectra(mid[l]), ref.Mono, slices.Equal[[]float64]) ||
			!slices.EqualFunc(stereoPower(left[l], right[l]), ref.Power, slices.Equal[[]float64]) {
			t.Fatal("wrong C6 source", l)
		}
	}
	return
}

func TestSpacingSource(t *testing.T) {
	dir, _, x, idx := unisonReference(t)
	mid, left, right := c6Recordings(t)
	var jobs []spacingProbe
	for _, i := range idx {
		k := x[i].K
		var a, b, c [][]float64
		for l, v := range grandGrid {
			if v != k.Held {
				a, b, c = append(a, mid[l]), append(b, left[l]), append(c, right[l])
				jobs = append(jobs, spacingProbe{k.Held, 1, 40, 980, fmt.Sprint(v), k.Hz, [][]float64{mid[l]}})
			}
		}
		jobs = append(jobs, spacingProbe{k.Held, 1, 40, 980, "mid", k.Hz, a},
			spacingProbe{k.Held, 1, 40, 980, "left", k.Hz, b},
			spacingProbe{k.Held, 1, 40, 980, "right", k.Hz, c},
			spacingProbe{k.Held, 1, 100, 980, "mid", k.Hz, a},
			spacingProbe{k.Held, 1, 40, 800, "mid", k.Hz, a})
		for h := 1; h <= 3; h++ {
			hz := k.Hz * float64(h) * math.Sqrt((1+k.B*float64(h*h))/(1+k.B))
			jobs = append(jobs, spacingProbe{k.Held, h, 40, 980, "stereo", hz, append(b, c...)})
		}
		wires := coupling.Wires(k, nil)
		t.Log(k.Held, wires[0].Partials[0], wires[1].Partials[0], wires[2].Partials[0])
	}
	spacingProbes(dir, "source", jobs)
}
