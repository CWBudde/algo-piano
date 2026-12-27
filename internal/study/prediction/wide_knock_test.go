package main

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/globalfit"
	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/radiation"
)

// The knock of the model ends at 720 Hz, and the top keys share a low sound
// that is loudest above. Give the hammer resonances up to 2 kHz and predict a
// key that they have not heard.
//
// The strengths of the present knock vary over the keyboard and also serve
// the lower keys. So keep it, with strings, hammers and soundboard, and add
// one knock whose strengths are the same for every key from 60 to 101. The
// spacing is even, as for the resonances of a plate, and each frequency has
// both decays of the present knock.
//
//	wide    160 to 2000 Hz
//	narrow  160 to 720 Hz, with the same choice of numbers
//
// A fit hears two strikes each of 60 to 84 and of three of 88, 93, 98 and
// 101. The fourth is left out in turn. No level is set for any key or
// dynamic. Each arm chooses its number of frequencies and its penalty on
// heard strikes of the key that is left out, in stream 0. A theoretical
// density of .057 modes per Hz gives 106 between 160 and 2000 Hz.
//
// The new knock helps if all points hold on the omitted strikes, averaged
// over both splits and three streams.
//
//  1. Wide lowers the whole distance by at least wideGain on 98 and on 101,
//     each predicted by the fits that have not heard this key.
//  2. No other key from 60 to 101 gets worse by more than wideLoss.
//  3. Wide is closer than narrow on 98 and on 101.
//
// The scope top hears the three upper keys alone and serves only 88 to 101.
// It decides nothing. The rule was fixed before the first fit.
const (
	wideGain  = .03
	wideLoss  = .005
	wideSteps = 512
)

var (
	wideArms    = []string{"wide", "narrow"}
	wideCounts  = []int{32, 64, 106}
	widePenalty = []float64{2e-5, 2e-4, 2e-3}
	wideKeys    = append(slices.Clone(middleDirectionKeys), secondKeys...)
)

func widePoles(arm string, count int) (p []bridgePole) {
	top := map[string]float64{"wide": 2000, "narrow": 720}[arm]
	for i := range count {
		hz := 160 + (top-160)*(float64(i)+.5)/float64(count)
		p = append(p, bridgePole{hz, .37, true}, bridgePole{hz, 1.4, true})
	}
	return
}

// wideJob is one fit. Gains hold both decays of each frequency in turn.
type wideJob struct {
	Stage, Arm, Scope         string
	Held, Stream, Omit, Count int
	Penalty                   float64
	Gains                     []float64
	Heard                     float64 // on the key left out
}

func (j wideJob) path(dir string) string {
	return filepath.Join(dir, fmt.Sprintf("wide-%s-%s-%s-%d-%d-%d-%d-%g.json", j.Stage, j.Arm, j.Scope, j.Held, j.Stream, j.Omit, j.Count, j.Penalty))
}

// wideStrike is the present sound of one strike and the force of its hammer.
type wideStrike struct {
	k     calibration
	v     int
	base  []float64
	force []float64
	ref   view
}

func (s wideStrike) bank(p []bridgePole) radiation.Strike {
	kit.Assert(s.v != s.k.Held, "wide omitted strike")
	r := radiation.Strike{Base: s.base, Mono: s.ref.mono, Power: s.ref.power}
	for _, pole := range p {
		r.Modes = append(r.Modes, pole.response(s.k, nil, s.force))
	}
	return r
}

func (s wideStrike) render(p []bridgePole, g []float64) []float64 {
	y := slices.Clone(s.base)
	for i, a := range g {
		for n, x := range p[i].response(s.k, nil, s.force) {
			y[n] += a * x
		}
	}
	return y
}

func (s wideStrike) parts(y []float64) [6]float64 { return limitsParts(s.k, y, s.ref) }

