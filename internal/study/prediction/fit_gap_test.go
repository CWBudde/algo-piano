package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// The same recording appears in three folds. Only its role changes. The
// register and bin labels are descriptive and never enter a calibration.
var gapBands = [...]string{"other", "H1", "H2", "H3", "H4", "H5", "H6", "H7", "H8", "H9+"}
var gapEdges = [...]int{0, 2, 5, 12, 22}

type gapCell struct {
	train, held, shared, above, energy float64
}
type gapGrid [len(gapEdges) - 1][len(gapBands)]gapCell

func gapBins(folds []calibration) [1024]int {
	hz := kit.Median(kit.Map(folds, func(c calibration) float64 { return c.Hz }))
	b := kit.Median(kit.Map(folds, func(c calibration) float64 { return c.B }))
	width := min(45., .45*hz)
	var bins [1024]int
	const step = float64(frames) / 4096
	for h := 1; ; h++ {
		n := float64(h)
		center := hz * n * math.Sqrt((1+b*n*n)/(1+b))
		lo := int(math.Ceil((center - width) / step))
		if lo >= len(bins) {
			return bins
		}
		for j := lo; j < len(bins) && float64(j)*step <= center+width; j++ {
			bins[j] = min(h, len(gapBands)-1)
		}
	}
}

// Signed contributions sum in absolute value to one frame's distance.
// The sign distinguishes overprediction from underprediction.
func gapParts(ref, y []float64) []float64 {
	d := kit.Sub(y, ref)
	scale := kit.Norm(d) * max(1, kit.Norm(ref))
	if scale != 0 {
		for j, x := range d {
			d[j] = x * math.Abs(x) / scale
		}
	}
	return d
}

func (g *gapGrid) measure(ref [][]float64, held, a, b [][]float64, bins *[1024]int) {
	for w, start := range gapEdges[:len(g)] {
		end := gapEdges[w+1]
		weight := .5 / float64(end-start) // two views, mean within each window
		for i := start; i < end; i++ {
			x := gapParts(ref[i], held[i])
			p := gapParts(ref[i], a[i])
			q := gapParts(ref[i], b[i])
			energy := max(1e-30, kit.Energy(ref[i]))
			for j, h := range x {
				cell := &g[w][bins[j]]
				cell.held += weight * math.Abs(h)
				cell.above += weight * max(0., h)
				cell.energy += weight * ref[i][j] * ref[i][j] / energy
				for _, t := range [2]float64{p[j], q[j]} {
					cell.train += .5 * weight * math.Abs(t)
					if t*h > 0 {
						cell.shared += .5 * weight * min(math.Abs(h), math.Abs(t))
					}
				}
			}
		}
	}
}

func gapRegister(key int) string {
	switch {
	case key <= 46:
		return "bass"
	case key <= 76:
		return "middle"
	default:
		return "treble"
	}
}

// Group by key and actual recorded dynamic before rendering. Keep the two
// training predictions separate in the score file. Fold denotes the dynamic
// excluded from calibration, even for an in-sample observation.
func gapRound(t *testing.T, r campaignRound, a kit.Array, refs map[int][][][]float64, scores, cells, keys *strings.Builder) {
	t.Helper()
	byKey := make(map[int][]calibration)
	for _, c := range r.Keys {
		byKey[c.Key] = append(byKey[c.Key], c)
	}
	lines := make([]strings.Builder, len(r.Keys))
	grids := make([]gapGrid, 2*len(r.Keys))
	kit.Parallel(len(r.Keys), 8, func(i int) {
		c := r.Keys[i]
		folds := byKey[c.Key]
		bins := gapBins(folds)
		l := slices.Index(grandGrid, c.Held)
		mono := decaySpectra(a.At(c.Key - 21).Rows()[l][:frames])
		power := refs[c.Key][l]
		for j, solver := range []string{"modal", "dwg"} {
			var ys [3][][]float64
			for k, f := range folds {
				ys[k] = decaySpectra(f.Render(c.Held, j == 1))
				m, attack, sustain := distance(mono, ys[k])
				p, _, _ := distance(power, ys[k])
				balanced := .5 * (m + compressed(mono, ys[k]))
				if k == l {
					x := r.Rows[2*i+j]
					if m != x.Mono || p != x.Power || attack != x.Attack || sustain != x.Sustain {
						t.Errorf("%s replay mismatch %d/%d/%s", r.Family, c.Key, c.Held, solver)
					}
				}
				fmt.Fprintf(&lines[i], "%s,%d,%d,%s,%d,%.12g,%.12g,%.12g,%.12g,%.12g\n", r.Family, c.Key, c.Held, solver, f.Held, m, p, attack, sustain, balanced)
			}
			for _, ref := range [][][]float64{mono, power} {
				grids[2*i+j].measure(ref, ys[l], ys[(l+1)%3], ys[(l+2)%3], &bins)
			}
		}
	})
	for i := range lines {
		scores.WriteString(lines[i].String())
	}
	for _, reg := range []string{"bass", "middle", "treble"} {
		writeGapGroup(cells, r, grids, reg, func(k int) bool { return gapRegister(k) == reg })
	}
	if r.Family == "baseline" {
		for _, k := range slices.Concat(campaignPanels...) {
			writeGapGroup(keys, r, grids, fmt.Sprint(k), func(key int) bool { return key == k })
		}
	}
}

