package kit

import (
	"errors"
	"math"
	"path/filepath"
	"slices"
	"testing"
)

var samples = []float64{3, 1, 4, 1, 5, 9, 2, 6}

func near(t *testing.T, name string, got, want []float64) {
	t.Helper()
	if len(got) != len(want) || Peak(Sub(got, want)) > 1e-12 {
		t.Errorf("%s = %v, want %v", name, got, want)
	}
}

// The expected values come from NumPy and SciPy.
func TestNumPyConventions(t *testing.T) {
	near(t, "Round", []float64{float64(Round(.5)), float64(Round(1.5)), float64(Round(-2.5)), Decimals(.125, 2)}, []float64{0, 2, -2, .12})
	near(t, "Percentile", []float64{Percentile(samples, 0), Percentile(samples, 15), Percentile(samples, 50), Percentile(samples, 95)}, []float64{1, 1.05, 3.5, 7.95})
	near(t, "Hann", Hann(5), []float64{0, .5, 1, .5, 0})
	near(t, "Spectrum", Spectrum(samples, Fill(8, 1)), []float64{961, 68.71572875253809, 13, 125.28427124746191, 9})
	near(t, "PCHIP", PCHIP([]float64{0, 1, 3, 4}, []float64{0, 2, 3, 1}, []float64{.5, 2, 3.5}), []float64{1.2053571428571428, 2.7142857142857144, 2.354166666666667})
	// The filter uses another series for the Bessel function.
	if d := Sub(ResamplePoly(samples, 3, 2)[:6], []float64{3.001818520661332, 1.4571536777459821, 1.5920073382287465, 4.002424694215109, 2.6375394735428133, 0.4361340384139697}); Peak(d) > 1e-8 {
		t.Errorf("ResamplePoly is off by %v", d)
	}
	near(t, "Interp", []float64{Interp(-1, []float64{0, 2}, []float64{5, 9}), Interp(.5, []float64{0, 2}, []float64{5, 9}), Interp(3, []float64{0, 2}, []float64{5, 9})}, []float64{5, 6, 9})
	near(t, "Median", []float64{NaNMedian([]float64{math.NaN(), 4, 1, 2, 9})}, []float64{3})
	if got := Combinations(4, 2); len(got) != 6 || !slices.Equal(got[1], []int{0, 2}) {
		t.Errorf("Combinations = %v", got)
	}
}

func TestReprMatchesPython(t *testing.T) {
	for v, want := range map[float64]string{1: "1.0", 1e-5: "1e-05", 1e16: "1e+16", 1e15: "1000000000000000.0", .1: "0.1", 1.5e-7: "1.5e-07", 123456789.125: "123456789.125"} {
		if got := Repr(v); got != want {
			t.Errorf("Repr(%v) = %s, want %s", v, got, want)
		}
	}
}

func TestObjectsKeepOrderAndNumbers(t *testing.T) {
	const text = `{"b":1,"a":[1.5,null,true],"c":{"x":1e-05}}`
	v := Decode([]byte(text))
	if got := string(Encode(v, true)); got != text {
		t.Errorf("round trip %s, want %s", got, text)
	}
	o := v.(*Object)
	changed := o.With("b", 2)
	if o.Int("b") != 1 || changed.Int("b") != 2 || !slices.Equal(changed.Keys(), []string{"b", "a", "c"}) {
		t.Errorf("With changed %v to %v", o, changed)
	}
	if !Equal(o.Get("c"), changed.Get("c")) || Equal(o, changed) {
		t.Error("Equal does not compare values")
	}
}

func TestFilesRoundTrip(t *testing.T) {
	dir := t.TempDir()
	want := NewArray([][]float64{{1, 2.5, -3}, {4, 5, 6}})
	for _, kind := range []string{"<f8", "<f4"} {
		want.Type = kind
		path := filepath.Join(dir, "a.npz")
		SaveNPZ(path, []string{"x"}, want)
		got := LoadNPZ(path)["x"]
		if !slices.Equal(got.Shape, want.Shape) || !slices.Equal(got.Data, want.Data) {
			t.Errorf("%s: %v %v, want %v %v", kind, got.Shape, got.Data, want.Shape, want.Data)
		}
	}
	pcm, rate, channels := DecodeWAV(EncodeWAV([]int16{0, 1, -32768, 32767}, 44100, 2))
	if rate != 44100 || channels != 2 || len(pcm) != 4 {
		t.Errorf("WAV %v %d Hz, %d channels", pcm, rate, channels)
	}
	path := filepath.Join(dir, "t.csv")
	WriteCSV(path, []*Object{NewObject("name", "a,b", "value", .1)})
	if rows := ReadCSV(path); len(rows) != 1 || rows[0].Text("name") != "a,b" || rows[0].Float("value") != .1 {
		t.Errorf("CSV %v", rows)
	}
}

func TestRunReportsFailures(t *testing.T) {
	cause := errors.New("broken")
	if err := Run(func() { Must(1, cause) }); !errors.Is(err, cause) {
		t.Errorf("Run returned %v", err)
	}
	if err := Run(func() { Edited("a a", [2]string{"a", "b"}) }); err == nil {
		t.Error("accepted an ambiguous edit")
	}
	if err := Run(func() { Parallel(8, 3, func(i int) { Assert(i != 5, "item %d", i) }) }); err == nil {
		t.Error("lost a failure in a worker")
	}
}

func TestExp2RoundsLikePython(t *testing.T) {
	for x, want := range map[float64]float64{0: 1, -3: .125, -7.25: 0.0065695032441696445, -5.5: 0.02209708691207961, -4.25: 0.052556025953357156, -2.5: 0.1767766952966369, -0.3333333333333333: 0.7937005259840998, 1.3333333333333333: 2.5198420997897464, 3.3333333333333335: 10.079368399158986, 4.916666666666667: 30.203978005814196, 6.583333333333333: 95.8916529201076} {
		if got := Exp2(x); got != want {
			t.Errorf("Exp2(%v) = %v, want %v", x, got, want)
		}
	}
}
