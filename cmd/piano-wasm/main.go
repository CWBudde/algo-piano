//go:build js && wasm

package main

import (
	"math"
	"strings"
	"syscall/js"
	"unsafe"

	"github.com/cwbudde/algo-dsp/dsp/effects/dynamics"
	"github.com/cwbudde/algo-dsp/dsp/effects/reverb"
	strike "github.com/cwbudde/algo-piano/dynamics"
	"github.com/cwbudde/algo-piano/internal/compact"
	"github.com/cwbudde/algo-piano/internal/measured"
	"github.com/cwbudde/algo-piano/internal/webvoice"
	"github.com/cwbudde/algo-piano/piano"
)

type liveVoice interface {
	NoteOn(int, int)
	NoteOff(int)
	Sustain(float64)
	Render([]float32)
	DynamicsResponse() *strike.Response
}

var (
	studyHybrid    func(int, string, piano.BridgeMode) (*piano.Piano, error)
	studyVoice     func(string, string, int) liveVoice
	webRate        int
	modalWurlitzer *measured.WurlitzerBank
	modalMkII      *measured.Bank
	tone           physicalTone
	globalPiano    *piano.Piano
	electric       liveVoice
	compactPiano   *compact.Engine
	compactActive  bool
	outputBuffer   []float32
	masterGain     = float32(1)
	limiterOn      bool
	limiters       [2]*dynamics.Limiter
	reverbOn       bool
	reverbs        [2]*reverb.Reverb
)

const (
	limiterCeilingDB      = -1.0
	limiterReleaseMS      = 80.0
	defaultReverbWet      = 0.2
	defaultReverbRoomSize = 0.72
)

func main() {
	registerBankLoader()
	registerExports()
	println("WASM piano module loaded")
	select {}
}

func registerExports() {
	js.Global().Set("wasmSetDynamics", js.FuncOf(wasmSetDynamics))
	js.Global().Set("wasmDynamicsCurve", js.FuncOf(wasmDynamicsCurve))
	js.Global().Set("wasmInit", js.FuncOf(wasmInit))
	js.Global().Set("wasmNoteOn", js.FuncOf(wasmNoteOn))
	js.Global().Set("wasmKeyDown", js.FuncOf(wasmKeyDown))
	js.Global().Set("wasmNoteOff", js.FuncOf(wasmNoteOff))
	js.Global().Set("wasmSetSustain", js.FuncOf(wasmSetSustain))
	js.Global().Set("wasmSetSustainAmount", js.FuncOf(wasmSetSustainAmount))
	js.Global().Set("wasmSetCouplingMode", js.FuncOf(wasmSetCouplingMode))
	js.Global().Set("wasmSetPhysicalParameter", js.FuncOf(wasmSetPhysicalParameter))
	js.Global().Set("wasmSetCompactParameter", js.FuncOf(wasmSetCompactParameter))
	js.Global().Set("wasmGetVoiceDefaults", js.FuncOf(wasmGetVoiceDefaults))
	js.Global().Set("wasmSetStringModel", js.FuncOf(wasmSetStringModel))
	js.Global().Set("wasmLoadIR", js.FuncOf(wasmLoadIR))
	js.Global().Set("wasmSetIRMix", js.FuncOf(wasmSetIRMix))
	js.Global().Set("wasmSetMasterGain", js.FuncOf(wasmSetMasterGain))
	js.Global().Set("wasmSetLimiterEnabled", js.FuncOf(wasmSetLimiterEnabled))
	js.Global().Set("wasmSetReverbEnabled", js.FuncOf(wasmSetReverbEnabled))
	js.Global().Set("wasmSetReverbAmount", js.FuncOf(wasmSetReverbAmount))
	js.Global().Set("wasmSetReverbRoomSize", js.FuncOf(wasmSetReverbRoomSize))
	js.Global().Set("wasmProcessBlock", js.FuncOf(wasmProcessBlock))
	js.Global().Set("wasmGetMemoryBuffer", js.FuncOf(wasmGetMemoryBuffer))
}

func wasmInit(this js.Value, args []js.Value) interface{} {
	if len(args) < 1 {
		return nil
	}
	sampleRate := args[0].Int()

	webRate = sampleRate
	globalPiano = nil
	electric = nil
	compactPiano = compact.New(sampleRate)
	compactActive = true
	initOutputEffects(float64(sampleRate))

	// Pre-allocate output buffer for 128 stereo frames
	outputBuffer = make([]float32, 128*2)

	println("Piano initialized at", sampleRate, "Hz")
	return nil
}

func wasmGetVoiceDefaults(this js.Value, args []js.Value) interface{} {
	if len(args) == 0 {
		return ""
	}
	raw, err := webvoice.Defaults(args[0].String())
	if err != nil {
		return ""
	}
	return raw
}

