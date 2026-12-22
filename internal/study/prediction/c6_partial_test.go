package main

import (
	"fmt"
	"math"
	"math/cmplx"
	"slices"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/globalfit"
	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/coupling"
)

// Integrate each work term in dB using the same divided difference
// of log energy for all three terms. This apportions the observed
// trajectory without disconnecting the board or changing the strike.
func partialDecay(steps [][2]coupling.PartialBalance, n, start, end int, slopeShare [3]float64) (loss, slope, endpoint, load float64) {
	for i := start; i < end; i++ {
		p := steps[i][n]
		old := steps[i-1][n].Energy
		x := (p.Energy - old) / old
		scale := 10 / math.Ln10 / old
		if x != 0 {
			scale *= math.Log1p(x) / x
		}
		for j, d := range p.Intrinsic {
			loss -= scale * d
			slope -= scale * d * slopeShare[j]
		}
		endpoint += scale * p.Endpoint
		load += scale * p.Load
	}
	return
}

// Sum squared force transforms at each wire's fixed-end frequency.
// For the same forces the lossless fixed-end midpoint solution also
// includes the rectangular patch, half-wire mass and a cos(w/2) factor.
func partialDrive(wires []coupling.Wire, force [][]float64, n, end int, mass float64) (spectral, ideal float64) {
	for j, w := range wires {
		omega := 2 * math.Pi * w.Partials[n].Hz / 48000
		var z complex128
		for i, f := range force[j][:end] {
			z += complex(f/48000, 0) * cmplx.Rect(1, -omega*float64(i))
		}
		a := cmplx.Abs(z)
		spectral += a * a
		wave := float64(n+1) * math.Pi
		a *= math.Sin(wave*w.Position) * math.Cos(.5*omega)
		if u := wave * w.Width / 2; u > 0 {
			a *= math.Sin(u) / u
		}
		ideal += a * a * float64(len(wires)) / mass
	}
	return
}

func partialBand(k calibration, n int, frame []float64) float64 {
	var p float64
	for j, a := range frame {
		if c6Bin(k, float64(j)*48000/4096) == n+1 {
			p += a * a
		}
	}
	return p
}

func partialProbe(s fieldState, d multiInput, i, id, mode, l int, z jointPoint) (string, string) {
	p, index := feltPanel(s, s.Keys[i], z.X)
	k, v := z.X.K, grandGrid[l]
	h, r, a, trace := z.Loss.TraceImpact(z.X.S, p.keys, index, oldSpeed(k, v), launchG, letOff, p.b.Modes, p.shape, 120, p.mass)
	kit.Assert(a.MaxResidual < 1e-10 && a.Work > 0 && trace.MaxResidual < 1e-14, "partial energy closure")
	var end int
	for j, f := range h {
		if f > 0 {
			end = j + 1
		}
		kit.Assert(f == trace.Force[0][j]+trace.Force[1][j]+trace.Force[2][j] && r[j] == trace.Reaction[0][j]+trace.Reaction[1][j]+trace.Reaction[2][j], "partial wire sum")
	}
	kit.Assert(end > 0 && end < 2048, "contact length")
	bank := s.Bodies[i]
	bank.Impact.apply(k, v, h, r)
	y := bank.mix(k, r, h)
	scale := kit.DB20(kit.RMS(y[:9600]))
	output := globalfit.FrameSpectra(y)
	bridge := globalfit.FrameSpectra(r)
	radiated := globalfit.FrameSpectra(bank.mix(k, r, make([]float64, len(h))))
	ref := d.Targets[84][l].Power
	individual := make([][][]float64, len(trace.Reaction))
	isolated := make([][][]float64, len(trace.Reaction))
	reconstructed := make([]float64, len(y))
	for j, w := range trace.Reaction {
		individual[j] = globalfit.FrameSpectra(w)
		// Split the *actual* bridge and action feeds by wire, with
		// all three contacts solved simultaneously. Only the linear
		// observation path is evaluated separately.
		f := slices.Clone(trace.Force[j])
		bank.Impact.apply(k, v, f, w)
		part := bank.mix(k, w, f)
		for m, a := range part {
			reconstructed[m] += a
		}
		isolated[j] = globalfit.FrameSpectra(part)
	}
	kit.Assert(kit.Norm(kit.Sub(reconstructed, y)) < 1e-10*kit.Norm(y), "linear radiation")
	wires := coupling.Wires(k, p.shape[index])
	var start, frames strings.Builder
	for n := range 2 {
		var slopeShare [3]float64
		for j, w := range wires {
			// The per-wire multiplier acts on every intrinsic term.
			q := w.Partials[n]
			slopeShare[j] = k.Slope * q.Hz * q.Hz / 1e6 / q.Loss
		}
		drive, ideal := partialDrive(wires, trace.Force, n, end, p.mass[index])
		initial := trace.Steps[end-1][n].Energy
		fmt.Fprintf(&start, "%d,%d,%d,%d,%d,%d,%g,%g,%g,%g,%g,%g,%g\n", mode, k.Held, v, n+1, id, end, a.Work, trace.MaxResidual, drive, ideal, initial, scale, wires[1].Partials[n].Hz)
		for j, frame := range output {
			centre := 2048 * (j + 1)
			loss, slope, endpoint, load := partialDecay(trace.Steps, n, end, centre, slopeShare)
			energy := trace.Steps[centre-1][n].Energy
			kit.Assert(math.Abs(kit.DB10(energy/initial)-loss-endpoint-load) < 1e-8, "partial decay closure")
			band := func(x []float64) float64 { return partialBand(k, n, x) }
			var sum, bound float64
			for m, w := range individual {
				sum += band(w[j])
				bound += math.Sqrt(band(isolated[m][j]))
			}
			// Compare to fixed masks across the three base calibrations.
			fixed := calibration{Hz: 1050, B: .001}
			common := kit.DB10(partialBand(fixed, n, frame)/partialBand(fixed, n, ref[j])) - scale
			fmt.Fprintf(&frames, "%d,%d,%d,%d,%d,%g,%g,%g,%g,%g,%g,%g,%g,%g,%g,%g,%g\n", mode, k.Held, v, n+1, j, energy, loss, slope, endpoint, load, sum, band(bridge[j]), band(radiated[j]), band(frame), band(ref[j]), common, bound*bound)
		}
	}
	return start.String(), frames.String()
}

