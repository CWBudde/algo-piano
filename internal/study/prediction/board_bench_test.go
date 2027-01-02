package main

import (
	"encoding/gob"
	"encoding/json"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/globalfit"
	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/coupling"
	"github.com/cwbudde/algo-piano/internal/study/prediction/radiation"
)

// A bench for soundboards that all keys share. It takes the strings and
// hammers of finished fits to all three dynamics, fits many soundboards to
// them at once and scores each key with and without having heard it.
//
//	TestBoardBenchStrikes  solves the best chain of every fit once
//	TestBoardBench         compares soundboards by leaving out one key after another
//	TestBoardBenchStrings  lets strings and hammer of a key follow a soundboard
//
// FIELD_RUN holds the fits and BENCH_OUT the files of the bench. Both hold
// fitted parameters, which stay outside Git.

const benchSteps, benchLimit = 256, 3

// benchStrike is one key with its three dynamics: string forces, hammer
// forces and the spectra of the recording.
type benchStrike struct {
	Name        string
	Key, Held   int
	K           calibration
	Poles       []bridgePole
	Gains       []float64 // of the soundboard that the strings were fitted with
	Heard       float64   // distance at the end of that fit
	Z, H        [3][]float64
	Mono, Power [3][][]float64
}

// benchKeys are the plain keys with a fit to all three dynamics.
func benchKeys() []int {
	all := slices.Concat(outerLow, middleDirectionKeys, outerHigh[:1], freshKeys)
	slices.Sort(all)
	return all
}

func benchFit(in lawInput, d multiInput, key, held int) *threeFit {
	return benchWhole(in, d, key, held).threeFit
}

// benchWhole loads the fit of stream 0 to all three dynamics with the inputs
// of its key.
func benchWhole(in lawInput, d multiInput, key, held int) freshFit {
	return benchArm(in, d, key, held, "all")
}

// benchArm does so for one of outerArms, which are the first of threeArms.
func benchArm(in lawInput, d multiInput, key, held int, arm string) freshFit {
	side := slices.Index(heightsSplits, held)
	kit.Assert(side >= 0 && !campaignExclude(key), "bench key")
	// The fits lie in the order of split, key and arm.
	only := func(keys []int, arms int) func(int) bool {
		n := arms*(side*len(keys)+slices.Index(keys, key)) + slices.Index(outerArms, arm)
		return func(m int) bool { return m == n }
	}
	outer := slices.Concat(outerLow, outerHigh)
	f := freshFit{in: in, d: d}
	switch {
	case slices.Contains(freshKeys, key):
		mine := only(freshKeys, len(outerArms))
		f = freshLoad(in, d, func(m int) bool { return mine(m - 2*len(freshControl)) })[0]
	case slices.Contains(outer, key):
		f.threeFit = outerLoad(in, d, only(outer, len(outerArms)))[0]
	default:
		f.threeFit = threeLoad(in, d, only(middleDirectionKeys, len(threeArms)))[0]
	}
	kit.Assert(f.arm == arm && f.run.Key == key && f.run.Held == held && f.run.Stream == 0, "bench fit")
	return f
}

func benchChains(f *threeFit, dir string) []threeChain {
	s := limitsRead[threeState](f.path(dir))
	kit.Assert(s.Stage == len(f.stages()), "unfinished fit")
	var out []threeChain
	for _, i := range threeOrder(s.Chains) {
		out = append(out, s.Chains[i])
	}
	return out
}

// benchSolve repeats the strikes of a chain without the shortcuts of the
// search.
func benchSolve(f *threeFit, c *threeChain) benchStrike {
	p, run := c.Keys[0], f.run
	k, bank := p.X.K, run.panel.banks[run.index]
	s := benchStrike{Name: f.name, Key: k.Key, Held: run.Held, K: k, Poles: bank.Poles, Gains: bank.Gains, Heard: c.objective()}
	keys := slices.Clone(run.panel.keys)
	keys[run.index] = k
	for l, v := range grandGrid {
		h, z, a := p.Loss.Impact(p.X.S, keys, run.index, oldSpeed(k, v), launchG, letOff, run.panel.b.Modes, run.panel.shape, 120, run.panel.mass, false)
		kit.Assert(a.MaxResidual < 1e-10, "energy")
		bank.Impact.apply(k, v, h, z)
		s.Z[l], s.H[l], s.Mono[l], s.Power[l] = z, h, f.refs[l].mono, f.refs[l].power
	}
	return s
}

