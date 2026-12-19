package struck

import (
	"archive/zip"
	"fmt"
	"math"
	"math/cmplx"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Hungarian assignment, one row per lower mode, with an extra dummy
// column per row so a mode can fade out instead of changing identity.
func etiAssign(cost [][]float64) []int {
	n := len(cost)
	if n == 0 {
		return nil
	}
	m := len(cost[0])
	u, v := make([]float64, n+1), make([]float64, m+1)
	owner, prev := make([]int, m+1), make([]int, m+1)
	for row := 1; row <= n; row++ {
		owner[0] = row
		used := make([]bool, m+1)
		dist := make([]float64, m+1)
		for j := range dist {
			dist[j] = math.Inf(1)
		}
		j := 0
		for owner[j] != 0 {
			used[j] = true
			i := owner[j]
			next, delta := 0, math.Inf(1)
			for k := 1; k <= m; k++ {
				if used[k] {
					continue
				}
				d := cost[i-1][k-1] - u[i] - v[k]
				if d < dist[k] {
					dist[k], prev[k] = d, j
				}
				if dist[k] < delta {
					next, delta = k, dist[k]
				}
			}
			for k := 0; k <= m; k++ {
				if used[k] {
					u[owner[k]] += delta
					v[k] -= delta
				} else {
					dist[k] -= delta
				}
			}
			j = next
		}
		for j != 0 {
			owner[j] = owner[prev[j]]
			j = prev[j]
		}
	}
	out := make([]int, n)
	for j, i := range owner[1:] {
		if i > 0 {
			out[i-1] = j
		}
	}
	return out
}

func etiModeCost(a, b gapMode) float64 {
	// Allow more frequency drift for broad, fast-decaying poles.
	width := .2 + .004*(a.hz+b.hz)/2 + (a.rate+b.rate)/(2*math.Pi)
	df := (a.hz - b.hz) / width
	dr := math.Log2((a.rate + .04) / (b.rate + .04))
	dz := math.Log2((cmplx.Abs(a.z) + 1e-8) / (cmplx.Abs(b.z) + 1e-8))
	return df*df + .45*dr*dr + .12*dz*dz
}

type etiMorphGroup struct {
	etiTrack
	match  []int
	unused []int
}

func etiMatch(g etiTrack) etiMorphGroup {
	cost := make([][]float64, len(g.lo))
	for i, a := range g.lo {
		for _, b := range g.hi {
			cost[i] = append(cost[i], etiModeCost(a, b))
		}
		for range g.lo {
			cost[i] = append(cost[i], 9)
		}
	}
	p := etiMorphGroup{etiTrack: g, match: etiAssign(cost)}
	for j := range g.hi {
		if !slices.Contains(p.match, j) {
			p.unused = append(p.unused, j)
		}
	}
	return p
}

func (g etiMorphGroup) modes(t float64) []gapMode {
	if t == 0 {
		return g.lo
	}
	if t == 1 {
		return g.hi
	}
	out := slices.Clone(g.lo)
	for i, a := range out {
		j := g.match[i]
		if j >= len(g.hi) {
			out[i].z *= complex(1-t, 0)
			continue
		}
		b := g.hi[j]
		m := &out[i]
		m.hz = (1-t)*a.hz + t*b.hz
		// Geometric rate interpolation with a floor for undamped modes.
		m.rate = math.Max(0, math.Exp((1-t)*math.Log(a.rate+1e-6)+t*math.Log(b.rate+1e-6))-1e-6)
		m.sustain = m.rate
		phase := cmplx.Phase(a.z) + t*cmplx.Phase(b.z*cmplx.Conj(a.z))
		if a.z == 0 {
			phase = cmplx.Phase(b.z)
		}
		m.z = cmplx.Rect((1-t)*cmplx.Abs(a.z)+t*cmplx.Abs(b.z), phase)
	}
	for _, j := range g.unused {
		m := g.hi[j]
		m.z *= complex(t, 0)
		out = append(out, m)
	}
	return out
}

func etiMorphPair(lo, hi []gapMode, n int) []etiMorphGroup {
	var groups []etiTrack
	index := map[int]int{}
	for side, modes := range [][]gapMode{lo, hi} {
		for _, m := range modes {
			i, ok := index[m.harmonic]
			if !ok {
				i = len(groups)
				index[m.harmonic] = i
				groups = append(groups, etiTrack{})
			}
			if side == 0 {
				groups[i].lo = append(groups[i].lo, m)
			} else {
				groups[i].hi = append(groups[i].hi, m)
			}
		}
	}
	var out []etiMorphGroup
	for _, g := range groups {
		g.left, g.right = etiLevels(g.lo, n), etiLevels(g.hi, n)
		out = append(out, etiMatch(g))
	}
	return out
}

func etiMorphRender(groups []etiMorphGroup, t float64, n int) []float64 {
	out := make([]float64, n)
	for _, g := range groups {
		modes := g.modes(t)
		g.addScaled(out, gapRender(modes, n, false), etiLevels(modes, n), t)
	}
	return out
}

func etiMorph(args []string) {
	kit.Args(args, 4, 4, "eti-morph ZIP DIRECTDIR MIDI NEWDIR")
	k := kit.Must(strconv.Atoi(args[2]))
	kit.Assert(slices.Contains(etiDiagnosisKeys, k), "expected 28, 29 or 45")
	z := kit.Must(zip.OpenReader(args[0]))
	defer func() { kit.Check(z.Close()) }()
	takes := etiCatalog(&z.Reader)[k]
	dir := workspace(args[3])
	kit.Check(os.Mkdir(dir, 0700))
	const n = 6 * sr
	read := func(r int) []float64 {
		x := takes[r-1].decode(dir, sr)
		kit.Assert(len(x) >= n, "short strike %d/%d", k, r)
		return x[:n]
	}
	rows := [][]string{strings.Fields("key rank spectral_pct attack_pct envelope_db hz onset_db transition_db early_db late_db filename")}
	pairs := [][]string{strings.Fields("key lo hi matched rendered")}
	var lo []gapMode
	j := etiFullJob(k)
	for i, h := range j.ranks {
		hi := etiMorphAnchor(args[1], k, h, read(h))
		if i > 0 {
			l := j.ranks[i-1]
			groups := etiMorphPair(lo, hi, n)
			unmatched := 0
			for _, g := range groups {
				unmatched += len(g.unused)
			}
			pairs = append(pairs, strings.Fields(fmt.Sprint(k, " ", l, " ", h, " ", 144-unmatched, " ", 144+unmatched)))
			for r := l + 1; r < h; r++ {
				y := etiMorphRender(groups, float64(r-l)/float64(h-l), n)
				x := read(r)
				e := gapMeasure(x).compare(gapMeasure(y))
				ref := etiSpectral(k, x, nil)
				spec := etiSpectral(k, y, &ref)
				row := strings.Fields(fmt.Sprintf("%d %d %.6f %.6f %.6f %.6f", k, r, e.spectral, e.attack, e.envelope, spec.Hz))
				for _, s := range spec.Segments {
					v := ""
					if s.BandMAE != nil {
						v = fmt.Sprintf("%.6f", *s.BandMAE)
					}
					row = append(row, v)
				}
				rows = append(rows, append(row, filepath.Base(takes[r-1].file.Name)))
			}
			fmt.Println("scored", k, l, h)
		}
		lo = hi
	}
	writeGapCSV(filepath.Join(dir, "pairs.csv"), pairs)
	writeGapCSV(filepath.Join(dir, "scores.csv"), rows)
}

func etiMorphAnchor(dir string, k, r int, x []float64) []gapMode {
	path := filepath.Join(dir, fmt.Sprintf("k%d-r%d.json", k, r))
	poles := loadGapRoot(k, kit.PitchHz(k), 0, path).modes
	kit.Assert(len(poles) == 144, "expected 144 independent poles")
	return etiProject(etiGram(poles, len(x)), poles, x)
}

func etiMorphListen(args []string) {
	kit.Args(args, 4, 4, "eti-morph-listen ZIP FITDIR DIRECTDIR NEWDIR")
	z := kit.Must(zip.OpenReader(args[0]))
	defer func() { kit.Check(z.Close()) }()
	ix := etiCatalog(&z.Reader)
	root := workspace(args[3])
	kit.Check(os.Mkdir(root, 0700))
	kit.Parallel(len(etiDiagnosisKeys), 3, func(i int) {
		k := etiDiagnosisKeys[i]
		const n = 6 * sr
		read := func(r int) []float64 {
			x := ix[k][r-1].decode(root, sr)
			kit.Assert(len(x) >= n, "short strike %d/%d", k, r)
			return slices.Clone(x[:n])
		}
		j := etiFullJob(k)
		notes := map[int]map[string][]float64{}
		var lo, sharedLo []gapMode
		for a, h := range j.ranks {
			hi := etiMorphAnchor(args[2], k, h, read(h))
			sharedHi := loadGapRoot(k, kit.PitchHz(k), a, j.path(args[1])).modes
			if a > 0 {
				l := j.ranks[a-1]
				groups := etiMorphPair(lo, hi, n)
				trajectory := etiAlign(sharedLo, sharedHi, kit.PitchHz(k)).coherence().renderer(n, true)
				for r := l + 1; r < h; r++ {
					t := float64(r-l) / float64(h-l)
					x := read(r)
					notes[r] = map[string][]float64{
						"reference":  x,
						"direct":     gapRender(etiMorphAnchor(args[2], k, r, x), n, false),
						"trajectory": trajectory(t),
						"morph":      etiMorphRender(groups, t, n),
					}
				}
				fmt.Println("rendered", k, l, h)
			}
			lo, sharedLo = hi, sharedHi
		}
		etiQuartetKey(root, k, notes, [4]string{"reference", "direct", "trajectory", "morph"})
	})
	etiQuartetPage(root, true)
}