func writeGapGroup(dst *strings.Builder, r campaignRound, grids []gapGrid, label string, include func(int) bool) {
	var sum gapGrid
	count := 0.
	for i, g := range grids {
		if !include(r.Keys[i/2].Key) {
			continue
		}
		count++
		for w, bands := range g {
			for h, c := range bands {
				s := &sum[w][h]
				s.train += c.train
				s.held += c.held
				s.shared += c.shared
				s.above += c.above
				s.energy += c.energy
			}
		}
	}
	for w, bands := range sum {
		for h, c := range bands {
			fmt.Fprintf(dst, "%s,%s,%d,%s,%.12g,%.12g,%.12g,%.12g,%.12g\n", r.Family, label, gapEdges[w], gapBands[h], c.train/count, c.held/count, c.shared/count, c.above/count, c.energy/count)
		}
	}
}

// Read both stopped campaigns without invoking a search or writing back to
// either work directory. There is only one common baseline.
func TestFitGapLoop(t *testing.T) {
	out := os.Getenv("FIT_GAP")
	if out == "" {
		t.Skip("offline replay of saved calibrations")
	}
	base := os.Getenv("GAP_BASE")
	second := os.Getenv("GAP_IDENTIFY")
	if base == "" || second == "" || base == second {
		t.Fatal("need both campaign directories")
	}
	seed := campaignSeeds(base)
	a, refs, hash := campaignInput(os.Getenv("IOWA_DIR"), os.Getenv("IOWA_CENTRAL"), false)
	if campaignHash([]string{hash, campaignHash(refs), campaignHash(seed)}) != firstCampaignInput {
		t.Fatal("different recordings or seeds")
	}
	var scores, cells, keys strings.Builder
	fmt.Fprintln(&scores, "family,key,velocity,solver,fold,mono,power,attack,sustain,balanced")
	fmt.Fprintln(&keys, "family,key,start,band,train,held,shared,above,energy")
	fmt.Fprintln(&cells, "family,register,start,band,train,held,shared,above,energy")
	for _, dir := range []string{base, second} {
		var history [][]calibration
		var attempted []string
		var ref campaignRound
		for n := range 6 {
			family, version, parent := "baseline", protocol, campaignHash(ref.Keys)
			if dir != base {
				family, version, parent = identificationStages[n], identificationProtocol, campaignHash(history)
			} else if n > 0 {
				family = queue(ref.Summary, attempted)
				attempted = append(attempted, family)
			}
			var snap savedRound
			kit.Check(json.Unmarshal(kit.Must(os.ReadFile(filepath.Join(dir, fmt.Sprintf("round-%02d.json", n)))), &snap))
			r := snap.Round
			if r.Protocol != version || r.Input != firstCampaignInput || r.Parent != parent || r.Family != family || snap.Digest != campaignHash(r) || !validRound(r, seed, ref.Keys) {
				t.Fatal("invalid checkpoint", dir, n)
			}
			history = append(history, r.Keys)
			if n == 0 {
				ref = r
				if dir != base {
					continue
				}
			} else if _, reasons := decision(ref.Rows, r.Rows); len(reasons) == 0 {
				t.Fatal("unexpected promotion", family)
			}
			gapRound(t, r, a, refs, &scores, &cells, &keys)
			t.Log("replayed", family)
		}
	}
	if !t.Failed() {
		kit.Check(os.WriteFile(filepath.Join(out, "scores.csv"), []byte(scores.String()), 0600))
		kit.Check(os.WriteFile(filepath.Join(out, "keys.csv"), []byte(keys.String()), 0600))
		kit.Check(os.WriteFile(filepath.Join(out, "bands.csv"), []byte(cells.String()), 0600))
	}
}

func TestFitGapDecomposition(t *testing.T) {
	// Two opposite signs and a silent bin. Only the first training
	// prediction repeats the held error. Its partner has reversed signs.
	ref := make([][]float64, 22)
	held := make([][]float64, 22)
	other := make([][]float64, 22)
	for i := range ref {
		ref[i] = []float64{3, 4, 0}
		held[i] = []float64{6, 0, 0}
		other[i] = []float64{0, 8, 0}
	}
	var bins [1024]int
	bins[0], bins[1] = 1, 2
	var g gapGrid
	for range 2 {
		g.measure(ref, held, held, other, &bins)
	}
	for i, w := range g {
		a, b := w[1], w[2]
		for _, d := range []float64{a.held - .36, b.held - .64, a.above - .36, b.above, a.energy + b.energy - 1, a.train + b.train - 1, a.shared + b.shared - .5} {
			if math.Abs(d) > 1e-12 {
				t.Fatal(i, w)
			}
		}
	}
	if kit.Norm(gapParts(ref[0], ref[0])) != 0 || gapParts([]float64{0}, []float64{.5})[0] != .5 {
		t.Fatal("exact fit or reference floor")
	}
}

func TestFitGapLabels(t *testing.T) {
	folds := []calibration{{Hz: 440}, {Hz: 441}, {Hz: 439}}
	bins := gapBins(folds)
	for bin, want := range map[int]int{0: 0, 38: 1, 50: 0, 75: 2, 300: 8, 338: 9, 375: 9} {
		if bins[bin] != want {
			t.Fatal(bin, bins[bin])
		}
	}
}