// wideStrikes solves the strikes of all keys for one split and stream. The
// omitted ones are for wideVerify alone.
func wideStrikes(in lawInput, d multiInput, held, stream int, omitted bool) []wideStrike {
	split := slices.Index(heightsSplits, held)
	var fits []*secondFit
	for _, set := range []struct {
		keys []int
		arm  string
	}{{middleDirectionKeys, "one"}, {secondKeys, "two"}} {
		at := stream*len(heightsSplits) + split
		for _, f := range secondLoad(in, d, set.keys, []string{set.arm}, func(n int) bool { return n/len(set.keys) == at }) {
			if set.arm == "one" {
				f.arm = "old"
			}
			fits = append(fits, f)
		}
	}
	kit.Assert(len(fits) == len(wideKeys), "wide fits")
	out := make([]wideStrike, 3*len(fits))
	kit.Parallel(len(fits), min(len(fits), runtime.GOMAXPROCS(0)), func(n int) {
		f := fits[n]
		kit.Assert(f.run.Held == held && f.run.Stream == stream && f.run.Key == wideKeys[n], "wide order")
		c := f.start()
		if f.arm == "two" {
			state := limitsRead[secondState](f.path(in.dir))
			kit.Assert(state.Stage == len(secondStages), "wide stage")
			c = &state.Chains[omitBest(state.Chains)[0]]
			f.check(c)
		}
		strikes := f.strikes(in, d, c, omitted)
		copy(out[3*n:], strikes)
		var heard float64
		for _, s := range strikes {
			if s.base != nil && s.v != held {
				part := s.parts(s.base)
				heard += kit.Sum(part[:]) / 2
			}
		}
		kit.Assert(math.Abs(heard-c.objective()) < 1e-6, "wide objective")
	})
	return out
}

// strikes solves the three commands of a chain directly, without an added
// knock. An omitted one is left empty unless asked for.
func (f *secondFit) strikes(in lawInput, d multiInput, c *lawChain, omitted bool) []wideStrike {
	p, held := c.Keys[0], f.run.Held
	k := p.X.K
	i := keyIndices(in.s, k.Key)[slices.Index(grandGrid, held)]
	bank := in.s.Bodies[i]
	out := make([]wideStrike, len(grandGrid))
	for l, v := range grandGrid {
		if v == held && !omitted {
			continue
		}
		panel, m := feltPanel(in.s, in.s.Keys[i], p.X)
		h, z, a := p.Loss.Impact(p.X.S, panel.keys, m, oldSpeed(k, v), launchG, letOff, panel.b.Modes, panel.shape, 120, panel.mass, false)
		if f.arm == "two" {
			h, z, a = p.Second.Impact(p.Loss, p.X.S, panel.keys, m, oldSpeed(k, v), launchG, letOff, panel.b.Modes, panel.shape, 120, panel.mass)
		}
		kit.Assert(a.MaxResidual < 1e-10 && a.Work > 0 && a.FeltLoss >= 0 && a.FeltStored == 0 && slices.Min(h) >= 0, "wide energy")
		bank.Impact.apply(k, v, h, z)
		b := bridgeBody{Poles: bank.Poles, Gains: f.board.gains(f.board.old, k.Key)}
		t := d.Targets[k.Key][l]
		out[l] = wideStrike{k, v, b.mix(k, z, h), h, view{t.Mono, t.Power}}
	}
	return out
}

func (j *wideJob) fit(all []wideStrike) {
	p := widePoles(j.Arm, j.Count)
	var train []wideStrike
	for _, s := range all {
		if s.base == nil || s.v == j.Held || s.k.Key == j.Omit || j.Scope == "top" && !slices.Contains(secondKeys, s.k.Key) {
			continue
		}
		train = append(train, s)
	}
	shapes := make([][]float64, len(train))
	for i := range shapes {
		shapes[i] = []float64{1}
	}
	j.Gains = radiation.FitField(shapes, func(i int) radiation.Strike { return train[i].bank(p) }, make([]float64, len(p)), 3, j.Penalty, wideSteps)
	for _, s := range all {
		if s.base != nil && s.v != j.Held && s.k.Key == j.Omit {
			part := s.parts(s.render(p, j.Gains))
			j.Heard += kit.Sum(part[:]) / 2
		}
	}
}

