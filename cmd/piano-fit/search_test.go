package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/cwbudde/qmc"
)

// searchTestDefs is a small, well-conditioned box: three linear knobs, so a
// normalized position maps to knob values and back without rounding.
func searchTestDefs() []knobDef {
	return []knobDef{
		{Name: "a", Min: 0.0, Max: 1.0},
		{Name: "b", Min: -2.0, Max: 2.0},
		{Name: "c", Min: 10.0, Max: 20.0},
	}
}

// searchTestConfig builds a render-free optimization: the synthetic quadratic
// objective from polish_test.go stands in for the real evaluator, so a whole
// search costs microseconds instead of the ~70 ms per evaluation a real render
// costs. That substitution is the reason cfg.evaluator exists.
func searchTestConfig(t *testing.T, defs []knobDef, target []float64) *optimizationConfig {
	t.Helper()
	dir := t.TempDir()
	outputPreset := filepath.Join(dir, "fitted.json")
	// Pre-create it: runOptimization writes an initial preset only when the
	// output does not exist yet, and the synthetic evaluator produces no
	// piano.Params for it to write.
	if err := os.WriteFile(outputPreset, []byte("{}\n"), 0o600); err != nil {
		t.Fatalf("seed output preset: %v", err)
	}

	vals := make([]float64, len(defs))
	for i := range defs {
		vals[i] = defs[i].Min
	}

	return &optimizationConfig{
		targets:          []noteTarget{{note: 60, referencePath: "synthetic", weight: 1.0}},
		aggregate:        aggregateMean,
		defs:             defs,
		initCandidate:    candidate{Vals: vals},
		baseVelocity:     100,
		baseReleaseAfter: 0.2,
		sampleRate:       8000,
		finalSampleRate:  8000,
		seed:             1,
		timeBudget:       60,
		maxEvals:         200,
		mayflyVariant:    "desma",
		mayflyPop:        10,
		mayflyRoundEvals: 240,
		workers:          1,
		topK:             5,
		refineTopK:       1,
		groups:           map[string]bool{"piano": true},
		workDir:          dir,
		outputPreset:     outputPreset,
		evaluator:        quadraticEvaluator(defs, target, nil),
	}
}

// TestSearchOptionsZeroValueIsTodaysBehaviour is the invariant that protects
// every tracked report: a run that sets none of the audit flags must configure
// the optimizer exactly as it was configured before those flags existed.
func TestSearchOptionsZeroValueIsTodaysBehaviour(t *testing.T) {
	var zero searchOptions

	if got := zero.effectiveMode(); got != searchMayfly {
		t.Fatalf("effectiveMode() = %q, want %q", got, searchMayfly)
	}

	want, err := newMayflyConfig("desma", 10, 5, 12)
	if err != nil {
		t.Fatalf("newMayflyConfig: %v", err)
	}
	got, err := newMayflyConfig("desma", 10, 5, 12)
	if err != nil {
		t.Fatalf("newMayflyConfig: %v", err)
	}
	applySearchOptions(got, zero, 10)
	if n := roundIterations(zero, 240, got); n != 4 {
		t.Fatalf("want 4 complete iterations, got %d", n)
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatal("zero-valued searchOptions modified the mayfly config")
	}
	if opts := warmStartOptions(zero, candidate{Vals: []float64{0.5}}, searchTestDefs()[:1]); opts != nil {
		t.Fatalf("zero-valued searchOptions produced %d run options, want none", len(opts))
	}
}

