package main

import (
	"fmt"
	"math"
	"os"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Does uneven hammer contact predict how the mixture of the wires changes
// with loudness? In loud_pitch_test.go partials glide against pp, each in its
// own way. If the wires are not level, a soft hammer reaches them in other
// proportions than a loud one, and their beats differ.
//
// The existing fits of all keys have wire heights. The glide was never a
// goal of these fits. Take the fit that has not heard the loud strike, mf or
// ff, and compute the glide of partials 1 to 3 on the 18 plain keys. Level
// wires with an even face are the control, with everything else unchanged.
//
// Uneven contact predicts the change if at mf and at ff the rank correlation
// with the recordings over all keys and partials
//
//  1. is higher than for 95% of random assignments of the fits to the keys,
//     which keep the three partials of a fit together,
//  2. is higher than that of the control.
//
// The rule was fixed before the first computation. It was known that many
// heights lie at their limit and differ between the two fits of a key. The
// evaluation is in calreport/uneven.go.
func TestUnevenMeasure(t *testing.T) {
	in, _ := lawData(t)
	var ids []int
	for i := range in.x {
		if k := in.x[i].K; k.Held != 32 && slices.Contains(pitchPlain, k.Key) {
			ids = append(ids, i)
		}
	}
	kit.Assert(len(ids) == 2*len(pitchPlain), "uneven keys")
	rows := make([]string, len(ids))
	kit.Parallel(len(ids), 4, func(n int) {
		i := ids[n]
		p := in.seed(i)
		held := slices.Index(grandGrid, p.X.K.Held)
		for level := range 2 {
			if level == 1 {
				p.X = omitPlain(p.X)
			}
			k := p.X.K
			panel, at := feltPanel(in.s, in.s.Keys[i], p.X)
			var y [2][]float64
			for j, l := range []int{0, held} {
				h, z, a := p.Loss.Impact(p.X.S, panel.keys, at, oldSpeed(k, grandGrid[l]), launchG, letOff, panel.b.Modes, panel.shape, 120, panel.mass, false)
				kit.Assert(a.MaxResidual < 1e-10, "uneven energy")
				bank := in.s.Bodies[i]
				bank.Impact.apply(k, grandGrid[l], h, z)
				y[j] = bank.mix(k, z, h)
			}
			for h := 1; h <= 3; h++ {
				hz := k.Hz * float64(h) * math.Sqrt((1+k.B*float64(h*h))/(1+k.B))
				rows[n] += fmt.Sprintf("%d,%d,%d,%d,%.4g,%.4g,%.5g\n", k.Key, k.Held, h, level, k.GapLeft, k.GapRight, pitchGlide(hz, pitchBand(hz, y[1]), pitchBand(hz, y[0])))
			}
		}
	})
	feltWrite(os.Getenv("FIELD_RUN"), "uneven", "Key,Velocity,Partial,Level,GapLeft,GapRight,Glide", rows)
}

// Level wires need no other change to the setting.
func TestUneven(t *testing.T) {
	x := feltSetting{K: calibration{Key: 60, GapLeft: 1e-4, GapRight: -1e-4, Cents: 1, Skew: .2, Stiffness: 1e10}}
	y := omitPlain(x)
	x.K.GapLeft, x.K.GapRight = 0, 0
	if x != y {
		t.Fatal(y)
	}
}
