package dwg

import (
	"errors"
	"fmt"
	"io"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/cwbudde/algo-piano/analysis"
	"github.com/cwbudde/algo-piano/internal/render"
	"github.com/cwbudde/algo-piano/irsynth"
	"github.com/cwbudde/algo-piano/piano"
	"github.com/cwbudde/mayfly"
	"github.com/cwbudde/qmc"
)

type topCandidate struct {
	Eval       int                `json:"eval"`
	Score      float64            `json:"score"`
	Similarity float64            `json:"similarity"`
	Knobs      map[string]float64 `json:"knobs"`
}

// candidateEvaluator renders and scores one candidate. It exists so follow-up
// stages can be unit-tested without rendering audio.
type candidateEvaluator func(cand candidate, scratchPath string, settings evalSettings) (optimizationEval, error)

// scorer compares a reference against a rendered candidate. midiNote is the
// note being rendered, so partial analysis can pin the fundamental instead of
// estimating it. A nil scorer falls back to the default legacy comparison.
type scorer func(reference, candidate []float64, sampleRate, midiNote int) analysis.Metrics

type optimizationConfig struct {
	log              io.Writer
	targets          []noteTarget
	aggregate        string
	baseParams       *piano.Params
	defs             []knobDef
	initCandidate    candidate
	baseVelocity     int
	baseReleaseAfter float64
	sampleRate       int
	finalSampleRate  int
	seed             int64
	timeBudget       float64
	maxEvals         int
	reportEvery      int
	checkpointEvery  int
	decayDBFS        float64
	decayHoldBlocks  int
	decayRelative    bool
	minDuration      float64
	maxDuration      float64
	finalMinDuration float64
	finalMaxDuration float64
	renderBlockSize  int
	refineTopK       int
	mayflyVariant    string
	mayflyPop        int
	mayflyRoundEvals int
	workers          int
	topK             int
	groups           map[string]bool
	// bodyTransfer is loaded once at startup. Candidate evaluations only apply
	// cheap rendering controls and never touch the artifact file or eigensolver.
	bodyTransfer     *irsynth.BodyModalTransfer
	bodyTransferPath string
	workDir          string
	outputIR         string
	outputPreset     string
	reportPath       string
	referencePath    string
	presetPath       string
	// scorer overrides the metric comparison; nil means analysis.Compare.
	scorer scorer

	// search carries the optimizer-audit knobs. Its zero value is exactly the
	// behaviour this tool had before those knobs existed (see searchOptions).
	search searchOptions
	// tracePath is the --trace JSONL destination; empty disables tracing.
	tracePath string
	// evaluator overrides the render-and-score step. It exists so the search
	// itself can be benchmarked against a synthetic objective at a fraction of
	// a second per evaluation instead of ~70 ms, which is what makes a
	// hundreds-of-configurations optimizer sweep affordable. nil means the
	// real one, so nothing outside a test or the bench harness is affected.
	evaluator candidateEvaluator

	// Deterministic polish stage (see polish.go).
	polish            bool
	polishOnly        bool
	polishKnobIndices []int
	polishEvals       int
	polishRounds      int
	polishStep        float64
	polishShrink      float64
	polishMinStep     float64

	// matchOutputGain enables the closed-form output-gain match applied to the
	// winning candidate before the preset is written.
	matchOutputGain bool

	// pass is the per-aspect pass name recorded in the report ("" or "none"
	// for an unrestricted run).
	pass string

	// scoreConstraints are secondary-profile ceilings every candidate must
	// respect (see constraint.go). An empty list leaves the search path
	// exactly as it was before the flag existed.
	scoreConstraints []scoreConstraint
	// metricConstraints are raw-metric ceilings every candidate must respect
	// (see metric_constraint.go), and metricProfiles the extra profile their
	// values are measured under. Both are empty unless --gate-thresholds or
	// --metric-constraint was given, and an empty pair leaves the search path
	// exactly as it was before those flags existed.
	metricConstraints []metricConstraint
	metricProfiles    []constraintProfile
	// gateThresholdsPath is the --gate-thresholds file the metric constraints
	// were loaded from, recorded verbatim in the report. Empty when only
	// ad-hoc --metric-constraint entries are active.
	gateThresholdsPath string
	// constraintRejects counts candidates rejected by either constraint kind.
	// It is shared across workers, so it is a pointer and it is atomic.
	constraintRejects *atomic.Int64
}

// constrained reports whether any constraint kind is active. Every place that
// used to test `len(cfg.scoreConstraints) > 0` must ask this instead, or the
// raw-metric constraints would be enforced but never reported.
func (cfg *optimizationConfig) constrained() bool {
	return len(cfg.scoreConstraints) > 0 || len(cfg.metricConstraints) > 0
}

// score compares reference and candidate audio using cfg.scorer, defaulting to
// the legacy profile when no scorer is configured.
//
// The default path pins the fundamental from the MIDI note rather than letting
// it be estimated off the reference. That only sharpens the partial metrics,
// which carry weight 0 in the legacy profile, so the reported Score stays
// bit-identical to every score recorded so far.
func (cfg *optimizationConfig) score(reference, cand []float64, sampleRate, midiNote int) analysis.Metrics {
	if cfg.scorer != nil {
		return cfg.scorer(reference, cand, sampleRate, midiNote)
	}
	return analysis.CompareWithOptions(reference, cand, sampleRate, analysis.Options{MIDINote: midiNote})
}

type evalSettings struct {
	// final selects the final-pass reference rendition of every target
	// instead of the (possibly downsampled) optimization-loop one.
	final           bool
	sampleRate      int
	minDuration     float64
	maxDuration     float64
	decayDBFS       float64
	decayHoldBlocks int
	decayRelative   bool
	renderBlockSize int
}

type optimizationEval struct {
	// aggregate is the value the optimizer minimises. For a single note it is
	// exactly metrics.Score.
	aggregate float64
	// notes carries the per-note breakdown; metrics mirrors notes[0].Metrics.
	notes        []noteReport
	metrics      analysis.Metrics
	params       *piano.Params
	bodyIR       []float32 // mono body IR
	roomIRL      []float32 // stereo room IR left
	roomIRR      []float32 // stereo room IR right
	velocity     int
	releaseAfter float64
	// constraintScores maps every constrained profile name to this
	// candidate's score under it. Nil when no constraint is configured.
	constraintScores map[string]float64
	// metricValues maps every constrained RAW metric to this candidate's
	// value for it. Nil when no metric constraint is configured.
	metricValues map[string]float64
	// constraintViolated records that aggregate is a penalty, not a score.
	constraintViolated bool
}