func benchSave[T any](path string, x T) {
	f := kit.Must(os.OpenFile(path+".tmp", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600))
	kit.Check(gob.NewEncoder(f).Encode(x))
	kit.Check(f.Close())
	kit.Check(os.Rename(path+".tmp", path))
}

func benchRead[T any](path string) (x T) {
	f := kit.Must(os.Open(path))
	defer func() { kit.Check(f.Close()) }()
	kit.Check(gob.NewDecoder(f).Decode(&x))
	return x
}

func benchPath(dir string, key, held int) string {
	return filepath.Join(dir, fmt.Sprintf("strike-%d-%d.gob", key, held))
}

func benchNumber(name string, otherwise int) int {
	if v := os.Getenv(name); v != "" {
		return kit.Must(strconv.Atoi(v))
	}
	return otherwise
}

func benchList[T any](name, otherwise string, read func(string) (T, error)) (out []T) {
	v := os.Getenv(name)
	if v == "" {
		v = otherwise
	}
	for _, x := range strings.Split(v, ",") {
		out = append(out, kit.Must(read(x)))
	}
	return out
}

func benchDecimal(s string) (float64, error) { return strconv.ParseFloat(s, 64) }

// TestBoardBenchStrikes prepares what is missing. BENCH_WORKERS keys at a time
// need about 1 GB each.
func TestBoardBenchStrikes(t *testing.T) {
	out := os.Getenv("BENCH_OUT")
	if out == "" {
		t.Skip("offline bench")
	}
	in, d := lawData(t)
	held := benchNumber("BENCH_HELD", 80)
	kit.Parallel(len(benchKeys()), benchNumber("BENCH_WORKERS", 2), func(i int) {
		path := benchPath(out, benchKeys()[i], held)
		if kit.Exists(path) {
			return
		}
		f := benchFit(in, d, benchKeys()[i], held)
		benchSave(path, benchSolve(f, &benchChains(f, in.dir)[0]))
	})
}

// factored scales each resonance by its known share at the key, as the gains
// of combinedField do, so that the fitted field stays smooth.
func (s *benchStrike) factored(l int, factor []float64) radiation.Strike {
	r := radiation.Strike{Base: s.K.Radiate(s.Z[l]), Mono: s.Mono[l], Power: s.Power[l]}
	for j, p := range s.Poles {
		r.Modes = append(r.Modes, kit.Scaled(p.response(s.K, s.Z[l], s.H[l]), factor[j]))
	}
	return r
}

// benchDesign is one way to share the soundboard between the keys.
type benchDesign struct {
	Nodes           int
	Penalty, Smooth float64
}

func (b benchDesign) String() string {
	return fmt.Sprintf("%d nodes, smooth %g, penalty %g", b.Nodes, b.Smooth, b.Penalty)
}

// fits leaves out nothing first and then each key once. The first start is no
// soundboard, the others are random.
func (b benchDesign) fits(keys []int, modes, start int) []radiation.BoardFit {
	var out []radiation.BoardFit
	initial := make([]float64, b.Nodes*modes)
	if start > 0 {
		rng := rand.New(rand.NewPCG(424243, uint64(start)))
		for j := range initial {
			initial[j] = kit.Clip(.5*rng.NormFloat64(), -benchLimit, benchLimit)
		}
	}
	for skip := -1; skip < len(keys); skip++ {
		f := radiation.BoardFit{Initial: initial, Penalty: b.Penalty, Smooth: b.Smooth, Split: b.Nodes/4 + 1}
		for i, key := range keys {
			x := fieldShape(key, "arc", b.Nodes)
			if i == skip {
				x = nil
			}
			f.Shapes = append(f.Shapes, x, x, x)
		}
		out = append(out, f)
	}
	return out
}

// benchRow is a key. In has heard it and Out has not.
type benchRow struct {
	Key               int
	Stored, None, Own float64
	In, Out           []float64
	OutGains          [][]float64 // as the strings hear them
}

