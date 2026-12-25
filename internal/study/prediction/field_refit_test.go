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

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/radiation"
)

// Does the acoustic field predict better if it is refitted with equal wire
// heights and an even hammer face? The present field was fitted together
// with free heights. All of this was fixed before scoring.
//
// Every fit hears command 32 and one of 80 and 127, on all thirteen
// development keys from 60 up. It minimizes the mean distance. The present
// field of a split never heard the omitted dynamic of any key.
//
// Both arms continue the same even fits with the same rounds of strings and
// hammer and the same random numbers. The arm old keeps the present field.
// The arm new refits it before each round to the strings and hammers it has
// found so far. Field, strings and hammers of one split and stream belong
// together, so each stream gets a field of its own.
//
// The field has twelve supports along the bridges. Only the last four are
// refitted. The one before also carries key 57 and stays as it is, so no
// key below 60 changes.
//
// Use the new field if all of this holds. Otherwise keep the old one.
//
//  1. In every stream new has a lower mean distance than old on the omitted
//     strikes of all keys and splits, by more than the larger range between
//     streams.
//  2. Averaged over splits and streams, no key from 60 to 88 loses more than
//     boardLoss.
//  3. The same average of the attack error on the omitted strikes falls on
//     each of 93, 98 and 101.
//  4. New has no more fits that fail the level or velocity check than old.
//
// A trial on training strikes set the number of field steps. 192 as before
// stopped short, and 3072 gained nothing over 768.
const (
	boardLoss   = .01
	boardRounds = 3
	boardDraws  = 50 // changes of the strings per round and chain
	boardFirst  = 8  // the first support that is refitted
	boardSteps  = 768
)

var boardKeys = []int{60, 62, 64, 67, 70, 73, 76, 81, 84, 88, 93, 98, 101}
var boardArms = []string{"old", "new"}

// Eight keys already have fits with equal heights and an even face that hear
// pp and one louder strike and minimize the distance. Add the others with
// the search of the last study.
var boardNew = []int{60, 62, 93, 98, 101}

func boardBase(key, held, stream int) *refitRun {
	return &refitRun{Arm: "even", Goal: "distance", Key: key, Held: held, Stream: stream, heights: !slices.Contains(refitKeys, key)}
}

func TestFieldRefitBase(t *testing.T) {
	in, d := lawData(t)
	var runs []*refitRun
	for stream := range lawStreams {
		for _, held := range heightsSplits {
			for _, key := range boardNew {
				runs = append(runs, boardBase(key, held, stream))
			}
		}
	}
	refitPrepare(in, d, runs)
	refitSearch(t, in.dir, runs)
}

// boardFit is one split and stream. Nodes is the field of arm new in each
// round. Chains hold the three finalists per arm, round and key.
type boardFit struct {
	Held, Stream int
	Nodes        [][]float64
	Chains       map[string][][][]lawChain
	runs         []*refitRun
	old          []float64
	factors      map[int][]float64
}

func (b *boardFit) path(dir string) string {
	return filepath.Join(dir, fmt.Sprintf("board-%d-%d.json", b.Held, b.Stream))
}

func (b *boardFit) save(dir string) {
	path := b.path(dir)
	kit.Check(os.WriteFile(path+".tmp", kit.Must(json.Marshal(b)), 0600))
	kit.Check(os.Rename(path+".tmp", path))
}

func (b *boardFit) gains(nodes []float64, key int) []float64 {
	return combinedField{nodes, b.factors}.gains(key)
}

// boardLoad joins the base fits of a split and stream with any finished
// rounds.
func boardLoad(in lawInput, d multiInput, held, stream int) *boardFit {
	b := &boardFit{Held: held, Stream: stream, Chains: map[string][][][]lawChain{}}
	if raw, err := os.ReadFile(b.path(in.dir)); err == nil {
		kit.Check(json.Unmarshal(raw, b))
		kit.Assert(b.Held == held && b.Stream == stream, "board checkpoint")
	}
	for _, key := range boardKeys {
		b.runs = append(b.runs, boardBase(key, held, stream))
	}
	refitPrepare(in, d, b.runs)
	b.old = (combinedFit{Name: "combined", Held: held, Skip: -1}).load(in.dir)
	b.factors = combinedProjection(in.s.Bodies[0].Poles)
	for _, r := range b.runs {
		r.load(in.dir)
		i := keyIndices(in.s, r.Key)[slices.Index(grandGrid, held)]
		kit.Assert(slices.Equal(b.gains(b.old, r.Key), in.s.Bodies[i].Gains), "board field")
	}
	return b
}

// chains returns the finalists of an arm after some rounds. Round 0 is the
// base fit.
func (b *boardFit) chains(arm string, round, key int) []lawChain {
	if round == 0 {
		return b.runs[key].Stages[2]
	}
	return b.Chains[arm][round-1][key]
}

func (b *boardFit) winner(arm string, round, key int) *lawChain {
	c := b.chains(arm, round, key)
	return &c[omitBest(c)[0]]
}