type optimizationResult struct {
	best             candidate
	bestScore        float64
	bestNotes        []noteReport
	bestMetrics      analysis.Metrics
	bestParams       *piano.Params
	bestBodyIR       []float32
	bestRoomIRL      []float32
	bestRoomIRR      []float32
	bestVelocity     int
	bestReleaseAfter float64
	top              []topCandidate
	evals            int
	elapsed          float64
	checkpoints      int
	polish           *polishSummary
	outputGainRatio  float64
	// bestConstraintScores is the winner's score under every constrained
	// profile, bestMetricValues its value for every constrained raw metric,
	// and constraintRejections the number of candidates the constraints
	// rejected. Without all three the run is unauditable.
	bestConstraintScores map[string]float64
	bestMetricValues     map[string]float64
	constraintRejections int
	// constraintInfeasible records that the run ended on a candidate that
	// breaches a constraint — the seed was infeasible and the budget never
	// found a feasible point, or the post-gain-match re-check found one. Such
	// a run must not report success, however good its primary score looks.
	constraintInfeasible bool
	// evalsPerIteration is the per-iteration evaluation cost the mayfly rounds
	// actually reported. 0 when no round ran (sampler modes, --polish-only).
	evalsPerIteration float64
}

type optimizationState struct {
	mu          sync.Mutex
	best        candidate
	bestEval    optimizationEval
	top         []topCandidate
	checkpoints int
}

