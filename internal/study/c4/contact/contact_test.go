//go:build offline

package contact

import (
	"math"
	"testing"

	"github.com/cwbudde/algo-piano/internal/hammerstudy"
)

func TestInitialPartialPower(t *testing.T) {
	x := make([]float64, hammerstudy.Rate/50)
	for i := range x {
		x[i] = 0.5 * math.Sin(2*math.Pi*261.6255653005986*3*float64(i)/hammerstudy.Rate)
	}
	p := power(x)
	for i, v := range p {
		want := 0.
		if i == 2 {
			want = 0.125
		}
		if math.Abs(v-want) > 1e-4 {
			t.Fatalf("partial %d got %g, want %g", i+1, v, want)
		}
	}
}
