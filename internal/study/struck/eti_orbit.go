package struck

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Split is the frequency difference in Hz of two near-degenerate bending
// directions. Angle rotates the strike direction into their eigenbasis.
// Gap is relative to the original fit. Width samples the pole face at
// three transverse positions. Focus mixes broad and concentrated flux.
type orbitField struct {
	Gap, Offset, Width, Focus, Angle, Split, Side float64
	reversed                                      bool
}

// wired73 uses the ETI comparison's overall sign convention. A group of
// four starts at E1, followed by 23 alternating groups of three. Wiring
// acts on the induced voltage, leaving flux and mechanical motion alone.
func (p orbitField) wired73(key int) orbitField {
	kit.Assert(key >= 28 && key <= 100, "outside 73-key harp")
	group := max(0, key-29) / 3
	p.reversed = group%2 == 0
	return p
}

type orbitPatch struct {
	Fork   forkPatch
	Fields map[string]orbitField
}

func (p orbitField) flux(x, y float64) float64 {
	u := x + p.Offset
	// Normalize by distance at rest. Side is lateral offset divided
	// by that distance, so |Side| < 1 preserves a positive axial gap.
	base := 1 + y*(y+2*p.Side)
	a := 1 / (base + u*u)
	if p.Width > 0 {
		lo, hi := u-p.Width, u+p.Width
		a = .5*a + .25/(base+lo*lo) + .25/(base+hi*hi)
	}
	return a * (1 + p.Focus*(a-1))
}

// Project a vertical impulse onto both principal axes and rotate their
// displacements back. The two modal responses approximate a common
// contact, with identical higher modes. The pickup reads dPhi/dt.
func (p orbitField) pickup(dst, x, z []float64, gap float64, sub int) {
	p.readFlux(dst, x, z, gap, sub, orbitField.flux)
}

type orbitFlux func(orbitField, float64, float64) float64

func (p orbitField) readFlux(dst, x, z []float64, gap float64, sub int, field orbitFlux) {
	s, c := math.Sincos(p.Angle * math.Pi / 180)
	scale := 1 / (gap * p.Gap)
	lastX, lastY := 0., 0.
	prev := field(p, 0, 0)
	for i, a := range x {
		d := (z[i] - a) * s
		u, v := (a+s*d)*scale, c*d*scale
		flux := 0.
		for j := 1; j <= sub; j++ {
			t := float64(j) / float64(sub)
			flux += field(p, lastX+t*(u-lastX), lastY+t*(v-lastY))
		}
		flux /= float64(sub)
		dst[i] = flux - prev
		if p.reversed {
			dst[i] = -dst[i]
		}
		prev, lastX, lastY = flux, u, v
	}
}

func orbitMotion(m forkPatch, rank int, split float64, e forkEdit) []float64 {
	a := m.at(rank)
	return forkMotion(a.Hz+split, m.Modes, a.Speed*e.Speed, m.Hardness*e.Hardness, e.Position, m.Damping*e.Damping)
}
func (m orbitPatch) render(rank int, p orbitField, e forkEdit) []float64 {
	x := orbitMotion(m.Fork, rank, 0, e)
	z := x
	if p.Angle != 0 && p.Split != 0 {
		z = orbitMotion(m.Fork, rank, p.Split, e)
	}
	p.Offset += e.Offset
	p.pickup(x, x, z, m.Fork.Gap*e.Gap, 4)
	return x
}

const orbitSize = 4096

var orbitStarts = []int{0, 4608, 14400, 38400, 72000, 115200, 168000, 230400, 278400}

// Retain two preceding samples per frame for the flux difference.
func orbitExcerpt(x []float64) []float64 {
	out := make([]float64, 0, len(orbitStarts)*(orbitSize+2))
	for _, start := range orbitStarts {
		if start == 0 {
			out = append(out, 0, 0)
		}
		out = append(out, x[max(0, start-2):start+orbitSize]...)
	}
	return out
}

type orbitExample struct {
	target, motion []float64
	lateral        map[float64][]float64
	rank           int
}

// Compare relative magnitudes across time with a single scale per strike.
// This sparse training objective includes onset and tail. Validation uses
// the full 48 kHz renderer and the original dense scoring windows.
func orbitObjective(m forkPatch, train []orbitExample) func(orbitField) float64 {
	return orbitFluxObjective(m, train, orbitField.flux)
}

func orbitFluxObjective(m forkPatch, train []orbitExample, field orbitFlux) func(orbitField) float64 {
	fft := etiPowerWindow(orbitSize, orbitSize)
	spectrum := func(dst, x []float64) []float64 {
		dst = dst[:0]
		for i := range orbitStarts {
			for _, v := range fft(x[i*(orbitSize+2)+2:])[:orbitSize/4] {
				dst = append(dst, math.Sqrt(v))
			}
		}
		return dst
	}
	for i := range train {
		train[i].target = spectrum(nil, train[i].target)
	}
	buf := make([]float64, len(train[0].motion))
	pred := make([]float64, len(train[0].target))
	return func(p orbitField) float64 {
		loss := 0.
		for _, t := range train {
			z := t.motion
			if p.Angle != 0 && p.Split != 0 {
				if t.lateral[p.Split] == nil {
					e := forkNeutral()
					e.Position = m.Position
					t.lateral[p.Split] = orbitExcerpt(orbitMotion(m, t.rank, p.Split, e))
				}
				z = t.lateral[p.Split]
			}
			p.readFlux(buf, t.motion, z, m.Gap, 1, field)
			spectrum(pred, buf)
			corr := kit.Dot(t.target, pred) / math.Sqrt(kit.Energy(t.target)*kit.Energy(pred))
			loss += math.Sqrt(max(0., 2-2*corr))
		}
		return loss / float64(len(train))
	}
}