// benchCompare scores all designs on the same strikes. No start has seen a
// key that the soundboard leaves out. The search can end in a poor optimum, so
// each soundboard keeps the start that suits the keys it hears best.
func benchCompare(strikes []benchStrike, factors map[int][]float64, designs []benchDesign, steps, starts int) (rows []benchRow, objective [][]float64) {
	modes := len(strikes[0].Poles)
	board := radiation.NewBoard(3*len(strikes), modes, func(i int) radiation.Strike {
		s := &strikes[i/3]
		return s.factored(i%3, factors[s.Key])
	})
	score := func(i int, gains []float64) float64 {
		return (board.Score(3*i, gains) + board.Score(3*i+1, gains) + board.Score(3*i+2, gains)) / 3
	}
	rows = make([]benchRow, len(strikes))
	var keys []int
	var own []radiation.BoardFit
	for i := range strikes {
		s := &strikes[i]
		keys = append(keys, s.Key)
		gains := slices.Clone(s.Gains)
		for j, w := range factors[s.Key] {
			gains[j] /= w
		}
		rows[i] = benchRow{Key: s.Key, Stored: score(i, gains), None: score(i, make([]float64, modes))}
		kit.Assert(math.Abs(rows[i].Stored-s.Heard) < 1e-4, "bench repeats %d: %v %v", s.Key, rows[i].Stored, s.Heard)
		f := radiation.BoardFit{Shapes: make([][]float64, 3*len(strikes)), Initial: gains}
		for l := range 3 {
			f.Shapes[3*i+l] = []float64{1}
		}
		own = append(own, f)
	}
	fitted, _ := board.Fit(own, benchLimit, steps)
	for i, g := range fitted {
		rows[i].Own = score(i, g)
	}
	for _, b := range designs {
		nodes, value := board.Fit(b.fits(keys, modes, 0), benchLimit, steps)
		each := []float64{kit.Mean(value)}
		for start := 1; start < starts; start++ {
			other, v := board.Fit(b.fits(keys, modes, start), benchLimit, steps)
			each = append(each, kit.Mean(v))
			for q := range other {
				if v[q] < value[q] {
					nodes[q], value[q] = other[q], v[q]
				}
			}
		}
		objective = append(objective, append(each, kit.Mean(value)))
		for i := range rows {
			r := &rows[i]
			shape := fieldShape(r.Key, "arc", b.Nodes)
			out := radiation.FieldMix(shape, nodes[i+1])
			r.In = append(r.In, score(i, radiation.FieldMix(shape, nodes[0])))
			r.Out = append(r.Out, score(i, out))
			for j, w := range factors[r.Key] {
				out[j] *= w
			}
			r.OutGains = append(r.OutGains, out)
		}
	}
	return rows, objective
}

func benchReport(rows []benchRow, designs []benchDesign, objective [][]float64) string {
	var b strings.Builder
	fmt.Fprintf(&b, "designs, with the mean objective of each start and of the chosen ones:\n")
	for n, x := range designs {
		fmt.Fprintf(&b, "%3d  %v: %.4f\n", n, x, objective[n])
	}
	fmt.Fprintf(&b, "\n%-9s %6s %6s %6s |", "keys", "stored", "none", "own")
	for n := range designs {
		fmt.Fprintf(&b, " %3d: in   out |", n)
	}
	line := func(name string, some []benchRow) {
		if len(some) == 0 {
			return
		}
		mean := func(f func(benchRow) float64) (sum float64) {
			for _, r := range some {
				sum += f(r) / float64(len(some))
			}
			return
		}
		fmt.Fprintf(&b, "\n%-9s %6.3f %6.3f %6.3f |", name, mean(func(r benchRow) float64 { return r.Stored }), mean(func(r benchRow) float64 { return r.None }), mean(func(r benchRow) float64 { return r.Own }))
		for n := range designs {
			fmt.Fprintf(&b, " %6.3f %6.3f |", mean(func(r benchRow) float64 { return r.In[n] }), mean(func(r benchRow) float64 { return r.Out[n] }))
		}
	}
	for _, r := range rows {
		line(strconv.Itoa(r.Key), []benchRow{r})
	}
	some := func(f func(key int) bool) (out []benchRow) {
		for _, r := range rows {
			if f(r.Key) {
				out = append(out, r)
			}
		}
		return
	}
	b.WriteString("\n")
	line("to 57", some(func(k int) bool { return k <= 57 }))
	line("58 to 75", some(func(k int) bool { return k > 57 && k < 76 }))
	line("from 76", some(func(k int) bool { return k > 75 }))
	line("known", some(func(k int) bool { return !slices.Contains(freshKeys, k) }))
	line("fresh", some(func(k int) bool { return slices.Contains(freshKeys, k) }))
	line("all", rows)
	b.WriteString("\n")
	return b.String()
}