func TestSearchOptionsOverrides(t *testing.T) {
	opts := searchOptions{
		iters:      40,
		ncRatio:    1.0,
		danceDamp:  0.99,
		flDamp:     0.95,
		gDamp:      0.98,
		stagnation: 7,
	}

	cfg, err := newMayflyConfig("desma", 10, 5, 12)
	if err != nil {
		t.Fatalf("newMayflyConfig: %v", err)
	}
	if n := roundIterations(opts, 240, cfg); n != 40 {
		t.Fatalf("override returned %d", n)
	}
	if cfg.NC != 20 {
		t.Fatalf("precondition: NC = %d, want the hardcoded 2*pop = 20", cfg.NC)
	}
	applySearchOptions(cfg, opts, 10)

	if cfg.NC != 10 {
		t.Fatalf("NC = %d, want round(1.0*10) = 10", cfg.NC)
	}
	if cfg.DanceDamp != 0.99 || cfg.FLDamp != 0.95 || cfg.GDamp != 0.98 {
		t.Fatalf("damping = (%v, %v, %v), want (0.99, 0.95, 0.98)", cfg.DanceDamp, cfg.FLDamp, cfg.GDamp)
	}
	if cfg.Convergence == nil || cfg.Convergence.StagnationIterations != 7 {
		t.Fatalf("Convergence = %+v, want StagnationIterations 7", cfg.Convergence)
	}
}

func TestParseSearchMode(t *testing.T) {
	for _, raw := range []string{"mayfly", "random", "halton", "cma", "cma-sep", "cma-block"} {
		if _, err := parseSearchMode(raw); err != nil {
			t.Fatalf("parseSearchMode(%q): %v", raw, err)
		}
	}
	if _, err := parseSearchMode("annealing"); err == nil {
		t.Fatal("parseSearchMode accepted an unknown mode")
	}
}

// TestWarmStartEvaluatesTheIncumbent pins the mechanism, not a statistic: the
// seeded position has to appear in the very first round's evaluations. Without
// this the flag could be silently inert — which is exactly what the production
// path was, because mayfly.Optimize takes no run options at all.
func TestWarmStartEvaluatesTheIncumbent(t *testing.T) {
	defs := searchTestDefs()
	incumbent := candidate{Vals: []float64{0.25, 1.0, 17.5}}
	want := toNormalized(incumbent, defs)

	cfg, err := newMayflyConfig("ma", 4, len(defs), 1)
	if err != nil {
		t.Fatalf("newMayflyConfig: %v", err)
	}

	var mu sync.Mutex
	var seen [][]float64
	cfg.ObjectiveFunc = func(pos []float64) float64 {
		mu.Lock()
		seen = append(seen, append([]float64(nil), pos...))
		mu.Unlock()

		return 1.0
	}

	opts := warmStartOptions(searchOptions{warmStart: true}, incumbent, defs)
	if len(opts) == 0 {
		t.Fatal("warm start produced no run options")
	}
	if _, err := runMayflyRound(cfg, opts...); err != nil {
		t.Fatalf("runMayflyRound: %v", err)
	}

	for _, pos := range seen {
		if len(pos) == len(want) && positionsEqual(pos, want) {
			return
		}
	}
	t.Fatalf("the incumbent %v was never evaluated across %d positions", want, len(seen))
}

func positionsEqual(a, b []float64) bool {
	for i := range a {
		if math.Abs(a[i]-b[i]) > 1e-12 {
			return false
		}
	}

	return true
}

// TestSearchModesRespectTheEvalBudget checks the control conditions consume
// exactly the budget they were given. A control that spends a different number
// of evaluations than the optimizer it is compared against measures nothing.
func TestSearchModesRespectTheEvalBudget(t *testing.T) {
	defs := searchTestDefs()
	target := []float64{0.3, 0.7, 0.5}

	for _, mode := range []searchMode{searchRandom, searchHalton, searchCMA, searchSepCMA, searchBlockCMA} {
		t.Run(string(mode), func(t *testing.T) {
			cfg := searchTestConfig(t, defs, target)
			cfg.search = searchOptions{mode: mode}

			res, err := runOptimization(cfg)
			if err != nil {
				t.Fatalf("runOptimization: %v", err)
			}
			if res.evals != cfg.maxEvals {
				t.Fatalf("evals = %d, want exactly the budget %d", res.evals, cfg.maxEvals)
			}
			if res.bestScore > cfg.evaluatorScoreAt(t, cfg.initCandidate) {
				t.Fatal("the sampler returned a result worse than the seed it started from")
			}
		})
	}
}

