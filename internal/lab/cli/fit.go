package cli

import (
	"flag"
	"fmt"
	"math"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/cwbudde/algo-piano/internal/lab/dataset"
	"github.com/cwbudde/algo-piano/internal/lab/experiment"
	"github.com/cwbudde/algo-piano/internal/lab/fit/modal"
)

type fitSettings struct {
	opts          modal.Options
	bark, release float64
	jobs          int
}

func (s *fitSettings) flags(fs *flag.FlagSet) {
	fs.Float64Var(&s.release, "release", .4, "seconds of release after key and pedal up")
	fs.Float64Var(&s.bark, "bark", 0, "upper-partial interpolation curve (0–1)")
	fs.IntVar(&s.jobs, "jobs", 1, "parallel note fits")
	fs.IntVar(&s.opts.Passes, "passes", 12, "refinement sweeps")
	fs.Float64Var(&s.opts.Duration, "duration", 6, "seconds per strike (0.2–40)")
	fs.Float64Var(&s.opts.MinHz, "min-hz", 0, "frequency floor in Hz (0 uses study defaults, use 30 for bass)")
}

func (s *fitSettings) apply(fs *flag.FlagSet, d *dataset.Prepared) error {
	supplied := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { supplied[f.Name] = true })
	if supplied["release"] {
		d.Release = s.release
	}
	if supplied["bark"] {
		d.Bark = s.bark
	}
	if !supplied["min-hz"] {
		s.opts.MinHz = d.MinHz
	}
	if !(d.Release >= 1./rate && d.Release <= 40 && d.Bark >= 0 && d.Bark <= 1 && s.opts.Duration >= .2 && s.opts.Duration <= 40 && s.jobs >= 1) {
		return fmt.Errorf("invalid release, bark, jobs or duration")
	}
	return nil
}

func slug(name string) string {
	return strings.TrimSuffix(strings.TrimSuffix(filepath.Base(name), ".gz"), ".json")
}

func fit(fs *flag.FlagSet, name string, args []string) error {
	var settings fitSettings
	settings.flags(fs)
	path := fs.String("out", "", "new bank (.json.gz), defaults to out/NAME.json.gz")
	model := fs.String("model", "modal", "fit model (modal)")
	notes := fs.String("notes", "60", "ascending pitches for explicit inputs, e.g. A2,G3,F4")
	velocities := fs.String("velocities", "80", "ascending layer velocities, e.g. 24,84,119.5")
	prepared := fs.Bool("prepared", false, "skip onset trimming and PCM scaling")
	credit := fs.String("credit", "", "recording credits for exports")
	fs.IntVar(&settings.opts.Modes, "modes", 144, "shared modes per pitch")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *model != "modal" {
		return fmt.Errorf("use fit compact or fit dwg for other models")
	}
	if *path == "" {
		*path = filepath.Join("out", slug(name)+".json.gz")
	}
	if !strings.HasSuffix(*path, ".json.gz") {
		return fmt.Errorf("--out must name a new .json.gz file")
	}
	if err := available(*path); err != nil {
		return err
	}
	var d *dataset.Prepared
	var err error
	if fs.NArg() == 0 {
		fs.Visit(func(f *flag.Flag) {
			if f.Name == "notes" || f.Name == "velocities" || f.Name == "prepared" {
				err = fmt.Errorf("--%s requires explicit audio inputs", f.Name)
			}
		})
		if err != nil {
			return err
		}
		d, err = dataset.Prepare(name)
		*prepared = true
	} else {
		d, err = explicit(name, *notes, *velocities, fs.Args())
	}
	if err != nil {
		return err
	}
	if *credit != "" {
		d.Credit = *credit
	}
	if err = settings.apply(fs, d); err != nil {
		return err
	}
	bank, err := experiment.Fit(d, *prepared, settings.opts, settings.jobs, fs.Output())
	if err != nil {
		return err
	}
	if err = experiment.WriteBank(*path, bank); err != nil {
		return err
	}
	_, err = fmt.Fprintln(fs.Output(), *path)
	return err
}

func explicit(name, notes, velocities string, files []string) (*dataset.Prepared, error) {
	d := &dataset.Prepared{Name: name, Release: .4}
	for _, s := range strings.Split(velocities, ",") {
		v, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
		if err != nil || math.IsNaN(v) || v < 1 || v > 127 || len(d.Velocities) > 0 && v <= d.Velocities[len(d.Velocities)-1] {
			return nil, fmt.Errorf("expected increasing velocities from 1 to 127, got %q", velocities)
		}
		d.Velocities = append(d.Velocities, v)
	}
	for _, s := range strings.Split(notes, ",") {
		k, err := key(s)
		if err != nil {
			return nil, err
		}
		if n := len(d.Notes); n > 0 && k <= d.Notes[n-1] {
			return nil, fmt.Errorf("notes must be strictly ascending")
		}
		d.Notes = append(d.Notes, k)
	}
	count := len(d.Velocities)
	if len(files) != count*len(d.Notes) {
		return nil, fmt.Errorf("expected %d inputs (%d notes × %d layers, soft to loud per note), got %d", count*len(d.Notes), len(d.Notes), count, len(files))
	}
	for i := range d.Notes {
		d.Files = append(d.Files, files[i*count:(i+1)*count])
	}
	return d, nil
}
