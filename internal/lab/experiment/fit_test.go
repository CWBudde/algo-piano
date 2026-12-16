package experiment

import (
	"bytes"
	"io"
	"math"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/fitcommon"
	"github.com/cwbudde/algo-piano/internal/lab/dataset"
	"github.com/cwbudde/algo-piano/internal/lab/fit/modal"
)

func TestIncrementalFit(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", dir)
	a, b := filepath.Join(dir, "a.wav"), filepath.Join(dir, "b.wav")
	write := func(path string, hz float64) {
		x := make([]float32, 12000)
		for i := range x {
			x[i] = float32(.2 * math.Sin(2*math.Pi*hz*float64(i)/48000))
		}
		if err := fitcommon.WriteMonoFloat32WAV(path, x, 48000); err != nil {
			t.Fatal(err)
		}
	}
	write(a, 440)
	write(b, 880)
	d := &dataset.Prepared{Name: "test", Release: .4, Notes: []int{69, 81}, Velocities: []float64{64}, Files: [][]string{{a}, {b}}}
	opts := modal.Options{Modes: 1, Duration: .25}
	first, err := Fit(d, true, opts, 2, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	d.Release = .7
	d.Bark = 1
	var log bytes.Buffer
	second, err := Fit(d, true, opts, 2, &log)
	if err != nil || strings.Count(log.String(), "cached") != 2 || !reflect.DeepEqual(first.Zones[0].Poles, second.Zones[0].Poles) || second.Zones[0].Release != .7 {
		t.Fatalf("expected cache hits: %v, %s", err, &log)
	}
	write(b, 875)
	log.Reset()
	if _, err = Fit(d, true, opts, 2, &log); err != nil || !strings.Contains(log.String(), "cached MIDI 69") || !strings.Contains(log.String(), "fitted MIDI 81") {
		t.Fatalf("wrong invalidation: %v %s", err, &log)
	}
	opts.Passes = 1
	log.Reset()
	if _, err = Fit(d, true, opts, 2, &log); err != nil || strings.Contains(log.String(), "cached") {
		t.Fatalf("reused different solver settings: %v %s", err, &log)
	}
}

func TestSplit(t *testing.T) {
	d := &dataset.Prepared{Velocities: []float64{24, 60, 84, 103.5, 119.5}, Files: [][]string{{"a", "b", "c", "d", "e"}}}
	train, test, err := Split(d)
	if err != nil || !slices.Equal(train.Files[0], []string{"a", "c", "e"}) || !slices.Equal(test.Files[0], []string{"b", "d"}) || !slices.Equal(test.Velocities, []float64{60, 103.5}) {
		t.Fatalf("unexpected split %v, %v, %v", train, test, err)
	}
	if _, _, err := Split(test); err == nil {
		t.Fatal("two anchors have no interior velocity")
	}
}
