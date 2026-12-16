package cli

import (
	"encoding/json"
	"flag"
	"fmt"
	"strings"

	metrics "github.com/cwbudde/algo-piano/internal/lab/evaluate"
)

func evaluate(fs *flag.FlagSet, sound string, args []string) error {
	for _, arg := range args {
		if arg == "--holdout" || arg == "-holdout" || strings.HasPrefix(arg, "--holdout=") || strings.HasPrefix(arg, "-holdout=") {
			return study(fs, sound, append([]string{"--modes", "144"}, args...), false)
		}
	}
	fs.Usage = func() {
		_, _ = fmt.Fprintln(fs.Output(), "pianolab evaluate SOUND [flags] AUDIO\npianolab evaluate DATASET --holdout velocity [sweep flags, default 144 modes]")
		fs.PrintDefaults()
	}
	pitch := fs.String("note", "60", "pitch (MIDI or scientific notation)")
	velocity := fs.Float64("velocity", 80, "velocity 1–127, including fractional anchors")
	prepared := fs.Bool("prepared", false, "skip reference trim and PCM scaling")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return fmt.Errorf("expected one reference recording after flags")
	}
	k, err := key(*pitch)
	if err != nil {
		return err
	}
	if !(*velocity >= 1 && *velocity <= 127) {
		return fmt.Errorf("expected velocity 1–127")
	}
	c, err := candidate(sound)
	if err != nil {
		return err
	}
	x, err := recording(fs.Arg(0), *prepared)
	if err != nil {
		return err
	}
	y, err := c.Render(k, *velocity, min(len(x), 10*rate))
	if err != nil {
		return err
	}
	result, err := metrics.Compare(x, y)
	if err != nil {
		return err
	}
	return json.NewEncoder(fs.Output()).Encode(result)
}