// field returns the nodes of an arm in a round. Round 0 is the present field.
func (b *boardFit) field(arm string, round int) []float64 {
	if arm == "old" || round == 0 {
		return b.old
	}
	return b.Nodes[round-1]
}

// with returns the fit of one key with another field. Its targets stay.
func (b *boardFit) with(nodes []float64, key int) *refitRun {
	r := *b.runs[key]
	r.panel.banks = slices.Clone(r.panel.banks)
	r.panel.banks[r.index].Gains = b.gains(nodes, r.Key)
	return &r
}

// boardStrike solves one strike directly. Everything that is not refitted
// goes into the fixed part.
func (b *boardFit) strike(in lawInput, p jointPoint, q trainingPair) (radiation.Strike, []float64) {
	kit.Assert(q.velocity != b.Held, "board omitted strike")
	k := p.X.K
	i := keyIndices(in.s, k.Key)[slices.Index(grandGrid, b.Held)]
	panel, n := feltPanel(in.s, in.s.Keys[i], p.X)
	h, z, a := p.Loss.Impact(p.X.S, panel.keys, n, oldSpeed(k, q.velocity), launchG, letOff, panel.b.Modes, panel.shape, 120, panel.mass, false)
	kit.Assert(a.MaxResidual < 1e-10 && a.Work > 0 && a.FeltLoss >= 0 && a.FeltStored == 0 && slices.Min(h) >= 0, "board energy")
	bank := in.s.Bodies[i]
	bank.Impact.apply(k, q.velocity, h, z)
	shape := fieldShape(k.Key, "arc", 12)
	fixed, free := slices.Clone(shape), slices.Clone(shape[boardFirst:])
	clear(fixed[boardFirst:])
	part := kit.Sum(free)
	kit.Assert(part > 0, "board support")
	s := radiation.Strike{Base: k.Radiate(z), Mono: q.ref.mono, Power: q.ref.power}
	rest := radiation.FieldMix(fixed, b.old)
	for j, pole := range bank.Poles {
		y := pole.response(k, z, h)
		w := b.factors[k.Key][j]
		for m, v := range y {
			s.Base[m] += rest[j] * w * v
			y[m] = part * w * v
		}
		s.Modes = append(s.Modes, y)
	}
	return s, kit.Scaled(free, 1/part)
}

// refit fits the last supports to the training strikes of the winners.
func (b *boardFit) refit(in lawInput, round int) []float64 {
	var points []jointPoint
	var pairs []trainingPair
	var shapes [][]float64
	for i, r := range b.runs {
		p := b.winner("new", round, i).Keys[0]
		row := in.pairs[keyIndices(in.s, r.Key)[slices.Index(grandGrid, b.Held)]]
		kit.Assert(len(row) == 2 && p.X == omitPlain(p.X), "board training")
		for _, q := range row {
			points, pairs = append(points, p), append(pairs, q)
			free := fieldShape(r.Key, "arc", 12)[boardFirst:]
			shapes = append(shapes, kit.Scaled(free, 1/kit.Sum(free)))
		}
	}
	nodes := slices.Clone(b.field("new", round))
	size := len(nodes) / 12
	// The same penalty per gain and strike as in the present field.
	penalty := .00002 * 48 / float64(len(points)) * float64(12-boardFirst) / 12
	copy(nodes[boardFirst*size:], radiation.FitField(shapes, func(j int) radiation.Strike {
		s, shape := b.strike(in, points[j], pairs[j])
		kit.Assert(slices.Equal(shape, shapes[j]), "board shape")
		return s
	}, nodes[boardFirst*size:], 3, penalty, boardSteps))
	return nodes
}

func (r *refitRun) rescore(c lawChain) lawChain {
	c = c.clone()
	w := r.worker(c.Keys[0])
	defer w.close()
	x := c.Keys[0].X
	c.Pull = r.pulled(x)
	c.Cost[0], c.Violation[0] = r.target.score(w.bench, &w.meter, x, nil)
	c.Touch[0] = c.Violation[0] <= omitTol && refitSmooth(w.bench.refitSweep(x, false))
	return c
}

// Both arms draw from the same numbers.
func (b *boardFit) advance(arm string, round, key, chain int) lawChain {
	r := b.with(b.field(arm, round+1), key)
	rng := rand.New(rand.NewPCG(uint64(918273+1000*b.Stream+r.Key), uint64(b.Held+1000*(round+boardRounds*chain))))
	return r.resume(rng, boardDraws, r.rescore(b.chains(arm, round, key)[chain]))
}