// wideRun shares the jobs out by split and stream, so that each process
// solves its strikes once. WIDE_SHARD=i/n picks every nth group of an arm.
func wideRun(in lawInput, d multiInput, jobs []wideJob) {
	shard, shards := 0, 1
	if s := os.Getenv("WIDE_SHARD"); s != "" {
		kit.Must(fmt.Sscanf(s, "%d/%d", &shard, &shards))
	}
	groups := 0
	for stream := range lawStreams {
		for _, held := range heightsSplits {
			var all []wideStrike
			for _, arm := range wideArms {
				groups++
				if (groups-1)%shards != shard {
					continue
				}
				for _, j := range jobs {
					if j.Stream != stream || j.Held != held || j.Arm != arm {
						continue
					}
					path := j.path(in.dir)
					if _, err := os.Stat(path); err == nil {
						continue
					}
					if all == nil {
						all = wideStrikes(in, d, held, stream, false)
					}
					j.fit(all)
					fmt.Println(filepath.Base(path), j.Heard)
					kit.Check(os.WriteFile(path+".tmp", kit.Must(json.Marshal(j)), 0600))
					kit.Check(os.Rename(path+".tmp", path))
				}
			}
		}
	}
}

func wideChoices() (jobs []wideJob) {
	for _, arm := range wideArms {
		for _, held := range heightsSplits {
			for _, count := range wideCounts {
				for _, penalty := range widePenalty {
					for _, omit := range secondKeys {
						jobs = append(jobs, wideJob{Stage: "choose", Arm: arm, Scope: "all", Held: held, Omit: omit, Count: count, Penalty: penalty})
					}
				}
			}
		}
	}
	return
}

// wideBest returns the setting of each arm with the lowest mean distance on
// heard strikes of the keys left out.
func wideBest(dir string) map[string]wideJob {
	sum := map[wideKey]float64{}
	best := map[string]wideJob{}
	for _, j := range wideChoices() {
		sum[wideKey{j.Arm, j.Count, j.Penalty}] += limitsRead[wideJob](j.path(dir)).Heard
	}
	for _, j := range wideChoices() {
		b, ok := best[j.Arm]
		if !ok || sum[wideKey{j.Arm, j.Count, j.Penalty}] < sum[wideKey{b.Arm, b.Count, b.Penalty}] {
			best[j.Arm] = j
		}
	}
	return best
}

type wideKey struct {
	arm     string
	count   int
	penalty float64
}

func wideFits(dir string) (jobs []wideJob) {
	best := wideBest(dir)
	for _, arm := range wideArms {
		for _, scope := range []string{"all", "top"} {
			for stream := range lawStreams {
				for _, held := range heightsSplits {
					for _, omit := range secondKeys {
						jobs = append(jobs, wideJob{Stage: "fit", Arm: arm, Scope: scope, Held: held, Stream: stream, Omit: omit, Count: best[arm].Count, Penalty: best[arm].Penalty})
					}
				}
			}
		}
	}
	return
}

func TestWideKnockChoose(t *testing.T) {
	in, d := lawData(t)
	wideRun(in, d, wideChoices())
}

func TestWideKnockFit(t *testing.T) {
	in, d := lawData(t)
	wideRun(in, d, wideFits(in.dir))
}

// TestWideKnockVerify is the only step that reads an omitted strike.
func TestWideKnockVerify(t *testing.T) {
	in, d := lawData(t)
	var choose, scores []string
	for _, j := range wideChoices() {
		choose = append(choose, fmt.Sprintf("%s,%d,%d,%g,%d,%.12g\n", j.Arm, j.Held, j.Count, j.Penalty, j.Omit, limitsRead[wideJob](j.path(in.dir)).Heard))
	}
	jobs := wideFits(in.dir)
	for stream := range lawStreams {
		for _, held := range heightsSplits {
			all := wideStrikes(in, d, held, stream, true)
			var here []wideJob
			here = append(here, wideJob{Arm: "old", Scope: "all"})
			for _, j := range jobs {
				if j.Held == held && j.Stream == stream {
					here = append(here, limitsRead[wideJob](j.path(in.dir)))
				}
			}
			rows := make([]string, len(here))
			kit.Parallel(len(here), runtime.GOMAXPROCS(0), func(n int) {
				j := here[n]
				for _, s := range all {
					top := slices.Contains(secondKeys, s.k.Key)
					if top && j.Omit != 0 && s.k.Key != j.Omit || !top && j.Scope == "top" {
						continue // heard this key, or does not serve it
					}
					y := s.base
					if j.Omit != 0 {
						y = s.render(widePoles(j.Arm, j.Count), j.Gains)
					}
					part := s.parts(y)
					rows[n] += fmt.Sprintf("%s,%s,%d,%d,%d,%d,%d", j.Arm, j.Scope, s.k.Key, held, stream, j.Omit, s.v)
					for _, x := range part {
						rows[n] += fmt.Sprintf(",%.7g", x)
					}
					rows[n] += "\n"
				}
			})
			scores = append(scores, rows...)
		}
	}
	feltWrite(in.dir, "choose", "Arm,Held,Count,Penalty,Omit,Heard", choose)
	feltWrite(in.dir, "wide", "Arm,Scope,Key,Held,Stream,Omit,Velocity,EarlyBelow,EarlyAround,EarlyAbove,LateBelow,LateAround,LateAbove", scores)
}

