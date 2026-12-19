// Package cli provides the offline pianolab commands.
package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/cwbudde/algo-piano/internal/lab/bench"
	"github.com/cwbudde/algo-piano/internal/lab/dataset"
	"github.com/cwbudde/algo-piano/internal/lab/diagnostic"
	"github.com/cwbudde/algo-piano/internal/lab/fit/compact"
	"github.com/cwbudde/algo-piano/internal/lab/fit/dwg"
	"github.com/cwbudde/algo-piano/internal/lab/fit/presetmodal"
	"github.com/cwbudde/algo-piano/scripts"
)

const usage = `pianolab — offline instrument tools

  pianolab render demo SOUND [--model MODEL] [--out demo.mp3]
  pianolab render midi SOUND FILE.mid [--model MODEL] [--out performance.mp3]
  pianolab render note SOUND [--note A3] [--velocity 80] [--out note.wav]
  pianolab render preset [--preset FILE] [--note 69] [--output output.wav] [options]
  Fitted piano renders accept --dynamics balanced|normalized|measured (default balanced).
  pianolab dataset list | inspect NAME | fetch NAME | prepare NAME
  pianolab fit DATASET [--modes 144] [--jobs 1] [--out BANK.json.gz]
  pianolab fit NAME [options] --out BANK.json.gz AUDIO...
  pianolab fit compact --ref AUDIO --out PREFIX [options]
  pianolab fit dwg --reference AUDIO --output-preset FILE [options]
  pianolab fit preset --reference AUDIO --output-preset FILE [options]
  pianolab fit preset-modal [--preset FILE] [--output-preset FILE] [options]
  pianolab ir [--output FILE] [options]
  pianolab evaluate SOUND [--note A3] [--velocity 80] AUDIO
  pianolab evaluate DATASET --holdout velocity [--modes 144] [--out DIR]
  pianolab sweep DATASET [--modes 16,32,64,144] [--holdout velocity] [--out DIR]
  pianolab compare DATASET --baseline SOUND [--candidate SOUND] [--out DIR]
  pianolab report NAME|DIR
  pianolab listen NAME|DIR [--port PORT]
  pianolab serve [NAME|DIR] [--port PORT]
  pianolab diagnose TOOL [options]
  pianolab bench [--max-evals 1500] [--seeds 5] [--out-dir DIR] [--report]

Measured sounds: rhodes, glockenspiel, vibraphone-hard, vibraphone-soft,
or a path to a measured .json.gz bank.
Fitted pianos: steinway, salamander, kawai-grand, meta-upright, yamaha-c3.
Piano models: modal (default), dwg, compact.
For evaluation and comparison use piano:model, a .voice.json file or preset:FILE.
Use --baseline original to compare a candidate with the dataset recordings.

Use --help after a command for its flags. Put audio inputs after all flags.
`

// fits are the solvers with their own flags. Any other name is a dataset.
var fits = map[string]func(args []string, out io.Writer) error{
	"compact":      compact.Run,
	"dwg":          dwg.Run,
	"preset":       dwg.RunPreset,
	"preset-modal": presetmodal.Run,
}

// Run executes one command. Arguments exclude argv[0].
func Run(args []string, out io.Writer) error {
	err := run(args, out)
	if errors.Is(err, flag.ErrHelp) {
		return nil
	}
	return err
}

func run(args []string, out io.Writer) error {
	if len(args) == 0 || args[0] == "help" || help(args[0]) {
		_, err := io.WriteString(out, usage)
		return err
	}
	command := args[0]
	args = args[1:]
	switch command {
	case "dataset":
		return dataset.Run(args, out)
	case "diagnose":
		return diagnostic.Run(args, out)
	case "bench":
		return bench.Run(args, out)
	case "ir":
		return synthesizeIR(args, out)
	case "fit":
		if len(args) > 0 && fits[args[0]] != nil {
			return fits[args[0]](args[1:], out)
		}
	}
	if command == "render" {
		if len(args) == 0 || help(args[0]) {
			_, err := io.WriteString(out, usage)
			return err
		}
		if args[0] == "preset" {
			return renderPreset(args[1:], out)
		}
		if args[0] != "note" && args[0] != "demo" && args[0] != "midi" {
			return fmt.Errorf("unknown render command %q", args[0])
		}
		command += " " + args[0]
		args = args[1:]
	}
	if command == "serve" && (len(args) == 0 || strings.HasPrefix(args[0], "--port")) {
		args = append([]string{"rhodes"}, args...)
	}
	fs := flag.NewFlagSet("pianolab "+command, flag.ContinueOnError)
	fs.SetOutput(out)
	var sound string
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		sound, args = args[0], args[1:]
	}
	if sound == "" && (len(args) == 0 || !help(args[0])) {
		return fmt.Errorf("expected an instrument after %q (see pianolab --help)", command)
	}
	var err error
	switch command {
	case "render demo", "render note", "render midi":
		err = render(fs, sound, args, strings.TrimPrefix(command, "render "))
	case "fit":
		err = fit(fs, sound, args)
	case "report", "listen", "serve":
		err = view(fs, command, sound, args)
	case "compare", "sweep":
		err = study(fs, sound, args, command == "compare")
	case "evaluate":
		err = evaluate(fs, sound, args)
	default:
		return fmt.Errorf("unknown command %q", command)
	}
	return err
}

func help(s string) bool { return s == "-h" || s == "--help" }

// Accept scientific pitch notation (middle C is C4) or a MIDI number.
func key(s string) (int, error) {
	s = strings.ToUpper(strings.TrimSpace(s))
	k, err := strconv.Atoi(s)
	if err != nil && len(s) >= 2 {
		if i := strings.IndexByte("C D EF G A B", s[0]); i >= 0 && s[0] != ' ' {
			octave := s[1:]
			if len(s) > 2 {
				switch s[1] {
				case '#':
					i++
					octave = s[2:]
				case 'B':
					i--
					octave = s[2:]
				}
			}
			var n int
			n, err = strconv.Atoi(octave)
			if n < 0 || n > 8 {
				return 0, fmt.Errorf("invalid octave in %q", s)
			}
			k = (n+1)*12 + i
		}
	}
	if err != nil || k < 21 || k > 108 {
		return 0, fmt.Errorf("expected A0–C8 or MIDI 21–108, got %q", s)
	}
	return k, nil
}

func measured(sound string) ([]byte, error) {
	if strings.HasSuffix(sound, ".json.gz") {
		return os.ReadFile(sound)
	}
	if filepath.Base(sound) == sound {
		if data, err := scripts.Lab.ReadFile("struck-study/" + sound + ".json.gz"); err == nil {
			return data, nil
		}
	}
	return nil, fmt.Errorf("unknown measured sound %q (see pianolab --help)", sound)
}

func available(path string) error {
	_, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	return fmt.Errorf("keeping existing file %s, choose a new --out path", path)
}
