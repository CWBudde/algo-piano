//go:build offline

// Package contact compares hammer substeps for isolated C4 strikes.
package contact

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"math/cmplx"
	"os"
	"path/filepath"
	"time"

	"github.com/cwbudde/algo-piano/analysis"
	"github.com/cwbudde/algo-piano/internal/fitcommon"
	"github.com/cwbudde/algo-piano/internal/hammerstudy"
	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/piano"
)

type result struct {
	Name string `json:"name"`
	piano.ContactStats
	PartialPower [8]float64 `json:"initial_partial_power"`
	Rise         float64    `json:"rise_ms"`
	Decay        float64    `json:"decay_db_per_second"`
	RenderFactor float64    `json:"wall_seconds_per_audio_second"`
}

// Run executes the study step with its own flags.
func Run(args []string) {
	fs := flag.NewFlagSet("studies c4 contact", flag.ExitOnError)
	dir := fs.String("out", "out/contact-reference", "output directory for convergence reports and stereo WAVs")
	_ = fs.Parse(args) // ExitOnError
	kit.Check(run(*dir))
}

func run(dir string) error {
	rig, err := hammerstudy.Load()
	if err != nil {
		return err
	}
	var results []result
	for _, velocity := range []int{32, 76, 118} {
		var takes []hammerstudy.Take
		for _, path := range []string{"dry", "full"} {
			for _, steps := range []int{0, 1, 2, 4} {
				p, err := rig.Engine(path, rig.Contact())
				if err != nil {
					return err
				}
				stats, err := p.StudyContact(steps)
				if err != nil {
					return err
				}
				start := time.Now()
				samples := hammerstudy.Render(p, velocity)
				factor := time.Since(start).Seconds() * 2 * hammerstudy.Rate / float64(len(samples))
				name := fmt.Sprintf("%s-v%d-%dx", path, velocity, steps)
				t, err := hammerstudy.Measure(name, rig.Contact(), samples)
				if err != nil {
					return err
				}
				takes = append(takes, t)
				mono := fitcommon.StereoToMono64(samples)
				// Self comparison fixes lag at zero for each onset.
				m := analysis.CompareWithOptions(mono, mono, hammerstudy.Rate, analysis.Options{SkipPartials: true})
				results = append(results, result{
					Name: name, ContactStats: *stats,
					PartialPower: power(mono[:hammerstudy.Rate/50]),
					Rise:         m.CandRiseTimeMS, Decay: m.CandDecayDBPerS,
					RenderFactor: factor,
				})
			}
		}
		if err := hammerstudy.Save(filepath.Join(dir, fmt.Sprintf("v%d", velocity)), takes); err != nil {
			return err
		}
	}
	data, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "convergence.json"), append(data, '\n'), 0644)
}

// Hann-weighted projections at nominal C4 harmonics over the first 20 ms.
// Coherent gain normalization gives A²/2 for an isolated sinusoid of peak A.
func power(mono []float64) (out [8]float64) {
	const c4 = 261.6255653005986
	for k := range out {
		var z complex128
		var weight float64
		for i, s := range mono {
			w := 0.5 - 0.5*math.Cos(2*math.Pi*float64(i)/float64(len(mono)-1))
			z += cmplx.Rect(w*s, -2*math.Pi*float64(k+1)*c4*float64(i)/hammerstudy.Rate)
			weight += w
		}
		a := cmplx.Abs(z) / weight
		out[k] = 2 * a * a
	}
	return out
}
