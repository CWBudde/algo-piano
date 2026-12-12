// Package hammerstudy shares C4 recording and attack measurements across offline commands.
package hammerstudy

import (
	"encoding/json"
	"fmt"
	"math"
	"math/cmplx"
	"os"
	"path/filepath"

	algofft "github.com/cwbudde/algo-fft"
	"github.com/cwbudde/algo-piano/piano"
	"github.com/cwbudde/algo-piano/preset"
	"github.com/cwbudde/wav"
	"github.com/go-audio/audio"
)

const Rate = 48000
const framesPerMS = Rate / 1000

type Window struct {
	RMS        float64 `json:"rms"`
	RelativeDB float64 `json:"db_re_sustain"`
	TrebleDB   float64 `json:"power_above_3khz_db_re_total"`
}

type Take struct {
	Name    string  `json:"name"`
	Contact float32 `json:"hammer_contact_time_scale"`
	Early   Window  `json:"ms_0_5"`
	Late    Window  `json:"ms_5_20"`
	Sustain float64 `json:"rms_ms_100_500"`
	Gain    float64 `json:"listening_gain"`
	samples []float32
}

type Rig struct {
	gate, body     *piano.Params
	bodyIR, roomIR []byte
}

func Load() (*Rig, error) {
	gate, err := preset.LoadJSON("assets/presets/fitted-c4-mayfly.json")
	if err != nil {
		return nil, err
	}
	body, err := preset.LoadJSON("assets/presets/default.json")
	if err != nil {
		return nil, err
	}
	// The fitted preset has a legacy room only. Supply the shipped body
	// explicitly and keep the fitted wet branch in the full comparison.
	if gate.IRWavPath == "" || gate.BodyIRWavPath != "" || gate.RoomIRWavPath != "" {
		return nil, fmt.Errorf("expected a legacy room-only gate preset")
	}
	bodyIR, err := os.ReadFile(body.BodyIRWavPath)
	if err != nil {
		return nil, err
	}
	roomIR, err := os.ReadFile(gate.IRWavPath)
	if err != nil {
		return nil, err
	}

	return &Rig{gate, body, bodyIR, roomIR}, nil
}

func (r *Rig) Contact() float32 { return r.gate.HammerContactTimeScale }

func (r *Rig) Engine(path string, scale float32) (*piano.Piano, error) {
	if path != "dry" && path != "body" && path != "full" {
		return nil, fmt.Errorf("unknown path %q", path)
	}
	gate, body := r.gate, r.body
	bodyIR, roomIR := r.bodyIR, r.roomIR
	params := *gate
	params.HammerContactTimeScale = scale
	params.IRWavPath = "" // install IRs below so load errors cannot silently select identity
	p := piano.NewPiano(Rate, 16, &params)
	dry, gain, wet := float32(1), float32(1), float32(0)
	if path != "dry" {
		if err := p.SetBodyIRFromBytes(bodyIR); err != nil {
			return nil, err
		}
		dry, gain = body.BodyDryMix, body.BodyIRGain
	}
	if path == "full" {
		if err := p.SetRoomIRFromBytes(roomIR); err != nil {
			return nil, err
		}
		wet = gate.IRWetMix
	}
	p.SetIRMix(dry, gain, wet, gate.IRGain)

	return p, nil
}

func Measure(name string, scale float32, samples []float32) (Take, error) {
	if len(samples) < Rate || len(samples)%2 != 0 {
		return Take{}, fmt.Errorf("need at least 500 ms of stereo samples")
	}
	var err error
	t := Take{Name: name, Contact: scale, samples: samples}
	t.Sustain = rms(t.samples[100*framesPerMS*2 : 500*framesPerMS*2])
	if !(t.Sustain > 0) {
		return Take{}, fmt.Errorf("%s has no sustain", t.Name)
	}
	for _, v := range t.samples {
		if !(v >= -1 && v <= 1) {
			return Take{}, fmt.Errorf("%s raw sample %g outside WAV encoder range", t.Name, v)
		}
	}
	t.Early, err = measure(t.samples[:5*framesPerMS*2], t.Sustain)
	if err != nil {
		return Take{}, err
	}
	t.Late, err = measure(t.samples[5*framesPerMS*2:20*framesPerMS*2], t.Sustain)
	if err != nil {
		return Take{}, err
	}

	return t, nil
}

// Save writes the original samples before applying a single listening gain
// to each take. Match sustain RMS and reserve 10% peak headroom for all files.
func Save(dir string, takes []Take) error {
	target := 0.1
	for _, t := range takes {
		for _, v := range t.samples {
			if v == 0 {
				continue
			}
			target = math.Min(target, 0.9*t.Sustain/math.Abs(float64(v)))
		}
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	for i := range takes {
		t := &takes[i]
		t.Gain = target / t.Sustain
		path := filepath.Join(dir, t.Name)
		if err := writeStereo(path+".wav", t.samples); err != nil {
			return err
		}
		for j, v := range t.samples {
			t.samples[j] = float32(float64(v) * t.Gain)
		}
		if err := writeStereo(path+"-listen.wav", t.samples); err != nil {
			return err
		}
	}
	data, err := json.MarshalIndent(takes, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "onset.json"), append(data, '\n'), 0644)
}

func Render(p *piano.Piano, velocity int) []float32 {
	const release = 7 * Rate / 2
	p.NoteOn(60, velocity)
	samples := make([]float32, 0, 2*5*Rate)
	for i := 0; i < 5*Rate; i += 128 {
		if i >= release && i-128 < release {
			p.NoteOff(60)
		}
		samples = append(samples, p.Process(128)...)
	}
	return samples
}

func rms(samples []float32) float64 {
	var sum float64
	for _, v := range samples {
		sum += float64(v) * float64(v)
	}
	return math.Sqrt(sum / float64(len(samples)))
}

// Measure stereo energy without downmixing. Hann window the original span,
// then zero-pad for a common bin grid across the two attack intervals.
func measure(samples []float32, sustain float64) (Window, error) {
	const size = 1024
	plan, err := algofft.NewPlanReal64(size)
	if err != nil {
		return Window{}, err
	}
	var total, treble float64
	n := len(samples) / 2
	for ch := 0; ch < 2; ch++ {
		buf := make([]float64, size)
		spec := make([]complex128, size/2+1)
		for i := 0; i < n; i++ {
			buf[i] = float64(samples[2*i+ch]) * (0.5 - 0.5*math.Cos(2*math.Pi*float64(i)/float64(n-1)))
		}
		if err := plan.Forward(spec, buf); err != nil {
			return Window{}, err
		}
		for k, z := range spec {
			a := cmplx.Abs(z)
			power := a * a
			if k != 0 && k != size/2 {
				power *= 2
			}
			total += power
			if k*Rate > 3000*size {
				treble += power
			}
		}
	}
	if !(treble > 0 && total > 0) {
		return Window{}, fmt.Errorf("empty attack spectrum")
	}
	level := rms(samples)
	return Window{level, 20 * math.Log10(level/sustain), 10 * math.Log10(treble/total)}, nil
}

func writeStereo(path string, samples []float32) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	enc := wav.NewEncoder(f, Rate, 32, 2, 3)
	if err := enc.Write(&audio.Float32Buffer{Format: &audio.Format{SampleRate: Rate, NumChannels: 2}, Data: samples, SourceBitDepth: 32}); err != nil {
		return err
	}
	return enc.Close()
}
