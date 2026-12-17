//go:build pianostudy || (js && wasm && pianoweb)

package piano

import "github.com/cwbudde/algo-piano/internal/physicalfit"

// NewStudyString reproduces a single independently fitted electric strike.
// The recorded layer occupies the solver's middle velocity slot.
func NewStudyString(key int, fit *physicalfit.Note) *Piano {
	p := NewDefaultParams()
	p.StringModel = StringModelDWG
	p.fit = map[int]*physicalfit.Note{key: fit}
	p.MinNote, p.MaxNote = key, key
	p.ModalPartials = 12
	p.ModalGainExponent = .5
	p.UnisonCrossfeed = .0001
	p.BridgeCoupling = .004
	p.BodyDryMix = 1
	p.RoomWetMix = 0
	p.ResonanceEnabled = true
	p.ResonanceGain = .00003
	p.PerNote[key] = &NoteParams{StrikePosition: .119}
	return NewPiano(48000, 16, p)
}