// TestBoardBench compares the product of BENCH_NODES, BENCH_SMOOTH and
// BENCH_PENALTY on all keys or on BENCH_KEYS. Every strike needs about 40 MB.
func TestBoardBench(t *testing.T) {
	dir := os.Getenv("BENCH_OUT")
	if dir == "" {
		t.Skip("offline bench")
	}
	held := benchNumber("BENCH_HELD", 80)
	var strikes []benchStrike
	keys := benchKeys()
	if os.Getenv("BENCH_KEYS") != "" {
		keys = benchList("BENCH_KEYS", "", strconv.Atoi)
	}
	for _, key := range keys {
		strikes = append(strikes, benchRead[benchStrike](benchPath(dir, key, held)))
	}
	var designs []benchDesign
	for _, n := range benchList("BENCH_NODES", "12", strconv.Atoi) {
		for _, s := range benchList("BENCH_SMOOTH", "0", benchDecimal) {
			for _, p := range benchList("BENCH_PENALTY", "2e-5", benchDecimal) {
				designs = append(designs, benchDesign{n, p, s})
			}
		}
	}
	rows, objective := benchCompare(strikes, combinedProjection(strikes[0].Poles), designs, benchNumber("BENCH_STEPS", benchSteps), benchNumber("BENCH_STARTS", 3))
	t.Log("\n" + benchReport(rows, designs, objective))
	kit.Check(os.WriteFile(filepath.Join(dir, fmt.Sprintf("bench-%d.json", held)), kit.Must(json.Marshal(struct {
		Designs []benchDesign
		Rows    []benchRow
	}{designs, rows})), 0o600))
}

// benchBoard gives a fit other gains of the soundboard.
func benchBoard(f *threeFit, gains []float64) *threeFit {
	g, s := *f, *f.secondFit
	g.secondFit = &s
	p := &s.run.panel
	p.banks = slices.Clone(p.banks)
	bank := p.banks[s.run.index]
	kit.Assert(len(gains) == len(bank.Poles), "bench gains")
	bank.Gains = gains
	p.banks[s.run.index] = bank
	s.body = newSecondBody(*p, s.run.index, coupling.NewSupport(p.keys, s.run.index, p.b.Modes, p.shape, 120, p.mass))
	return &g
}

// benchFollow searches strings and hammer from the best chains of a fit.
func benchFollow(f *threeFit, chains []threeChain, rounds int) (before float64, best threeChain) {
	out := make([]threeChain, len(chains))
	start := make([]float64, len(chains))
	kit.Parallel(len(chains), runtime.GOMAXPROCS(0), func(i int) {
		c := chains[i].clone()
		w := f.worker(&c)
		w.score(&c, nil)
		c.Touch[0] = c.excess() <= omitTol && w.smooth(&c, nil)
		w.close()
		start[i] = c.objective()
		out[i] = f.climb(rand.New(rand.NewPCG(uint64(558101+f.run.Key), uint64(i))), rounds, c)
	})
	return start[0], out[threeOrder(out)[0]]
}