func runOptimization(cfg *optimizationConfig) (*optimizationResult, error) {
	// Progress can originate on several optimizer workers.
	var logMu sync.Mutex
	logf := func(format string, args ...any) {
		if cfg.log == nil {
			return
		}
		logMu.Lock()
		defer logMu.Unlock()
		_, _ = fmt.Fprintf(cfg.log, format, args...)
	}
	if err := os.MkdirAll(cfg.workDir, 0o755); err != nil {
		return nil, fmt.Errorf("failed to create work-dir: %w", err)
	}

	start := time.Now()
	deadline := start.Add(time.Duration(cfg.timeBudget * float64(time.Second)))
	variant := strings.ToLower(cfg.mayflyVariant)
	optEvalSettings := evalSettings{
		sampleRate:      cfg.sampleRate,
		minDuration:     cfg.minDuration,
		maxDuration:     cfg.maxDuration,
		decayDBFS:       cfg.decayDBFS,
		decayHoldBlocks: cfg.decayHoldBlocks,
		decayRelative:   cfg.decayRelative,
		renderBlockSize: cfg.renderBlockSize,
	}
	finalEvalSettings := evalSettings{
		final:           true,
		sampleRate:      cfg.finalSampleRate,
		minDuration:     cfg.finalMinDuration,
		maxDuration:     cfg.finalMaxDuration,
		decayDBFS:       cfg.decayDBFS,
		decayHoldBlocks: cfg.decayHoldBlocks,
		decayRelative:   cfg.decayRelative,
		renderBlockSize: cfg.renderBlockSize,
	}

	eval := cfg.evaluator
	if eval == nil {
		eval = func(c candidate, scratchPath string, settings evalSettings) (optimizationEval, error) {
			return evaluateCandidate(cfg, c, scratchPath, settings)
		}
	}

	trace, err := newTraceWriter(cfg.tracePath)
	if err != nil {
		return nil, err
	}
	defer func() {
		if closeErr := trace.close(); closeErr != nil {
			logf("trace: %v\n", closeErr)
		}
	}()

	// --polish-only skips the stochastic search entirely: the incoming
	// candidate is scored once at final settings and handed straight to the
	// deterministic polish stage, so the whole run is reproducible.
	initialSettings := optEvalSettings
	if cfg.polishOnly {
		initialSettings = finalEvalSettings
	}

	initialScratch := filepath.Join(cfg.workDir, "candidate_ir_init.wav")
	best := cloneCandidate(cfg.initCandidate)
	initialEval, err := eval(best, initialScratch, initialSettings)
	if err != nil {
		return nil, fmt.Errorf("initial evaluation failed: %w", err)
	}
	logf("Start score=%.4f similarity=%.2f%% [%s]\n", initialEval.aggregate, initialEval.metrics.Similarity*100.0, formatDominant(initialEval.metrics))
	if cfg.constrained() {
		if len(cfg.scoreConstraints) > 0 {
			logf("Start constrained scores: %s\n", formatConstraintScores(cfg.scoreConstraints, initialEval.constraintScores))
		}
		if len(cfg.metricConstraints) > 0 {
			logf("Start constrained metrics: %s\n", formatMetricValues(cfg.metricConstraints, initialEval.metricValues))
		}
		if initialEval.constraintViolated {
			// Not fatal: the search can still work its way back into the
			// feasible region, because the penalty is ordered by violation.
			// But a seed outside the region means every reported "improvement"
			// below the penalty is a move towards feasibility, not a score
			// gain, so say so loudly.
			logf("WARNING: the seed candidate already breaches a constraint\n")
		}
	}

	state := &optimizationState{
		best:     best,
		bestEval: cloneOptimizationEval(initialEval),
		top:      updateTopCandidates(nil, cfg.topK, 1, initialEval.aggregate, initialEval.metrics, cfg.defs, best),
	}

	if _, err := os.Stat(cfg.outputPreset); err != nil && errors.Is(err, os.ErrNotExist) {
		if err := writeOutputs(outputRequest{
			outputIR:         cfg.outputIR,
			outputPreset:     cfg.outputPreset,
			reportPath:       cfg.reportPath,
			referencePath:    cfg.referencePath,
			presetPath:       cfg.presetPath,
			sampleRate:       initialSettings.sampleRate,
			note:             cfg.targets[0].note,
			velocity:         initialEval.velocity,
			releaseAfter:     initialEval.releaseAfter,
			elapsed:          time.Since(start).Seconds(),
			evals:            1,
			variant:          variant,
			searchMode:       cfg.search.effectiveMode(),
			defs:             cfg.defs,
			best:             best,
			bestScore:        initialEval.aggregate,
			bestMetrics:      initialEval.metrics,
			bestParams:       initialEval.params,
			bestBodyIR:       initialEval.bodyIR,
			bestRoomIRL:      initialEval.roomIRL,
			bestRoomIRR:      initialEval.roomIRR,
			bodyTransfer:     cfg.bodyTransfer,
			bodyTransferPath: cfg.bodyTransferPath,
			checkpoints:      0,
			top:              state.top,
			notes:            targetNotes(cfg.targets),
			perNote:          initialEval.notes,
			aggregate:        cfg.aggregate,
			pass:             cfg.pass,
			rendersPerEval:   len(cfg.targets),

			scoreConstraints:     cfg.scoreConstraints,
			metricConstraints:    cfg.metricConstraints,
			gateThresholds:       cfg.gateThresholdsPath,
			constraintRejections: constraintRejectCount(cfg),
			bestConstraintScores: initialEval.constraintScores,
			bestMetricValues:     initialEval.metricValues,
		}); err != nil {
			logf("initial write failed: %v\n", err)
		}
	}

	var evals int64 = 1
	var rounds int64
	var improves int64
	var outputMu sync.Mutex
	var latestPersistedImprove int64
	// sampleIndex is shared so parallel sampler workers walk disjoint parts of
	// one sequence instead of each replaying it from the start.
	var sampleIndex atomic.Int64
	var stats roundStats
	// searchErr carries the first fatal search failure out of the workers. A
	// search that cannot run at all must fail the whole invocation rather than
	// leave a report describing the seed candidate.
	var searchErrMu sync.Mutex
	var searchErr error
	recordSearchErr := func(err error) {
		searchErrMu.Lock()
		defer searchErrMu.Unlock()
		if searchErr == nil {
			searchErr = err
		}
	}

	workers := cfg.workers
	if workers == 0 {
		workers = runtime.GOMAXPROCS(0)
	}
	if workers < 1 {
		workers = 1
	}

	var wg sync.WaitGroup
	for i := 0; !cfg.polishOnly && i < workers; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			workerScratch := filepath.Join(cfg.workDir, fmt.Sprintf("candidate_ir_worker_%d.wav", workerID))

			// The objective is identical for every round, so it is built once
			// per worker and shared by the mayfly path and the sampler
			// controls alike. That sharing is the point: budget accounting,
			// best-tracking, constraint penalties and tracing are then
			// provably the same across search modes, and the sampling strategy
			// is the only thing a comparison measures.
			objective := func(pos []float64) float64 {
				if time.Now().After(deadline) {
					return currentBestScore(state) + 1.0
				}
				evalNum, ok := reserveEval(&evals, cfg.maxEvals)
				if !ok {
					return currentBestScore(state) + 1.0
				}

				cand := fromNormalized(pos, cfg.defs)
				evalRes, err := eval(cand, workerScratch, optEvalSettings)
				if err != nil {
					return currentBestScore(state) + 0.8
				}

				improved := false
				var improveNum int64
				checkpointDue := false
				var bestSnapshot candidate
				var bestEvalSnapshot optimizationEval
				var topSnapshot []topCandidate
				bestScore := 0.0

				state.mu.Lock()
				state.top = updateTopCandidates(state.top, cfg.topK, int(evalNum), evalRes.aggregate, evalRes.metrics, cfg.defs, cand)
				if evalRes.aggregate < state.bestEval.aggregate {
					state.best = cloneCandidate(cand)
					state.bestEval = cloneOptimizationEval(evalRes)
					improved = true
					improveNum = atomic.AddInt64(&improves, 1)
					if cfg.checkpointEvery > 0 && improveNum%int64(cfg.checkpointEvery) == 0 {
						checkpointDue = true
					}
					bestSnapshot = cloneCandidate(state.best)
					bestEvalSnapshot = cloneOptimizationEval(state.bestEval)
					topSnapshot = cloneTopCandidates(state.top)
				}
				bestScore = state.bestEval.aggregate
				state.mu.Unlock()

				if improved {
					logf("Improved #%d eval=%d score=%.4f sim=%.2f%% [%s]\n", improveNum, evalNum, bestEvalSnapshot.aggregate, bestEvalSnapshot.metrics.Similarity*100.0, formatDominant(bestEvalSnapshot.metrics))
					outputMu.Lock()
					if improveNum > latestPersistedImprove {
						latestPersistedImprove = improveNum
						if checkpointDue {
							state.mu.Lock()
							checkpointNum := state.checkpoints + 1
							state.mu.Unlock()
							if err := writeOutputs(outputRequest{
								outputIR:         cfg.outputIR,
								outputPreset:     cfg.outputPreset,
								reportPath:       cfg.reportPath,
								referencePath:    cfg.referencePath,
								presetPath:       cfg.presetPath,
								sampleRate:       optEvalSettings.sampleRate,
								note:             cfg.targets[0].note,
								velocity:         bestEvalSnapshot.velocity,
								releaseAfter:     bestEvalSnapshot.releaseAfter,
								elapsed:          time.Since(start).Seconds(),
								evals:            int(atomic.LoadInt64(&evals)),
								variant:          variant,
								searchMode:       cfg.search.effectiveMode(),
								defs:             cfg.defs,
								best:             bestSnapshot,
								bestScore:        bestEvalSnapshot.aggregate,
								bestMetrics:      bestEvalSnapshot.metrics,
								bestParams:       bestEvalSnapshot.params,
								bestBodyIR:       bestEvalSnapshot.bodyIR,
								bestRoomIRL:      bestEvalSnapshot.roomIRL,
								bestRoomIRR:      bestEvalSnapshot.roomIRR,
								bodyTransfer:     cfg.bodyTransfer,
								bodyTransferPath: cfg.bodyTransferPath,
								checkpoints:      checkpointNum,
								top:              topSnapshot,
								notes:            targetNotes(cfg.targets),
								perNote:          bestEvalSnapshot.notes,
								aggregate:        cfg.aggregate,
								pass:             cfg.pass,
								rendersPerEval:   len(cfg.targets),

								scoreConstraints:     cfg.scoreConstraints,
								metricConstraints:    cfg.metricConstraints,
								gateThresholds:       cfg.gateThresholdsPath,
								constraintRejections: constraintRejectCount(cfg),
								bestConstraintScores: bestEvalSnapshot.constraintScores,
								bestMetricValues:     bestEvalSnapshot.metricValues,
							}); err != nil {
								logf("checkpoint write failed: %v\n", err)
							} else {
								state.mu.Lock()
								if checkpointNum > state.checkpoints {
									state.checkpoints = checkpointNum
								}
								state.mu.Unlock()
							}
						}
					}
					outputMu.Unlock()
				}

				if cfg.reportEvery > 0 && evalNum%int64(cfg.reportEvery) == 0 {
					logf("Progress eval=%d/%d elapsed=%.1fs best=%.4f\n", evalNum, cfg.maxEvals, time.Since(start).Seconds(), bestScore)
				}
				trace.record(traceRecord{
					Eval:      evalNum,
					TimeSec:   time.Since(start).Seconds(),
					Worker:    workerID,
					Aggregate: evalRes.aggregate,
					Best:      bestScore,
				})

				return evalRes.aggregate
			}

			if mode := cfg.search.effectiveMode(); mode.isCMA() {
				err := runCMA(cfg.search, cfg.seed+int64(workerID-1), deadline,
					func() int { return cfg.maxEvals - int(atomic.LoadInt64(&evals)) },
					func() []float64 { return toNormalized(currentBestCandidate(state), cfg.defs) }, objective)
				if err != nil {
					recordSearchErr(fmt.Errorf("%s search failed: %w", mode, err))
				}
				return
			}
			if mode := cfg.search.effectiveMode(); mode != searchMayfly {
				var halton *qmc.Halton
				if mode == searchHalton {
					var err error
					halton, err = newSamplerHalton(len(cfg.defs), cfg.seed)
					if err != nil {
						recordSearchErr(fmt.Errorf("%s search failed: %w", mode, err))
						return
					}
				}
				run := samplerRun{
					mode:      mode,
					dims:      len(cfg.defs),
					seed:      cfg.seed,
					workerID:  workerID,
					deadline:  deadline,
					evals:     &evals,
					maxEvals:  cfg.maxEvals,
					index:     &sampleIndex,
					objective: objective,
					halton:    halton,
				}
				if err := run.run(); err != nil {
					// Fatal, not a warning. A sampler that cannot produce
					// points ends the run after the single seed evaluation,
					// and pianolab fit preset would otherwise exit 0 with a report that
					// looks like a completed search — which is exactly how a
					// 39-dimensional Halton run entered a benchmark table as
					// a valid observation.
					recordSearchErr(fmt.Errorf("%s search failed: %w", mode, err))
				}

				return
			}

			for {
				if time.Now().After(deadline) {
					return
				}
				if atomic.LoadInt64(&evals) >= int64(cfg.maxEvals) {
					return
				}

				round := int(atomic.AddInt64(&rounds, 1))
				remaining := cfg.maxEvals - int(atomic.LoadInt64(&evals))
				if remaining <= 0 {
					return
				}
				budget := minInt(cfg.mayflyRoundEvals, remaining)

				mayflyConfig, err := newMayflyConfig(variant, cfg.mayflyPop, len(cfg.defs), 1)
				if err != nil {
					recordSearchErr(fmt.Errorf("mayfly round %d setup failed: %w", round, err))
					return
				}
				applySearchOptions(mayflyConfig, cfg.search, cfg.mayflyPop)
				mayflyConfig.MaxIterations = roundIterations(cfg.search, budget, mayflyConfig)
				mayflyConfig.Rand = rand.New(rand.NewSource(cfg.seed + int64(round)*7919))
				mayflyConfig.ObjectiveFunc = objective

				// The warm start reads the incumbent at round construction
				// time, so each restart re-enters the search from the best
				// point known when it began rather than from noise.
				runOpts := warmStartOptions(cfg.search, currentBestCandidate(state), cfg.defs)
				res, err := runMayflyRound(mayflyConfig, runOpts...)
				if err != nil {
					recordSearchErr(fmt.Errorf("mayfly round %d failed: %w", round, err))
					return
				}
				stats.observe(res)
			}
		}(i + 1)
	}
	wg.Wait()

	searchErrMu.Lock()
	failure := searchErr
	searchErrMu.Unlock()
	if failure != nil {
		return nil, failure
	}

	if perIter := stats.evalsPerIteration(); perIter > 0 {
		logf("Mayfly rounds=%d iterations=%d evals/iteration=%.1f\n",
			stats.rounds.Load(), stats.iterations.Load(), perIter)
	}

	state.mu.Lock()
	finalBest := cloneCandidate(state.best)
	finalEval := cloneOptimizationEval(state.bestEval)
	finalTop := cloneTopCandidates(state.top)
	finalCheckpoints := state.checkpoints
	state.mu.Unlock()

	refineTopK := cfg.refineTopK
	if refineTopK < 1 {
		refineTopK = 1
	}
	seen := make(map[string]struct{}, refineTopK)
	candidates := make([]candidate, 0, refineTopK)
	addCandidate := func(c candidate) {
		if len(candidates) >= refineTopK {
			return
		}
		key := candidateKey(c)
		if _, ok := seen[key]; ok {
			return
		}
		seen[key] = struct{}{}
		candidates = append(candidates, c)
	}
	addCandidate(finalBest)
	for _, entry := range finalTop {
		if len(candidates) >= refineTopK {
			break
		}
		addCandidate(candidateFromTop(entry, cfg.defs, finalBest))
	}

	refinedTop := make([]topCandidate, 0, cfg.topK)
	var refinedBest candidate
	var refinedEval optimizationEval
	hasRefinedBest := false
	for i, cand := range candidates {
		if cfg.polishOnly {
			break
		}
		scratchPath := filepath.Join(cfg.workDir, fmt.Sprintf("candidate_ir_refine_%d.wav", i+1))
		evalRes, err := eval(cand, scratchPath, finalEvalSettings)
		if err != nil {
			logf("refine eval %d failed: %v\n", i+1, err)
			continue
		}
		refinedTop = updateTopCandidates(refinedTop, cfg.topK, i+1, evalRes.aggregate, evalRes.metrics, cfg.defs, cand)
		if !hasRefinedBest || evalRes.aggregate < refinedEval.aggregate {
			refinedBest = cloneCandidate(cand)
			refinedEval = cloneOptimizationEval(evalRes)
			hasRefinedBest = true
		}
	}
	if hasRefinedBest {
		finalBest = refinedBest
		finalEval = refinedEval
		if len(refinedTop) > 0 {
			finalTop = refinedTop
		}
	}

	// Deterministic polish stage. Every worker goroutine has returned at
	// wg.Wait() above, so from here on the state is single-threaded and no
	// mutex is required.
	var polishResult *polishSummary
	if cfg.polish || cfg.polishOnly {
		if !hasRefinedBest && !cfg.polishOnly {
			// The refine pass produced nothing, so there is no score at final
			// settings yet. Spend one evaluation establishing the baseline the
			// polish stage (and the report) will be compared against.
			baselinePath := filepath.Join(cfg.workDir, "candidate_ir_polish_base.wav")
			if evalRes, err := eval(finalBest, baselinePath, finalEvalSettings); err != nil {
				logf("polish baseline eval failed: %v\n", err)
			} else {
				finalEval = cloneOptimizationEval(evalRes)
				atomic.AddInt64(&evals, 1)
			}
		}

		polishImproves := 0
		pcfg := polishConfig{
			knobIndices: cfg.polishKnobIndices,
			maxEvals:    cfg.polishEvals,
			rounds:      cfg.polishRounds,
			initialStep: cfg.polishStep,
			shrink:      cfg.polishShrink,
			minStep:     cfg.polishMinStep,
			settings:    finalEvalSettings,
			scratchPath: filepath.Join(cfg.workDir, "candidate_ir_polish.wav"),
		}
		pcfg.onImprove = func(cand candidate, ev optimizationEval, evalNum int) {
			polishImproves++
			logf("Polish improved #%d eval=%d score=%.4f sim=%.2f%%\n", polishImproves, evalNum, ev.aggregate, ev.metrics.Similarity*100.0)
			if cfg.checkpointEvery <= 0 || polishImproves%cfg.checkpointEvery != 0 {
				return
			}
			finalCheckpoints++
			if err := writeOutputs(outputRequest{
				outputIR:         cfg.outputIR,
				outputPreset:     cfg.outputPreset,
				reportPath:       cfg.reportPath,
				referencePath:    cfg.referencePath,
				presetPath:       cfg.presetPath,
				sampleRate:       finalEvalSettings.sampleRate,
				note:             cfg.targets[0].note,
				velocity:         ev.velocity,
				releaseAfter:     ev.releaseAfter,
				elapsed:          time.Since(start).Seconds(),
				evals:            int(atomic.LoadInt64(&evals)) + evalNum,
				variant:          variant,
				searchMode:       cfg.search.effectiveMode(),
				defs:             cfg.defs,
				best:             cand,
				bestScore:        ev.aggregate,
				bestMetrics:      ev.metrics,
				bestParams:       ev.params,
				bestBodyIR:       ev.bodyIR,
				bestRoomIRL:      ev.roomIRL,
				bestRoomIRR:      ev.roomIRR,
				bodyTransfer:     cfg.bodyTransfer,
				bodyTransferPath: cfg.bodyTransferPath,
				checkpoints:      finalCheckpoints,
				top:              finalTop,
				notes:            targetNotes(cfg.targets),
				perNote:          ev.notes,
				aggregate:        cfg.aggregate,
				pass:             cfg.pass,
				rendersPerEval:   len(cfg.targets),

				scoreConstraints:     cfg.scoreConstraints,
				metricConstraints:    cfg.metricConstraints,
				gateThresholds:       cfg.gateThresholdsPath,
				constraintRejections: constraintRejectCount(cfg),
				bestConstraintScores: ev.constraintScores,
				bestMetricValues:     ev.metricValues,
			}); err != nil {
				logf("polish checkpoint write failed: %v\n", err)
			}
		}

		polishedBest, polishedEval, summary := polishCandidate(cfg.defs, eval, pcfg, finalBest, finalEval)
		finalBest = polishedBest
		finalEval = polishedEval
		atomic.AddInt64(&evals, int64(summary.Evals))
		finalTop = updateTopCandidates(finalTop, cfg.topK, int(atomic.LoadInt64(&evals)), finalEval.aggregate, finalEval.metrics, cfg.defs, finalBest)
		polishResult = &summary
		logf("Polish evals=%d improvements=%d score %.6f -> %.6f final_step=%.4f converged=%v\n",
			summary.Evals, summary.Improvements, summary.ScoreBefore, summary.ScoreAfter, summary.FinalStep, summary.Converged)
	}

	// Analytic output-gain match. analysis.Compare RMS-normalises both signals
	// before computing any metric, so output_gain is score-invariant and can
	// only be solved in closed form, never searched.
	outputGainRatio := 0.0
	if cfg.matchOutputGain && finalEval.params != nil {
		ratio, err := matchOutputGain(cfg, finalBest, finalEvalSettings)
		if err != nil {
			logf("output-gain match skipped: %v\n", err)
		} else {
			outputGainRatio = ratio
			finalEval.params.OutputGain *= float32(ratio)
			logf("Matched output_gain x%.4f -> %.4f\n", ratio, finalEval.params.OutputGain)
			// Re-score the matched parameters. Under the default relative
			// decay this is a no-op up to float32 rounding -- output_gain is
			// score-invariant, which is exactly what this branch relies on --
			// but under --decay-relative=false a louder render crosses the
			// fixed stop threshold later and is scored over a longer window,
			// so the pre-match score would not describe the preset that is
			// about to be written. Re-rendering once per target at final
			// settings is negligible next to a fitting run and keeps the
			// reported score and metrics honest in both decay modes.
			// The same re-score also re-checks every score constraint: it goes
			// through scoreParams, which measures the constrained profiles on
			// the very same render, so best_constraint_scores describes the
			// preset that is written rather than the candidate as the search
			// last saw it. rejectsBefore is read first because this re-score
			// is the winner, not a search candidate: it must not be counted as
			// a rejection (see postMatchEval).
			rejectsBefore := constraintRejectCount(cfg)
			rescored, rerr := scoreParams(
				cfg, finalEval.params, finalEval.bodyIR, finalEval.roomIRL, finalEval.roomIRR,
				finalEval.velocity, finalEval.releaseAfter, finalEvalSettings,
			)
			if rerr != nil {
				logf("output-gain re-score skipped: %v\n", rerr)
			} else {
				rescored = postMatchEval(cfg, rescored, rejectsBefore)
				if rescored.aggregate != finalEval.aggregate {
					logf("Re-scored after gain match: %.6f -> %.6f\n", finalEval.aggregate, rescored.aggregate)
				}
				finalEval = rescored
				if len(cfg.scoreConstraints) > 0 {
					logf("Post-gain-match constrained scores: %s\n",
						formatConstraintScores(cfg.scoreConstraints, finalEval.constraintScores))
				}
				if len(cfg.metricConstraints) > 0 {
					logf("Post-gain-match constrained metrics: %s\n",
						formatMetricValues(cfg.metricConstraints, finalEval.metricValues))
				}
			}
		}
	}

	return &optimizationResult{
		best:             finalBest,
		bestScore:        finalEval.aggregate,
		bestNotes:        finalEval.notes,
		bestMetrics:      finalEval.metrics,
		bestParams:       finalEval.params,
		bestBodyIR:       finalEval.bodyIR,
		bestRoomIRL:      finalEval.roomIRL,
		bestRoomIRR:      finalEval.roomIRR,
		bestVelocity:     finalEval.velocity,
		bestReleaseAfter: finalEval.releaseAfter,
		top:              finalTop,
		evals:            int(atomic.LoadInt64(&evals)),
		elapsed:          time.Since(start).Seconds(),
		checkpoints:      finalCheckpoints,
		polish:           polishResult,
		outputGainRatio:  outputGainRatio,

		bestConstraintScores: finalEval.constraintScores,
		bestMetricValues:     finalEval.metricValues,
		constraintRejections: constraintRejectCount(cfg),
		constraintInfeasible: cfg.constrained() && finalEval.constraintViolated,
		evalsPerIteration:    stats.evalsPerIteration(),
	}, nil
}

