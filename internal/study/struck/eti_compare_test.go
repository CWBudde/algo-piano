package struck

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestETICompareSources(t *testing.T) {
	for k, want := range map[int]string{28: "attack", 29: "trajectory", 45: "attack"} {
		if got := etiComparePrediction(k); got != want {
			t.Errorf("MIDI %d got %q want %q", k, got, want)
		}
	}
}

func TestETICompareSequence(t *testing.T) {
	tone := func(v float64) []float64 {
		x := make([]float64, sr/2)
		for j := range x {
			x[j] = v
		}
		return x
	}
	notes := map[int]etiQuartet{
		2: {tone(.5), tone(-1), tone(.75), tone(.25)},
		3: {tone(1), tone(4), tone(.1), tone(.25)},
	}
	// The fourth source has a peak after the matched interval. It must
	// set the headroom for all four sources together.
	notes[3][3][opening] = .5
	for _, id := range []string{"sweep", "pair0"} {
		p := etiPattern{id, []int{2, 3}, sr / 2}
		out := etiCompareSequence(p, notes)
		for m, x := range out {
			if len(x) != sr || kit.Peak(x) > .85 {
				t.Fatalf("invalid size or peak for %s source %d", id, m)
			}
			for i := range p.Ranks {
				want := .85 / 2
				if i == 0 && id == "sweep" {
					want /= 2
				}
				strike := x[i*p.Samples:][:p.Samples]
				if rms := kit.RMS(strike[:opening]); !(math.Abs(rms-want) < 1e-10) {
					t.Fatalf("level at %s source %d rank %d got %g want %g", id, m, p.Ranks[i], rms, want)
				}
				if kit.Peak(strike[len(strike)-sr/50:]) != 0 {
					t.Fatal("missing gap")
				}
			}
		}
		if out[1][0] >= 0 || out[3][p.Samples+opening] != .85 {
			t.Fatal("wrong model order or peak")
		}
	}
	if notes[2][1][sr/2-1] != -1 {
		t.Fatal("mutated input")
	}
}

func TestETIComparePage(t *testing.T) {
	dir := t.TempDir()
	etiComparePage(dir)
	page, err := os.ReadFile(filepath.Join(dir, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"ID":"note41"`, `"ID":"pair7","Ranks":[38,39,38,39,38,39]`, `href="/report.html"`, `id="sustain"`} {
		if !strings.Contains(string(page), want) {
			t.Errorf("missing %s", want)
		}
	}
	if err := kit.Run(func() { etiComparePage(dir) }); err == nil {
		t.Fatal("existing comparison page overwritten")
	}
}

func TestETIMorphPage(t *testing.T) {
	dir := t.TempDir()
	etiQuartetPage(dir, true)
	b, err := os.ReadFile(filepath.Join(dir, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	if !strings.Contains(s, "const morph =  true ") && !strings.Contains(s, "const morph = true;") {
		t.Fatal("missing morph configuration")
	}
	if strings.Contains(s, "/report.html") || !strings.Contains(s, "Velocity-dependent modes") {
		t.Fatal("wrong comparison page")
	}
}
