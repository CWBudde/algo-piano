package main

import (
	"fmt"
	"math"
	"math/cmplx"
	"math/rand/v2"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/physical"
	"gonum.org/v1/gonum/mat"
)

// Positive-frequency bins in the same ±45 Hz band as decayBand.
// One complex gain per wire, constant over time and frequency.
type wireBand [3][]complex128
type wireMix [3]complex128
type wireFrame struct {
	band       wireBand
	ref, board float64
	phase      [3]float64
}

func (b wireBand) level(w wireMix) float64 {
	var energy float64
	for i, a := range b[0] {
		z := a*w[0] + b[1][i]*w[1] + b[2][i]*w[2]
		energy += real(z)*real(z) + imag(z)*imag(z)
	}
	return kit.DB10(energy)
}

func wireFrames(p physical.DecayProbe, ref []float64) []wireFrame {
	const n = 4096
	t := p.Endpoints
	source, board := decaySpectra(ref[:frames]), decaySpectra(p.Signal)
	var rows []wireFrame
	for i := range board {
		f := wireFrame{ref: kit.DB20(decayBand(source[i], p.Hz)), board: kit.DB20(decayBand(board[i], p.Hz))}
		var phase wireMix
		for j, x := range t.Out {
			window := x[i*n/2 : i*n/2+n]
			phase[j] = hannTone(window, p.Hz)
			for k, z := range kit.RFFT(kit.Windowed(window, kit.Hann(n)), n) {
				if math.Abs(float64(k)*frames/n-p.Hz) <= 45 {
					f.band[j] = append(f.band[j], z)
				}
			}
		}
		for j, z := range phase {
			f.phase[j] = cmplx.Phase(z/phase[1]) * 180 / math.Pi
		}
		rows = append(rows, f)
	}
	return rows
}

func (b wireBand) matrix(complexGains bool) *mat.Dense {
	n := len(b[0])
	cols := 3
	if complexGains {
		cols = 6
	}
	a := mat.NewDense(2*n, cols, nil)
	for j, x := range b {
		for i, z := range x {
			a.Set(i, j, real(z))
			a.Set(i+n, j, imag(z))
			if complexGains {
				a.Set(i, j+3, -imag(z))
				a.Set(i+n, j+3, real(z))
			}
		}
	}
	return a
}

// Maximum 20 log10(||B*w|| / ||A*w||) for any nonzero fixed mix.
// If A=U*S*V', substitute w=V*S^-1*u. The denominator becomes ||u||.
// Reject rank loss instead of silently regularizing an unbounded ratio.
func maxRise(a, b wireBand, complexGains bool) (float64, wireMix) {
	start := a.matrix(complexGains)
	_, cols := start.Dims()
	var svd mat.SVD
	kit.Assert(svd.Factorize(start, mat.SVDThin) && svd.Rank(1e-10) == cols, "singular wire band")
	var v, ratio, directions mat.Dense
	svd.VTo(&v)
	for j, s := range svd.Values(nil) {
		for i := range cols {
			v.Set(i, j, v.At(i, j)/s)
		}
	}
	ratio.Mul(b.matrix(complexGains), &v)
	kit.Assert(svd.Factorize(&ratio, mat.SVDThin), "invalid wire ratio")
	svd.VTo(&directions)
	var w mat.VecDense
	w.MulVec(&v, directions.ColView(0))
	var mix wireMix
	for i := range mix {
		mix[i] = complex(w.AtVec(i), 0)
		if complexGains {
			mix[i] += complex(0, w.AtVec(i+3))
		}
	}
	bound := kit.DB20(svd.Values(nil)[0])
	kit.Assert(math.Abs(b.level(mix)-a.level(mix)-bound) < 1e-7, "wire bound failed reconstruction")
	return bound, mix
}

// The common recording gain is unknown. Remove a single dB offset
// per strike, retaining the decay slope and all modulation.
func (w wireMix) mse(take []wireFrame) float64 {
	var sum, square float64
	for _, f := range take {
		d := f.band.level(w) - f.ref
		sum += d
		square += d * d
	}
	n := float64(len(take))
	return max(0, square/n-(sum/n)*(sum/n))
}