func initOutputEffects(sampleRate float64) {
	for channel := range limiters {
		limiter, err := dynamics.NewLimiter(sampleRate)
		if err != nil {
			println("failed to create output limiter:", err.Error())
			continue
		}
		if err := limiter.SetThreshold(limiterCeilingDB); err != nil {
			println("failed to set limiter ceiling:", err.Error())
		}
		if err := limiter.SetRelease(limiterReleaseMS); err != nil {
			println("failed to set limiter release:", err.Error())
		}
		limiters[channel] = limiter

		room := reverb.NewReverb()
		room.SetDry(1)
		room.SetWet(defaultReverbWet)
		room.SetRoomSize(defaultReverbRoomSize)
		reverbs[channel] = room
	}
}

func wasmNoteOn(this js.Value, args []js.Value) interface{} {
	if len(args) < 2 || compactPiano == nil {
		return nil
	}
	note := args[0].Int()
	velocity := args[1].Int()
	if compactActive {
		compactPiano.NoteOn(note, velocity)
	} else if electric != nil {
		electric.NoteOn(note, velocity)
	} else {
		globalPiano.NoteOn(note, velocity)
	}
	return nil
}

func wasmKeyDown(this js.Value, args []js.Value) interface{} {
	if len(args) < 1 || compactPiano == nil {
		return nil
	}
	note := args[0].Int()
	if globalPiano != nil {
		globalPiano.KeyDown(note)
	}
	return nil
}

func wasmNoteOff(this js.Value, args []js.Value) interface{} {
	if len(args) < 1 || compactPiano == nil {
		return nil
	}
	note := args[0].Int()
	if compactActive {
		compactPiano.NoteOff(note)
	} else if electric != nil {
		electric.NoteOff(note)
	} else {
		globalPiano.NoteOff(note)
	}
	return nil
}

func wasmSetSustain(this js.Value, args []js.Value) interface{} {
	if len(args) < 1 || compactPiano == nil {
		return nil
	}
	depth := 0.
	if args[0].Bool() {
		depth = 1
	}
	setPedal(depth)
	return nil
}

// wasmSetSustainAmount sets continuous sustain pedal depth in [0,1], mapping a
// half-pedal onto physical damper contact rather than a release timer.
func wasmSetSustainAmount(this js.Value, args []js.Value) interface{} {
	if len(args) < 1 || compactPiano == nil {
		return nil
	}
	setPedal(args[0].Float())
	return nil
}

func setPedal(depth float64) {
	compactPiano.Sustain(depth)
	if electric != nil {
		electric.Sustain(depth)
	} else if globalPiano != nil {
		globalPiano.SetSustainPedalAmount(float32(depth))
	}
}

func wasmSetCouplingMode(this js.Value, args []js.Value) interface{} {
	if len(args) < 1 || globalPiano == nil {
		return false
	}
	modeRaw := strings.TrimSpace(strings.ToLower(args[0].String()))
	mode := piano.CouplingMode(modeRaw)
	return globalPiano.SetCouplingMode(mode)
}

func wasmSetStringModel(this js.Value, args []js.Value) interface{} {
	if len(args) < 1 || compactPiano == nil {
		return false
	}
	name := strings.TrimSpace(strings.ToLower(args[0].String()))
	var overrides string
	if len(args) > 1 {
		overrides = args[1].String()
	}
	// Older callers supply a combined voice name without a sound.
	sound := "steinway"
	if len(args) > 2 {
		sound = args[2].String()
		if studyVoice != nil {
			if voice := studyVoice(name, sound, webRate); voice != nil {
				electric = voice
				tone = newPhysicalTone(webRate)
				compactActive = false
				globalPiano = nil
				return true
			}
		}
		switch sound {
		case "rhodes-mk2":
			if name != "modal" || modalMkII == nil {
				return false
			}
			electric = measured.NewLive(modalMkII, webRate)
			tone = newPhysicalTone(webRate)
			compactActive = false
			globalPiano = nil
			return true
		case "wurlitzer":
			if name == "compact" {
				break
			}
			if name != "modal" || modalWurlitzer == nil {
				return false
			}
			electric = modalWurlitzer.NewLive(webRate)
			tone = newPhysicalTone(webRate)
			compactActive = false
			globalPiano = nil
			return true
		case "rhodes":
			if name != "modal" {
				break
			}
			bank, err := loadRhodes()
			if err != nil {
				println("cannot load Rhodes:", err.Error())
				return false
			}
			next, err := measured.NewRhodes(bank, webRate, overrides)
			if err != nil {
				return false
			}
			electric = next
			tone = newPhysicalTone(webRate)
			compactActive = false
			globalPiano = nil
			return true
		case "steinway", "salamander", "kawai-grand", "meta-upright", "yamaha-c3":
		default:
			return false
		}
		switch name {
		case "compact":
			name = sound
		case "dwg", "modal":
		case "dwg-hybrid":
			if studyHybrid == nil || sound != "steinway" {
				return false
			}
		default:
			return false
		}
	}
	if compactPiano.Select(name) {
		if !compactActive {
			compactPiano.Reset()
		}
		compactActive = true
		electric = nil
		globalPiano = nil
		return true
	}
	bridge := piano.BridgeParallel
	if sound != "rhodes" && len(args) > 3 {
		bridge = piano.BridgeMode(args[3].String())
	}
	var next *piano.Piano
	var err error
	if name == "dwg-hybrid" && studyHybrid != nil {
		next, err = studyHybrid(webRate, overrides, bridge)
	} else {
		next, err = webvoice.NewWithBridge(webRate, name, sound, overrides, bridge)
	}
	if err != nil {
		println("cannot select model:", err.Error())
		return false
	}
	electric = nil
	globalPiano = next
	tone = newPhysicalTone(webRate)
	compactActive = false
	return true
}

