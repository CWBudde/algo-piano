package summary

import (
	"bufio"
	"cmp"
	"encoding/csv"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

type spectra [][]float64

func frames(p *kit.Object, k string) spectra {
	x := p.Rows(k)
	require(len(x) == 22, k)
	for _, r := range x {
		require(len(r) == 1024, k)
	}
	return x
}

// Each JSON line contains spectra for one solver and one trial. Cache the
// two source views per note, retaining only scalar diagnostics for output.
func reduceStream(dir, path string, mechanisms bool) {
	var rows []*kit.Object
	var fields []string
	for _, run := range []struct {
		name, ref string
		keys      []int
	}{{"original", joint, keys}, {"fresh", "contact-fresh-joint", fresh}} {
		ref := readLog(archive(run.ref+".log.txt"), run.keys, control, joint)
		log := lines(filepath.Join(dir, run.name+".log"))
		require(len(log) == 4 && log[0] == lines(archive("contact-refit.log.txt"))[0], run.name)
		for v, b := range ref.boards {
			require(slices.Contains(log[1:], fmt.Sprint(v, " ", b)), run.name, v)
		}
		sources := map[take][2]spectra{}
		file := kit.Must(os.Open(filepath.Join(dir, run.name+".jsonl")))
		scan := bufio.NewScanner(file)
		scan.Buffer(nil, 8<<20)
		for scan.Scan() {
			p := kit.Decode(scan.Bytes()).(*kit.Object)
			id := trialID(p)
			require(slices.Contains(run.keys, id.k) && p.Get("Signal") == nil, id)
			if p.Get("Mono") != nil {
				insert(sources, id.take, [2]spectra{frames(p, "Mono"), frames(p, "Power")})
			}
			src, y := lookup(sources, id.take), frames(p, "Prediction")
			for _, k := range words("Signal Mono Power Prediction") {
				p.Delete(k)
			}
			reducePrediction(p, src, y, mechanisms)
			if id.stage == "joint" {
				expected := lookup(ref.scores, trial{id.prediction, joint})
				for i, k := range words("score mono power attack sustain") {
					require(math.Abs(p.Float(k)-expected[i]) < 5.01e-10, id, k)
				}
				require(math.Abs(p.Float("Train")-ref.fits[stageKey{id.take, joint}][8]) < 5.01e-11, id)
			}
			for _, k := range p.Keys() {
				if !slices.Contains(fields, k) {
					fields = append(fields, k)
				}
			}
			rows = append(rows, p)
		}
		kit.Check(scan.Err())
		kit.Check(file.Close())
	}
	checkTrials(rows, mechanisms)
	slices.SortFunc(rows, func(a, b *kit.Object) int {
		x, y := trialID(a), trialID(b)
		return cmp.Or(cmp.Compare(x.k, y.k), cmp.Compare(x.v, y.v), cmp.Compare(x.stage, y.stage), cmp.Compare(x.model, y.model))
	})
	f := kit.Must(os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0666))
	w := csv.NewWriter(f)
	kit.Check(w.Write(fields))
	for _, r := range rows {
		kit.Check(w.Write(kit.Map(fields, func(k string) string {
			if r.Has(k) {
				return r.Text(k)
			}
			return ""
		})))
	}
	w.Flush()
	kit.Check(w.Error())
	kit.Check(f.Close())
}

func reducePrediction(p *kit.Object, src [2]spectra, y spectra, extra bool) {
	var errs [2][]float64
	var pooled float64
	for i, x := range src {
		var total, loss float64
		for j, frame := range x {
			power, diff := kit.Energy(frame), kit.Energy(kit.Sub(frame, y[j]))
			total += power
			loss += diff
			errs[i] = append(errs[i], math.Sqrt(diff/max(1, power)))
		}
		pooled += math.Sqrt(loss/total) / 2
	}
	a, b := errs[0], errs[1]
	p.Set("mono", kit.Mean(a))
	p.Set("power", kit.Mean(b))
	p.Set("attack", kit.Mean(a[:2]))
	p.Set("sustain", kit.Mean(a[5:]))
	for _, win := range []struct {
		name   string
		lo, hi int
	}{{"score", 0, 22}, {"early", 0, 5}, {"middle", 5, 10}, {"late", 10, 22}, {"tail", 14, 22}} {
		p.Set(win.name, .5*(kit.Mean(a[win.lo:win.hi])+kit.Mean(b[win.lo:win.hi])))
	}
	p.Set("pooled", pooled)
	if p.Int("Key") < 81 {
		return
	}
	hz := p.Float("Hz")
	var low, band []int
	for j := range 1024 {
		f := float64(j) * 48000 / 4096
		if f < .8*hz {
			low = append(low, j)
		}
		if math.Abs(f-hz) <= 60 {
			band = append(band, j)
		}
	}
	// Normalize the first harmonic independently to remove the early
	// low-frequency transient while preserving decay and beating.
	var shape, beats [2][]float64
	var peak [2]float64
	x := src[1]
	residual := spectra{kit.Sub(x[0], y[0]), kit.Sub(x[1], y[1])}
	energy := func(z spectra) float64 { return kit.Energy(z[0]) + kit.Energy(z[1]) }
	attack := func(z spectra, indices []int) []float64 {
		return kit.Map(indices, func(j int) float64 { return z[0][j]*z[0][j] + z[1][j]*z[1][j] })
	}
	for i, z := range []spectra{x, y} {
		name := []string{"src", "pred"}[i]
		e := attack(z, low)
		peak[i] = float64(low[kit.ArgMax(e)]) * 48000 / 4096
		p.Set(name+"Low", kit.Sum(e)/energy(z))
		var h []float64
		for _, frame := range z[:10] {
			v := kit.Map(band, func(j int) float64 { return frame[j] })
			shape[i] = append(shape[i], v...)
			h = append(h, kit.Energy(v))
		}
		norm := kit.Sum(h[:2])
		p.Set(name+"H1", norm/energy(z))
		p.Set(name+"Rise", kit.DB10(h[7]/h[4]))
		p.Set(name+"Drop", kit.DB10(kit.Mean(h[5:])/kit.Mean(h[:2])))
		shape[i] = kit.Scaled(shape[i], 1/math.Sqrt(norm))
		beats[i] = kit.Map(h, func(v float64) float64 { return math.Sqrt(v / norm) })
	}
	relative := func(v [2][]float64) float64 { return kit.Norm(kit.Sub(v[0], v[1])) / kit.Norm(v[0]) }
	p.Set("bandError", relative(shape))
	errLow := kit.Sum(attack(residual, low))
	p.Set("lowResidual", errLow/energy(residual))
	p.Set("h1Residual", kit.Sum(attack(residual, band))/energy(residual))
	if extra {
		p.Set("attackPowerError", kit.Mean(b[:2]))
		p.Set("beatError", relative(beats))
		p.Set("srcPeakLow", peak[0])
		p.Set("predPeakLow", peak[1])
		p.Set("lowError", math.Sqrt(errLow/kit.Sum(attack(x, low))))
	}
}