// constraintRejectCount reads the shared rejection counter.
func constraintRejectCount(cfg *optimizationConfig) int {
	if cfg.constraintRejects == nil {
		return 0
	}
	return int(cfg.constraintRejects.Load())
}

// synthesizeIRs generates the body/room impulse responses for a candidate when
// the IR groups are active. They do not depend on the note, so they are built
// once per evaluation and shared across every note target.
func synthesizeIRs(cfg *optimizationConfig, irCfgs irConfigs) (bodyIR, roomL, roomR []float32, err error) {
	if cfg.bodyTransfer != nil {
		ir, gerr := irsynth.GenerateModalBody(cfg.bodyTransfer, irCfgs.modalBody)
		if gerr != nil {
			return nil, nil, nil, fmt.Errorf("modal body IR: %w", gerr)
		}
		bodyIR = ir
	} else if cfg.groups["body-ir"] {
		ir, gerr := irsynth.GenerateBody(irCfgs.body)
		if gerr != nil {
			return nil, nil, nil, fmt.Errorf("body IR: %w", gerr)
		}
		bodyIR = ir
	}
	if cfg.groups["room-ir"] {
		l, r, gerr := irsynth.GenerateRoom(irCfgs.room)
		if gerr != nil {
			return nil, nil, nil, fmt.Errorf("room IR: %w", gerr)
		}
		roomL, roomR = l, r
	}
	return bodyIR, roomL, roomR, nil
}

