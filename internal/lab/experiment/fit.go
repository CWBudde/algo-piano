// Package experiment runs repeatable measured modal fits over isolated strikes.
package experiment

import (
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/cwbudde/algo-piano/internal/lab/dataset"
	"github.com/cwbudde/algo-piano/internal/lab/fit/modal"
	"github.com/cwbudde/algo-piano/internal/lab/performance"
)

// Bump when solver changes affect the resulting coefficients.
const solverVersion = "modal-v1"

// Fit computes one joint fit per pitch. Each worker holds one note's samples.
func Fit(d *dataset.Prepared, prepared bool, opts modal.Options, jobs int, log io.Writer) (*performance.Bank, error) {
	if jobs < 1 || len(d.Notes) == 0 || len(d.Files) != len(d.Notes) || len(d.Velocities) == 0 {
		return nil, fmt.Errorf("invalid job count or empty dataset")
	}
	bank := &performance.Bank{Name: d.Name, Credit: d.Credit, Bark: d.Bark, Velocities: d.Velocities, Zones: make([]performance.Zone, len(d.Notes))}
	for i, n := range d.Notes {
		if len(d.Files[i]) != len(d.Velocities) {
			return nil, fmt.Errorf("MIDI %d: inconsistent velocity count", n)
		}
		high := 108
		if i+1 < len(d.Notes) {
			high = (n + d.Notes[i+1]) / 2
		}
		bank.Zones[i] = performance.Zone{Root: n, High: high, Release: d.Release}
	}
	dir, err := os.UserCacheDir()
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(filepath.Clean(dir)+"/", "/mnt/Projekte/") {
		return nil, fmt.Errorf("set XDG_CACHE_HOME to a system drive directory")
	}
	dir = filepath.Join(dir, "pianolab", "fits", solverVersion)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	var mu sync.Mutex
	var wg sync.WaitGroup
	var failure error
	next, done := 0, 0
	for range min(jobs, len(d.Notes)) {
		wg.Go(func() {
			for {
				mu.Lock()
				if failure != nil || next == len(d.Notes) {
					mu.Unlock()
					return
				}
				i := next
				next++
				mu.Unlock()
				poles, hit, err := fitNote(dir, d.Files[i], prepared, opts)
				mu.Lock()
				if failure == nil {
					if err != nil {
						failure = fmt.Errorf("MIDI %d: %w", d.Notes[i], err)
					} else {
						bank.Zones[i].Poles = poles
						done++
						status := "fitted"
						if hit {
							status = "cached"
						}
						_, failure = fmt.Fprintf(log, "%s MIDI %d (%d/%d), %d layers, %d modes\n", status, d.Notes[i], done, len(d.Notes), len(d.Velocities), opts.Modes)
					}
				}
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	if failure != nil {
		return nil, failure
	}
	return bank, bank.Validate()
}

// Hash the actual ordered inputs and all solver parameters. Playback settings
// (bark, release, velocity mapping and room) never affect the solver.
func fitNote(dir string, files []string, prepared bool, opts modal.Options) ([]modal.Pole, bool, error) {
	h := sha256.New()
	if err := json.NewEncoder(h).Encode(opts); err != nil {
		return nil, false, err
	}
	layers := make([][]float64, len(files))
	for l, path := range files {
		x, err := dataset.Recording(path, prepared)
		if err != nil {
			return nil, false, err
		}
		layers[l] = x
		if err := binary.Write(h, binary.LittleEndian, uint64(len(x))); err != nil {
			return nil, false, err
		}
		if err := binary.Write(h, binary.LittleEndian, x); err != nil {
			return nil, false, err
		}
	}
	path := filepath.Join(dir, fmt.Sprintf("%x.json", h.Sum(nil)))
	var ps []modal.Pole
	if data, err := os.ReadFile(path); err == nil && json.Unmarshal(data, &ps) == nil && len(ps) == opts.Modes && len(ps) > 0 {
		valid := true
		for _, p := range ps {
			if len(p.X) != len(files) || len(p.Y) != len(files) || p.Hz <= 0 || p.Rate <= 0 {
				valid = false
				break
			}
		}
		if valid {
			return ps, true, nil
		}
	}
	ps, err := modal.Fit(layers, opts)
	if err != nil {
		return nil, false, err
	}
	f, err := os.CreateTemp(dir, ".fit-*")
	if err != nil {
		return nil, false, err
	}
	defer func() { _ = os.Remove(f.Name()) }()
	if err := errors.Join(json.NewEncoder(f).Encode(ps), f.Close()); err != nil {
		return nil, false, err
	}
	return ps, false, os.Rename(f.Name(), path)
}

// WriteBank publishes a fitted bank to a new file, never replacing an existing fit.
func WriteBank(path string, b *performance.Bank) error {
	if err := b.Validate(); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0644)
	if err != nil {
		return err
	}
	gz := gzip.NewWriter(f)
	if err := errors.Join(json.NewEncoder(gz).Encode(b), gz.Close(), f.Close()); err != nil {
		return errors.Join(err, os.Remove(path))
	}
	return nil
}

// Split excludes alternate interior layers from the training set. Endpoints
// are retained even for an even layer count. No held-out audio reaches Fit.
func Split(d *dataset.Prepared) (train, test *dataset.Prepared, err error) {
	for _, row := range d.Files {
		if len(row) != len(d.Velocities) {
			return nil, nil, fmt.Errorf("incomplete velocity row")
		}
	}
	if len(d.Velocities) < 3 {
		return nil, nil, fmt.Errorf("velocity holdout requires at least three layers")
	}
	subset := func(held bool) *dataset.Prepared {
		part := *d
		part.Velocities = nil
		part.Files = make([][]string, len(d.Files))
		for j, v := range d.Velocities {
			if (j%2 == 1 && j < len(d.Velocities)-1) != held {
				continue
			}
			part.Velocities = append(part.Velocities, v)
			for i, files := range d.Files {
				part.Files[i] = append(part.Files[i], files[j])
			}
		}
		return &part
	}
	return subset(false), subset(true), nil
}