// evaluatorScoreAt scores one candidate with the configured evaluator, so a
// test can state "no worse than the seed" without duplicating the objective.
func (cfg *optimizationConfig) evaluatorScoreAt(t *testing.T, c candidate) float64 {
	t.Helper()
	ev, err := cfg.evaluator(c, "", evalSettings{})
	if err != nil {
		t.Fatalf("evaluator: %v", err)
	}

	return ev.aggregate
}

// TestHaltonSearchIsReproducibleAtAFixedSeed pins what the Halton control
// guarantees now that it scrambles.
//
// It used to guarantee more: no RNG at all, so the same flags gave the same
// answer at any seed and a comparison against it needed no seed averaging.
// That is gone on purpose. Unscrambled Halton does not fill a high-dimensional
// box at the budgets this tool runs at — over 39 knobs and 600 points its
// adjacent coordinates correlate at 0.81, because the last dimensions are
// still walking a linear ramp through their first period — and a control that
// is not filling the box flatters the optimizer it is supposed to check.
// Scrambling fixes the coverage and costs seed-independence, so the control is
// now averaged over seeds like the others.
//
// What survives, and what this test pins, is reproducibility at a fixed seed.
func TestHaltonSearchIsReproducibleAtAFixedSeed(t *testing.T) {
	defs := searchTestDefs()
	target := []float64{0.3, 0.7, 0.5}

	run := func(seed int64) float64 {
		cfg := searchTestConfig(t, defs, target)
		cfg.search = searchOptions{mode: searchHalton}
		cfg.seed = seed
		res, err := runOptimization(cfg)
		if err != nil {
			t.Fatalf("runOptimization: %v", err)
		}

		return res.bestScore
	}

	first, second := run(1), run(1)
	if first != second {
		t.Fatalf("halton is not reproducible at a fixed seed: %v then %v", first, second)
	}
	// And the seed has to actually reach the sampler. A scrambled sequence
	// that ignored it would be the unscrambled sequence wearing a new name.
	if other := run(7); other == first {
		t.Fatalf("seeds 1 and 7 both gave %v; the scrambling seed is not reaching the sampler", first)
	}
}

// TestHaltonSamplerBurnsIn pins that the control no longer starts at Halton
// index 1.
//
// Point 1 is (1/2, 1/3, 1/5, 1/7, ...), a corner of the box in every
// coordinate with a large base. The joint sweep has skipped past it since it
// was written (--sweep-joint-skip defaults to 64); the --search halton control
// did not, which made the two disagree about the same sequence.
func TestHaltonSamplerBurnsIn(t *testing.T) {
	const dims = 5

	burned, err := newSamplerHalton(dims, 1)
	if err != nil {
		t.Fatalf("newSamplerHalton: %v", err)
	}
	raw, err := qmc.NewHalton(dims, qmc.WithScrambling(1))
	if err != nil {
		t.Fatalf("NewHalton: %v", err)
	}

	got := burned.At(0)
	want := raw.At(samplerHaltonBurnIn)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("first sampled point = %v, want the point %d into the sequence = %v",
			got, samplerHaltonBurnIn, want)
	}
	if reflect.DeepEqual(got, raw.At(0)) {
		t.Fatal("the sampler still starts at the first Halton point; the burn-in is not applied")
	}
}