// Keep the fixed response in single-IR stages. The engine installs only
// synthesized buffers after loading the other half of the pair from disk.
func prepareIRPaths(p *piano.Params, body, room []float32) {
	p.IRSet = ""
	if len(body) > 0 {
		p.BodyIRWavPath = ""
	}
	if len(room) > 0 {
		p.RoomIRWavPath = ""
	} else if p.RoomIRWavPath == "" {
		p.RoomIRWavPath = p.IRWavPath
	}
	p.IRWavPath = ""
}

// renderTarget renders one note for an already-applied candidate.
func renderTarget(
	cfg *optimizationConfig,
	params *piano.Params,
	bodyIR, roomL, roomR []float32,
	note int,
	velocity int,
	releaseAfter float64,
	settings evalSettings,
) ([]float64, error) {
	if needsIRSynthesis(cfg.groups) {
		mono, _, err := renderCandidateWithDualIR(
			params, bodyIR, roomL, roomR,
			note, velocity, settings.sampleRate,
			settings.decayDBFS, settings.decayHoldBlocks, settings.decayRelative,
			settings.minDuration, settings.maxDuration,
			settings.renderBlockSize, releaseAfter,
		)
		return mono, err
	}
	mono, _, err := renderCandidateFromParams(
		params, note, velocity, settings.sampleRate,
		settings.decayDBFS, settings.decayHoldBlocks, settings.decayRelative,
		settings.minDuration, settings.maxDuration,
		settings.renderBlockSize, releaseAfter,
	)
	return mono, err
}

