package strikecheck

import (
	"math"
	"testing"
)

func TestPair(t *testing.T) {
	for _, split := range []float64{0, 1.4} {
		x := make([]float64, 2*rate)
		for i := range x {
			s := float64(i) / rate
			x[i] = math.Exp(-1.5*s) * math.Sin(2*math.Pi*261*s)
			if split > 0 {
				x[i] += .65 * math.Exp(-2*s) * math.Sin(2*math.Pi*(261+split)*s)
			}
		}
		a, b, ok := stablePair(track(x, 262))
		if split == 0 {
			if ok {
				t.Fatal("false pair")
			}
			continue
		}
		if !ok || math.Abs(b.hz-a.hz-split) > .01 || math.Abs(a.loss-13.029) > .05 || math.Abs(b.loss-17.372) > .05 {
			t.Fatal(a, b, ok)
		}
	}
}

func TestPartition(t *testing.T) {
	r := [][]float64{{3, 4, 0}}
	a := [][]float64{{0, 4, 0}}
	b := [][]float64{{3, 0, 0}}
	p := compare(r, a, b)
	if math.Abs(p.delta[0]-.2) > 1e-10 {
		t.Fatal(p)
	}
}

func TestDecay(t *testing.T) {
	z := make([]complex128, 17)
	for i := range z {
		z[i] = complex(math.Pow(10, -12*float64(i)/400), 0)
	}
	loss, ripple := decay(z)
	if math.Abs(loss-12) > 1e-6 || ripple > 1e-5 {
		t.Fatal(loss, ripple)
	}
}

func TestOpposingBands(t *testing.T) {
	r, a, b := make([]float64, 50), make([]float64, 50), make([]float64, 50)
	r[22], r[45] = 3, 4
	a[45], b[22] = 4, 3
	p := compare([][]float64{r}, [][]float64{a}, [][]float64{b})
	if p.delta[1] >= 0 || p.delta[2] <= 0 || math.Abs(p.delta[1]+p.delta[2]-.2) > 1e-10 {
		t.Fatal(p)
	}
}
