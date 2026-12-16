package bridge

import (
	"math"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestDistance(t *testing.T) {
	x := make([]float64, 96000)
	for i := range x {
		x[i] = math.Sin(float64(i) / 10)
	}
	if d := analyze(x).distance(kit.Scaled(x, .1)); kit.Peak(d[:]) > 1e-9 {
		t.Errorf("distance %v to the same signal at another level", d)
	}
	y := append(x[:48000:48000], kit.Scaled(x[48000:], .5)...)
	if d := analyze(x).distance(y); math.Abs(d[1]-kit.DB20(2)) > 1e-9 || d[0] == 0 {
		t.Errorf("distance %v to a faster decay", d)
	}
}