// referenceFor picks the optimization-rate or final-rate reference rendition.
func referenceFor(t noteTarget, settings evalSettings) []float64 {
	if settings.final {
		return t.finalRef
	}
	return t.optRef
}

// evaluateCandidate renders and scores every note target.
//
// The targets are rendered SEQUENTIALLY on purpose: the optimizer already
// parallelises at the evaluation level, so rendering notes concurrently would
// oversubscribe the machine and make timing (and therefore the time-budget
// stop) non-reproducible.
func evaluateCandidate(cfg *optimizationConfig, cand candidate, scratchPath string, settings evalSettings) (optimizationEval, error) {
	irCfgs, params, evalVelocity, evalReleaseAfter := applyCandidate(
		cfg.baseParams,
		settings.sampleRate,
		cfg.baseVelocity,
		cfg.baseReleaseAfter,
		cfg.defs,
		cand,
	)

	var bodyIR, roomL, roomR []float32
	if needsIRSynthesis(cfg.groups) {
		var err error
		bodyIR, roomL, roomR, err = synthesizeIRs(cfg, irCfgs)
		if err != nil {
			return optimizationEval{}, err
		}
		prepareIRPaths(params, bodyIR, roomL)
	}

	return scoreParams(cfg, params, bodyIR, roomL, roomR, evalVelocity, evalReleaseAfter, settings)
}

// scoreParams renders every note target with an already-built parameter set
// and scores it. evaluateCandidate uses it to score a candidate; the analytic
// output-gain match uses it to re-score the winner AFTER the gain has been
// folded into the parameters, so the reported score and metrics always belong
// to the preset that is actually written.
func scoreParams(
	cfg *optimizationConfig,
	params *piano.Params,
	bodyIR, roomL, roomR []float32,
	velocity int,
	releaseAfter float64,
	settings evalSettings,
) (optimizationEval, error) {
	reports := make([]noteReport, 0, len(cfg.targets))
	// Per constrained profile, one noteReport per target, so the constrained
	// score is aggregated across notes exactly like the primary one.
	var constraintNotes map[string][]noteReport
	if cfg.constrained() {
		constraintNotes = make(map[string][]noteReport, len(cfg.scoreConstraints)+len(cfg.metricProfiles))
	}
	for _, t := range cfg.targets {
		mono, err := renderTarget(cfg, params, bodyIR, roomL, roomR, t.note, velocity, releaseAfter, settings)
		if err != nil {
			return optimizationEval{}, err
		}
		m := cfg.score(referenceFor(t, settings), mono, settings.sampleRate, t.note)
		reports = append(reports, noteReport{
			Note:          t.note,
			ReferencePath: t.referencePath,
			Score:         m.Score,
			Similarity:    m.Similarity,
			Metrics:       m,
		})
		// Same rendered buffer, extra Compare per constrained profile.
		for profile, cm := range scoreConstraintMetrics(
			cfg.scoreConstraints, cfg.metricProfiles, referenceFor(t, settings), mono, settings.sampleRate, t.note,
		) {
			constraintNotes[profile] = append(constraintNotes[profile], noteReport{
				Note:          t.note,
				ReferencePath: t.referencePath,
				// Score and Similarity are the SANITIZED ones, so a non-finite
				// comparison aggregates as the worst case 1.0 and breaches
				// every score ceiling below it instead of clearing them all.
				Score:      cm.Sanitized.Score,
				Similarity: cm.Sanitized.Similarity,
				// Metrics stays RAW, because worstMetricValues and
				// applyMetricConstraints must be able to SEE a non-finite raw
				// metric: the sanitized stand-ins are not worst-case values
				// and would clear the very ceilings they should breach. Both
				// views come from the one comparison above, so this costs
				// nothing. See scoreConstraintMetrics.
				Metrics: cm.Raw,
			})
		}
	}
	if len(reports) == 0 {
		return optimizationEval{}, errors.New("no note targets configured")
	}

	weights := targetWeights(cfg.targets)
	ev := optimizationEval{
		aggregate:    aggregateScores(reports, weights, cfg.aggregate),
		notes:        reports,
		metrics:      reports[0].Metrics,
		params:       params,
		bodyIR:       bodyIR,
		roomIRL:      roomL,
		roomIRR:      roomR,
		velocity:     velocity,
		releaseAfter: releaseAfter,
	}
	if !cfg.constrained() {
		return ev, nil
	}
	scores := make(map[string]float64, len(constraintNotes))
	for profile, notes := range constraintNotes {
		scores[profile] = aggregateScores(notes, weights, cfg.aggregate)
	}
	ev = applyScoreConstraints(cfg.scoreConstraints, ev, scores, cfg.constraintRejects)
	// The raw metrics come from the SAME per-note comparisons, under the one
	// profile the gate scores with, so no extra render and no extra compare
	// happens here.
	return applyMetricConstraints(
		cfg.metricConstraints, ev,
		worstMetricValues(cfg.metricConstraints, constraintNotes[metricConstraintProfile]),
		cfg.constraintRejects,
	), nil
}