func orbitSearch(start orbitField, geometry, motion bool, score func(orbitField) float64) orbitField {
	p := start
	best := score(p)
	try := func(q orbitField) {
		if v := score(q); v < best-1e-8 {
			p, best = q, v
		}
	}
	if geometry && p.Width == 0 {
		// Explore width and effective distance jointly before local refinement.
		for _, width := range []float64{0, .4, .8, 1.2} {
			for _, focus := range []float64{-.75, 0, .75} {
				for _, gap := range []float64{.65, .85, 1, 1.25, 1.6} {
					for _, offset := range []float64{.8, 1, 1.2} {
						q := start
						q.Width, q.Focus = width, focus
						q.Gap *= gap
						q.Offset *= offset
						try(q)
					}
				}
			}
		}
	}
	if motion && p.Angle == 0 {
		seed := p
		for _, split := range []float64{-.6, -.22, -.08, -.03, .03, .08, .22, .6} {
			for _, angle := range []float64{3, 8, 20, 36} {
				q := seed
				q.Split, q.Angle = split, angle
				for _, side := range []float64{-.55, 0, .55} {
					q.Side = side
					try(q)
				}
			}
		}
	}
	for _, step := range []float64{.24, .12, .06, .03} {
		base := p
		for _, dg := range []float64{-1, 0, 1} {
			for _, do := range []float64{-1, 0, 1} {
				if dg == 0 && do == 0 {
					continue
				}
				q := base
				q.Gap *= math.Exp(step * dg)
				q.Offset = max(.02, q.Offset+step*do)
				try(q)
			}
		}
		if geometry {
			base = p
			for _, w := range []float64{-1, 0, 1, 2} {
				for _, a := range []float64{-1, 0, 1, 2} {
					q := base
					q.Width = min(1.5, max(0., q.Width+w*step))
					q.Focus = min(1., max(-1., q.Focus+a*step))
					if q != base {
						try(q)
					}
				}
			}
		}
		if motion && p.Angle != 0 {
			base = p
			for _, n := range []float64{-1, 1} {
				q := base
				q.Side = max(-.8, min(.8, q.Side+step*n))
				try(q)
			}
			base = p
			for _, j := range []float64{-1, 0, 1} {
				for _, k := range []float64{-1, 0, 1} {
					q := base
					q.Angle = min(45., max(0., q.Angle+40*step*j))
					q.Split *= math.Exp(2 * step * k)
					if q != base {
						try(q)
					}
				}
			}
		}
	}
	return p
}

func etiOrbit(args []string) {
	kit.Args(args, 3, 3, "eti-orbit ZIP FORK NEWDIR")
	root := workspace(args[2])
	kit.Check(os.Mkdir(root, 0700))
	z := kit.Must(zip.OpenReader(args[0]))
	defer z.Close()
	ix := etiCatalog(&z.Reader)
	save := func(name string, v any) {
		kit.Check(os.WriteFile(filepath.Join(root, name), kit.Must(json.Marshal(v)), 0600))
	}
	kit.Parallel(3, 3, func(i int) {
		k := etiDiagnosisKeys[i]
		var m forkPatch
		name := fmt.Sprintf("%d.json", k)
		kit.Check(json.Unmarshal(kit.Must(os.ReadFile(filepath.Join(args[1], name))), &m))
		e := forkNeutral()
		e.Position = m.Position
		var train []orbitExample
		for _, rank := range etiTrain[2] {
			x := ix[k][rank-1].decode(root, sr)
			train = append(train, orbitExample{orbitExcerpt(x), orbitExcerpt(orbitMotion(m, rank, 0, e)), map[float64][]float64{}, rank})
		}
		score := orbitObjective(m, train)
		fields := map[string]orbitField{"original": {Gap: 1, Offset: m.Offset}}
		fields["refit"] = orbitSearch(fields["original"], false, false, score)
		fields["geometry"] = orbitSearch(fields["refit"], true, false, score)
		fields["motion"] = orbitSearch(fields["refit"], false, true, score)
		start := fields["geometry"]
		if score(fields["motion"]) < score(start) {
			start = fields["motion"]
		}
		fields["both"] = orbitSearch(start, true, true, score)
		patch := orbitPatch{m, fields}
		for label, f := range fields {
			fmt.Println(k, label, f, score(f))
		}
		save(name, patch)
		var rows []forkScore
		for _, r := range etiHeldRanks(etiFullJob(k)) {
			raw := ix[k][r-1].decode(root, sr)
			ref := gapMeasure(raw[:6*sr])
			for _, model := range []string{"original", "refit", "geometry", "motion", "both"} {
				y := patch.render(r, fields[model], e)
				kit.Assert(kit.Finite(y) && kit.Peak(y) > 0, "invalid output")
				v := ref.compare(gapMeasure(y))
				rows = append(rows, forkScore{k, r, model, v.spectral, v.attack, v.envelope})
			}
		}
		save(fmt.Sprintf("%d-scores.json", k), rows)
	})
}
