// Command c4-attribution partitions the 48 kHz C4 gate error without
// changing the metric, then repeats the measurement with radiation bypassed.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"

	"github.com/cwbudde/algo-piano/analysis"
	"github.com/cwbudde/algo-piano/internal/c4diag"
	"github.com/cwbudde/algo-piano/internal/fitcommon"
	"github.com/cwbudde/algo-piano/piano"
	"github.com/cwbudde/algo-piano/preset"
)

func main() {
	reference := flag.String("reference", "reference/c4.wav", "C4 reference WAV")
	flag.Parse()
	paths := flag.Args()
	if len(paths) == 0 {
		paths = []string{"assets/presets/fitted-c4-mayfly.json", "out/stages-20261212/constrained.json"}
	}
	if err := run(*reference, paths); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(reference string, paths []string) error {
	ref, sr, err := fitcommon.ReadWAVMono(reference)
	if err != nil {
		return err
	}
	ref, err = fitcommon.ResampleIfNeeded(ref, sr, c4diag.Rate)
	if err != nil {
		return err
	}
	var reports []c4diag.Report
	for _, path := range paths {
		params, err := preset.LoadJSON(path)
		if err != nil {
			return err
		}
		piano.ApplyDefaultRoomIR(params)
		for _, ir := range []string{params.BodyIRWavPath, params.RoomIRWavPath, params.IRWavPath} {
			if ir != "" {
				if _, err := os.Stat(ir); err != nil {
					return err
				}
			}
		}
		var duration int
		for _, route := range []string{"full", "dry"} {
			audio := c4diag.Render(*params, 60, 118, route == "dry", duration)
			duration = len(audio)
			m, t := analysis.CompareWithSpectralTrace(ref, audio, c4diag.Rate, analysis.Options{MIDINote: 60})
			r := c4diag.Summarize(t)
			r.Preset, r.Route, r.RMSE, r.Lag, r.Frames = path, route, m.SpectralRMSEDB, m.LagSamples, m.AlignedFrames
			if len(t.Frames) == 0 || math.Abs(math.Hypot(r.Below, r.Above)-r.RMSE) > 1e-8 {
				return fmt.Errorf("%s %s: spectral attribution failed", path, route)
			}
			reports = append(reports, r)
		}
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(reports)
}
