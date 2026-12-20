package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/globalfit"
	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Summarize signed pairwise offsets. Use the same stretch prior on both
// signals, so it only locates search windows and cancels in each difference.
func upperOffsets(c calibration, a, b []float64) (float64, float64) {
	const size = 131072
	spectrum := func(x []float64) []float64 { return kit.PaddedSpectrum(x[:frames], kit.Hann(frames), size) }
	p, q := spectrum(a), spectrum(b)
	var diff []float64
	for n := 2.; n <= 8; n++ {
		center := kit.PitchHz(c.Key) * n * math.Sqrt((1+c.B*n*n)/(1+c.B)) * size / frames
		diff = append(diff, peakOffset(q, center)-peakOffset(p, center))
	}
	median := kit.Median(diff)
	for j := range diff {
		diff[j] = math.Abs(diff[j] - median)
	}
	return median, kit.Median(diff)
}

func TestIdentificationAudit(t *testing.T) {
	dir := os.Getenv("IDENTIFY_AUDIT")
	if dir == "" {
		t.Skip("offline score diagnostics")
	}
	a, refs, _ := campaignInput(os.Getenv("IOWA_DIR"), os.Getenv("IOWA_CENTRAL"), false)
	var bass, info strings.Builder
	fmt.Fprintln(&bass, "midi,held,solver,h1_signed_cents,upper_signed_cents,upper_mad_cents")
	fmt.Fprintln(&info, "family,midi,held,solver,brightness_db,shape,usable_tracks_min")
	for n, family := range identificationStages {
		var snap savedRound
		data, err := os.ReadFile(filepath.Join(dir, fmt.Sprintf("round-%02d.json", n)))
		if os.IsNotExist(err) && n > 0 {
			break
		}
		kit.Check(err)
		kit.Check(json.Unmarshal(data, &snap))
		r := snap.Round
		if r.Input != firstCampaignInput || r.Family != family || snap.Digest != campaignHash(r) {
			t.Fatal("mismatched audit input")
		}
		for i, c := range r.Keys {
			l := slices.Index(grandGrid, c.Held)
			x := a.At(c.Key - 21).Rows()[l][:frames]
			target := attackView(globalfit.FrameSpectra(x[:attackSamples]))
			usable := 12
			for j, v := range grandGrid {
				if v != c.Held {
					usable = min(usable, len(lossTracks(c, refs[c.Key][j])))
				}
			}
			for j, name := range []string{"modal", "dwg"} {
				y := c.Radiate(c.Drive(c.Held, j == 1, attackSamples))
				if n == 0 && c.Key <= 46 {
					full := c.Render(c.Held, j == 1)
					if !slices.Equal(full[:attackSamples], y) {
						t.Fatal("different causal prefix")
					}
					h1 := campaignPitch(full, c.Key) - campaignPitch(x, c.Key)
					if math.Abs(h1) != r.Rows[2*i+j].Cents {
						t.Fatal("pitch mismatch")
					}
					upper, mad := upperOffsets(c, x, full)
					fmt.Fprintf(&bass, "%d,%d,%s,%.8f,%.8f,%.8f\n", c.Key, c.Held, name, h1, upper, mad)
				}
				early := attackView(globalfit.FrameSpectra(y))
				fmt.Fprintf(&info, "%s,%d,%d,%s,%.8f,%.8f,%d\n", family, c.Key, c.Held, name, math.Abs(target.bright-early.bright), kit.Norm(kit.Sub(target.shape, early.shape)), usable)
			}
		}
	}
	kit.Check(os.WriteFile(filepath.Join(dir, "bass.csv"), []byte(bass.String()), 0600))
	kit.Check(os.WriteFile(filepath.Join(dir, "early.csv"), []byte(info.String()), 0600))
}
