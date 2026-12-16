// Package diagnostic exposes the historical single-note analysis commands.
package diagnostic

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
)

// ErrGate indicates that at least one enforced distance threshold was exceeded.
var ErrGate = errors.New("distance thresholds exceeded")

type command struct {
	*flag.FlagSet
	out      io.Writer
	writeErr error
	legacy   bool
}

// Run executes a named diagnostic with its own flag set. Warnings are kept
// separate from stdout so JSON output can be piped to other tools.
func Run(args []string, out io.Writer) error {
	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" || args[0] == "help" {
		_, err := fmt.Fprint(out, `Usage: pianolab diagnose <tool> [flags]

  piano-distance    Compare a reference with a WAV or rendered preset
  spectral-compare  Inspect spectral error by time window and frequency band
  piano-string-fit  Infer initial DWG or modal settings from an isolated note
  c4-attribution    Partition C4 gate error for full and dry rendering

Use <tool> --help for options.
`)
		return err
	}
	c := command{FlagSet: flag.NewFlagSet(args[0], flag.ContinueOnError), out: out}
	c.SetOutput(out)
	err := c.run(args[0], args[1:])
	if errors.Is(err, flag.ErrHelp) {
		return nil
	}
	return err
}

func (c *command) printf(format string, args ...any) {
	if c.writeErr == nil {
		_, c.writeErr = fmt.Fprintf(c.out, format, args...)
	}
}

func (c *command) run(tool string, args []string) error {
	var err error
	switch tool {
	case "piano-distance", "distance":
		err = c.distance(args)
	case "spectral-compare", "spectral":
		err = c.spectral(args)
	case "piano-string-fit", "string-fit":
		err = c.stringFit(args)
	case "c4-attribution", "c4":
		err = c.attribution(args)
	default:
		return fmt.Errorf("unknown diagnostic %q", tool)
	}
	if err != nil {
		return err
	}
	return c.writeErr
}

// Legacy runs an original standalone entry point, including its help, flag
// failure, and threshold-gate exit conventions.
func Legacy(tool string) int {
	c := command{FlagSet: flag.NewFlagSet(os.Args[0], flag.ExitOnError), out: os.Stdout, legacy: true}
	err := c.run(tool, os.Args[1:])
	switch {
	case err == nil, errors.Is(err, flag.ErrHelp):
		return 0
	case errors.Is(err, ErrGate):
		return 2
	default:
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
}
