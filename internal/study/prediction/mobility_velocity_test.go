package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/coupling"
	"github.com/cwbudde/algo-piano/internal/study/prediction/radiation"
)

// Every location and velocity has the same output vector in each fold.
// Normalize each modal velocity by its peak driving-point admittance
// with unit shape. For the acceleration readout, normalize by the modal
// angular frequency as well to leave comparable coefficient bounds.
func observePlate(k calibration, m coupling.Mode, x []float64, accel bool) []float64 {
	y := make([]float64, len(x))
	// End-of-step velocity has 1/cos(t) times the midpoint amplitude,
	// while the integrator prewarps damping by 1/cos²(t). Differencing
	// the velocity adds 2 sin(t) per sample at resonance.
	t := math.Pi * m.Hz / 48000
	gain := 2 * m.Loss * m.Mass / math.Cos(t)
	if accel {
		gain /= 2 * math.Sin(t)
	}
	var prev float64
	for i, v := range x {
		z := v
		if accel {
			z = v - prev
		}
		y[i] = z * gain
		prev = v
	}
	k.Weights = [8]float64{}
	return k.Radiate(y)
}

func TestObservePlate(t *testing.T) {
	for _, hz := range []float64{500, 3000, 12000, 15000} {
		m := coupling.Mode{Mass: 5, Hz: hz, Loss: 40}
		theta := math.Pi * hz / 48000
		x := make([]float64, 48000)
		// Steady state of a single resonator for a unit midpoint force.
		for i := range x {
			x[i] = math.Sin(float64(i+1)*2*theta) * math.Cos(theta) / (2 * m.Loss * m.Mass)
		}
		for _, acc := range []bool{false, true} {
			y := observePlate(calibration{}, m, x, acc)
			if math.Abs(kit.RMS(y)-math.Sqrt(.5)) > 1e-10 {
				t.Fatal("normalization", hz, acc)
			}
		}
	}
}

func TestMobilityVelocity(t *testing.T) {
	dir, d, _ := fieldInput(t)
	b := mobilityPlates[0].board()
	mech := b.trained(t, dir, d, longSchedule())
	parent := b.panel(t, dir, b.Name+"-00", d, mech, 120, true)
	r := parent.State
	train := d.Data.training()
	checkIdentificationSplit(r.Keys, train)
	var out strings.Builder
	fmt.Fprintln(&out, "Path,Key,Held,Score,Mono,Power,Attack,Sustain,Cents,Decay,Residual,Train")
	paths := []string{"velocity", "acceleration", "direct", "extra"}
	for l, held := range grandGrid {
		var idx []int
		var keys []calibration
		var shape [][]float64
		for i, k := range r.Keys {
			if k.Held == held {
				idx = append(idx, i)
				keys = append(keys, k)
				shape = append(shape, b.Shapes[k.Key])
			}
		}
		if len(keys) != 24 {
			t.Fatal("mixed dynamics")
		}
		traces := make([]bodyTrace, 72)
		kit.Parallel(72, runtime.GOMAXPROCS(0), func(j int) {
			n := j / 3
			i := idx[n]
			v := held
			if j%3 != 2 {
				v = train[i][j%3].velocity
				if v == held {
					panic("held dynamic in field")
				}
			}
			body, h, f, a := coupling.StrikeLoaded(keys, n, v, b.Modes, shape, 120)
			if !(a.MaxResidual < 1e-10 && a.FeltStored == 0) {
				panic("velocity balance")
			}
			r.Bodies[i].Impact.apply(keys[n], v, h, f)
			traces[j] = bodyTrace{modes: body, force: f, impact: h, audit: a}
		})
		for _, path := range paths {
			shapes := make([][]float64, 48)
			for j := range shapes {
				shapes[j] = []float64{1}
			}
			init := make([]float64, len(b.Modes))
			if path == "velocity" || path == "acceleration" {
				for j := range init {
					init[j] = .5 * math.Cos(float64(j)*2.4)
				}
			}
			strike := func(n, q int) radiation.Strike {
				tr := traces[3*n+q]
				k, i := keys[n], idx[n]
				s := radiation.Strike{Base: make([]float64, 48000)}
				switch path {
				case "extra":
					s.Base = r.Bodies[i].mix(k, tr.force, tr.impact)
				case "direct":
					k.Weights = [8]float64{}
					s.Base = k.Radiate(tr.force)
				}
				for j, y := range tr.modes {
					s.Modes = append(s.Modes, observePlate(k, b.Modes[j], y, path == "acceleration"))
				}
				if q < 2 {
					x := train[i][q]
					s.Mono, s.Power = x.ref.mono, x.ref.power
				}
				return s
			}
			w := radiation.FitField(shapes, func(j int) radiation.Strike { return strike(j/2, j%2) }, init, 3, .00002, 128)
			rows := make([]observation, 24)
			costs := make([]float64, 24)
			kit.Parallel(24, runtime.GOMAXPROCS(0), func(n int) {
				k, i := keys[n], idx[n]
				for q := range 2 {
					y := bodyPrediction(strike(n, q), w)
					costs[n] += .5 * (actionLoss{}).score(actionTake{trainingPair: train[i][q]}, y)
				}
				y := bodyPrediction(strike(n, 2), w)
				ref := d.Data.Targets[k.Key][l]
				spectra := decaySpectra(y)
				m, a, s := distance(ref.Mono, spectra)
				p, _, _ := distance(ref.Power, spectra)
				rows[n] = observation{Key: k.Key, Held: k.Held, Solver: path, Score: .5 * (m + p), Mono: m, Power: p, Attack: a, Sustain: s, Cents: math.Abs(campaignPitch(y, k.Key) - d.Held[i].Pitch), Decay: math.Abs(campaignDecay(y) - d.Held[i].Decay), Excess: traces[n*3+2].audit.MaxResidual}
			})
			for n, x := range rows {
				fmt.Fprintf(&out, "%s,%d,%d", path, x.Key, held)
				values := []float64{x.Score, x.Mono, x.Power, x.Attack, x.Sustain, x.Cents, x.Decay, x.Excess, costs[n]}
				if !kit.Finite(values) {
					t.Fatal("velocity readout")
				}
				for _, q := range values {
					fmt.Fprintf(&out, ",%.17g", q)
				}
				fmt.Fprintln(&out)
			}
			t.Log(path, held, kit.Mean(costs), summarize(rows))
		}
	}
	dst := filepath.Join(dir, "radiating.csv")
	kit.Check(os.WriteFile(dst+".tmp", []byte(out.String()), 0600))
	kit.Check(os.Rename(dst+".tmp", dst))
}