// Read only the previously selected training winners. No force or
// audio trajectories are retained in the numerical archive.
func TestC6Partial(t *testing.T) {
	dir, s, x, idx := unisonReference(t)
	rows := jointHistory(dir, x, idx)
	_, d, _ := fieldInput(t)
	starts, frames := make([]string, 18), make([]string, 18)
	kit.Parallel(18, 3, func(j int) {
		pool := rows
		if j < 9 {
			pool = rows[:3*inverseStarts]
		}
		l := j / 3 % 3
		id := jointParents(pool, grandGrid[l])[0]
		starts[j], frames[j] = partialProbe(s, d.Data, idx[l], id+3, j/9+1, j%3, rows[id].Point)
	})
	writePartialProbes(dir, starts, frames)
}

func writePartialProbes(dir string, starts, frames []string) {
	feltWrite(dir, "launch", "Case,Held,Velocity,Partial,Id,Samples,Work,Residual,ForcePower,Ideal,Release,Level,Hz", starts)
	feltWrite(dir, "bands", "Case,Held,Velocity,Partial,Frame,Energy,Intrinsic,Slope,Endpoint,Load,Separate,Bridge,Radiated,Output,Reference,CommonError,AlignedBound", frames)
}

// Check the velocity contrast on both microphones separately using
// the same masks and a common stereo normalization within each take.
func TestC6PartialChannels(t *testing.T) {
	dir, s, _, idx := unisonReference(t)
	_, left, right := c6Recordings(t)
	k := s.Keys[idx[2]]
	var rows strings.Builder
	for l, v := range grandGrid {
		g := 1 / math.Sqrt((kit.Power(left[l][:9600])+kit.Power(right[l][:9600]))/2)
		a := globalfit.FrameSpectra(kit.Scaled(left[l], g))
		b := globalfit.FrameSpectra(kit.Scaled(right[l], g))
		for j := range a {
			for n := range 2 {
				fmt.Fprintf(&rows, "%d,%d,%d,%g,%g\n", v, j, n+1, partialBand(k, n, a[j]), partialBand(k, n, b[j]))
			}
		}
	}
	feltWrite(dir, "channels", "Velocity,Frame,Partial,Left,Right", []string{rows.String()})
}

// A rigid lossless wire gives an independent closed form for the energy
// at release. A moving, loaded support exercises both work terms.
func TestPartialBalance(t *testing.T) {
	k := calibration{Key: 84, Count: 3, Position: .135, Hammer: 4, Hz: 1051, B: .003, Cents: 1.2, Mass: .007, Stiffness: 9e9, GapLeft: .00005, GapRight: -.00003, RateLoss: .4}
	mass := []float64{.004}
	loss := coupling.WireLoss{.8, 1, 1.3}
	for _, loaded := range []bool{false, true} {
		var modes []coupling.Mode
		shape := [][]float64{nil}
		if loaded {
			modes = coupling.Pilot(2.56)
			shape[0] = []float64{.1, .2, -.4, .15, .3, -.25, .25, .5}
			k.Base, k.Slope, k.Strength = .3, .15, .8
		}
		keys := []calibration{k}
		f, r, a, tr := loss.TraceImpact(coupling.Surface{}, keys, 0, 4, launchG, letOff, modes, shape, 120, mass)
		g, q, b := loss.Impact(coupling.Surface{}, keys, 0, 4, launchG, letOff, modes, shape, 120, mass, false)
		if !slices.Equal(f, g) || !slices.Equal(r, q) || a != b || !(tr.MaxResidual < 1e-15) {
			t.Fatal("trace changed strike", a, b, tr.MaxResidual)
		}
		end := len(f)
		for end > 0 && f[end-1] == 0 {
			end--
		}
		if end == 0 || end > 2048 {
			t.Fatal("no release")
		}
		for n := range 2 {
			initial := tr.Steps[end-1][n].Energy
			intrinsic, _, endpoint, load := partialDecay(tr.Steps, n, end, len(f), [3]float64{})
			if !(math.Abs(kit.DB10(tr.Steps[len(f)-1][n].Energy/initial)-intrinsic-endpoint-load) < 1e-8) {
				t.Fatal("work accounting")
			}
			if !loaded {
				_, ideal := partialDrive(coupling.Wires(k, nil), tr.Force, n, end, mass[0])
				if !(math.Abs(ideal/initial-1) < 1e-11 && intrinsic == 0 && endpoint == 0 && load == 0) {
					t.Fatal("lossless projection", ideal, initial)
				}
			} else if !(intrinsic < 0 && endpoint != 0 && load != 0) {
				t.Fatal("missing exchange")
			}
		}
	}
}
