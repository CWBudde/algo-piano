// Command studies runs the steps of the offline piano studies in scripts.
//
// Every study keeps its notes, shell drivers and templates under scripts. The
// steps read and write files in the working directories given as arguments.
package main

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/bridge"
	"github.com/cwbudde/algo-piano/internal/study/c4"
	"github.com/cwbudde/algo-piano/internal/study/compactbank"
	"github.com/cwbudde/algo-piano/internal/study/decay"
	"github.com/cwbudde/algo-piano/internal/study/globalfit"
	"github.com/cwbudde/algo-piano/internal/study/keyboard"
	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/mx100a"
	"github.com/cwbudde/algo-piano/internal/study/physical"
	"github.com/cwbudde/algo-piano/internal/study/pnc"
	"github.com/cwbudde/algo-piano/internal/study/prediction/d7report"
	"github.com/cwbudde/algo-piano/internal/study/prediction/reports"
	"github.com/cwbudde/algo-piano/internal/study/prediction/summary"
	"github.com/cwbudde/algo-piano/internal/study/strikecheck"
	"github.com/cwbudde/algo-piano/internal/study/struck"
)

var studies = map[string]map[string]func(args []string){
	"keyboard":    keyboard.Steps,
	"prediction":  predictionSteps(),
	"overlay":     kit.OverlaySteps,
	"bridge":      bridge.Steps,
	"c4":          c4.Steps,
	"compact":     compactbank.Steps,
	"struck":      struck.Steps,
	"decay":       decay.Steps,
	"global":      globalfit.Steps,
	"mx100a":      mx100a.Steps,
	"pnc":         pnc.Steps,
	"physical":    physical.Steps,
	"strikecheck": strikecheck.Steps,
}

func predictionSteps() map[string]func([]string) {
	steps := maps.Clone(reports.Steps)
	for _, group := range []map[string]func([]string){summary.Steps, d7report.Steps} {
		for name, run := range group {
			if _, exists := steps[name]; exists {
				panic("duplicate prediction step " + name)
			}
			steps[name] = run
		}
	}
	return steps
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "studies:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) < 2 || studies[args[0]] == nil || studies[args[0]][args[1]] == nil {
		fmt.Fprintln(os.Stderr, "usage: studies STUDY STEP [arguments]")
		for _, s := range slices.Sorted(maps.Keys(studies)) {
			fmt.Fprintln(os.Stderr, " ", s, slices.Sorted(maps.Keys(studies[s])))
		}
		return errors.New("unknown study or step")
	}
	return kit.Run(func() { studies[args[0]][args[1]](args[2:]) })
}
