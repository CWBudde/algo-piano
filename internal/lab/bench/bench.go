// Package bench runs pianolab fit preset across a matrix of fitting cases,
// search configurations and seeds, and renders the collected artifacts into
// docs/optimizer-benchmark.md.
//
// It exists to answer one question: does the Mayfly metaheuristic in
// pianolab fit preset actually beat trivial controls (uniform random sampling, a
// Halton low-discrepancy sequence) at the same evaluation budget? Answering it
// honestly needs independent invocations rather than one run's internal
// statistics, which is why every cell of the matrix is a separate process with
// its own seed and its own artifact directory.
package bench

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// buildTags is the tag set the driver builds pianolab fit preset with. It is recorded in
// summary.json and in the generated document because the asm kernels change
// how many evaluations fit in a given wall time.
const buildTags = "asm"

// options collects every driver flag.
type options struct {
	outDir    string
	buildDir  string
	docPath   string
	configs   string
	cases     string
	reference string
	preset    string
	maxEvals  int
	seeds     int
	seedList  string
	jobs      int
	dryRun    bool
	force     bool
	report    bool
}

// Run executes the matrix or renders its report. Arguments omit the command
// name.
func Run(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("pianolab bench", flag.ContinueOnError)
	fs.SetOutput(out)
	var opts options
	fs.StringVar(&opts.outDir, "out-dir", "out/optbench", "Root directory for run artifacts and summary.json")
	fs.StringVar(&opts.buildDir, "build-dir", "out/optbench/bin", "Directory the pianolab binary is built into")
	fs.StringVar(&opts.docPath, "doc", "docs/optimizer-benchmark.md", "Markdown document --report writes")
	fs.StringVar(&opts.configs, "configs", "", "Optional JSON file with extra search configurations to append to the matrix")
	fs.StringVar(&opts.cases, "cases", "",
		"Optional comma-separated case names to restrict the matrix to, e.g. \"sustain,attack\" (default: all)")
	fs.StringVar(&opts.reference, "reference", "reference/c4.wav", "Reference WAV passed to every run")
	fs.StringVar(&opts.preset, "preset", "assets/presets/default.json", "Base preset passed to every run")
	fs.IntVar(&opts.maxEvals, "max-evals", 1500, "Evaluation budget per run (never a time budget: runs must be comparable by eval count)")
	fs.IntVar(&opts.seeds, "seeds", 5, "Number of seeds per (case, config), numbered 1..n")
	fs.StringVar(&opts.seedList, "seed-list", "", "Explicit comma-separated seed list, e.g. \"1,7,13\" (wins over --seeds)")
	fs.IntVar(&opts.jobs, "jobs", 0, "Concurrent pianolab fit preset processes (0 = max(1, GOMAXPROCS-2))")
	fs.BoolVar(&opts.dryRun, "dry-run", false, "Print the command lines that would be executed and exit")
	fs.BoolVar(&opts.force, "force", false, "Re-run cells whose result.json already exists")
	fs.BoolVar(&opts.report, "report", false, "Skip the matrix: render the document from the existing artifacts under --out-dir")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return fmt.Errorf("unexpected argument %q", fs.Arg(0))
	}
	if opts.report {
		return runReport(opts)
	}

	return runBench(opts, out)
}

// resolveMatrix builds the case/config/seed matrix from the flags.
func resolveMatrix(opts options) ([]benchCase, []benchConfig, []int64, error) {
	cases, err := selectCases(defaultCases(), opts.cases)
	if err != nil {
		return nil, nil, nil, err
	}
	configs := defaultConfigs()
	if opts.configs != "" {
		if configs, err = loadConfigs(opts.configs); err != nil {
			return nil, nil, nil, err
		}
	}
	seeds, err := resolveSeeds(opts.seedList, opts.seeds)
	if err != nil {
		return nil, nil, nil, err
	}

	return cases, configs, seeds, nil
}

