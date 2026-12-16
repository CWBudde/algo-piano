package diagnostic

import (
	"encoding/json"
	"math"
	"path/filepath"
	"testing"

	"github.com/cwbudde/algo-piano/analysis"
	"github.com/cwbudde/algo-piano/internal/fitcommon"
	"github.com/cwbudde/algo-piano/piano"
	"github.com/cwbudde/algo-piano/preset"
)

func TestC4FitPreset(t *testing.T) {
	const rate = 44100
	path := filepath.Join(t.TempDir(), "c4.wav")
	x := make([]float32, rate)
	for i := range x {
		sec := float64(i) / rate
		for k := 1.0; k <= 8; k++ {
			hz := analysis.MIDIToHz(60) * k * math.Sqrt(1+0.0003*k*k)
			x[i] += float32(0.25 * math.Exp(-sec) * math.Sin(2*math.Pi*hz*sec) / k)
		}
	}
	if err := fitcommon.WriteMonoWAV(path, x, rate); err != nil {
		t.Fatal(err)
	}
	for _, model := range []string{"dwg", "modal"} {
		r, err := fit(path, 60, model)
		if err != nil {
			t.Fatal(err)
		}
		data, err := json.Marshal(r)
		if err != nil {
			t.Fatal(err)
		}
		var p preset.File
		if err := json.Unmarshal(data, &p); err != nil {
			t.Fatal(err)
		}
		params := piano.NewDefaultParams()
		if err := preset.ApplyFile(params, &p); err != nil {
			t.Fatal(err)
		}
		n := params.PerNote[60]
		if n == nil || string(params.StringModel) != model || n.Inharmonicity != float32(r.Stretch.Inharmonicity) || n.Inharmonicity <= 0 {
			t.Fatalf("invalid fitted %s preset %s", model, data)
		}
		if model == "dwg" {
			if n.Loss != float32(r.Decay.Loss) {
				t.Fatalf("loss %v", n.Loss)
			}
		} else {
			freq := analysis.MIDIToHz(60) * math.Sqrt(1+r.Stretch.B)
			retention := 1 - float64(params.ModalUndampedLoss)*(1-float64(n.Loss)+.00000035*freq)
			if math.Abs(retention-r.Decay.PerSample) > 1e-7 {
				t.Fatalf("modal retention %.9g, target %.9g", retention, r.Decay.PerSample)
			}
		}
	}
}
