// Package webvoice builds the physical web voices from the same presets
// as the offline renderer, without filesystem access in the browser.
package webvoice

import (
	"encoding/json"
	"fmt"
	"path"

	"github.com/cwbudde/algo-piano/assets"
	"github.com/cwbudde/algo-piano/internal/compact"
	"github.com/cwbudde/algo-piano/piano"
	"github.com/cwbudde/algo-piano/preset"
)

func profile(model string) (preset.File, error) {
	var f preset.File
	var name string
	switch model {
	case "dwg":
		name = "fitted-c4-mayfly"
	case "modal":
		name = "modal-prior"
	default:
		return f, fmt.Errorf("unknown model %q", model)
	}
	data, err := assets.Web.ReadFile("presets/" + name + ".json")
	if err != nil {
		return f, err
	}
	if err = json.Unmarshal(data, &f); err != nil {
		return f, err
	}
	// Match the engine's legacy single-IR interpretation before exposing
	// the four independent mixer controls to the browser.
	if f.RoomIRWavPath == "" && f.BodyIRWavPath == "" && f.IRWavPath != "" {
		f.RoomIRWavPath, f.IRWavPath = f.IRWavPath, ""
		unity := float32(1)
		f.BodyDryMix, f.BodyIRGain, f.RoomWetMix, f.RoomGain = f.IRDryMix, &unity, f.IRWetMix, f.IRGain
	}
	return f, nil
}

func Defaults(model string) (string, error) {
	f, err := profile(model)
	if err != nil {
		return "", err
	}
	data, err := json.Marshal(f)
	return string(data), err
}

func New(rate int, model, overrides string) (*piano.Piano, error) {
	f, err := profile(model)
	if err != nil {
		return nil, err
	}
	if overrides != "" {
		var values map[string]float64
		if err = json.Unmarshal([]byte(overrides), &values); err != nil {
			return nil, err
		}
		if err = json.Unmarshal([]byte(overrides), &f); err != nil {
			return nil, err
		}
	}
	p := piano.NewDefaultParams()
	if err = preset.ApplyFile(p, &f); err != nil {
		return nil, err
	}
	p.MinNote, p.MaxNote = compact.MinNote, compact.MaxNote
	body, room := p.BodyIRWavPath, p.RoomIRWavPath
	p.BodyIRWavPath, p.RoomIRWavPath, p.IRWavPath = "", "", ""
	engine := piano.NewPiano(rate, 16, p)
	for _, ir := range []struct {
		name    string
		install func([]byte) error
	}{{body, engine.SetBodyIRFromBytes}, {room, engine.SetRoomIRFromBytes}} {
		if ir.name == "" {
			continue
		}
		data, err := assets.Web.ReadFile(path.Join("presets", ir.name))
		if err != nil {
			return nil, err
		}
		if err = ir.install(data); err != nil {
			return nil, err
		}
	}
	return engine, nil
}
