// Package physicalfit holds the measured, dry piano string parameters.
// See scripts/steinway-physical for the offline solvers.
package physicalfit

import (
	"compress/gzip"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"slices"
	"sync"

	"github.com/cwbudde/algo-piano/scripts/steinway-physical/full-range"
)

//go:embed dwg-rhodes.json.gz dwg.json.gz modal.json.gz dwg-salamander.json.gz modal-salamander.json.gz
var files embed.FS

type Pole struct {
	Hz, Rate float64
	X, Y     [3]float64
}

// MaxExtraOrders is the additional spatial bandwidth available to bass fits.
const MaxExtraOrders = 36

type Note struct {
	Poles []Pole
	Corr  [2]float64
	Shift [3]float64
	// Each loop stores frequency, loss rate, treble damping and stiffness.
	Loops  [3][4]float64
	Hz     [12]float64
	Rotate [2][12]float64
	Force  [3][72]float64
	// Strike level corrections indexed by MIDI velocity. Zero means unity.
	Adjust, Adjust44 [128]float64

	// Optional waveguide calibration. Zero values preserve the original fit.
	Attack     [3]float64   // radiation rise in seconds at velocities 32, 80, 127
	Spread     [3]float64   // additional high-frequency loss per second, per string
	Dispersive bool         // use a shorter allpass when the six-section fit fails
	ExtraHz    []float64    // additional strike orders starting with the thirteenth
	ExtraForce [3][]float64 // per velocity, string-major real/imaginary pairs
}

const Modes = 144

type notes = map[int]*Note

type instrument struct{ model, sound string }

type bankSet map[instrument]func() (notes, error)
type opener func(string) (fs.File, error)

var banks = newBanks(openWeb, 48, 83)

func openWeb(name string) (fs.File, error) {
	f, err := files.Open(name)
	if err != nil {
		return fullrange.OpenShared(name)
	}
	return f, nil
}

func newBanks(open opener, first, last int) bankSet {
	loader := func(model, name string) func() (notes, error) {
		return sync.OnceValues(func() (notes, error) { return read(open, model, name, first, last) })
	}
	set := bankSet{
		{"dwg", "steinway"}:     loader("dwg", "dwg"),
		{"modal", "steinway"}:   loader("modal", "modal"),
		{"dwg", "salamander"}:   loader("dwg", "dwg-salamander"),
		{"modal", "salamander"}: loader("modal", "modal-salamander"),
	}
	if first == 48 && last == 83 {
		set[instrument{"dwg", "rhodes"}] = loader("dwg", "dwg-rhodes")
	}
	// These instruments share the same source bank across builds.
	for _, sound := range []string{"kawai-grand", "meta-upright", "yamaha-c3"} {
		for _, model := range []string{"modal", "dwg"} {
			set[instrument{model, sound}] = loader(model, model+"-"+sound)
		}
	}
	return set
}

func read(open opener, model, name string, first, last int) (notes, error) {
	file, err := open(name + ".json.gz")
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
	for n := range b {
		if n < first || n > last {
			delete(b, n)
		}
	}
	for n := first; n <= last; n++ {
		v := b[n]
		if v == nil || (model == "modal" && len(v.Poles) != Modes) || (model == "dwg" && v.Hz[0] <= 0) {
			return nil, fmt.Errorf("invalid %s fit for key %d", name, n)
		}
	}
	return b, nil
}

// Bank makes the mutable modal coefficients private to the instrument.
func Bank(model, sound string, modes int, full bool) (notes, error) {
	selected := banks
	if full {
		if fullBanks == nil {
			return nil, fmt.Errorf("web fits require keys in C3–B5")
		}
		selected = fullBanks
	}
	load, ok := selected[instrument{model, sound}]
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
		b[n] = &Note{Poles: slices.Clone(v.Poles[:modes]), Corr: v.Corr, Shift: v.Shift,
			Adjust: v.Adjust, Adjust44: v.Adjust44}
	}
	return b, nil
}
