// Package dynamics maps a MIDI strike to independent timbre and amplitude.
// All gains are ratios against the calibration already in the selected bank.
package dynamics

//go:generate go run generate.go

import (
	"fmt"
	"math"
)

// Settings affects future strikes. Start with Defaults before editing controls.
type Settings struct {
	Mode                 string // balanced, normalized, measured or custom
	Range, Individuality float64
	Sensitivity, Timbre  float64 // exponents applied to normalized velocity
	Tilt                 float64 // dB per octave about middle C
}

// Defaults returns the acoustic piano playback settings.
func Defaults() Settings {
	return Settings{Mode: "balanced", Range: 1, Individuality: 1, Sensitivity: 1, Timbre: 1}
}

type anchors [3]float64

// Response is a voice's note-on calibration. Its zero value is a bypass.
type Response struct {
	settings                    Settings
	sound                       string
	metaPhysical, electricModal bool
	keys, balancedKeys          *[88][3]int16
	shared                      anchors
}

// New starts acoustic pianos in Balanced and preserves the native Rhodes curve.
func New(sound, model string) Response {
	r := Response{sound: sound, metaPhysical: sound == "meta-upright" && model != "compact", electricModal: (sound == "rhodes" || sound == "wurlitzer") && model == "modal"}
	if keys, ok := measured[sound]; ok {
		r.keys = &keys
		r.balancedKeys = balanced[sound]
		r.settings = Defaults()
		for _, row := range keys {
			for i, x := range row {
				r.shared[i] += float64(x) / (100 * 88)
			}
		}
	}
	return r
}

// SetDynamics validates a complete update before applying it.
func (r *Response) SetDynamics(s Settings) error {
	switch s.Mode {
	case "original": // Compatibility for callers requesting the bank calibration.
	case "normalized", "measured":
	case "balanced":
		if r.balancedKeys == nil {
			return fmt.Errorf("balanced dynamics require a fitted acoustic piano")
		}
	case "custom":
		if !(s.Range >= .25 && s.Range <= 2 && s.Individuality >= 0 && s.Individuality <= 1 && s.Sensitivity >= .25 && s.Sensitivity <= 3 && s.Timbre >= .25 && s.Timbre <= 3 && s.Tilt >= -3 && s.Tilt <= 3) {
			return fmt.Errorf("invalid custom dynamics settings")
		}
	default:
		return fmt.Errorf("unknown dynamics mode %q", s.Mode)
	}
	if r.sound == "" && s.Mode != "original" {
		return fmt.Errorf("dynamics require a fitted instrument")
	}
	r.settings = s
	return nil
}

func db(x float64) float64 { return 20 * math.Log10(x) }

func standard(v float64) float64 {
	if v <= 32 {
		return db(.26 * v / 32)
	}
	if v <= 80 {
		return db(.26 + .29*(v-32)/48)
	}
	return db(.55 + .45*(v-80)/47)
}

// PCHIP for the fixed, slightly uneven 32/80/127 grid. Endpoint slopes
// cannot reverse the direction of a monotone pair of adjacent segments.
func (a anchors) level(v float64) float64 {
	if v <= 32 {
		return a[0] + db(v/32)
	}
	d0, d1 := (a[1]-a[0])/48, (a[2]-a[1])/47
	mid := 0.
	if d0 > 0 && d1 > 0 {
		mid = 285 / (142/d0 + 143/d1)
	}
	if v <= 80 {
		return cubic(a[0], a[1], 48*max(0., (143*d0-48*d1)/95), 48*mid, (v-32)/48)
	}
	return cubic(a[1], a[2], 47*mid, 47*max(0., (142*d1-47*d0)/95), (v-80)/47)
}

func cubic(a, b, m, n, t float64) float64 {
	return a + t*(m+t*(3*(b-a)-2*m-n+t*(m+n-2*(b-a))))
}

func (r *Response) key(note int, amount float64) anchors {
	a := r.shared
	for i, x := range r.keys[note-21] {
		a[i] += amount * (float64(x)/100 - a[i])
	}
	return a
}

func (r *Response) original(note int, v float64) float64 {
	if r.metaPhysical {
		return r.key(note, 1).level(v)
	}
	if r.electricModal {
		if r.sound == "wurlitzer" {
			return db(.08/(3000./32768)) + 1.05*db(v/127)
		}
		return db(.08/(3000./32768)) + 1.5*db(v/127)
	}
	return standard(v)
}

// DynamicsDB returns the target attack RMS in dB relative to 3000/32768.
// This is the dry calibration, before tone edits, room and master effects.
func (r *Response) DynamicsDB(note, velocity int) float64 {
	if note < 21 || note > 108 || velocity <= 0 {
		return math.Inf(-1)
	}
	v := float64(min(127, velocity))
	s := r.settings
	switch s.Mode {
	case "normalized":
		return standard(v)
	case "balanced":
		row := r.balancedKeys[note-21]
		a := anchors{float64(row[0]) / 100, float64(row[1]) / 100, float64(row[2]) / 100}
		return a[2] + .75*(a.level(v)-a[2])
	case "measured":
		if r.keys != nil {
			return r.key(note, 1).level(v)
		}
	case "custom":
		x := 127 * math.Pow(v/127, s.Sensitivity)
		var hard, level float64
		if r.keys != nil {
			a := r.key(note, s.Individuality)
			hard, level = a[2], a.level(x)
		} else {
			hard, level = r.original(note, 127), r.original(note, x)
		}
		return hard + s.Range*(level-hard) + s.Tilt*float64(note-60)/12
	}
	return r.original(note, v)
}

// Strike selects the timbre layer and compensates its built-in level.
// Untouched voices skip all logarithms and power functions.
func (r *Response) Strike(note, velocity int) (int, float64) {
	s := r.settings
	if s.Mode == "" || s.Mode == "original" || note < 21 || note > 108 || velocity <= 0 ||
		(s.Mode == "measured" && (r.metaPhysical || r.keys == nil)) ||
		(s.Mode == "normalized" && !r.metaPhysical && !r.electricModal) {
		return velocity, 1
	}
	v := min(velocity, 127)
	if s.Mode == "custom" && s.Timbre != 1 {
		v = max(1, int(math.Round(127*math.Pow(float64(v)/127, s.Timbre))))
	}
	return v, math.Pow(10, (r.DynamicsDB(note, velocity)-r.original(note, float64(v)))/20)
}
