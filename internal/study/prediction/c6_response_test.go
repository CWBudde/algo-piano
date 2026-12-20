package main

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/globalfit"
	"github.com/cwbudde/algo-piano/internal/study/kit"
	"gonum.org/v1/gonum/mat"
)

// Real and imaginary rows of each demodulated window stay adjacent.
func portBand(y []float64, hz float64) []float64 {
	z := baseband(y, hz)
	out := make([]float64, 2*len(z))
	for i, x := range z {
		out[2*i], out[2*i+1] = real(x), imag(x)
	}
	return out
}

type portResponse struct {
	bench *feltBench
	k     calibration
	count int
	scale float64
	a     *mat.Dense
}

// Each column excites a single hammer contact at a single allowed sample.
// The whole system, including the other two wires, stays connected.
func newPortResponse(b *feltBench, k calibration, f [][]float64, scale float64) portResponse {
	n := len(f[0])
	if n == 0 || len(f) != 3 || n != len(f[1]) || n != len(f[2]) {
		panic("wire contacts")
	}
	q := portResponse{bench: b, k: k, count: n, scale: scale}
	for j := range f {
		unit := make([][]float64, 3)
		unit[j] = []float64{scale}
		ir := b.full.render(unit, frames)
		delayed := make([]float64, frames)
		for l := range n {
			copy(delayed[l:], ir)
			if l > 0 {
				delayed[l-1] = 0
			}
			col := portBand(delayed, k.Hz)
			if q.a == nil {
				q.a = mat.NewDense(len(col), 3*n, nil)
			}
			q.a.SetCol(j*n+l, col)
		}
	}
	return q
}

func (q portResponse) replay(x []float64) ([]float64, float64) {
	var f [3][]float64
	for j := range f {
		f[j] = kit.Scaled(x[j*q.count:(j+1)*q.count], q.scale)
	}
	y := slices.Clone(q.bench.full.render(f[:], frames))
	var via mat.VecDense
	via.MulVec(q.a, mat.NewVecDense(len(x), x))
	band := portBand(y, q.k.Hz)
	err := kit.Norm(kit.Sub(via.RawVector().Data, band)) / kit.Norm(band)
	if !(err < 1e-8) {
		panic("wire response mismatch")
	}
	return y, err
}

const portTail = 2 * c6TailStart

func (q portResponse) solve(out *strings.Builder, channel string, ref, original []float64) [][]float64 {
	target := portBand(ref, q.k.Hz)
	var signals [][]float64
	rows, cols := q.a.Dims()
	for _, start := range []int{0, portTail} {
		a := q.a.Slice(start, rows, 0, cols).(*mat.Dense)
		y := target[start:]
		control, _ := portCertificate(a, y, original, false)
		for j, fit := range []portFit{control, pushFit(a, y), signedFit(a, y)} {
			x := fit.weights
			signal, err := q.replay(x)
			z := portBand(signal, q.k.Hz)
			whole := kit.Norm(kit.Sub(z, target)) / kit.Norm(target)
			tail := kit.Norm(kit.Sub(z[portTail:], target[portTail:])) / kit.Norm(target[portTail:])
			region, score := "whole", whole
			if start == 0 {
				signals = append(signals, signal)
			} else {
				region, score = "tail", tail
			}
			if !(math.Abs(score-fit.error) < 1e-8 && kit.Norm(x) <= 1+1e-9 &&
				(j == 0 || math.Abs(score-fit.lower) < 1e-8) && (j == 2 || slices.Min(x) >= 0 && kit.Sum(x) <= 1+1e-9)) {
				panic("optimality or force check")
			}
			var positive, negative float64
			for _, v := range x {
				positive += max(v, 0)
				negative += max(-v, 0)
			}
			label := []string{"hammer", "push", "signed"}[j]
			fmt.Fprintf(out, "%d,%s,%s,%s,%g,%g,%g,%g,%g,%g,%g,%g\n", q.k.Held, channel, region, label, whole, tail, fit.lower, fit.support, positive, negative, kit.Norm(x), err)
		}
	}
	return signals
}

// Keep the control's gain in every fit. Only a recording's unknown
// overall gain is removed, with one common gain for the two stereo inputs.
func portLevels(out *strings.Builder, k calibration, view string, channels [][][]float64) {
	var levels [22][4]float64
	for _, signals := range channels {
		for j, x := range signals {
			for l, spec := range globalfit.FrameSpectra(x) {
				levels[l][j] += c6BandPower(k, spec)
			}
		}
	}
	for j, r := range levels {
		if j*2048 < poleCut {
			continue
		}
		fmt.Fprintf(out, "%d,%s,%d,%g,%g,%g,%g\n", k.Held, view, j, kit.DB10(r[0]/float64(len(channels))), kit.DB10(r[1]/r[0]), kit.DB10(r[2]/r[0]), kit.DB10(r[3]/r[0]))
	}
}

