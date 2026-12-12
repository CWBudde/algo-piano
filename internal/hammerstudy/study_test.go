package hammerstudy

import (
	"math"
	"testing"
)

func TestWindowsAndSustain(t *testing.T) {
	samples := make([]float32, Rate)
	for i := 0; i < len(samples)/2; i++ {
		f, a := 1000., 0.125
		if i < Rate/200 {
			a = 0.25
		} else if i < Rate/50 {
			f = 6000
			a = 0.5
		}
		v := float32(a * math.Sin(2*math.Pi*f*float64(i)/Rate))
		samples[2*i], samples[2*i+1] = v, -v
	}
	m, err := Measure("test", 1, samples)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(m.Early.RelativeDB-6.02) > 0.01 || math.Abs(m.Late.RelativeDB-12.04) > 0.01 || m.Early.TrebleDB > -40 || m.Late.TrebleDB < -0.01 {
		t.Fatalf("unexpected windows %+v %+v", m.Early, m.Late)
	}
}
