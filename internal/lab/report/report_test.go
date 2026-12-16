package report

import (
	"io"
	"math"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/fitcommon"
	"github.com/cwbudde/algo-piano/internal/lab/dataset"
)

func TestPortableComparison(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "input.wav")
	x := make([]float32, 12000)
	for i := range x {
		x[i] = float32(.1 * math.Sin(2*math.Pi*440*float64(i)/rate))
	}
	if err := fitcommon.WriteMonoFloat32WAV(src, x, rate); err != nil {
		t.Fatal(err)
	}
	d := &dataset.Prepared{Name: "A < B", Notes: []int{69}, Velocities: []float64{103.5}, Files: [][]string{{src}}}
	c := Candidate{Label: "Test", Render: func(key int, vel float64, n int) ([]float64, error) {
		y := make([]float64, n)
		for i := range y {
			y[i] = 4 * float64(x[i])
		}
		return y, nil
	}}
	dest := filepath.Join(dir, "results")
	if err := Build(dest, d, "test", []Candidate{c}, io.Discard); err != nil {
		t.Fatal(err)
	}
	if err := Build(dest, d, "test", []Candidate{c}, io.Discard); err == nil {
		t.Fatal("overwrote a study")
	}
	root, err := os.OpenRoot(dest)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = root.Close() }()
	h := handler(root)
	for path, want := range map[string]int{"/": 200, "/measurements.csv": 200, "/strike-000-00.wav": 200, "/strike-000-01.wav": 200, "/../input.wav": 404, "/unexpected": 404} {
		r := httptest.NewRecorder()
		h.ServeHTTP(r, httptest.NewRequest("GET", path, nil))
		if r.Code != want {
			t.Errorf("%s: %d", path, r.Code)
		}
		if path == "/" && (!strings.Contains(r.Body.String(), "A &lt; B") || !strings.Contains(r.Body.String(), "0.00%")) {
			t.Errorf("unexpected page %s", r.Body.String())
		}
	}
	a, err := os.ReadFile(filepath.Join(dest, "strike-000-00.wav"))
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dest, "strike-000-01.wav"))
	if err != nil || string(a) != string(b) {
		t.Fatal("level matching failed")
	}
}
