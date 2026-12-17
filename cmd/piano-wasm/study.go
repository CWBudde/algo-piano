//go:build js && wasm && pianostudy

package main

import (
	"encoding/json"
	"syscall/js"
	"unsafe"

	"github.com/cwbudde/algo-piano/internal/physicalfit"
	"github.com/cwbudde/algo-piano/internal/studyvoice"
	"github.com/cwbudde/algo-piano/piano"
)

func init() {
	var current *studyvoice.Bank
	studyVoice = func(model, sound string, rate int) liveVoice {
		if current != nil && current.Model == model && current.Sound == sound {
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
		if rows.Length() == 0 || rows.Length() > 128 {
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
