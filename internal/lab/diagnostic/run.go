// Package diagnostic holds the single-note analysis tools of pianolab.
package diagnostic

import (
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/cwbudde/algo-piano/internal/bodyiraudit"
)

// ErrGate indicates that at least one enforced distance threshold was exceeded.
var ErrGate = errors.New("distance thresholds exceeded")

type command struct {
	*flag.FlagSet
	out      io.Writer
	writeErr error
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
  body-ir-audit     Separate a body response's level from its coloration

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
	case "body-ir-audit", "body-ir":
		err = bodyiraudit.Run(args, c.out)
	default:
		return fmt.Errorf("unknown diagnostic %q", tool)
	}
	if err != nil {
		return err
	}
	return c.writeErr
}
