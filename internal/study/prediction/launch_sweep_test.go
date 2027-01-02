package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/coupling"
)

// Use the frozen Level fit. No held audio, target spectra or reference
// scores are needed to measure the response to a physical impact speed.
func launchState(t *testing.T) (string, fieldState) {
	t.Helper()
	dir := os.Getenv("FIELD_RUN")
	if dir == "" {
		t.Skip("offline launch study")
	}
	raw := kit.Must(os.ReadFile(filepath.Join(dir, "panel-balance-03.json")))
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "39467169a0117af5ecf8d7ca95dfddb5e826a9a3c33ace849cd86a4fec8d2307" {
		t.Fatal("wrong Level fit")
	}
	var saved struct {
		Panel  panelCalibration
		Digest string
	}
	kit.Check(json.Unmarshal(raw, &saved))
	r := saved.Panel.State
	if saved.Digest != campaignHash(saved.Panel) || !r.coherent("arc", 12) || len(r.Keys) != 72 {
		t.Fatal("invalid launch fit")
	}
	return dir, r
}

func oldSpeed(k calibration, v int) float64 {
	if k.Top == 0 && k.Exponent == 0 {
		return 4 * float64(v) / 127
	}
	return k.Top * math.Pow(float64(v)/127, k.Exponent)
}

type speedPanel struct {
	surface coupling.Surface
	b       mobilityBoard
	keys    []calibration
	banks   []bridgeBody
	shape   [][]float64
	mass    []float64
}

func launchPanel(r fieldState, held int) speedPanel {
	p := speedPanel{b: gaugeBoard(mobilityPlates[0].board())}
	for i, k := range r.Keys {
		if k.Held != held {
			continue
		}
		bank := r.Bodies[i]
		if bank.Impact == nil || bank.Impact.Compression != 0 || bank.Impact.Lag != 0 || bank.Impact.Support {
			panic("impact path")
		}
		p.keys = append(p.keys, k)
		p.banks = append(p.banks, bank)
		p.mass = append(p.mass, coupling.ScaleMass(k.Key))
		p.shape = append(p.shape, p.b.Shapes[k.Key])
	}
	if len(p.keys) != len(r.Keys)/3 || len(p.keys) < 24 {
		panic("bad split")
	}
	return p
}

func (p speedPanel) probe(n int, speed, gravity, gap float64) string {
	keys := p.keys
	k, bank := keys[n], p.banks[n]
	h, z, a := p.surface.Impact(keys, n, speed, gravity, gap, p.b.Modes, p.shape, 120, p.mass, true)
	m := k.Mass
	if m == 0 {
		m = .008 * math.Pow(260/k.Hz, .15)
	}
	if !(a.MaxResidual < 1e-10 && a.Input > 0 && a.Work > 0 && a.FeltStored == 0 && math.Abs(a.Input-.5*m*speed*speed) < 1e-16) {
		panic("energy")
	}
	db, ms := contactH1(h, k.Hz)
	pulses := 0
	for j, x := range h {
		if x > 0 && (j == 0 || h[j-1] == 0) {
			pulses++
		}
	}
	bank.Impact.apply(k, 127, h, z)
	y := bank.mix(k, z, h)
	values := []float64{speed, a.Input, a.Work / a.Input, ms, db, reactionH1(k, z, a.Input), reactionH1(k, y, 1), kit.DB20(kit.RMS(y)), a.MaxResidual}
	if !kit.Finite(values) {
		panic("nonfinite probe")
	}
	return fmt.Sprintf("%d,%d,%d,%.15g,%.12g,%.12g,%.12g,%.12g,%.12g,%.12g,%.12g,%.12g\n", k.Key, k.Held, pulses, values[0], values[1], values[2], values[3], values[4], values[5], values[6], values[7], values[8])
}

func sweepLaunch(t *testing.T, dir string, r fieldState, label string, points int, gravity float64, law func(calibration, int) float64) {
	sweepGap(t, dir, r, label, points, gravity, letOff, law)
}

func sweepGap(t *testing.T, dir string, r fieldState, label string, points int, gravity, gap float64, law func(calibration, int) float64) {
	sweepSurface(t, dir, r, label, points, gravity, gap, law, coupling.Surface{})
}

func sweepSurface(t *testing.T, dir string, r fieldState, label string, points int, gravity, gap float64, law func(calibration, int) float64, surface coupling.Surface) {
	var out strings.Builder
	fmt.Fprintln(&out, "Index,Key,Held,Pulses,Speed,Input,Transfer,LastMS,ForceDB,Normalized,PitchBand,Wide,Residual")
	for _, v := range grandGrid {
		p := launchPanel(r, v)
		p.surface = surface
		rows := make([]string, 24*points)
		kit.Parallel(len(rows), runtime.GOMAXPROCS(0), func(j int) {
			n, i := j/points, j%points+1
			rows[j] = fmt.Sprintf("%d,%s", i, p.probe(n, law(p.keys[n], i), gravity, gap))
		})
		out.WriteString(strings.Join(rows, ""))
		t.Log(label, v, len(rows))
	}
	path := filepath.Join(dir, "launch-"+label+".csv")
	kit.Check(os.WriteFile(path+".tmp", []byte(out.String()), 0600))
	kit.Check(os.Rename(path+".tmp", path))
}

func TestLaunchGrid(t *testing.T) {
	dir, r := launchState(t)
	sweepLaunch(t, dir, r, "original", 32, 0, oldSpeed)
	sweepLaunch(t, dir, r, "grid", 203, 0, func(_ calibration, i int) float64 { return float64(i+1) / 200 })
}

func TestLaunchGravity(t *testing.T) {
	dir, r := launchState(t)
	sweepLaunch(t, dir, r, "contact", 32, 9.81, oldSpeed)
	sweepLaunch(t, dir, r, "gravity", 203, 9.81, func(_ calibration, i int) float64 { return float64(i+1) / 200 })
}
