package struck

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Point limit of the charged surface in DAFx17 paper 79, §5.4.
// Treat the axial field at the tine as proportional to linked flux.
// g² + (Side+y)² = 1 + y(2 Side+y) in orbit coordinates.
func poleFlux(p orbitField, x, y float64) float64 {
	u := p.Offset + x
	r2 := 1 + y*(2*p.Side+y) + u*u
	return math.Sqrt(1-p.Side*p.Side) / (r2 * math.Sqrt(r2))
}

type poleResult struct {
	Key, Rank                               int
	Model                                   string
	Gap, Offset, Spectral, Attack, Envelope float64
}

func rhodesPole(args []string) {
	kit.Args(args, 3, 3, "rhodes-pole ZIP JOINT NEWDIR")
	runPole(args, false)
}

func rhodesMotion(args []string) {
	kit.Args(args, 3, 3, "rhodes-motion ZIP JOINT NEWDIR")
	runPole(args, true)
}

func runPole(args []string, compare bool) {
	root := workspace(args[2])
	kit.Check(os.Mkdir(root, 0700))
	z := kit.Must(zip.OpenReader(args[0]))
	defer z.Close()
	ix := etiCatalog(&z.Reader)
	keys := []int{28, 29, 45}
	kit.Parallel(len(keys), 3, func(i int) {
		k := keys[i]
		var m jointPatch
		kit.Check(json.Unmarshal(kit.Must(os.ReadFile(filepath.Join(args[1], fmt.Sprintf("%d.json", k)))), &m))
		orbit := m.Base.Tine.Base.Orbit
		start := orbit.Fields["both"]
		control := jointControl{m.Base.Models["both"].Stiffness, 1, 1}
		motion := func(rank int, split float64) etiTransitionTrace {
			field := start
			field.Split = split
			orbit.Fields["both"] = field
			t := etiTransitionTrace{keepMotion: true}
			m.traceRender(rank, control, 6*sr, &t)
			return t
		}
		var train []orbitExample
		for _, rank := range etiTrain[2] {
			t := motion(rank, start.Split)
			lateral := map[float64][]float64{start.Split: orbitExcerpt(t.second)}
			if compare {
				lateral[start.Split/2] = orbitExcerpt(motion(rank, start.Split/2).second)
			}
			train = append(train, orbitExample{orbitExcerpt(ix[k][rank-1].decode(root, sr)), orbitExcerpt(t.motion), lateral, rank})
		}
		calibrate := func(p orbitField, field orbitFlux) orbitField {
			return orbitSearch(p, false, false, orbitFluxObjective(orbit.Fork, slices.Clone(train), field))
		}
		point := start
		point.Width, point.Focus = 0, 0
		type modelSpec struct {
			name string
			p    orbitField
			flux orbitFlux
		}
		models := []modelSpec{
			{"original", start, orbitField.flux},
			{"legacy", calibrate(start, orbitField.flux), orbitField.flux},
		}
		if compare {
			halfAngle, halfSplit, single := start, start, start
			halfAngle.Angle /= 2
			halfSplit.Split /= 2
			single.Angle = 0
			face := single
			face.Focus, face.Width, face.Side = 0, 0, 0
			field := surfaceField()
			models = append(models,
				modelSpec{"angle", calibrate(halfAngle, orbitField.flux), orbitField.flux},
				modelSpec{"split", calibrate(halfSplit, orbitField.flux), orbitField.flux},
				modelSpec{"single", calibrate(single, orbitField.flux), orbitField.flux},
				modelSpec{"surface", calibrate(face, field), field})
		} else {
			models = append(models, modelSpec{"pole", calibrate(point, poleFlux), poleFlux})
		}
		phase := rhodesPhaseAnalyzer()
		var rows []poleResult
		var drift []rhodesDrift
		for _, r := range etiHeldRanks(etiJob{key: k, ranks: jointDense}) {
			x := ix[k][r-1].decode(root, sr)[:6*sr]
			ref := gapMeasure(x)
			drift = append(drift, phase(x, k, "eti", r)...)
			t := motion(r, start.Split)
			var half etiTransitionTrace
			if compare {
				half = motion(r, start.Split/2)
			}
			y := make([]float64, len(x))
			for _, model := range models {
				p := model.p
				second := t.second
				if p.Split != start.Split {
					second = half.second
				}
				p.readFlux(y, t.motion, second, orbit.Fork.Gap, 4, model.flux)
				score := ref.compare(gapMeasure(y))
				rows = append(rows, poleResult{k, r, model.name, p.Gap, p.Offset, score.spectral, score.attack, score.envelope})
				drift = append(drift, phase(y, k, model.name, r)...)
			}
		}
		save := func(name string, v any) {
			kit.Check(os.WriteFile(filepath.Join(root, fmt.Sprintf("%d-%s.json", k, name)), kit.Must(json.Marshal(v)), 0600))
		}
		save("scores", rows)
		save("phase", drift)
	})
}
