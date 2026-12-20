package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/coupling"
)

const letOff = .0012
const launchG = 9.81

// Below the softest calibrated point, use a smooth curve in log release
// speed. At 32 match the speed and slope of the old contact law. At 1
// use the chosen soft limit and a multiple of the secant slope. No per-note gain.
func launchCurve(k calibration, v int, minimum, initial float64) float64 {
	if v >= 32 {
		return oldSpeed(k, v)
	}
	return fractionalImpact(k, float64(v), minimum, initial)
}

func fractionalImpact(k calibration, v, minimum, initial float64) float64 {
	exponent := k.Exponent
	if exponent == 0 {
		exponent = 1
	}
	anchor := oldSpeed(k, 32)
	high := coupling.ReleaseSpeed(anchor, letOff, launchG)
	slope := 31 * exponent / 32 * anchor * anchor / (high * high)
	t := (v - 1) / 31
	rise := math.Log(high / minimum)
	release := minimum * math.Exp(t*rise+t*t*(t-1)*(slope-rise)+(initial-1)*rise*t*(1-t)*(1-t))
	f := coupling.Flight(release, letOff, launchG)
	if !f.Hit {
		panic("silent launch")
	}
	return f.Speed
}

func TestSoftLaunch(t *testing.T) {
	for _, k := range []calibration{{}, {Top: 5, Exponent: 1.25}} {
		for _, u := range []float64{.18, .25, .4} {
			prev := 0.
			for v := 1; v <= 127; v++ {
				x := launchCurve(k, v, u, 1)
				if !(x > prev) || v >= 32 && x != oldSpeed(k, v) {
					t.Fatal(u, v, x)
				}
				prev = x
			}
		}
	}
}

func TestLaunchCurves(t *testing.T) {
	dir, r := launchState(t)
	for _, speed := range []float64{.18, .25, .4} {
		name := fmt.Sprintf("release%03d", int(math.Round(1000*speed)))
		t.Run(name, func(t *testing.T) {
			sweepLaunch(t, dir, r, name, 32, launchG, func(k calibration, v int) float64 { return launchCurve(k, v, speed, 1) })
		})
	}
	t.Run("upper", func(t *testing.T) {
		sweepLaunch(t, dir, r, "upper", 95, launchG, func(k calibration, i int) float64 { return oldSpeed(k, i+32) })
	})
}

// Compare the same 72 withheld recordings under three interpretations.
// The soft control curves agree by construction at all recorded levels.
func TestLaunchScores(t *testing.T) {
	dir, r := launchState(t)
	_, d, _ := fieldInput(t)
	var out strings.Builder
	fmt.Fprintln(&out, "Trial,Key,Held,Score,Mono,Power,Attack,Sustain,Cents,Decay,Residual")
	for _, trial := range []string{"original", "contact", "release"} {
		rows := make([]string, 72)
		kit.Parallel(len(rows), runtime.GOMAXPROCS(0), func(i int) {
			k := r.Keys[i]
			p := launchPanel(r, k.Held)
			n := slices.Index(p.keys, k)
			speed, g := oldSpeed(k, k.Held), launchG
			switch trial {
			case "original":
				g = 0
			case "release":
				speed = coupling.Flight(speed, letOff, g).Speed
			}
			h, z, a := coupling.ImpactPanel(p.keys, n, speed, g, letOff, p.b.Modes, p.shape, 120, p.mass, false)
			if !(a.MaxResidual < 1e-10 && a.FeltStored == 0 && a.Work > 0) {
				panic("bad impact energy")
			}
			bank := p.banks[n]
			bank.Impact.apply(k, k.Held, h, z)
			y := bank.mix(k, z, h)
			ref := d.Data.Targets[k.Key][slices.Index(grandGrid, k.Held)]
			spectra := decaySpectra(y)
			m, start, ring := distance(ref.Mono, spectra)
			power, _, _ := distance(ref.Power, spectra)
			rows[i] = fmt.Sprintf("%s,%d,%d,%.16g,%.16g,%.16g,%.16g,%.16g,%.16g,%.16g,%.16g\n", trial, k.Key, k.Held, .5*(m+power), m, power, start, ring, math.Abs(campaignPitch(y, k.Key)-d.Held[i].Pitch), math.Abs(campaignDecay(y)-d.Held[i].Decay), a.MaxResidual)
		})
		out.WriteString(strings.Join(rows, ""))
		t.Log(trial)
	}
	path := filepath.Join(dir, "launch-scores.csv")
	kit.Check(os.WriteFile(path+".tmp", []byte(out.String()), 0600))
	kit.Check(os.Rename(path+".tmp", path))
}