func wasmSetPhysicalParameter(this js.Value, args []js.Value) interface{} {
	if (globalPiano == nil && electric == nil) || len(args) < 2 || args[1].Type() != js.TypeNumber {
		return false
	}
	v := args[1].Float()
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return false
	}
	switch args[0].String() {
	case "hammer_stiffness_scale":
		if globalPiano == nil {
			return false
		}
		globalPiano.SetHammerStiffnessScale(float32(max(.6, min(1.8, v))))
	case "voice_gain":
		tone.setGain(max(.01, min(5, v)))
	case "brightness":
		tone.setBrightness(max(-12, min(12, v)))
	default:
		return false
	}
	return true
}

func wasmSetCompactParameter(this js.Value, args []js.Value) interface{} {
	if compactPiano == nil || len(args) < 2 || args[1].Type() != js.TypeNumber {
		return false
	}
	return compactPiano.Set(args[0].String(), args[1].Float())
}

// wasmLoadIR applies an impulse response at runtime.
//
// Usage: wasmLoadIR(kind, buffer) with kind "body" or "room". The legacy
// single-argument form wasmLoadIR(buffer) is still accepted and targets the
// room slot. Returns true on success.
func wasmLoadIR(this js.Value, args []js.Value) interface{} {
	if len(args) < 1 || globalPiano == nil {
		return false
	}

	kind := "room"
	src := args[0]
	if len(args) >= 2 {
		kind = strings.TrimSpace(strings.ToLower(args[0].String()))
		src = args[1]
	}
	if kind != "body" && kind != "room" {
		println("unknown IR kind:", kind)
		return false
	}

	irData, ok := irBytesFromJS(src)
	if !ok {
		return false
	}

	var err error
	if kind == "body" {
		err = globalPiano.SetBodyIRFromBytes(irData)
	} else {
		err = globalPiano.SetRoomIRFromBytes(irData)
	}
	if err != nil {
		println("failed to apply", kind, "IR:", err.Error())
		return false
	}

	println("applied", kind, "IR:", len(irData), "bytes")
	return true
}

// irBytesFromJS copies an ArrayBuffer/Uint8Array into a Go byte slice.
func irBytesFromJS(src js.Value) ([]byte, bool) {
	uint8Array := js.Global().Get("Uint8Array")
	arrayBuffer := js.Global().Get("ArrayBuffer")

	if src.InstanceOf(arrayBuffer) {
		src = uint8Array.New(src)
	}
	if !src.InstanceOf(uint8Array) {
		println("IR data is not an ArrayBuffer/Uint8Array")
		return nil, false
	}

	length := src.Get("byteLength").Int()
	if length == 0 {
		println("IR data is empty")
		return nil, false
	}

	irData := make([]byte, length)
	copied := js.CopyBytesToGo(irData, src)
	if copied != length {
		println("IR copy mismatch:", copied, "of", length)
		return nil, false
	}
	return irData, true
}

// wasmSetIRMix sets the dual-IR mix: (bodyDry, bodyGain, roomWet, roomGain).
func wasmSetIRMix(this js.Value, args []js.Value) interface{} {
	if len(args) < 4 || globalPiano == nil {
		return false
	}
	globalPiano.SetIRMix(
		float32(args[0].Float()),
		float32(args[1].Float()),
		float32(args[2].Float()),
		float32(args[3].Float()),
	)
	return true
}

