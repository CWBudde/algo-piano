//go:build offline

package piano

import "math"

// RadiationStudy configures one isolated DWG strike before NoteOn.
// Cents transposes the whole unison. Damping rates are in nepers/second.
type RadiationStudy struct {
	Cents, ScatterDB, ScatterDecay, ScatterCorner, UpperRelease, StringRelease, ModeDB float64
}

// ConfigureRadiationStudy changes only the struck group in this offline instance.
func (p *Piano) ConfigureRadiationStudy(note int, model RadiationStudy) {
	bank := p.ringing.bank
	g := bank.Group(note)
	if bank.stringModel != StringModelDWG || g == nil || g.isActive() {
		panic("expected an unstruck DWG note")
	}
	for i, s := range g.strings {
		f := s.f0 * float32(math.Exp2(model.Cents/1200))
		wave := NewStringWaveguide(p.sampleRate, f)
		_, inh := stringSettings(note, p.params)
		wave.SetLoopLoss(s.baseReflection, s.lowpassCoeff)
		wave.initDispersion(inh)
		// Extra loss per round trip, independent of register.
		wave.damperReflection = wave.baseReflection * float32(math.Exp(-model.StringRelease/float64(f)))
		wave.SetDamper(true)
		g.strings[i] = wave
	}
	u := &bank.upper[note]
	sr := float64(p.sampleRate)
	u.scatter *= float32(math.Pow(10, model.ScatterDB/20))
	u.decay = float32(math.Exp(-model.ScatterDecay / sr))
	u.pole = float32(math.Exp(-2 * math.Pi * model.ScatterCorner / sr))
	u.release = float32(math.Exp(-model.UpperRelease / sr))
	for j := range u.n {
		u.modes[j].gain *= float32(math.Pow(10, model.ModeDB/20))
	}
}