func (w wireMix) unit() wireMix {
	var norm float64
	for _, v := range w {
		norm += real(v * cmplx.Conj(v))
	}
	for j := range w {
		w[j] /= complex(math.Sqrt(norm), 0)
	}
	return w
}

// Diagnostic envelope search only. Never feed an output weight back
// to the simulator. The rigorous two-frame bounds above use no search.
func envelopeMix(train ...[]wireFrame) wireMix {
	score := func(w wireMix) float64 {
		var e float64
		for _, t := range train {
			e += w.mse(t)
		}
		return e
	}
	rng := rand.New(rand.NewPCG(91, 32))
	best := wireMix{1, 1, 1}.unit()
	minCost := score(best)
	for start := range 16 {
		w := best
		if start != 0 {
			for j := range w {
				w[j] = complex(rng.NormFloat64(), rng.NormFloat64())
			}
			w = w.unit()
		}
		cost := score(w)
		for step := .5; step >= 1e-5; step *= .5 {
			for range 64 {
				old := cost
				for j := range w {
					for _, d := range []complex128{1, -1, 1i, -1i} {
						c := w
						c[j] += complex(step, 0) * d
						c = c.unit()
						if e := score(c); e < cost {
							w, cost = c, e
						}
					}
				}
				if old == cost {
					break
				}
			}
		}
		if cost < minCost {
			best, minCost = w, cost
		}
	}
	return best
}

func evaluateG6Wires(ref [][]float64, probes []physical.DecayProbe) {
	fmt.Println("solver,velocity,frame,hz1,hz2,hz3,last_contact_sample,strength,max_correction,low_deg,high_deg,low_db,mid_db,high_db,sum_power_db,mean_db,board_db,recording_db,train_mix_db,pp_mix_db,max_real_db,max_complex_db,pp_minus_take_bound_db")
	for _, solver := range []string{"modal", "dwg"} {
		var takes [3][]wireFrame
		var traces [3]physical.DecayProbe
		for _, p := range probes {
			if p.Solver != solver {
				continue
			}
			l := slices.Index(grandGrid, p.Velocity)
			kit.Assert(l >= 0 && takes[l] == nil && p.Key == 91, "unexpected strike")
			traces[l] = p
			takes[l] = wireFrames(p, ref[l])
		}
		// Fit and freeze a readout on mf and ff. The pp-only readout
		// intentionally sees the answer and is just a capacity check.
		train := envelopeMix(takes[1][2:], takes[2][2:])
		pp := envelopeMix(takes[0][2:])
		if traces[0].Stage == "g6-gap-wires" {
			reportGapCapacity(solver, takes)
		}
		for l, v := range grandGrid {
			p, t := traces[l], traces[l].Endpoints
			a, b := takes[l][6].band, takes[l][9].band
			realMax, _ := maxRise(a, b, false)
			complexMax, _ := maxRise(a, b, true)
			// Bound the difference in swell between pp and this take for
			// every common set of complex gains. Per-strike gains cancel.
			up, _ := maxRise(b, takes[0][9].band, true)
			down, _ := maxRise(takes[0][6].band, a, true)
			for i, f := range takes[l] {
				var levels [3]float64
				var power float64
				for j, x := range f.band {
					e := real(inner(x, x))
					levels[j] = kit.DB10(e)
					power += e
				}
				fmt.Printf("%s,%d,%d,%.7f,%.7f,%.7f,%d,%g,%g,%.6f,%.6f", solver, v, i,
					t.NominalHz[0], t.NominalHz[1], t.NominalHz[2], slices.Max(t.LastContact[:]),
					p.Strength, t.PeakCorrection, f.phase[0], f.phase[2])
				fmt.Printf(",%.7f,%.7f,%.7f,%.7f,%.7f,%.7f,%.7f,%.7f,%.7f,%.7f,%.7f,%.7f\n",
					levels[0], levels[1], levels[2], kit.DB10(power), f.band.level(wireMix{1. / 3, 1. / 3, 1. / 3}),
					f.board, f.ref, f.band.level(train), f.band.level(pp), realMax, complexMax, up+down)
			}
		}
	}
}