// Transfer only the slope in log speed from the two MIDI studies.
// Neither instrument's intercept is a calibration of the Iowa grand.
// The reported velocities differ from impact speed, so apply slopes
// to the release proxy and preserve Level's first recorded anchor.
func TestLaunchSpacing(t *testing.T) {
	dir, r := launchState(t)
	for _, x := range []struct {
		name  string
		slope float64
	}{
		{"log25", math.Ln2 / 25}, {"log71", math.Ln10 / 71.3},
	} {
		t.Run(x.name, func(t *testing.T) {
			sweepLaunch(t, dir, r, x.name, 32, launchG, func(k calibration, v int) float64 {
				if v >= 32 {
					return oldSpeed(k, v)
				}
				u := coupling.ReleaseSpeed(oldSpeed(k, 32), letOff, launchG) * math.Exp(x.slope*float64(v-32))
				return coupling.Flight(u, letOff, launchG).Speed
			})
		})
	}
}

// Both choices come from the simulated physical-speed probes. They
// leave the fitted string, contact and soundboard settings untouched.
func TestLaunchFrontier(t *testing.T) {
	dir, r := launchState(t)
	for _, x := range []struct {
		name             string
		minimum, initial float64
	}{
		{"wide", .22, .6}, {"both", .435, .2},
	} {
		t.Run(x.name, func(t *testing.T) {
			sweepLaunch(t, dir, r, x.name, 32, launchG, func(k calibration, v int) float64 {
				return launchCurve(k, v, x.minimum, x.initial)
			})
		})
	}
}

// Hold the player's release command fixed as regulation varies. Recompute
// both the collision velocity and the height where gravity switches off.
func TestLaunchSensitivity(t *testing.T) {
	dir, r := launchState(t)
	for _, x := range []struct {
		name string
		gap  float64
	}{
		{"near", .0254 / 32}, {"far", .0254 / 16}, {"quarter", letOff},
	} {
		t.Run(x.name, func(t *testing.T) {
			points := 127
			if x.name == "quarter" {
				points = 125
			}
			sweepGap(t, dir, r, x.name, points, launchG, x.gap, func(k calibration, i int) float64 {
				if x.name == "quarter" {
					if i == 125 {
						return oldSpeed(k, 32)
					}
					return fractionalImpact(k, 1+float64(i-1)/4, .435, .2)
				}
				u := coupling.ReleaseSpeed(launchCurve(k, i, .435, .2), letOff, launchG)
				return coupling.Flight(u, x.gap, launchG).Speed
			})
		})
	}
}

// Cross-check the omitted keys where dropping one key changed the
// controller selected by the speed grid. Keep the 23 neighbours connected.
func TestLaunchOmissions(t *testing.T) {
	dir, r := launchState(t)
	var out strings.Builder
	fmt.Fprintln(&out, "Index,Key,Held,Pulses,Speed,Input,Transfer,LastMS,ForceDB,Normalized,PitchBand,Wide,Residual")
	for _, v := range grandGrid {
		p := launchPanel(r, v)
		for _, x := range []struct {
			key              int
			minimum, initial float64
		}{{67, .22, .7}, {76, .215, .5}, {101, .415, .3}} {
			n := slices.IndexFunc(p.keys, func(k calibration) bool { return k.Key == x.key })
			rows := make([]string, 32)
			kit.Parallel(len(rows), runtime.GOMAXPROCS(0), func(i int) {
				speed := launchCurve(p.keys[n], i+1, x.minimum, x.initial)
				rows[i] = fmt.Sprintf("%d,%s", i+1, p.probe(n, speed, launchG, letOff))
			})
			out.WriteString(strings.Join(rows, ""))
		}
	}
	path := filepath.Join(dir, "launch-omitted.csv")
	kit.Check(os.WriteFile(path+".tmp", []byte(out.String()), 0600))
	kit.Check(os.Rename(path+".tmp", path))
}

// Re-evaluate the control chosen by minimax screening over regulation.
// Only velocities below 32 can differ from the original release commands.
func TestLaunchRegulation(t *testing.T) {
	dir, r := launchState(t)
	for i := range 9 {
		gap := .0254 / 32 * (1 + float64(i)/8)
		if i == 4 {
			gap = letOff
		}
		name := fmt.Sprintf("gap%d", i)
		t.Run(name, func(t *testing.T) {
			sweepGap(t, dir, r, name, 32, launchG, gap, func(k calibration, v int) float64 {
				u := coupling.ReleaseSpeed(launchCurve(k, v, .445, .3), letOff, launchG)
				return coupling.Flight(u, gap, launchG).Speed
			})
		})
	}
}