// matchOutputGain renders the winning candidate once per note at final
// settings and returns the closed-form gain ratio that puts the rendering at
// the reference level.
func matchOutputGain(cfg *optimizationConfig, cand candidate, settings evalSettings) (float64, error) {
	irCfgs, params, velocity, releaseAfter := applyCandidate(
		cfg.baseParams, settings.sampleRate, cfg.baseVelocity, cfg.baseReleaseAfter, cfg.defs, cand,
	)
	var bodyIR, roomL, roomR []float32
	if needsIRSynthesis(cfg.groups) {
		var err error
		bodyIR, roomL, roomR, err = synthesizeIRs(cfg, irCfgs)
		if err != nil {
			return 1.0, err
		}
		prepareIRPaths(params, bodyIR, roomL)
	}

	pairs := make([]gainPair, 0, len(cfg.targets))
	for _, t := range cfg.targets {
		mono, err := renderTarget(cfg, params, bodyIR, roomL, roomR, t.note, velocity, releaseAfter, settings)
		if err != nil {
			return 1.0, err
		}
		pairs = append(pairs, gainPair{reference: referenceFor(t, settings), candidate: mono, weight: t.weight})
	}
	return matchOutputGainRatio(pairs), nil
}

func renderCandidateWithDualIR(
	params *piano.Params,
	bodyIR []float32,
	roomIRL []float32,
	roomIRR []float32,
	note int,
	velocity int,
	sampleRate int,
	decayDBFS float64,
	decayHoldBlocks int,
	decayRelative bool,
	minDuration float64,
	maxDuration float64,
	blockSize int,
	releaseAfter float64,
) ([]float64, []float32, error) {
	if params == nil {
		return nil, nil, errors.New("nil params")
	}
	p := piano.NewPiano(sampleRate, 16, params)
	if len(bodyIR) > 0 {
		p.SetBodyIR(bodyIR)
	}
	if len(roomIRL) > 0 && len(roomIRR) > 0 {
		p.SetRoomIR(roomIRL, roomIRR)
	}
	return renderPiano(p, note, velocity, sampleRate, decayDBFS, decayHoldBlocks, decayRelative, minDuration, maxDuration, blockSize, releaseAfter)
}

func renderCandidateFromParams(
	params *piano.Params,
	note int,
	velocity int,
	sampleRate int,
	decayDBFS float64,
	decayHoldBlocks int,
	decayRelative bool,
	minDuration float64,
	maxDuration float64,
	blockSize int,
	releaseAfter float64,
) ([]float64, []float32, error) {
	if params == nil {
		return nil, nil, errors.New("nil params")
	}
	p := piano.NewPiano(sampleRate, 16, params)
	return renderPiano(p, note, velocity, sampleRate, decayDBFS, decayHoldBlocks, decayRelative, minDuration, maxDuration, blockSize, releaseAfter)
}

func renderPiano(
	p *piano.Piano,
	note int,
	velocity int,
	sampleRate int,
	decayDBFS float64,
	decayHoldBlocks int,
	decayRelative bool,
	minDuration float64,
	maxDuration float64,
	blockSize int,
	releaseAfter float64,
) ([]float64, []float32, error) {
	p.NoteOn(note, velocity)

	if decayHoldBlocks < 1 {
		decayHoldBlocks = 1
	}
	if minDuration < 0 {
		minDuration = 0
	}
	if maxDuration < minDuration {
		maxDuration = minDuration
	}

	minFrames := int(float64(sampleRate) * minDuration)
	maxFrames := int(float64(sampleRate) * maxDuration)
	releaseAtFrame := int(float64(sampleRate) * releaseAfter)
	if releaseAtFrame < 0 {
		releaseAtFrame = 0
	}
	if maxFrames < 1 {
		return nil, nil, errors.New("max duration too small")
	}

	detector := render.NewDecayDetector(decayDBFS, decayHoldBlocks, decayRelative)
	if blockSize < 16 {
		blockSize = 16
	}
	framesRendered := 0
	noteReleased := false
	stereo := make([]float32, 0, maxFrames*2)

	for framesRendered < maxFrames {
		framesToRender := blockSize
		if framesRendered+framesToRender > maxFrames {
			framesToRender = maxFrames - framesRendered
		}
		if !noteReleased && framesRendered >= releaseAtFrame {
			p.NoteOff(note)
			noteReleased = true
		}
		block := p.Process(framesToRender)
		stereo = append(stereo, block...)
		framesRendered += framesToRender

		if framesRendered >= minFrames {
			if detector.Update(block) {
				break
			}
		} else {
			detector.Track(block)
		}
	}

	return stereoToMono64(stereo), stereo, nil
}

func cloneCandidate(c candidate) candidate {
	vals := make([]float64, len(c.Vals))
	copy(vals, c.Vals)
	return candidate{Vals: vals}
}