// TestBoardBenchStrings gives the keys in BENCH_KEYS the soundboard that
// design BENCH_DESIGN found without them and lets strings and hammer follow.
// The same search with the stored soundboard shows what more search alone
// brings. New strikes go to BENCH_NEXT for another round of TestBoardBench.
func TestBoardBenchStrings(t *testing.T) {
	dir := os.Getenv("BENCH_OUT")
	if dir == "" {
		t.Skip("offline bench")
	}
	in, d := lawData(t)
	held, design, rounds := benchNumber("BENCH_HELD", 80), benchNumber("BENCH_DESIGN", 0), benchNumber("BENCH_ROUNDS", 100)
	var found struct{ Rows []benchRow }
	kit.Check(json.Unmarshal(kit.Must(os.ReadFile(filepath.Join(dir, fmt.Sprintf("bench-%d.json", held)))), &found))
	for _, key := range benchList("BENCH_KEYS", "51", strconv.Atoi) {
		r := found.Rows[slices.IndexFunc(found.Rows, func(r benchRow) bool { return r.Key == key })]
		f := benchFit(in, d, key, held)
		chains := benchChains(f, in.dir)[:benchNumber("BENCH_CHAINS", 4)]
		same, more := benchFollow(f, chains, rounds)
		kit.Assert(math.Abs(same-chains[0].objective()) < 1e-6, "bench start")
		g := benchBoard(f, r.OutGains[design])
		first, best := benchFollow(g, chains, rounds)
		kit.Assert(math.Abs(first-r.Out[design]) < 1e-3, "bench soundboard %v %v", first, r.Out[design])
		t.Logf("%d stored %.4f, more search %.4f | left out %.4f, strings follow %.4f, passes %v", key, same, more.objective(), first, best.objective(), omitPasses(&best.lawChain))
		if next := os.Getenv("BENCH_NEXT"); next != "" {
			benchSave(benchPath(next, key, held), benchSolve(g, &best))
		}
	}
}

// The bench has to find a soundboard that was put in, also at keys that it
// does not hear, and to show a key that does not follow its neighbours.
func TestBoardBenchPlanted(t *testing.T) {
	poles := []bridgePole{{Hz: 300, T60: .01}, {Hz: 450, T60: .01}, {Hz: 700, T60: .01}, {Hz: 1100, T60: .01}, {Hz: 1700, T60: .01}}
	design := benchDesign{Nodes: 12}
	nodes := make([]float64, design.Nodes*len(poles))
	for j := range nodes {
		nodes[j] = 1.4 * math.Sin(float64(j)*1.7)
	}
	const odd = 66
	rng := rand.New(rand.NewPCG(5, 6))
	factors := map[int][]float64{}
	var strikes []benchStrike
	for key := 58; key <= 74; key += 2 {
		factors[key] = []float64{1, .5, .8, 1, 1}
		s := benchStrike{Key: key, Held: 80, K: calibration{Key: key, Held: 80, Hz: kit.PitchHz(key), Low: 55, High: 6000, Decay: 1}, Poles: poles}
		s.Gains = radiation.FieldMix(fieldShape(key, "arc", design.Nodes), nodes)
		for j, w := range factors[key] {
			if key == odd {
				s.Gains[j] = -2 * s.Gains[j]
			}
			s.Gains[j] *= w
		}
		for l := range 3 {
			z, h := make([]float64, 48000), make([]float64, 48000)
			for i := range z {
				x := float64(i) / 48000
				for n := 1; n <= 8; n++ {
					z[i] += math.Exp(-x*float64(2+n)) * math.Sin(2*math.Pi*s.K.Hz*float64(n)*x+float64(l*n))
				}
				if i < 400 {
					z[i] += 3 * rng.NormFloat64()
				}
			}
			s.Z[l], s.H[l] = z, h
			y := bridgeBody{Poles: poles, Gains: s.Gains}.mix(s.K, z, h)
			s.Mono[l] = globalfit.FrameSpectra(kit.Scaled(y, 1/kit.RMS(y[:9600])))
			s.Power[l] = s.Mono[l]
		}
		strikes = append(strikes, s)
	}
	clean := slices.DeleteFunc(slices.Clone(strikes), func(s benchStrike) bool { return s.Key == odd })
	rows, _ := benchCompare(clean, factors, []benchDesign{design}, 80, 3)
	for _, r := range rows {
		// Nothing but the last key settles the soundboard above it.
		if !(r.None > .1 && r.In[0] < .15*r.None && (r.Key == 74 || r.Out[0] < .15*r.None)) {
			t.Errorf("planted %+v", r)
		}
	}
	rows, _ = benchCompare(strikes, factors, []benchDesign{design}, 80, 1)
	i := slices.IndexFunc(rows, func(r benchRow) bool { return r.Key == odd })
	if r := rows[i]; !(r.Own < .01 && r.Out[0] > r.None) {
		t.Errorf("odd key %+v", r)
	}
}
