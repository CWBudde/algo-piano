// Package physicalfit holds the measured, dry Steinway B string parameters.
// See scripts/steinway-physical for the offline solvers.
package physicalfit

import (
	"compress/gzip"
	"embed"
	"encoding/json"
	"fmt"
	"slices"
	"sync"
)

//go:embed dwg.json.gz modal.json.gz
var files embed.FS

type Pole struct {
	Hz, Rate float64
	X, Y     [3]float64
}

type Note struct {
	Poles []Pole
	Corr  [2]float64
	Shift [3]float64
	// Each loop stores frequency, loss rate, treble damping and stiffness.
	Loops            [3][4]float64
	Hz               [12]float64
	Rotate           [2][12]float64
	Force            [3][72]float64
	Adjust, Adjust44 [128]float64
}

const Modes = 144

type notes = map[int]*Note

var loadDWG = sync.OnceValues(func() (notes, error) { return read("dwg") })
var loadModal = sync.OnceValues(func() (notes, error) { return read("modal") })

func read(name string) (notes, error) {
	file, err := files.Open(name + ".json.gz")
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	z, err := gzip.NewReader(file)
	if err != nil {
		return nil, err
	}
	defer func() { _ = z.Close() }()
	var b notes
	if err = json.NewDecoder(z).Decode(&b); err != nil {
		return nil, err
	}
	for n := 48; n <= 83; n++ {
		v := b[n]
		if v == nil || (name == "modal" && len(v.Poles) != Modes) || (name == "dwg" && v.Hz[0] <= 0) {
			return nil, fmt.Errorf("invalid %s fit for key %d", name, n)
		}
	}
	return b, nil
}

// Bank makes the mutable modal coefficients private to the instrument.
func Bank(model string, modes int) (notes, error) {
	if model == "dwg" {
		return loadDWG()
	}
	if model != "modal" || modes < 3 || modes > Modes {
		return nil, fmt.Errorf("invalid physical voice %q or mode count %d", model, modes)
	}
	src, err := loadModal()
	if err != nil {
		return nil, err
	}
	b := make(notes, len(src))
	for n, v := range src {
		b[n] = &Note{Poles: slices.Clone(v.Poles[:modes]), Corr: v.Corr, Shift: v.Shift}
	}
	return b, nil
}