// TestWideKnockLevel was added after the verdict. It scales the added knock on
// the top keys and lists its level in thirds of an octave, to tell a wrong
// level from a wrong pattern.
func TestWideKnockLevel(t *testing.T) {
	in, d := lawData(t)
	var levels, thirds []string
	for _, j := range wideFits(in.dir) {
		if j.Arm != "wide" || j.Scope != "all" {
			continue
		}
		j = limitsRead[wideJob](j.path(in.dir))
		all := slices.DeleteFunc(wideStrikes(in, d, j.Held, j.Stream, true), func(s wideStrike) bool { return s.k.Key != j.Omit })
		p := widePoles(j.Arm, j.Count)
		for _, s := range all {
			knock := kit.Sub(s.render(p, j.Gains), s.base)
			at := func(db float64) []float64 {
				y := slices.Clone(s.base)
				for i, a := range knock {
					y[i] += math.Pow(10, db/20) * a
				}
				return y
			}
			id := fmt.Sprintf("%d,%d,%d,%d", j.Omit, j.Held, j.Stream, s.v)
			for db := -12.; db <= 12; db += 3 {
				part := s.parts(at(db))
				levels = append(levels, fmt.Sprintf("%s,%g,%.7g,%.7g\n", id, db, kit.Sum(part[:]), part[3]))
			}
			spectra := func(y []float64) [][]float64 { return globalfit.FrameSpectra(kit.Scaled(y, 1/kit.RMS(y[:9600]))) }
			sounds := [][][]float64{s.ref.mono, spectra(s.base), spectra(at(0))}
			for band := 0; ; band++ {
				hz := 160 * math.Exp2(float64(band)/3)
				if hz*math.Cbrt(2) > s.k.Hz/math.Sqrt2 {
					break
				}
				row := fmt.Sprintf("%s,%d", id, band)
				for _, z := range sounds {
					var e float64
					for _, r := range z[2:7] {
						for i, a := range r {
							if h := float64(i) * 48000 / 4096; h >= hz && h < hz*math.Cbrt(2) {
								e += a * a / 5
							}
						}
					}
					row += fmt.Sprintf(",%.5g", kit.DB10(e))
				}
				thirds = append(thirds, row+"\n")
			}
		}
	}
	feltWrite(in.dir, "level", "Key,Held,Stream,Velocity,DB,Whole,Low", levels)
	feltWrite(in.dir, "thirds", "Key,Held,Stream,Velocity,Band,Recorded,Old,Wide", thirds)
}

