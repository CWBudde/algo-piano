package struck

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Fractions of the summed modal elastic energy envelope. Cross terms
// between modes are excluded. This traces a simulated partition, not
// instantaneous power flowing through the block.
func lowStrainShares(modes []geometryMode, h mountHandoff, seconds float64) [3]float64 {
	var acc [3]float64
	var total float64
	for i, m := range modes {
		w := phaseEnergy(mountHandoff{state: h.state[i:], TimeMS: h.TimeMS}, 1, seconds)
		acc[0] += w * m.strain.Tine
		acc[1] += w * m.strain.Bar
		acc[2] += w * (m.strain.Translation + m.strain.Rotation)
		total += w
	}
	for i := range acc {
		acc[i] /= total
	}
	kit.Assert(math.Abs(acc[0]+acc[1]+acc[2]-1) < 1e-5 && kit.Finite(acc[:]), "invalid energy partition")
	return acc
}

func TestLowStrainShares(t *testing.T) {
	modes := []geometryMode{{assemblyMode: assemblyMode{strain: modeStrain{Tine: 1}}}, {assemblyMode: assemblyMode{strain: modeStrain{Bar: .6, Rotation: .4}}}}
	h := mountHandoff{state: []forkCoordinate{{v: 1, decay: 1}, {v: 2, decay: 2}}}
	got := lowStrainShares(modes, h, math.Log(2))
	for i, x := range []float64{.5, .3, .2} {
		if math.Abs(got[i]-x) > 1e-10 {
			t.Fatal(got)
		}
	}
}

// Fixed symmetric probes in length and log stiffness. Keep the 48
// element geometry and rerun spring tuning before each contact solve.
// Screen on high training ranks only. Require a 2% mean reduction and
// positive changes on a majority of whole training keys before fitting.
func TestLowCouplingStudy(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" {
		t.Skip()
	}
	var base registerParams
	kit.Check(json.Unmarshal(kit.Must(os.ReadFile(filepath.Join(root, "LOW_REGISTER.json"))), &base))
	rows := [][]string{strings.Fields("key rank probe spectral attack body tail late tine_200ms bar_200ms mount_200ms tine_2s bar_2s mount_2s split")}
	analyze := panelAnalyzer(decayStarts...)
	type probe struct {
		name       string
		bar, mount float64
		voice      stagedVoice
	}
	probes := []probe{{name: "control"}, {name: "short", bar: .95, mount: 1}, {name: "long", bar: 1.05, mount: 1}, {name: "soft", bar: 1, mount: 1 / 1.2}, {name: "stiff", bar: 1, mount: 1.2}}
	key := 0
	lowEach(func(s lowStrike) {
		if s.Key != key {
			key = s.Key
			probes[0].voice = s.Voice
			for i := 1; i < len(probes); i++ {
				q := &probes[i]
				p := tunedDecode(base, make([]float64, tunedDim))
				for j := range p.BarScale {
					p.BarScale[j] *= q.bar
				}
				p.Mount *= q.mount
				q.voice.v, q.voice.m, q.voice.q, _ = p.voice(key, 48)
			}
		}
		ref := analyze(s.X)
		for i, q := range probes {
			u := q.voice
			var tr mountTrace
			n := decayLength
			if i == 0 {
				n = opening
			}
			u.v.renderLoss(u.m, s.Rank, n, u.q, &tr, &s.Loss)
			a, b := lowStrainShares(u.v.modes, tr.Handoff, .2), lowStrainShares(u.v.modes, tr.Handoff, 2)
			y := s.Y
			if i > 0 {
				orbit := u.m.Tine.Base.Orbit
				field := orbit.Fields["both"]
				field.Angle = u.v.angle
				field.pickup(tr.x, tr.x, tr.z, orbit.Fork.Gap, 4)
				y = tr.x
			}
			c := decayMetric(ref, analyze(y))
			row := phaseRow(key, s.Rank, q.name, stageSpectral(c), c.Attack, c.Body, c.Tail, c.Late, a[0], a[1], a[2], b[0], b[1], b[2])
			rows = append(rows, append(row, s.Split))
		}
	})
	writeGapCSV(filepath.Join(root, "coupling.csv"), rows)
}