func cloneOptimizationEval(in optimizationEval) optimizationEval {
	out := optimizationEval{
		aggregate:    in.aggregate,
		notes:        append([]noteReport(nil), in.notes...),
		metrics:      in.metrics,
		params:       cloneParams(in.params),
		velocity:     in.velocity,
		releaseAfter: in.releaseAfter,

		constraintViolated: in.constraintViolated,
	}
	if in.constraintScores != nil {
		out.constraintScores = make(map[string]float64, len(in.constraintScores))
		for k, v := range in.constraintScores {
			out.constraintScores[k] = v
		}
	}
	if in.metricValues != nil {
		out.metricValues = make(map[string]float64, len(in.metricValues))
		for k, v := range in.metricValues {
			out.metricValues[k] = v
		}
	}
	if len(in.bodyIR) > 0 {
		out.bodyIR = append([]float32(nil), in.bodyIR...)
	}
	if len(in.roomIRL) > 0 {
		out.roomIRL = append([]float32(nil), in.roomIRL...)
	}
	if len(in.roomIRR) > 0 {
		out.roomIRR = append([]float32(nil), in.roomIRR...)
	}
	return out
}

func cloneTopCandidates(in []topCandidate) []topCandidate {
	out := make([]topCandidate, len(in))
	for i := range in {
		entry := topCandidate{
			Eval:       in[i].Eval,
			Score:      in[i].Score,
			Similarity: in[i].Similarity,
			Knobs:      make(map[string]float64, len(in[i].Knobs)),
		}
		for k, v := range in[i].Knobs {
			entry.Knobs[k] = v
		}
		out[i] = entry
	}
	return out
}

func candidateFromTop(entry topCandidate, defs []knobDef, fallback candidate) candidate {
	vals := make([]float64, len(fallback.Vals))
	copy(vals, fallback.Vals)
	for i, d := range defs {
		if v, ok := entry.Knobs[d.Name]; ok {
			vals[i] = clamp(v, d.Min, d.Max)
			if d.IsInt {
				vals[i] = math.Round(vals[i])
			}
		}
	}
	return candidate{Vals: vals}
}

func candidateKey(c candidate) string {
	var b strings.Builder
	for i, v := range c.Vals {
		if i > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, "%.6g", v)
	}
	return b.String()
}

func newMayflyConfig(variant string, pop int, dims int, iters int) (*mayfly.Config, error) {
	var cfg *mayfly.Config
	switch variant {
	case "ma":
		cfg = mayfly.NewDefaultConfig()
	case "desma":
		cfg = mayfly.NewDESMAConfig()
	case "olce":
		cfg = mayfly.NewOLCEConfig()
	case "eobbma":
		cfg = mayfly.NewEOBBMAConfig()
	case "gsasma":
		cfg = mayfly.NewGSASMAConfig()
	case "hmma":
		cfg = mayfly.NewHMMAConfig()
	case "mpma":
		cfg = mayfly.NewMPMAConfig()
	case "aoblmoa":
		cfg = mayfly.NewAOBLMOAConfig()
	default:
		return nil, fmt.Errorf("unsupported variant %q", variant)
	}
	cfg.ProblemSize = dims
	cfg.LowerBound = 0.0
	cfg.UpperBound = 1.0
	cfg.MaxIterations = iters
	cfg.NPop = pop
	cfg.NPopF = pop
	cfg.NC = 2 * pop
	cfg.NM = maxInt(1, int(math.Round(0.05*float64(pop))))
	return cfg, nil
}

func reserveEval(evals *int64, maxEvals int) (int64, bool) {
	for {
		cur := atomic.LoadInt64(evals)
		if cur >= int64(maxEvals) {
			return 0, false
		}
		if atomic.CompareAndSwapInt64(evals, cur, cur+1) {
			return cur + 1, true
		}
	}
}

// currentBestCandidate snapshots the incumbent so a warm-started round can be
// seeded from it without holding the lock across the whole round.
func currentBestCandidate(state *optimizationState) candidate {
	state.mu.Lock()
	best := cloneCandidate(state.best)
	state.mu.Unlock()

	return best
}

func currentBestScore(state *optimizationState) float64 {
	state.mu.Lock()
	score := state.bestEval.aggregate
	state.mu.Unlock()
	return score
}

// updateTopCandidates records a candidate under its aggregate score. For a
// single note the aggregate is exactly metrics.Score.
func updateTopCandidates(top []topCandidate, topK int, eval int, score float64, metrics analysis.Metrics, defs []knobDef, cand candidate) []topCandidate {
	entry := topCandidate{
		Eval:       eval,
		Score:      score,
		Similarity: metrics.Similarity,
		Knobs:      make(map[string]float64, len(defs)),
	}
	for i, d := range defs {
		entry.Knobs[d.Name] = cand.Vals[i]
	}
	top = append(top, entry)
	sort.Slice(top, func(i, j int) bool {
		if top[i].Score == top[j].Score {
			return top[i].Eval < top[j].Eval
		}
		return top[i].Score < top[j].Score
	})
	if len(top) > topK {
		top = top[:topK]
	}
	return top
}

func cloneParams(src *piano.Params) *piano.Params {
	if src == nil {
		return piano.NewDefaultParams()
	}
	d := *src
	d.PerNote = make(map[int]*piano.NoteParams, len(src.PerNote))
	for k, v := range src.PerNote {
		if v == nil {
			d.PerNote[k] = nil
			continue
		}
		nv := *v
		d.PerNote[k] = &nv
	}
	return &d
}

func formatDominant(m analysis.Metrics) string {
	type comp struct {
		name   string
		weight float64
		norm   float64
	}
	comps := []comp{
		{"time", analysis.WeightTime, m.TimeNorm},
		{"env", analysis.WeightEnvelope, m.EnvelopeNorm},
		{"spec", analysis.WeightSpectral, m.SpectralNorm},
		{"decay", analysis.WeightDecay, m.DecayNorm},
	}
	best := comps[0]
	for _, c := range comps[1:] {
		if c.weight*c.norm > best.weight*best.norm {
			best = c
		}
	}
	pct := 0.0
	if m.Score > 0 {
		pct = best.weight * best.norm / m.Score * 100
	}

	label := best.name

	// When spectral dominates, show which time position and band are worst.
	if best.name == "spec" {
		// Find worst band.
		worstBand := "low"
		worstBandVal := m.SpectralLowRMSEDB
		if m.SpectralMidRMSEDB > worstBandVal {
			worstBand = "mid"
			worstBandVal = m.SpectralMidRMSEDB
		}
		if m.SpectralHighRMSEDB > worstBandVal {
			worstBand = "hi"
		}

		if len(m.SpectralPositions) > 1 {
			worst := m.SpectralPositions[0]
			for _, sp := range m.SpectralPositions[1:] {
				if sp.RMSEDB > worst.RMSEDB {
					worst = sp
				}
			}
			label = fmt.Sprintf("spec/%s@%.1fs", worstBand, worst.OffsetSec)
		} else {
			label = fmt.Sprintf("spec/%s", worstBand)
		}
	}

	return fmt.Sprintf("%s:%.0f%%", label, pct)
}