// runBench builds pianolab fit preset once and executes the whole matrix.
func runBench(opts options, out io.Writer) error {
	if opts.maxEvals < 1 {
		return fmt.Errorf("--max-evals must be >= 1, got %d", opts.maxEvals)
	}
	cases, configs, seeds, err := resolveMatrix(opts)
	if err != nil {
		return err
	}

	jobs := opts.jobs
	if jobs < 1 {
		jobs = defaultJobs()
	}

	// --dry-run must not build anything, so the binary path is only a label
	// here. It is the same path a real run would use.
	bin := filepath.Join(opts.buildDir, "pianolab")
	matOpts := matrixOptions{
		OutDir:    opts.outDir,
		MaxEvals:  opts.maxEvals,
		Reference: opts.reference,
		Preset:    opts.preset,
	}
	specs := expandMatrix(cases, configs, seeds, matOpts)

	if opts.dryRun {
		lines := []string{
			fmt.Sprintf("# go build -tags %s -buildvcs=false -o %s ./cmd/pianolab", buildTags, bin),
			fmt.Sprintf("# %d runs = %d cases x %d configs x %d seeds, %d concurrent",
				len(specs), len(cases), len(configs), len(seeds), jobs),
		}
		for _, spec := range specs {
			lines = append(lines, spec.commandLine(bin))
		}
		_, err := fmt.Fprintln(out, strings.Join(lines, "\n"))

		return err
	}

	if bin, err = buildPianoFit(opts.buildDir); err != nil {
		return err
	}

	// SIGINT stops the pool from launching further runs; in-flight processes
	// are left to finish so their result.json is complete and reusable.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	outcomes := runMatrix(ctx, bin, specs, jobs, opts.force)
	sortOutcomes(outcomes)

	sum := matrixSummary{
		GeneratedAt: time.Now().UTC().Format(time.RFC3339),
		Command:     regenerateCommand(opts),
		MaxEvals:    opts.maxEvals,
		Seeds:       seeds,
		Jobs:        jobs,
		Workers:     1,
		BuildTags:   buildTags,
		Reference:   opts.reference,
		Preset:      opts.preset,
		Runs:        outcomes,
	}
	summaryPath := filepath.Join(opts.outDir, "summary.json")
	if err := writeSummary(summaryPath, sum); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "bench: wrote %s (%d runs, %d failed)\n",
		summaryPath, len(outcomes), countFailures(outcomes))

	if ctx.Err() != nil {
		return fmt.Errorf("interrupted: the matrix is incomplete, rerun to fill the gaps")
	}

	return nil
}

// countFailures counts runs with no usable result.
func countFailures(rows []runOutcome) int {
	n := 0
	for _, r := range rows {
		if !r.OK {
			n++
		}
	}

	return n
}

// runReport regenerates the document from artifacts alone. It never builds or
// runs pianolab fit preset, so it works on an artifact tree copied from another machine.
func runReport(opts options) error {
	_, _, seeds, err := resolveMatrix(opts)
	if err != nil {
		return err
	}
	fallback := dataset{
		OutDir:    opts.outDir,
		MaxEvals:  opts.maxEvals,
		Jobs:      opts.jobs,
		Workers:   1,
		BuildTags: buildTags,
		Seeds:     seeds,
		Reference: opts.reference,
		Preset:    opts.preset,
	}
	if fallback.Jobs < 1 {
		fallback.Jobs = defaultJobs()
	}

	ds, err := loadDataset(opts.outDir, fallback)
	if err != nil {
		return err
	}
	if len(ds.Records) == 0 {
		return fmt.Errorf("no run artifacts found under %s (run the matrix first)", opts.outDir)
	}

	doc := buildDoc(ds, regenerateCommand(opts))
	if err := os.MkdirAll(filepath.Dir(opts.docPath), 0o755); err != nil {
		return fmt.Errorf("doc dir: %w", err)
	}
	if err := os.WriteFile(opts.docPath, []byte(renderMarkdown(doc)), 0o600); err != nil {
		return fmt.Errorf("write doc: %w", err)
	}
	fmt.Fprintf(os.Stderr, "bench: wrote %s from %d runs\n", opts.docPath, len(ds.Records))

	return nil
}

// regenerateCommand renders the exact command that reproduces the current
// invocation, so the generated header is actionable rather than decorative.
func regenerateCommand(opts options) string {
	parts := []string{"go", "run", "-buildvcs=false", "./cmd/pianolab", "bench", "--report"}
	if opts.outDir != "out/optbench" {
		parts = append(parts, "--out-dir", opts.outDir)
	}
	if opts.docPath != "docs/optimizer-benchmark.md" {
		parts = append(parts, "--doc", opts.docPath)
	}
	if opts.configs != "" {
		parts = append(parts, "--configs", opts.configs)
	}
	if opts.cases != "" {
		parts = append(parts, "--cases", opts.cases)
	}
	quoted := make([]string, 0, len(parts))
	for _, p := range parts {
		quoted = append(quoted, shellQuote(p))
	}

	return strings.Join(quoted, " ")
}
