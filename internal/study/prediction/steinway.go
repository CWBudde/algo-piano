package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"sync"

	"github.com/cwbudde/algo-piano/internal/study/globalfit"
	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/physical"
)

var grandGrid = []int{32, 80, 127}

// Require a distinct recorded take at every layer. No pitch shifting or
// fabricated middle layer. Apply the same exclusions to the upright control.
func excludeGrand(k int) bool { return reserved(k) || k < 23 || k > 107 }

func iowaPath(dir, central string, k, l int) string {
	if central != "" && k >= 48 && k < 84 {
		if k < 60 {
			central = filepath.Join(central, "octave")
		}
		return filepath.Join(central, fmt.Sprintf("I%d-%d.aiff", k, l))
	}
	// Iowa's upper mf notes sound one semitone below their file labels.
	if l == 1 && k >= 102 {
		k++
	}
	name := []string{"C", "Db", "D", "Eb", "E", "F", "Gb", "G", "Ab", "A", "Bb", "B"}[k%12]
	file := fmt.Sprintf("Piano.%s.%s%d.aiff", []string{"pp", "mf", "ff"}[l], name, k/12-1)
	if k == 23 && l == 2 {
		if _, err := os.Stat(filepath.Join(dir, "long-"+file)); err == nil {
			file = "long-" + file
		}
	}
	return filepath.Join(dir, file)
}

func iowaStrike(path string, k, l int) (raw, mid []float64, start int) {
	seconds := 2
	if k == 23 && l == 2 {
		seconds = 6
	}
	raw = kit.Float32s(kit.FFmpeg(nil, "-threads", "1", "-filter_threads", "1", "-i", path, "-t", fmt.Sprint(seconds+2), "-af", globalfit.Rumble(k), "-ar", "48000", "-ac", "2", "-f", "f32le", "-"))
	mid = make([]float64, len(raw)/2)
	for i := range mid {
		mid[i] = (raw[2*i] + raw[2*i+1]) / math.Sqrt2
	}
	kit.Assert(len(mid) >= seconds*frames, "short file %s", path)
	start = max(0, globalfit.Onset(mid[:seconds*frames])-4) * 96
	return
}
func iowaTake(path string, k, l int, mono []float64, selected []int) [][]float64 {
	return iowaTakeBands(path, k, l, mono, selected, nil)
}

func iowaTakeBands(path string, k, l int, mono []float64, selected []int, bands *physical.BridgeBands) [][]float64 {
	raw, mid, start := iowaStrike(path, k, l)
	kit.Assert(start+len(mono) <= len(mid), "short strike %s", path)
	copy(mono, mid[start:])
	if !slices.Contains(selected, k) {
		return nil
	}
	left, right := make([]float64, frames), make([]float64, frames)
	for i := range left {
		left[i], right[i] = raw[2*(start+i)], raw[2*(start+i)+1]
	}
	if bands != nil {
		*bands = physical.StereoBridgeBands(left, right)
	}
	return stereoPower(left, right)
}

func traceKeys(mode string) []int {
	if mode == "d7-bridge" || mode == "d7-reactive" || mode == "d7-refit" || mode == "d7-joint" || mode == "d7-polar" || mode == "d7-tension" || mode == "d7-direction" || mode == "d7-complexity" || mode == "d7-unison" || mode == "d7-energy" || mode == "d7-pair" || mode == "d7-spatial" {
		return []int{95, 96, 97, 98, 99, 100, 101}
	}
	if mode == "hammer-feedback" {
		return append(slices.Clone(panel), traceKeys("g6-feedback")...)
	}
	if mode == "shared-poles" || physical.BridgeStudy(mode) {
		return []int{85, 87, 88, 89, 90, 91, 92}
	}
	if mode == "bridge-validation" || mode == "beats-validation" {
		return []int{72, 76, 80, 84, 92, 96}
	}
	return panel
}