func wasmSetMasterGain(this js.Value, args []js.Value) interface{} {
	if len(args) < 1 {
		return false
	}
	masterGain = float32(clamp01(args[0].Float()))
	return true
}

func wasmSetLimiterEnabled(this js.Value, args []js.Value) interface{} {
	if len(args) < 1 {
		return false
	}
	limiterOn = args[0].Bool()
	if !limiterOn {
		for _, limiter := range limiters {
			if limiter != nil {
				limiter.Reset()
			}
		}
	}
	return true
}

func wasmSetReverbEnabled(this js.Value, args []js.Value) interface{} {
	if len(args) < 1 {
		return false
	}
	reverbOn = args[0].Bool()
	if !reverbOn {
		for _, room := range reverbs {
			if room != nil {
				room.Reset()
			}
		}
	}
	return true
}

func wasmSetReverbAmount(this js.Value, args []js.Value) interface{} {
	if len(args) < 1 {
		return false
	}
	wet := clamp01(args[0].Float())
	for _, room := range reverbs {
		if room != nil {
			room.SetWet(wet)
		}
	}
	return true
}

func wasmSetReverbRoomSize(this js.Value, args []js.Value) interface{} {
	if len(args) < 1 || args[0].Type() != js.TypeNumber {
		return false
	}
	size := args[0].Float()
	if math.IsNaN(size) || math.IsInf(size, 0) {
		return false
	}
	// Room size sets comb feedback directly. Match algo-dsp's limit below unity.
	size = min(0.98, max(0, size))
	for _, room := range reverbs {
		if room != nil {
			room.SetRoomSize(size)
		}
	}
	return true
}

func clamp01(value float64) float64 {
	if value < 0 {
		return 0
	}
	if value > 1 {
		return 1
	}
	return value
}

func wasmProcessBlock(this js.Value, args []js.Value) interface{} {
	if len(args) < 1 || compactPiano == nil {
		return 0
	}

	numFrames := args[0].Int()
	if numFrames < 1 {
		return 0
	}
	if numFrames > 128 {
		numFrames = 128
	}

	output := outputBuffer[:2*numFrames]
	if compactActive {
		compactPiano.Render(output)
	} else {
		if electric != nil {
			electric.Render(output)
		} else {
			globalPiano.ProcessInto(output)
		}
		tone.process(output)
	}
	processOutputEffects(output)

	// Return pointer to buffer in WASM linear memory
	ptr := &outputBuffer[0]
	return float64(uintptr(unsafe.Pointer(ptr)))
}

// Enforce the advertised ceiling even during the limiter attack.
var limiterPeak = math.Pow(10, limiterCeilingDB/20)

func processOutputEffects(output []float32) {
	for i := 0; i+1 < len(output); i += 2 {
		for channel := 0; channel < 2; channel++ {
			sample := float64(output[i+channel])
			if reverbOn && reverbs[channel] != nil {
				sample = reverbs[channel].ProcessSample(sample)
			}
			sample *= float64(masterGain)
			if limiterOn && limiters[channel] != nil {
				sample = max(-limiterPeak, min(limiterPeak, limiters[channel].ProcessSample(sample)))
			}
			output[i+channel] = float32(sample)
		}
	}
}

func wasmGetMemoryBuffer(this js.Value, args []js.Value) interface{} {
	mem := js.Global().Get("__algoPianoWasmMemory")
	if !mem.Truthy() {
		return js.Null()
	}
	return mem.Get("buffer")
}

func activeResponse() *strike.Response {
	switch {
	case compactActive && compactPiano != nil:
		return &compactPiano.Response
	case electric != nil:
		return electric.DynamicsResponse()
	case globalPiano != nil:
		return &globalPiano.Response
	default:
		return nil
	}
}

func wasmSetDynamics(_ js.Value, args []js.Value) any {
	r := activeResponse()
	if r == nil || len(args) != 6 || args[0].Type() != js.TypeString {
		return false
	}
	for _, a := range args[1:] {
		if a.Type() != js.TypeNumber {
			return false
		}
	}
	return r.SetDynamics(strike.Settings{Mode: args[0].String(), Range: args[1].Float(), Individuality: args[2].Float(), Sensitivity: args[3].Float(), Timbre: args[4].Float(), Tilt: args[5].Float()}) == nil
}

func wasmDynamicsCurve(_ js.Value, args []js.Value) any {
	r := activeResponse()
	if r == nil || len(args) != 1 || args[0].Type() != js.TypeNumber {
		return nil
	}
	n := args[0].Int()
	if n < 21 || n > 108 {
		return nil
	}
	values := make([]any, 127)
	for i := range values {
		values[i] = r.DynamicsDB(n, i+1)
	}
	return values
}
