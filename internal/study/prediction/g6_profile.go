package main

import (
	"fmt"
	"io"
	"math"
	"math/cmplx"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/physical"
	"gonum.org/v1/gonum/mat"
)

const g6ProfileHeader = "stage,strength,low_hz,velocity,solver,actual_low_hz,max_correction,mono,power,objective,env_rmse_db,mean_swell_db,board_swell_db,ref_swell_db,low_phase_deg,high_phase_deg,left_floor,right_floor,mono_floor"

type g6ProfileRef struct {
	channels    [3][]complex128
	mono, power [][]float64
}

func newProfileRef(path string, l int, power [][]float64) g6ProfileRef {
	raw, mid, start := iowaStrike(path, 91, l)
	ref := g6ProfileRef{mono: decaySpectra(mid[start : start+frames]), power: power}
	for c, x := range g6Channels(raw[2*start : 2*(start+frames)]) {
		ref.channels[c] = baseband(x, kit.PitchHz(91))
	}
	return ref
}

// Fractional RMS left after an unrestricted, constant complex gain
// per wire, independently for each microphone and strike. This is
// a representation diagnostic, never a playback or prediction path.
func wireProjection(wires wireBand, targets [3][]complex128) [3]float64 {
	x := wires.matrix(true)
	var svd mat.SVD
	kit.Assert(svd.Factorize(x, mat.SVDThin) && svd.Rank(1e-10) == 6, "rank deficient wire projection")
	var u mat.Dense
	svd.UTo(&u)
	var result [3]float64
	for c, y := range targets {
		v := mat.NewVecDense(len(y)*2, nil)
		for i, z := range y {
			v.SetVec(i, real(z))
			v.SetVec(i+len(y), imag(z))
		}
		var co, res mat.VecDense
		co.MulVec(u.T(), v)
		res.MulVec(&u, &co)
		res.SubVec(v, &res)
		result[c] = mat.Norm(&res, 2) / mat.Norm(v, 2)
	}
	return result
}

func g6Swell(y [20]float64) float64 {
	// fundamentalDB starts at frame 2, so 299 and 427 ms are indices 4 and 7.
	return y[7] - y[4]
}

func g6Envelope(reference, predicted [][]float64, hz float64) (rmse, change, recorded float64) {
	ref, board := fundamentalDB(reference, hz), fundamentalDB(predicted, hz)
	delta := kit.Sub(board[:], ref[:])
	meanDelta := kit.Mean(delta)
	for i := range delta {
		delta[i] -= meanDelta
	}
	return kit.RMS(delta), g6Swell(board), g6Swell(ref)
}

func g6ProfileRow(out io.Writer, p physical.DecayProbe, refs [3]g6ProfileRef) {
	r := refs[slices.Index(grandGrid, p.Velocity)]
	t := p.Endpoints
	s := decaySpectra(p.Signal)
	mono, _, _ := distance(r.mono, s)
	power, _, _ := distance(r.power, s)
	env, board, ref := g6Envelope(r.mono, s, p.Hz)
	mean := fundamentalDB(decaySpectra(t.Mean), p.Hz)
	var wires wireBand
	var ph wireMix
	for j, x := range t.Out {
		wires[j] = baseband(x, kit.PitchHz(91))
		ph[j] = hannTone(x[6*2048:8*2048], p.Hz)
	}
	phase := func(j int) float64 { return cmplx.Phase(ph[j]/ph[1]) * 180 / math.Pi }
	residual := wireProjection(wires, r.channels)
	low := wires[0]
	hz := kit.PitchHz(91) + cmplx.Phase(inner(low[:len(low)-1], low[1:]))*frames/(2*math.Pi*poleHop)
	fmt.Fprintf(out, "%s,%g,%.7f,%d,%s,%.7f,%.10g,%.9f,%.9f,%.9f,%.7f,%.7f,%.7f,%.7f,%.7f,%.7f,%.8f,%.8f,%.8f\n",
		p.Stage, p.Strength, t.NominalHz[0], p.Velocity, p.Solver, hz, t.PeakCorrection, mono, power, .5*(mono+power),
		env, g6Swell(mean), board, ref, phase(0), phase(2), residual[0], residual[1], residual[2])
}

// Capture only the two training recordings in the same order as splitGrid.
// The per-microphone projections contribute one scalar to calibration.
// Their complex coefficients never reach the physical renderer.
func trainingMicLoss(refs [3]g6ProfileRef, held int) func(int, *physical.EndpointTrace) float64 {
	var train [][3][]complex128
	for i, r := range refs {
		if i != held {
			train = append(train, r.channels)
		}
	}
	return func(i int, t *physical.EndpointTrace) float64 {
		var wires wireBand
		for j, x := range t.Out {
			wires[j] = baseband(x, kit.PitchHz(91))
		}
		floors := wireProjection(wires, train[i])
		return .5 * (floors[0] + floors[1])
	}
}

func g6RadiationRow(out io.Writer, held int, p physical.DecayProbe, ref []float64, power [][]float64) {
	y := decaySpectra(p.Signal)
	mono := decaySpectra(ref)
	a, _, _ := distance(mono, y)
	b, _, _ := distance(power, y)
	env, board, recorded := g6Envelope(mono, y, p.Hz)
	scan, src := scanG6(p.Signal), scanG6(ref)
	fmt.Fprintf(out, "%d,%s,%d,%s,%g,%.9f,%.9f,%.9f,%.7f,%.7f,%.7f,%.5f,%.2f,%.5f,%.2f\n", held, p.Stage, p.Velocity, p.Solver, p.Strength, a, b, .5*(a+b), env, board, recorded, kit.DB20(cmplx.Abs(scan.tone)/scan.strongest), scan.peakHz, kit.DB20(cmplx.Abs(src.tone)/src.strongest), src.peakHz)
}

// Same fundamental change as g6Swell, evaluating only the two frames.
// The common normalization gain cancels in their ratio.
func radiationSwell(x []float64, hz float64) float64 {
	level := func(i int) float64 {
		power := kit.Spectrum(x[i*2048:i*2048+4096], kit.Hann(4096))
		return decayBand(kit.Map(power[:1024], math.Sqrt), hz)
	}
	return 20 * math.Log10(level(9)/level(6))
}