// TestWideKnockAgreement was added after the verdict. It compares the added
// knock between fits that differ in one respect: the correlation of the
// strengths, and that of the level at each frequency around its smoothed
// course over 17 bins. Shuffled gives each frequency the strengths of another,
// as all fits have the same frequencies and may agree for that reason alone.
func TestWideKnockAgreement(t *testing.T) {
	dir := os.Getenv("FIELD_RUN")
	if dir == "" {
		t.Skip("set FIELD_RUN")
	}
	type knock struct {
		job              wideJob
		detail, shuffled []float64
	}
	rng := rand.New(rand.NewPCG(11, 12))
	var all []knock
	for _, j := range wideFits(dir) {
		if j.Arm == "wide" && j.Scope == "all" {
			j = limitsRead[wideJob](j.path(dir))
			p, mixed := widePoles(j.Arm, j.Count), make([]float64, len(j.Gains))
			for to, from := range rng.Perm(j.Count) {
				copy(mixed[2*to:2*to+2], j.Gains[2*from:])
			}
			all = append(all, knock{j, wideDetail(p, j.Gains), wideDetail(p, mixed)})
		}
	}
	var rows []string
	for i, a := range all {
		for _, b := range all[i+1:] {
			x, y := a.job, b.job
			if b2i(x.Held != y.Held)+b2i(x.Stream != y.Stream)+b2i(x.Omit != y.Omit) == 1 {
				rows = append(rows, fmt.Sprintf("%d,%d,%d,%d,%d,%d,%.7g,%.7g,%.7g\n", x.Held, x.Stream, x.Omit, y.Held, y.Stream, y.Omit, wideCorrelation(x.Gains, y.Gains, false), wideCorrelation(a.detail, b.detail, true), wideCorrelation(a.detail, b.shuffled, true)))
			}
		}
	}
	feltWrite(dir, "agreement", "Held,Stream,Omit,OtherHeld,OtherStream,OtherOmit,Strength,Detail,Shuffled", rows)
}

// wideDetail is the level in dB of the knock after a short click, from 160 to
// 2000 Hz, less its mean over 17 bins.
func wideDetail(p []bridgePole, g []float64) (out []float64) {
	click := make([]float64, frames)
	click[0] = 1
	s := wideStrike{base: make([]float64, frames), force: click}
	z := globalfit.FrameSpectra(s.render(p, g))
	level := func(i int) float64 {
		var e float64
		for _, r := range z[2:7] {
			e += r[i] * r[i]
		}
		return kit.DB10(e)
	}
	for i := 14; i <= 170; i++ {
		var smooth float64
		for j := i - 8; j <= i+8; j++ {
			smooth += level(j) / 17
		}
		out = append(out, level(i)-smooth)
	}
	return
}

func wideCorrelation(a, b []float64, centred bool) float64 {
	var ma, mb float64
	if centred {
		ma, mb = kit.Sum(a)/float64(len(a)), kit.Sum(b)/float64(len(b))
	}
	var ab, aa, bb float64
	for i := range a {
		x, y := a[i]-ma, b[i]-mb
		ab, aa, bb = ab+x*y, aa+x*x, bb+y*y
	}
	return ab / math.Sqrt(aa*bb)
}

// Three keys with different pulses and one knock above 720 Hz. The wide arm
// predicts a fourth that it has not heard, the narrow one cannot.
func TestWideKnock(t *testing.T) {
	rng := rand.New(rand.NewPCG(9, 10))
	truth := widePoles("wide", 12)
	gains := make([]float64, len(truth))
	for i := range gains {
		if truth[i].Hz > 800 {
			gains[i] = 2*rng.Float64() - 1
		}
	}
	var all []wideStrike
	for n, key := range secondKeys {
		force, base := make([]float64, frames), make([]float64, frames)
		for i := range 40 + 10*n {
			force[i] = 15 * math.Sin(math.Pi*float64(i)/float64(40+10*n))
		}
		k := calibration{Key: key, Held: 80, Hz: 261.6 * math.Exp2(float64(key-60)/12)}
		for i := range base {
			base[i] = .01 * math.Sin(2*math.Pi*k.Hz*float64(i)/48000)
		}
		s := wideStrike{k: k, v: 127, base: base, force: force}
		y := s.render(truth, gains)
		z := globalfit.FrameSpectra(kit.Scaled(y, 1/kit.RMS(y[:9600])))
		s.ref = view{z, z}
		all = append(all, s)
	}
	score := map[string]float64{}
	for _, arm := range wideArms {
		j := wideJob{Arm: arm, Scope: "all", Held: 80, Omit: 101, Count: 12}
		j.fit(all)
		score[arm] = j.Heard
	}
	part := all[3].parts(all[3].base)
	if old := kit.Sum(part[:]) / 2; score["wide"] > .1*old || score["narrow"] < .5*old {
		t.Fatal(old, score)
	}
	if p := widePoles("wide", 106); p[0].Hz < 160 || p[211].Hz > 2000 {
		t.Fatal(p[0], p[211])
	}
}