func TestRoundBudgetIncludesInitializationAndOffspring(t *testing.T) {
	for _, ratio := range []float64{0, 1.0} {
		cfg, err := newMayflyConfig("desma", 10, 3, 1)
		if err != nil {
			t.Fatal(err)
		}
		opts := searchOptions{ncRatio: ratio}
		applySearchOptions(cfg, opts, 10)
		cfg.MaxIterations = roundIterations(opts, 240, cfg)
		cfg.ObjectiveFunc = func(x []float64) float64 { return x[0] }
		result, err := runMayflyRound(cfg)
		if err != nil {
			t.Fatal(err)
		}
		want := 20 + cfg.MaxIterations*(20+cfg.NC+2*cfg.NM+cfg.EliteCount)
		if result.FuncEvalCount != want || want > 240 || want+20+cfg.NC+2*cfg.NM+cfg.EliteCount <= 240 {
			t.Fatalf("ratio %v: got %d calls, estimated %d for %d iterations", ratio, result.FuncEvalCount, want, cfg.MaxIterations)
		}
	}
}

// TestTraceRecordsEveryEvaluation keeps the trace honest: a convergence curve
// drawn from a trace that quietly dropped records would understate how many
// evaluations the run spent reaching a score.
func TestTraceRecordsEveryEvaluation(t *testing.T) {
	defs := searchTestDefs()
	cfg := searchTestConfig(t, defs, []float64{0.3, 0.7, 0.5})
	cfg.search = searchOptions{mode: searchRandom}
	cfg.tracePath = filepath.Join(t.TempDir(), "trace.jsonl")

	res, err := runOptimization(cfg)
	if err != nil {
		t.Fatalf("runOptimization: %v", err)
	}

	file, err := os.Open(cfg.tracePath)
	if err != nil {
		t.Fatalf("open trace: %v", err)
	}
	defer func() { _ = file.Close() }()

	count := 0
	var last traceRecord
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		if err := json.Unmarshal(scanner.Bytes(), &last); err != nil {
			t.Fatalf("trace line %d is not valid JSON: %v", count+1, err)
		}
		count++
	}
	if err := scanner.Err(); err != nil {
		t.Fatalf("scan trace: %v", err)
	}

	// The seed evaluation is scored before the workers start and is not part
	// of the search, so the trace carries one record fewer than res.evals.
	if want := res.evals - 1; count != want {
		t.Fatalf("trace has %d records, want %d", count, want)
	}
	if last.Best > last.Aggregate && last.Best != res.bestScore {
		t.Fatalf("final trace record disagrees with the result: best %v, result %v", last.Best, res.bestScore)
	}
}

// TestEvaluatorInjectionIsUsed pins that a configured evaluator really
// replaces the render path. The whole synthetic benchmark rests on it.
func TestEvaluatorInjectionIsUsed(t *testing.T) {
	defs := searchTestDefs()
	cfg := searchTestConfig(t, defs, []float64{0.3, 0.7, 0.5})
	cfg.search = searchOptions{mode: searchRandom}
	cfg.maxEvals = 25

	var mu sync.Mutex
	calls := 0
	inner := cfg.evaluator
	cfg.evaluator = func(c candidate, scratch string, settings evalSettings) (optimizationEval, error) {
		mu.Lock()
		calls++
		mu.Unlock()

		return inner(c, scratch, settings)
	}

	// The targets carry no reference audio at all, so a run that reached the
	// real evaluator would fail rather than return — reaching the end is
	// already most of the proof. The count check adds the rest: at least the
	// whole eval budget went through the injection. It is ">=" because the
	// refine-top-k pass re-scores the winner at final settings after the
	// search, outside the search budget.
	if _, err := runOptimization(cfg); err != nil {
		t.Fatalf("runOptimization: %v", err)
	}
	if calls < cfg.maxEvals {
		t.Fatalf("injected evaluator called %d times, want at least the budget %d", calls, cfg.maxEvals)
	}
}