func runSteinway(dir, central string, trace string, selected []int, seedPath string) {
	if trace == "bb4-contact" {
		runBB4Contact(dir, central)
		return
	}
	if trace == "g6-component" {
		runG6Component(dir)
		return
	}
	if trace == "shared-poles" {
		runSharedPoles(dir, central)
		return
	}
	a := kit.Array{Shape: []int{88, 3, 2 * frames}, Data: make([]float64, 88*3*2*frames)}
	var wg sync.WaitGroup
	var bands [88][3]physical.BridgeBands
	var refs [88][3][][]float64
	slots := make(chan struct{}, 4)
	for k := 23; k <= 107; k++ {
		if excludeGrand(k) {
			continue
		}
		for l := range grandGrid {
			slots <- struct{}{}
			wg.Go(func() {
				defer func() { <-slots }()
				var target *physical.BridgeBands
				if trace == "d7-joint" || trace == "d7-polar" || trace == "d7-tension" || trace == "d7-direction" || trace == "d7-complexity" || trace == "d7-unison" || trace == "d7-pair" || trace == "d7-spatial" {
					target = &bands[k-21][l]
				}
				refs[k-21][l] = iowaTakeBands(iowaPath(dir, central, k, l), k, l, a.At(k - 21).Rows()[l], selected, target)
			})
		}
	}
	wg.Wait()
	spectra := map[int][][][]float64{}
	for _, k := range selected {
		spectra[k] = refs[k-21][:]
	}
	h := sha256.New()
	kit.Check(binary.Write(h, binary.LittleEndian, a.Data))
	fmt.Fprintf(os.Stderr, "Iowa mono SHA256 %x\n", h.Sum(nil))
	switch trace {
	case "d7-bridge", "d7-reactive", "d7-refit", "d7-joint", "d7-polar", "d7-tension", "d7-direction", "d7-complexity", "d7-unison", "d7-energy", "d7-pair", "d7-spatial":
		runD7Bridge(a, spectra, selected, trace, &bands, seedPath)
		return
	case "contact-geometry", "contact-mechanisms":
		runGeometry(a, spectra, selected, trace == "contact-mechanisms")
		return
	case "restrike", "restrike-energy", "contact-audit", "contact-joint", "contact-stereo", "contact-both":
		runRestrike(a, spectra, trace, selected)
		return
	}
	if trace == "hammer-feedback" {
		runFeedback(a, spectra)
		return
	}
	if trace == "g6-radiation" || physical.WireTraceStudy(trace) || trace == "mic-fir" || trace == "mic-radiation" {
		runBridgeObservations(a, dir, central, spectra, trace)
		return
	}
	if trace != "" {
		runTreble(a, dir, central, spectra, trace)
		return
	}
	grandFolds(a, spectra)
}

func runMatched(src kit.Array, dir string) {
	a := kit.Array{Shape: []int{88, 3, 2 * frames}, Data: make([]float64, 88*3*2*frames)}
	spectra := map[int][][][]float64{}
	for k := 23; k <= 107; k++ {
		if excludeGrand(k) {
			continue
		}
		for i, v := range grandGrid {
			l := slices.Index(grid, v)
			x := src.At(k - 21).Rows()[l]
			copy(a.At(k - 21).Rows()[i], x)
			if slices.Contains(panel, k) {
				spectra[k] = append(spectra[k], stereoRef(dir, k, l, x))
			}
		}
	}
	grandFolds(a, spectra)
}

func grandFolds(a kit.Array, spectra map[int][][][]float64) {
	for _, k := range panel {
		for l, v := range grandGrid {
			x := a.At(k - 21).Rows()[l]
			fmt.Fprintf(os.Stderr, "source %d %d mono=%.6f stereo=%.6f\n", k, v, attackBrightness(x), highShare(spectra[k][l]))
		}
	}
	runFolds(a, spectra, "spatial", grandGrid, excludeGrand)
}
