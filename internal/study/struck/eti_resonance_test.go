package struck

import (
	"encoding/json"
	"math"
	"slices"
	"testing"
)

func TestETIResonances(t *testing.T) {
	x := make([]float64, 6*sr)
	for i := range x {
		s := float64(i) / sr
		tone := func(hz float64) float64 { return math.Sin(2 * math.Pi * hz * s) }
		// A strong slow chirp, a weaker beating pair, and an isolated transient.
		x[i] = tone(110) + .6*math.Pow(10, -.3*s)*tone(445+.5*s) + .1*(tone(949.5)+tone(950.5))
		if s < .3 {
			x[i] += tone(802)
		}
	}
	peaks := etiResonances(x, 45)
	if len(peaks) != 2 {
		for _, p := range peaks {
			t.Log(p.Hz, p.LevelDB, p.EarlyFrames, p.LateFrames)
		}
		t.Fatalf("expected two persistent peaks, got %d", len(peaks))
	}
	p := peaks[0]
	if p.H != 4 || math.Abs(p.Hz-445.6) > .02 || math.Abs(p.Cents-1200*math.Log2(445.6/440)) > .1 || len(p.Flags) != 0 {
		t.Fatalf("unexpected peak H%d %.4f Hz %.3f cents, flags %v", p.H, p.Hz, p.Cents, p.Flags)
	}
	if p.EarlyFrames != 5 || p.LateFrames != 47 || len(p.TrackHz) != 55 || len(p.LevelsDB) != 55 {
		t.Fatal("missing track data")
	}
	if p.EarlySlope == nil || p.LateSlope == nil || math.Abs(*p.EarlySlope+6) > .01 || math.Abs(*p.LateSlope+6) > .01 || p.Modulation == nil || *p.Modulation > .01 {
		t.Fatal("wrong exponential decay")
	}
	if p.GlideCents == nil || math.Abs(*p.GlideCents-1200*math.Log2(448.5/445.6)) > .1 {
		t.Fatal("wrong glide")
	}
	if peaks[1].Modulation == nil || *peaks[1].Modulation < 2 {
		t.Fatal("missed beating")
	}
	if _, err := json.Marshal(peaks); err != nil {
		t.Fatal(err)
	}
}

func TestETIResonanceGaps(t *testing.T) {
	var tracks []*etiRidge
	for _, i := range []int{0, 2, 4, 8} {
		tracks = etiFollow(tracks, []etiTone{{540, -10 - float64(i)}}, i)
	}
	if len(tracks) != 1 {
		t.Fatal("unexpected tracking across short gaps")
	}
	p, ok := tracks[0].measure(110, true)
	if !ok || p.EarlyFrames != 3 || p.EarlySlope == nil || math.Abs(*p.EarlySlope+10) > 1e-10 || p.TrackHz[1] != nil || p.LevelsDB[1] != nil {
		t.Fatal("missing frames shifted decay slope")
	}
	if p.LateFrames != 0 || p.LateSlope != nil || p.Modulation != nil || p.GlideCents != nil || !slices.Contains(p.Flags, "short late coverage") || !slices.Contains(p.Flags, "uncertain fundamental") {
		t.Fatal("unreliable estimates were not flagged")
	}
}