// TestHaltonSamplerClearsTheOldBaseTableWall pins that the failure this test
// used to reproduce is gone rather than merely relocated.
//
// --search halton on the joint piano,body-ir,room-ir,mix selection once
// exceeded a hand-written 64-prime base table, printed a warning, and exited 0
// with a report holding one evaluation — which then entered a benchmark table
// as if it were a finished 600-evaluation run. qmc sieves its bases on demand,
// so there is no table to exceed; 65 dimensions has to run the full budget.
func TestHaltonSamplerClearsTheOldBaseTableWall(t *testing.T) {
	const dims = 65
	defs := make([]knobDef, dims)
	for i := range defs {
		defs[i] = knobDef{Name: fmt.Sprintf("x%02d", i), Min: 0, Max: 1}
	}
	target := make([]float64, dims)

	cfg := searchTestConfig(t, defs, target)
	cfg.search.mode = searchHalton

	res, err := runOptimization(cfg)
	if err != nil {
		t.Fatalf("halton at %d dimensions: %v", dims, err)
	}
	if res.evals < cfg.maxEvals {
		t.Fatalf("ran %d evaluations of a %d budget; the sampler stopped early", res.evals, cfg.maxEvals)
	}
}

// TestSamplerRejectsANonSamplerMode keeps the fatal-error path exercised. The
// dimensionality wall that used to reach it is gone, so this drives
// samplerRun.run directly: a search error must come back as an error, because
// the alternative is a run that reports its seed candidate as a result.
func TestSamplerRejectsANonSamplerMode(t *testing.T) {
	var index atomic.Int64
	evals := int64(0)
	run := samplerRun{
		mode:      searchMayfly,
		dims:      3,
		deadline:  time.Now().Add(time.Minute),
		evals:     &evals,
		maxEvals:  10,
		index:     &index,
		objective: func([]float64) float64 { return 0 },
	}
	if err := run.run(); err == nil {
		t.Fatal("samplerRun must refuse a mode that is not a sampler")
	}
}

func TestMayflyFailuresAreFatal(t *testing.T) {
	for _, variant := range []string{"unknown", "desma"} {
		cfg := searchTestConfig(t, searchTestDefs(), []float64{.1, .2, .3})
		cfg.mayflyVariant = variant
		cfg.search.ncRatio = 3 // invalid parent pair count at library validation
		if _, err := runOptimization(cfg); err == nil {
			t.Fatalf("%s: failed search returned success", variant)
		}
	}
}

func TestCMARepeatability(t *testing.T) {
	for _, mode := range []searchMode{searchCMA, searchSepCMA, searchBlockCMA} {
		t.Run(string(mode), func(t *testing.T) {
			run := func(workers int) float64 {
				defs := searchTestDefs()
				cfg := searchTestConfig(t, defs, []float64{.08, .06, .10})
				cfg.workers = workers
				cfg.search.mode = mode
				cfg.maxEvals = 231
				r, err := runOptimization(cfg)
				if err != nil {
					t.Fatal(err)
				}
				if r.evals != cfg.maxEvals || r.bestScore >= cfg.evaluatorScoreAt(t, cfg.initCandidate) {
					t.Fatalf("evals=%d score=%g", r.evals, r.bestScore)
				}
				return r.bestScore
			}
			if run(1) != run(1) {
				t.Fatal("fixed seed changed result")
			}
			run(3)
		})
	}
}

func TestCMAInitialSigma(t *testing.T) {
	first := func(sigma float64) float64 {
		remaining := 1
		var x float64
		err := runCMA(searchOptions{mode: searchSepCMA, sigma: sigma}, 17, time.Now().Add(time.Second), func() int { return remaining }, func() []float64 { return []float64{.5, .5, .5} }, func(v []float64) float64 { remaining--; x = v[0]; return x })
		if err != nil || remaining != 0 {
			t.Fatalf("remaining %d error %v", remaining, err)
		}
		return x - .5
	}
	a, b := first(.001), first(.002)
	if a == 0 || math.Abs(b-2*a) > 1e-12 {
		t.Fatalf("steps %g and %g", a, b)
	}
}
