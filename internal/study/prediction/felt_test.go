package main

import (
	"fmt"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/prediction/coupling"
)

// Hold all settings except the wire heights fixed. Wide-only launch
// leaves 25 dB of median broadband rise but misses the pitch-band limit.
func TestFeltGeometry(t *testing.T) {
	dir, s := launchState(t)
	for _, scale := range []float64{0, .5, .1, 1.25} {
		r := s.fork()
		for i := range r.Keys {
			r.Keys[i].GapLeft *= scale
			r.Keys[i].GapRight *= scale
		}
		sweepLaunch(t, dir, r, fmt.Sprintf("height%03d", int(scale*100)), 32, launchG, wideLaunch)
	}
}

func wideLaunch(k calibration, v int) float64 { return launchCurve(k, v, .22, .6) }

func TestFeltDeformation(t *testing.T) {
	dir, r := launchState(t)
	for _, x := range []struct {
		name    string
		surface coupling.Surface
	}{
		{"relax080", coupling.Surface{Relax: 80e-6}},
		{"relax248", coupling.Surface{Relax: 248e-6}},
		{"rate100", coupling.Surface{RateSpeed: .1}},
		{"linear100", coupling.Surface{Depth: .0001}},
		{"linear250", coupling.Surface{Depth: .00025}},
		{"round250", coupling.Surface{Depth: .00025, Rounded: true}},
		{"linear500", coupling.Surface{Depth: .0005}},
		{"round500", coupling.Surface{Depth: .0005, Rounded: true}},
	} {
		t.Run(x.name, func(t *testing.T) {
			sweepSurface(t, dir, r, x.name, 32, launchG, letOff, wideLaunch, x.surface)
		})
	}
}

func TestFeltLoss(t *testing.T) {
	dir, r := launchState(t)
	for _, speed := range []float64{.03, .01, .05, .1} {
		x := coupling.Surface{RateSpeed: speed}
		name := fmt.Sprintf("loss%03d", int(speed*1000))
		sweepSurface(t, dir, r, name, 32, launchG, letOff, wideLaunch, x)
	}
}