// REFIT_SHARD=i/6 selects one split and stream. Finished rounds are kept.
func TestFieldRefitFit(t *testing.T) {
	in, d := lawData(t)
	shard, shards := 0, 1
	if v := os.Getenv("REFIT_SHARD"); v != "" {
		kit.Must(fmt.Sscanf(v, "%d/%d", &shard, &shards))
	}
	mean := func(b *boardFit, arm string, round int, nodes []float64) float64 {
		cost := make([]float64, len(b.runs))
		kit.Parallel(len(cost), runtime.GOMAXPROCS(0), func(i int) {
			c := b.with(nodes, i).rescore(*b.winner(arm, round, i))
			cost[i] = c.objective()
		})
		return kit.Mean(cost)
	}
	for job := shard; job < lawStreams*len(heightsSplits); job += shards {
		b := boardLoad(in, d, heightsSplits[job%2], job/2)
		for round := range boardRounds {
			if len(b.Nodes) == round {
				before := mean(b, "new", round, b.field("new", round))
				b.Nodes = append(b.Nodes, b.refit(in, round))
				t.Logf("%d %d round %d field: training %.5f -> %.5f", b.Held, b.Stream, round+1, before, mean(b, "new", round, b.Nodes[round]))
				b.save(in.dir)
			}
			for _, arm := range boardArms {
				if len(b.Chains[arm]) > round {
					continue
				}
				out := make([][]lawChain, len(b.runs))
				for i := range out {
					out[i] = make([]lawChain, refitFinal)
				}
				kit.Parallel(len(out)*refitFinal, runtime.GOMAXPROCS(0), func(j int) {
					out[j/refitFinal][j%refitFinal] = b.advance(arm, round, j/refitFinal, j%refitFinal)
				})
				b.Chains[arm] = append(b.Chains[arm], out)
				b.save(in.dir)
				var cost float64
				failed := 0
				for i := range b.runs {
					c := b.winner(arm, round+1, i)
					cost += c.objective() / float64(len(b.runs))
					failed += b2i(!omitPasses(c))
				}
				t.Logf("%d %d round %d %s: training %.5f, %d fail", b.Held, b.Stream, round+1, arm, cost, failed)
			}
		}
	}
}

// How much of the training error could any field remove? Give every key a
// field of its own, with strings and hammer of the last round of new. This
// explains the result and does not decide anything. It never reads an
// omitted strike.
func TestFieldRefitBound(t *testing.T) {
	in, d := lawData(t)
	var rows []string
	for _, held := range heightsSplits {
		b := boardLoad(in, d, held, 0)
		for i, r := range b.runs {
			p := b.winner("new", boardRounds, i).Keys[0]
			row := in.pairs[keyIndices(in.s, r.Key)[slices.Index(grandGrid, held)]]
			// The strikes scale each response by its weight on the fitted
			// supports, so begin at the gains of the shared field there.
			free := fieldShape(r.Key, "arc", 12)[boardFirst:]
			nodes := b.field("new", boardRounds)
			start := radiation.FieldMix(kit.Scaled(free, 1/kit.Sum(free)), nodes[boardFirst*len(nodes)/12:])
			strikes := make([]radiation.Strike, len(row))
			for j, q := range row {
				strikes[j], _ = b.strike(in, p, q)
			}
			m := newInverseMeter(p.X.K)
			measure := func(g []float64) (score, attack float64) {
				for j, q := range row {
					z := m.measure(bodyPrediction(strikes[j], g), q.ref)
					score, attack = score+z.Score/2, attack+z.Attack/2
				}
				return
			}
			score, attack := measure(start)
			c := b.with(nodes, i).rescore(*b.winner("new", boardRounds, i))
			kit.Assert(math.Abs(score-c.objective()) < 1e-6, "bound start")
			line := fmt.Sprintf("%d,%d,%.12g,%.12g", r.Key, held, score, attack)
			for _, limit := range []float64{3, 30} {
				g := radiation.Fit(strikes, start, limit, 0, 2*boardSteps)
				score, attack = measure(g)
				line += fmt.Sprintf(",%.12g,%.12g", score, attack)
			}
			m.fft.plan.Close()
			rows = append(rows, line+"\n")
			t.Log(line)
		}
	}
	feltWrite(in.dir, "bound", "Key,Held,Shared,SharedAttack,Own,OwnAttack,Wide,WideAttack", rows)
}

func TestFieldRefit(t *testing.T) {
	for key := 25; key < boardKeys[0]; key++ {
		// Between 57 and 60 lie two keys that are not in the development set.
		if s := fieldShape(key, "arc", 12); key <= 57 && kit.Peak(s[boardFirst:]) != 0 {
			t.Fatal("lower key", key)
		}
	}
	for _, key := range boardKeys {
		if s := fieldShape(key, "arc", 12); !(kit.Sum(s[boardFirst:]) > 0) || kit.Peak(s[:boardFirst-1]) != 0 {
			t.Fatal("shape", key, s)
		}
	}
	// The three groups of base fits have distinct files.
	seen := map[string]bool{}
	for _, key := range boardKeys {
		for _, held := range heightsSplits {
			p := boardBase(key, held, 1).path("")
			if seen[p] || boardBase(key, held, 1).heights == slices.Contains(refitKeys, key) {
				t.Fatal(p)
			}
			seen[p] = true
		}
	}
}
