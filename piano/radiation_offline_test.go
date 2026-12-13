//go:build offline

package piano

import (
	"math"
	"testing"
)

func TestRadiationStudyIsolatedStrike(t *testing.T) {
	p := NewPiano(48000, 16, NewDefaultParams())
	bank := p.ringing.bank
	prev := bank.Group(60).strings[0]
	neighbor := bank.Group(61).strings[0]
	before := bank.upper[60]
	p.ConfigureRadiationStudy(60, RadiationStudy{Cents: 7, ScatterDB: 3, ScatterDecay: .6, ScatterCorner: 3200, UpperRelease: 12, StringRelease: 20, ModeDB: -2})
	next := bank.Group(60).strings[0]
	if next == prev || next.f0 <= prev.f0 || bank.Group(61).strings[0] != neighbor {
		t.Fatal("wrong note retuned")
	}
	loss := -float64(next.f0) * math.Log(float64(next.damperReflection/next.baseReflection))
	if math.Abs(loss-20) > .001 {
		t.Fatalf("damper loss %g", loss)
	}
	p.NoteOn(60, 118)
	p.Process(128)
	upper := bank.upper[60]
	if upper.scatter <= before.scatter || upper.modes[0].gain >= before.modes[0].gain || upper.pole == before.pole || upper.release == before.release || upper.decay == before.decay {
		t.Fatal("upper settings lost on strike")
	}
}
