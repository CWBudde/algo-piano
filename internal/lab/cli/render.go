package cli

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/cwbudde/algo-piano/dynamics"
	"github.com/cwbudde/algo-piano/internal/lab/export"
	"github.com/cwbudde/algo-piano/internal/lab/performance"
	"github.com/cwbudde/algo-piano/scripts"
)

func render(fs *flag.FlagSet, sound string, args []string, kind string) error {
	demo := kind == "demo"
	note := kind == "note"
	var midiPath string
	if kind == "midi" && len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		midiPath, args = args[0], args[1:]
	}
	model := fs.String("model", "", "measured for struck banks, modal/dwg/compact for acoustic pianos")
	defaultMode := "original"
	if performance.IsPiano(sound) {
		defaultMode = dynamics.Defaults().Mode
	}
	response := fs.String("dynamics", defaultMode, "fitted piano velocity response: balanced, normalized or measured")
	path := fs.String("out", "", "new WAV, MP3 or FLAC file under out/ by default")
	room := fs.Bool("room", !note, "apply the stereo comparison room")
	normalize := fs.Bool("normalize", !note, "target -17.6 LUFS with true peak protection")
	var reuse bool
	if demo {
		fs.BoolVar(&reuse, "reuse", false, "return an existing default demo path without checking its contents")
	}
	var pitch string
	var vel int
	var seconds float64
	if note {
		fs.StringVar(&pitch, "note", "60", "pitch (MIDI or scientific notation)")
		fs.IntVar(&vel, "velocity", 80, "MIDI velocity 1–127")
		fs.Float64Var(&seconds, "duration", 6, "seconds to hold the note (up to 40)")
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	if kind == "midi" && midiPath == "" {
		return fmt.Errorf("expected a MIDI path before flags")
	}
	if fs.NArg() != 0 {
		return fmt.Errorf("unexpected argument %q", fs.Arg(0))
	}
	if *model == "" || *model == "modal" {
		*model = "modal"
		if !performance.IsPiano(sound) {
			*model = "measured"
		}
	}
	switch *response {
	case "original":
	case "normalized", "measured", "balanced":
		if !performance.IsPiano(sound) {
			return fmt.Errorf("--dynamics %s requires a fitted acoustic piano", *response)
		}
	default:
		return fmt.Errorf("unknown dynamics mode %q", *response)
	}
	var data []byte
	var err error
	if *model == "measured" {
		data, err = measured(sound)
		if err != nil {
			return err
		}
	}
	slug := strings.TrimSuffix(filepath.Base(sound), ".json.gz")
	label := *model
	if label == "measured" {
		label = "modal"
	}
	stem := fmt.Sprintf("algo-piano-%s-%s", slug, label)
	if *response != "original" {
		stem += "-" + *response
		label += ", " + *response + " dynamics"
	}
	var k int
	if note {
		k, err = key(pitch)
		if err != nil {
			return err
		}
		if vel < 1 || vel > 127 || !(seconds >= 1./48000 && seconds <= 40) {
			return fmt.Errorf("invalid velocity or duration")
		}
	}
	if *path == "" {
		filename := stem + "-rachmaninoff.mp3"
		if midiPath != "" {
			filename = stem + "-" + strings.TrimSuffix(filepath.Base(midiPath), filepath.Ext(midiPath)) + ".mp3"
		}
		if note {
			filename = fmt.Sprintf("%s-%d-v%d.wav", stem, k, vel)
		}
		*path = filepath.Join("out", filename)
		if reuse {
			if info, err := os.Stat(*path); err == nil && info.Mode().IsRegular() {
				_, err = fmt.Fprintf(fs.Output(), "Existing render: %s (choose a new output to render again)\n", *path)
				return err
			}
		}
	}
	if err := available(*path); err != nil {
		return err
	}
	inst, err := performance.New(sound, *model, data)
	if err != nil {
		return err
	}
	if performance.IsPiano(sound) {
		s := dynamics.Defaults()
		s.Mode = *response
		if err := inst.SetDynamics(s); err != nil {
			return err
		}
	}
	opts := export.Options{Report: fs.Output(), Room: *room, Normalize: *normalize, Title: inst.Name, Credit: inst.Credit}
	var audio []float32
	if midiPath != "" {
		f, err := os.Open(midiPath)
		if err != nil {
			return err
		}
		defer func() { _ = f.Close() }()
		opts.Title = filepath.Base(midiPath) + " (" + inst.Name + ")"
		audio, err = inst.MIDI(f)
		if err != nil {
			return err
		}
	} else if demo {
		score, err := scripts.Lab.ReadFile("kawai-dwg/listen/prelude.txt")
		if err != nil {
			return err
		}
		opts.Composer = "Sergei Rachmaninoff"
		opts.Title = fmt.Sprintf("Prelude in C-sharp minor, Op. 3 No. 2 (Opening, %s, %s)", inst.Name, label)
		audio, err = inst.Prelude(bytes.NewReader(score))
		if err != nil {
			return err
		}
	} else {
		audio, err = inst.Note(k, vel, seconds)
		if err != nil {
			return err
		}
	}
	if err = export.Write(*path, audio, opts); err != nil {
		return err
	}
	if !*normalize {
		_, err = fmt.Fprintln(fs.Output(), *path)
		return err
	}
	return nil
}
