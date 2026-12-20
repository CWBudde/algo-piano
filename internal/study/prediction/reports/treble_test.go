package reports

import (
	"github.com/cwbudde/algo-piano/internal/study/kit"
	"math"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"
	"testing"
)

func TestBodyFixedLag(t *testing.T) {
	rng := rand.New(rand.NewPCG(42, 1))
	var x, y stereo
	for c := range x {
		x[c] = make([]float64, 54000)
		y[c] = make([]float64, 54000)
		for i := range x[c] {
			v := rng.NormFloat64()
			x[c][i] = v
			if i >= pad+10240 && i < pad+24576 {
				v = -v
			}
			y[c][(i+73)%54000] = v
		}
	}
	lag, r := compareBody(x, y)
	back, _ := compareBody(y, x)
	if lag != 73 || back != -73 || !slices.Equal(r, []float64{1, 1, -1, 1}) {
		t.Fatalf("lags %d %d correlations %v", lag, back, r)
	}
}
func TestBodyBand(t *testing.T) {
	var s stereo
	for c, f := range []float64{400, 880} {
		s[c] = make([]float64, rate)
		for i := range rate {
			s[c][i] = math.Sin(2 * math.Pi * f * float64(i) / rate)
		}
	}
	y := bandpass(s)
	for i := 2400; i < rate-2400; i++ {
		if math.Abs(y[0][i]-s[0][i]) > 1e-4 || math.Abs(y[1][i]) > 1e-4 {
			t.Fatalf("filter mismatch at %d", i)
		}
	}
}
func TestBodyTwoRates(t *testing.T) {
	floor := kit.Linspace(.00001, .001, 18)
	db := kit.Matrix(18, 22)
	decay := func(i int, t float64) float64 {
		a := math.Pow(10, -6.*hop/rate/t)
		return math.Pow(a, float64(i)) * 2 / (1 + a)
	}
	for i, f := range floor {
		for j := range db[i] {
			db[i][j] = kit.DB10((.99*decay(j, .35)+.01*decay(j, 1.5))*(1-f) + f)
		}
	}
	for _, cap := range []int{0, 85, 600} {
		p, loss, held := fitDecay(db, floor, cap)
		if cap == 600 {
			if !slices.Equal(p, []float64{.35, 1.5, -20}) || loss >= 1e-8 || slices.Max(held) >= 1e-8 {
				t.Fatalf("fit %v loss %g held %v", p, loss, held)
			}
		} else if slices.Min(held) <= .1 {
			t.Fatalf("cap %d: %v", cap, held)
		}
	}
}
func TestBodyArchive(t *testing.T) {
	dir := root("treblebody")
	data := []rows{read(dir, "strikes"), read(dir, "pairs"), read(dir, "bands")}
	verify := func() { verifyBody(data[0], data[1], data[2]) }
	verify()
	for i, rs := range data {
		data[i] = rs[1:]
		if kit.Run(verify) == nil {
			t.Errorf("accepted missing row in table %d", i)
		}
		data[i] = rs
	}
}

// Compare fresh FFmpeg measurements with the archived unrounded CSVs.
func TestBodyReplay(t *testing.T) {
	dir := os.Getenv("TREBLE_BODY_REPLAY")
	if dir == "" {
		t.Skip("set TREBLE_BODY_REPLAY to a fresh treble-body extraction")
	}
	for _, name := range []string{"strikes", "pairs", "bands"} {
		want, got := read(root("treblebody"), name), read(dir, name)
		if len(want) != len(got) {
			t.Fatalf("%s: got %d rows, want %d", name, len(got), len(want))
		}
		for i, r := range want {
			if !slices.Equal(r.Keys(), got[i].Keys()) {
				t.Fatalf("%s: mismatched columns", name)
			}
			for _, key := range r.Keys() {
				a, b := r.Text(key), got[i].Text(key)
				if a == b {
					continue
				}
				x, xerr := strconv.ParseFloat(a, 64)
				y, yerr := strconv.ParseFloat(b, 64)
				if xerr != nil || yerr != nil || !closeTo(x, y, 1e-10) {
					t.Fatalf("%s row %d %s: got %q, want %q", name, i+1, key, b, a)
				}
			}
		}
	}
}
