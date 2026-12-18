//go:build js && wasm && pianoweb

package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"strings"
	"syscall/js"
	"unsafe"

	"github.com/cwbudde/algo-piano/dynamics"
	"github.com/cwbudde/algo-piano/internal/compact"
	"github.com/cwbudde/algo-piano/internal/hybrid"
	"github.com/cwbudde/algo-piano/internal/measured"
	"github.com/cwbudde/algo-piano/internal/physicalfit"
	"github.com/cwbudde/algo-piano/internal/studyvoice"
	"github.com/cwbudde/algo-piano/piano"
)

func init() {
	var mkII *hybrid.SingleBank
	hybrids := make(map[string]*piano.HybridBank)
	js.Global().Set("wasmInstallHybrid", js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) != 2 || !args[1].InstanceOf(js.Global().Get("Uint8Array")) {
			return false
		}
		sound := args[0].String()
		switch sound {
		case "steinway", "salamander", "kawai-grand", "meta-upright", "yamaha-c3", "rhodes-mk2":
		default:
			return false
		}
		data := make([]byte, args[1].Length())
		js.CopyBytesToGo(data, args[1])
		// HYB1 pairs two gzip banks. Older private servers send the strike alone.
		var sustain io.Reader
		if len(data) >= 8 && string(data[:4]) == "HYB1" {
			n := binary.LittleEndian.Uint32(data[4:8])
			data = data[8:]
			if n == 0 || n >= uint32(len(data)) {
				return false
			}
			sustain = bytes.NewReader(data[n:])
			data = data[:n]
		}
		if sound == "rhodes-mk2" {
			if sustain == nil {
				return false
			}
			bank, err := hybrid.DecodeSingleSustain(bytes.NewReader(data), sustain, 28, 100)
			if err != nil {
				println("cannot load Mark II hybrid:", err.Error())
				return false
			}
			mkII = bank
			return true
		}
		bank, err := piano.LoadHybridSustainBank(bytes.NewReader(data), sustain, compact.MinNote, compact.MaxNote)
		if err != nil {
			println("cannot load hybrid:", sound, err.Error())
			return false
		}
		hybrids[sound] = bank
		return true
	}))
	studyHybrid = func(sound string, rate int, overrides string, bridge piano.BridgeMode) (*piano.Piano, error) {
		cfg := piano.NewDefaultParams()
		cfg.MinNote, cfg.MaxNote = compact.MinNote, compact.MaxNote
		cfg.ResonanceEnabled, cfg.ResonanceGain = true, .00003
		cfg.BridgeMode = bridge
		var controls struct {
			Gain *float32 `json:"resonance_gain"`
		}
		if overrides != "" {
			if err := json.Unmarshal([]byte(overrides), &controls); err != nil {
				return nil, err
			}
			if controls.Gain != nil {
				if *controls.Gain < 0 || *controls.Gain > .00037 {
					return nil, fmt.Errorf("invalid hybrid resonance gain")
				}
				cfg.ResonanceGain = *controls.Gain
			}
		}
		return piano.NewHybridPianoForSound(sound, rate, 16, cfg, hybrids[sound])
	}

	var current *studyvoice.Bank
	studyVoice = func(model, sound string, rate int) liveVoice {
		if model == "dwg-hybrid" && sound == "rhodes-mk2" && mkII != nil {
			return measured.NewMarkIIHybrid(mkII, rate)
		}
		if current != nil && current.Model == model && current.Sound == sound {
			if model == "compact" {
				if !compactPiano.Select(sound) {
					return nil
				}
				compactPiano.Reset()
				return &compactStudy{Live: current.NewLive(rate), harp: strings.HasPrefix(sound, "harpsi-"), pedal: sound == "cp80"}
			}
			return current.NewLive(rate)
		}
		return nil
	}
	js.Global().Set("wasmInstallStudy", js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) != 1 {
			return false
		}
		v := args[0]
		b := &studyvoice.Bank{Model: v.Get("model").String(), Sound: v.Get("sound").String()}
		rows := v.Get("rows")
		if b.Model == "compact" {
			payload := v.Get("compact")
			if !payload.InstanceOf(js.Global().Get("Uint8Array")) || rows.Length() != 0 {
				return false
			}
			data := make([]byte, payload.Length())
			js.CopyBytesToGo(data, payload)
			if err := compact.InstallWebBank(b.Sound, data); err != nil {
				println("invalid study Compact bank:", err.Error())
				return false
			}
		} else if rows.Length() == 0 || rows.Length() > 128 {
			return false
		}
		for i := 0; i < rows.Length(); i++ {
			r := rows.Index(i)
			samples := copySamples(r.Get("data"))
			if len(samples) < 9600 {
				return false
			}
			b.Strikes = append(b.Strikes, studyvoice.Strike{Key: r.Get("key").Int(), Velocity: r.Get("velocity").Int(), Samples: samples})
		}
		actions := v.Get("actions")
		for i := range b.Actions {
			if a := actions.Index(i); a.Truthy() {
				b.Actions[i] = copySamples(a)
			}
		}
		current = b
		return true
	}))
	// Worker only. Run the same 48 kHz physical engine used by the fitter.
	js.Global().Set("wasmStudyLoop", js.FuncOf(func(_ js.Value, args []js.Value) any {
		var fit physicalfit.Note
		key, n := args[0].Int(), args[1].Int()
		if key < 21 || key > 108 || n < 9600 || n > 288000 || json.Unmarshal([]byte(args[2].String()), &fit) != nil {
			return nil
		}
		p := piano.NewStudyString(key, &fit)
		p.NoteOn(key, 80)
		out := make([]float32, n)
		for i := 0; i < n; i += 128 {
			y := p.Process(128)
			for j := range min(128, n-i) {
				out[i+j] = y[j*2]
			}
		}
		a := js.Global().Get("Uint8Array").New(n * 4)
		js.CopyBytesToJS(a, unsafe.Slice((*byte)(unsafe.Pointer(&out[0])), n*4))
		return a
	}))
}

func copySamples(a js.Value) []float32 {
	if !a.InstanceOf(js.Global().Get("Uint8Array")) || a.Length() == 0 || a.Length()%4 != 0 || a.Length() > 48000*4*30 {
		return nil
	}
	v := make([]float32, a.Length()/4)
	js.CopyBytesToGo(unsafe.Slice((*byte)(unsafe.Pointer(&v[0])), a.Length()), a)
	return v
}

// The existing Compact engine owns all partials and dynamics. The fitted
// voice supplies only action sounds and shares the selected output effects.
type compactStudy struct {
	*studyvoice.Live
	harp, pedal bool
}

func (c *compactStudy) DynamicsResponse() *dynamics.Response { return &compactPiano.Response }

func (c *compactStudy) NoteOn(key, v int) {
	if v <= 0 || key < 48 || key > 83 {
		return
	}
	gain := .045
	if c.harp {
		v = 80
	} else {
		gain = 3000. / 32768 * math.Pow(10, compactPiano.DynamicsDB(key, v)/20)
	}
	c.Live.Hold(key, gain)
	compactPiano.NoteOn(key, v)
}

func (c *compactStudy) NoteOff(key int) {
	compactPiano.NoteOff(key)
	c.Live.NoteOff(key)
}

func (c *compactStudy) Sustain(depth float64) {
	if !c.pedal {
		compactPiano.Sustain(0)
		return
	}
	c.Live.Sustain(depth)
}

func (c *compactStudy) Render(out []float32) {
	compactPiano.Render(out)
	c.Live.Mix(out)
}
