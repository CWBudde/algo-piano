package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Use the same seed-based search windows for both treatments, even when
// the unrestricted optimizer has changed the stretch of a fitted string.
type multiPeaks struct {
	offset [8]float64
	usable [8]bool
	count  int
}

func multiSpectrum(seed calibration, x []float64) multiPeaks {
	const size = 131072
	p := kit.PaddedSpectrum(x[:frames], kit.Hann(frames), size)
	// PaddedSpectrum returns power. Discard edge hits and peaks more
	// than 40 dB below the strongest bin in the measurement range.
	floor := 1e-4 * slices.Max(p[:size/4])
	var out multiPeaks
	for j := range out.offset {
		n := float64(j + 1)
		center := kit.PitchHz(seed.Key) * n * math.Sqrt((1+seed.B*n*n)/(1+seed.B)) * size / frames
		if center*math.Exp2(70./1200) >= size/4 {
			break
		}
		offset, power, interior := campaignPeak(p, center)
		out.offset[j] = offset
		out.usable[j] = interior && power >= floor && power > 0
		out.count++
	}
	return out
}

func writeMultiPeaks(b *strings.Builder, family string, c calibration, solver string, ref, sim multiPeaks) {
	fmt.Fprintf(b, "%s,%d,%d,%s", family, c.Key, c.Held, solver)
	for j := range ref.offset {
		if j < ref.count {
			fmt.Fprintf(b, ",%.10f", sim.offset[j]-ref.offset[j])
		} else {
			b.WriteByte(',')
		}
	}
	for _, s := range []multiPeaks{ref, sim} {
		b.WriteByte(',')
		for _, ok := range s.usable {
			if ok {
				b.WriteByte('1')
			} else {
				b.WriteByte('0')
			}
		}
	}
	b.WriteByte('\n')
}

// Offline only. Derive the comparison from frozen checkpoints without
// exposing pitch diagnostics to the optimizer or editing the original fits.
func TestMultiPeaks(t *testing.T) {
	out := os.Getenv("MULTI_PEAKS")
	if out == "" {
		t.Skip("offline partial diagnostics")
	}
	d, a, _ := multiData(t)
	mode := multiMode()
	parent := campaignHash(d)
	refs := make([]multiPeaks, len(d.Seed))
	for i, c := range d.Seed {
		x := a.At(c.Key - 21).Rows()[slices.Index(grandGrid, c.Held)]
		refs[i] = multiSpectrum(c, x)
	}
	var report strings.Builder
	fmt.Fprintln(&report, "family,key,held,solver,h1,h2,h3,h4,h5,h6,h7,h8,source_ok,model_ok")
	dir := os.Getenv("MULTI_FITS")
	if dir == "" {
		t.Fatal("set MULTI_FITS to a checkpoint directory")
	}
	for n, name := range mode.available(t, dir) {
		fit := mode.load(dir, n, parent)
		multiCheck(t, d.Seed, fit)
		parent = campaignHash(fit)
		lines := make([]strings.Builder, len(d.Seed))
		kit.Parallel(len(lines), 8, func(i int) {
			c := fit.Best[i].Key
			for j, solver := range []string{"modal", "dwg"} {
				sim := multiSpectrum(d.Seed[i], c.Render(c.Held, j == 1))
				writeMultiPeaks(&lines[i], name, c, solver, refs[i], sim)
			}
		})
		for i := range lines {
			report.WriteString(lines[i].String())
		}
	}
	name := "free-peaks.csv"
	if mode.locked() {
		name = "peaks.csv"
	}
	kit.Check(os.WriteFile(filepath.Join(out, name), []byte(report.String()), 0600))
}
