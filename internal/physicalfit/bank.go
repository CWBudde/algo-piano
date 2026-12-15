// Package physicalfit holds the measured, dry Steinway B and Yamaha C5 string parameters.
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

//go:embed dwg.json.gz modal.json.gz dwg-salamander.json.gz modal-salamander.json.gz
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

type instrument struct{ model, sound string }

var banks = map[instrument]func() (notes, error){
	{"dwg", "steinway"}:     loader("dwg", "dwg"),
	{"modal", "steinway"}:   loader("modal", "modal"),
	{"dwg", "salamander"}:   loader("dwg", "dwg-salamander"),
	{"modal", "salamander"}: loader("modal", "modal-salamander"),
}

func loader(model, name string) func() (notes, error) {
	return sync.OnceValues(func() (notes, error) { return read(model, name) })
}

func read(model, name string) (notes, error) {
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
		if v == nil || (model == "modal" && len(v.Poles) != Modes) || (model == "dwg" && v.Hz[0] <= 0) {
			return nil, fmt.Errorf("invalid %s fit for key %d", name, n)
		}
	}
	return b, nil
}

// Bank makes the mutable modal coefficients private to the instrument.
func Bank(model, sound string, modes int) (notes, error) {
	load, ok := banks[instrument{model, sound}]
	if !ok {
		return nil, fmt.Errorf("unknown physical model %q or sound %q", model, sound)
	}
	if model == "dwg" {
		return load()
	}
	if modes < 3 || modes > Modes {
		return nil, fmt.Errorf("invalid modal mode count %d", modes)
	}
	src, err := load()
	if err != nil {
		return nil, err
	}
	b := make(notes, len(src))
	for n, v := range src {
		b[n] = &Note{Poles: slices.Clone(v.Poles[:modes]), Corr: v.Corr, Shift: v.Shift}
	}
	return b, nil
}
