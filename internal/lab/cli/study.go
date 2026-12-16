package cli

import (
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/cwbudde/algo-piano/internal/lab/dataset"
	"github.com/cwbudde/algo-piano/internal/lab/experiment"
	"github.com/cwbudde/algo-piano/internal/lab/fit/compact"
	"github.com/cwbudde/algo-piano/internal/lab/performance"
	"github.com/cwbudde/algo-piano/internal/lab/report"
	"github.com/cwbudde/algo-piano/piano"
	"github.com/cwbudde/algo-piano/preset"
)

func mono(audio []float32) []float64 {
	x := make([]float64, len(audio)/2)
	for i := range x {
		x[i] = .5 * (float64(audio[2*i]) + float64(audio[2*i+1]))
	}
	return x
}

func candidate(id string) (report.Candidate, error) {
	if strings.HasSuffix(id, ".voice.json") {
		render, err := compact.LoadStrike(id)
		return report.Candidate{Label: filepath.Base(id), Render: render}, err
	}
	if path, ok := strings.CutPrefix(id, "preset:"); ok {
		params, err := preset.LoadJSON(path)
		if err != nil {
			return report.Candidate{}, err
		}
		params.RoomWetMix = 0
		params.Limiter.Enabled = false
		player := piano.NewPiano(rate, 1, params)
		return report.Candidate{Label: filepath.Base(path), Render: func(key int, vel float64, n int) ([]float64, error) {
			if key < params.MinNote || key > params.MaxNote {
				return nil, fmt.Errorf("key %d outside preset range", key)
			}
			player.Reset()
			player.NoteOn(key, int(math.Round(vel)))
			buf := make([]float32, 2*n)
			for i := 0; i < len(buf); i += 256 {
				player.ProcessInto(buf[i:min(i+256, len(buf))])
			}
			return mono(buf), nil
		}}, nil
	}
	sound, model, hasModel := strings.Cut(id, ":")
	if performance.IsPiano(sound) {
		if !hasModel {
			model = "modal"
		}
		inst, err := performance.New(sound, model, nil)
		if err != nil {
			return report.Candidate{}, err
		}
		return report.Candidate{Label: inst.Name + " " + model, Credit: inst.Credit, Render: func(key int, vel float64, n int) ([]float64, error) {
			audio, err := inst.Note(key, int(math.Round(vel)), float64(n)/rate)
			if err != nil {
				return nil, err
			}
			return mono(audio), nil
		}}, nil
	}
	data, err := measured(id)
	if err != nil {
		return report.Candidate{}, err
	}
	bank, err := performance.DecodeBank(data)
	if err != nil {
		return report.Candidate{}, err
	}
	return report.Candidate{Label: slug(id), Credit: bank.Credit, Render: bank.RenderStrike}, nil
}

func study(fs *flag.FlagSet, name string, args []string, compare bool) error {
	dir := fs.String("out", "", "new study directory (default out/lab/NAME)")
	var settings fitSettings
	var baseline, other, counts, holdout string
	if compare {
		fs.StringVar(&baseline, "baseline", "", "first bank or piano:model")
		fs.StringVar(&other, "candidate", name, "second bank or piano:model")
	} else {
		settings.flags(fs)
		fs.StringVar(&counts, "modes", "16,32,64,144", "comma-separated mode counts")
		fs.StringVar(&holdout, "holdout", "none", "none or velocity (alternate interior layers)")
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return fmt.Errorf("unexpected argument %q", fs.Arg(0))
	}
	if *dir == "" {
		*dir = filepath.Join("out", "lab", slug(name))
	}
	if err := available(*dir); err != nil {
		return err
	}
	var candidates []report.Candidate
	var modes []int
	if compare {
		if baseline == "" {
			return fmt.Errorf("specify --baseline SOUND or BANK.json.gz")
		}
		ids := []string{baseline, other}
		if baseline == "original" {
			ids = ids[1:]
		}
		for _, id := range ids {
			c, err := candidate(id)
			if err != nil {
				return err
			}
			candidates = append(candidates, c)
		}
		if len(candidates) == 2 {
			candidates[0].Label = "Baseline · " + candidates[0].Label
			candidates[1].Label = "Candidate · " + candidates[1].Label
		}
	} else {
		if holdout != "none" && holdout != "velocity" {
			return fmt.Errorf("use --holdout velocity or none")
		}
		seen := map[int]bool{}
		for _, part := range strings.Split(counts, ",") {
			n, err := strconv.Atoi(strings.TrimSpace(part))
			if err != nil || n < 1 || seen[n] {
				return fmt.Errorf("expected distinct positive mode counts")
			}
			seen[n] = true
			modes = append(modes, n)
		}
	}
	d, err := dataset.Prepare(name)
	if err != nil {
		return err
	}
	train, test := d, d
	protocol := "Bank comparison"
	if !compare {
		if err = settings.apply(fs, d); err != nil {
			return err
		}
		protocol = "Fitted strikes"
		if holdout == "velocity" {
			train, test, err = experiment.Split(d)
			if err != nil {
				return err
			}
			protocol = "Held-out velocities"
		}
	}
	for _, n := range modes {
		settings.opts.Modes = n
		bank, err := experiment.Fit(train, true, settings.opts, settings.jobs, fs.Output())
		if err != nil {
			return err
		}
		candidates = append(candidates, report.Candidate{Label: fmt.Sprintf("%d modes", n), Credit: bank.Credit, Render: bank.RenderStrike})
	}
	return report.Build(*dir, test, protocol, candidates, fs.Output())
}

func view(fs *flag.FlagSet, command, name string, args []string) error {
	var port int
	if command != "report" {
		fs.IntVar(&port, "port", 0, "localhost port (0 selects a free port)")
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return fmt.Errorf("unexpected argument %q", fs.Arg(0))
	}
	dir := name
	if _, err := os.Stat(filepath.Join(dir, "index.html")); os.IsNotExist(err) {
		dir = filepath.Join("out", "lab", slug(name))
	}
	if command == "report" {
		f, err := os.Open(filepath.Join(dir, "summary.txt"))
		if err != nil {
			return err
		}
		defer func() { _ = f.Close() }()
		_, err = io.Copy(fs.Output(), f)
		return err
	}
	return report.Serve(dir, port, command == "listen", fs.Output())
}