func portStrike(s fieldState, i int, x feltSetting, targets [][]float64, checks, errors, levels, curve *strings.Builder) {
	p, n := feltPanel(s, s.Keys[i], x)
	b := p.prepare(n)
	defer b.close()
	k := x.K
	speed := oldSpeed(k, k.Held)
	f := b.mech.Forces(k, x.S, speed, launchG, letOff)
	h, r, a := x.S.Impact(p.keys, n, speed, launchG, letOff, p.b.Modes, p.shape, 120, p.mass, false)
	if !(len(f) == 3 && a.MaxResidual < 1e-10 && a.FeltStored == 0 && a.FeltLoss >= 0 && a.Work > 0 && slices.Min(h) >= 0) {
		panic("C6 energy")
	}
	total := kit.Sum(h)
	bank := s.Bodies[i]
	bank.Impact.apply(k, k.Held, h, r)
	direct := bank.mix(k, r, h)
	gain := 1 / kit.RMS(direct[:poleCut])
	ref := kit.Scaled(direct, gain)
	q := newPortResponse(&b, k, f, total*gain)
	original := kit.Scaled(slices.Concat(f...), 1/total)
	control, replay := q.replay(original)
	err := kit.Norm(kit.Sub(control, ref)) / kit.Norm(ref)
	if !(err < 1e-8 && math.Abs(kit.Sum(original)-1) < 1e-10) {
		panic("C6 direct reconstruction")
	}
	var all [][][]float64
	for j, ch := range []string{"mid", "left", "right"} {
		fits := q.solve(errors, ch, targets[j], original)
		all = append(all, append([][]float64{targets[j]}, fits...))
	}
	portLevels(levels, k, "mid", all[:1])
	portLevels(levels, k, "stereo", all[1:])
	weights := q.fitLevel(curve, original, targets)
	var drive [3][]float64
	for j := range drive {
		drive[j] = kit.Scaled(weights[j*q.count:(j+1)*q.count], total)
	}
	work := b.mech.InputWork(drive[:])
	diff := math.Abs(b.mech.InputWork(f)-a.Work) / a.Work
	if !(work > 0 && diff < 1e-10) {
		panic("wire work")
	}
	// Even if gravity acts throughout contact, a retreating hammer must
	// lose at least this much momentum before the last push ends.
	mass := 2 * a.Input / (speed * speed)
	stop := mass * (speed - launchG*float64(q.count)/frames)
	fmt.Fprintf(checks, "%d,%d,%d,%d,%g,%g,%g,%g,%g,%g,%g,%g,%g,%g\n", k.Held, len(p.keys), len(p.b.Modes), q.count, total/frames, a.MaxResidual, err, replay, a.Input, a.Work, work, diff, stop, speed)
}

func TestC6Response(t *testing.T) {
	dir, s, x, idx := unisonReference(t)
	mid, left, right := c6Recordings(t)
	var checks, errors, levels, curve strings.Builder
	for l, i := range idx {
		gain := 1 / math.Sqrt(.5*(kit.Power(left[l][:poleCut])+kit.Power(right[l][:poleCut])))
		targets := [][]float64{kit.Scaled(mid[l], 1/kit.RMS(mid[l][:poleCut])), kit.Scaled(left[l], gain), kit.Scaled(right[l], gain)}
		portStrike(s, i, x[i], targets, &checks, &errors, &levels, &curve)
		t.Log("verified", x[i].K.Held)
	}
	feltWrite(dir, "checks", "Held,Keys,Modes,Samples,Impulse,Residual,Direct,Replay,Input,HammerWork,FitWork,WorkError,StopImpulse,Speed", []string{checks.String()})
	feltWrite(dir, "errors", "Held,Channel,Region,Input,Whole,Tail,Lower,Support,Push,Pull,Norm,Replay", []string{errors.String()})
	feltWrite(dir, "levels", "Held,View,Frame,RecordedDB,HammerDB,PushDB,SignedDB", []string{levels.String()})
	feltWrite(dir, "curve", "Held,Frame,ErrorDB,RMSDB,Score,AttackDB,PeakShare,Sum,Replay", []string{curve.String()})
}
