package struck

import (
	"math"
	"math/cmplx"
	"os"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// The trace is an observation, independent of the alignment search.
func harpPitchAt(ref phaseTrack, i, key int) float64 {
	if key >= 52 {
		return ref.hzAt(i)
	}
	t := phaseTime(i)
	a, b := inspectHz(ref, 2, t-.02, t+.02), inspectHz(ref, 4, t-.02, t+.02)
	if math.Abs(1200*math.Log2(a/b)) <= 1 {
		return (a + b) / 2
	}
	return math.NaN()
}

// Search one time origin per frame using only the wired reference
// model. Apply the same angle times harmonic number to all lanes, so
// the alignment cannot independently undo a change in pickup polarity.
func harpRotations(ref, m phaseTrack) []complex128 {
	const steps = 720
	var grid [steps]complex128
	for i := range grid {
		grid[i] = cmplx.Rect(1, turn*float64(i)/steps)
	}
	rot := make([]complex128, len(ref.lines[0]))
	cross := make([]complex128, min(len(ref.lines), len(m.lines)))
	for i := range rot {
		if phaseTime(i) <= .2 {
			continue
		}
		var aa, bb float64
		for j := range cross {
			a, b := ref.lines[j][i], m.lines[j][i]
			cross[j] = a * cmplx.Conj(b)
			aa += real(a * cmplx.Conj(a))
			bb += real(b * cmplx.Conj(b))
		}
		if aa < 1e-5*ref.level*ref.level || bb < 1e-5*m.level*m.level {
			continue
		}
		best := 0.
		for _, q := range grid {
			var z complex128
			for j := len(cross) - 1; j >= 0; j-- {
				z = (z + cross[j]) * q
			}
			if real(z) > best {
				best = real(z)
				rot[i] = cmplx.Conj(q) // cross = ref * conj(model), search used its inverse rotation
			}
		}
		// Avoid interpolating across ambiguous jumps or poor matches.
		if best < .5*math.Sqrt(aa*bb) || rot[i-1] != 0 && cmplx.Abs(rot[i]-rot[i-1]) > 1 {
			rot[i] = 0
		}
	}
	return rot
}

const harpWidth = .9

func harpAudio(s lowStrike) ([][]float64, phaseTrack) {
	rec := kit.ReadF32(s.path())
	tr, o := lowMechanical(s, len(rec))
	wired := harpRead(o, tr.x, 1)
	narrow := harpRead(o, tr.x, harpWidth)
	old := o.Fields["both"]
	old.reversed = false
	dry := make([]float64, len(rec))
	old.pickup(dry, tr.x, tr.x, o.Fork.Gap, 4)
	x := lossAudio([][]float64{rec, dry, wired, narrow})
	ref := phaseBands(x[0], gapPitch(x[0][:sr], s.Key))
	nominal := kit.PitchHz(s.Key)
	m := phaseBands(x[2], nominal)
	rot := harpRotations(ref, m)
	for j := 1; j <= 3; j++ {
		model := m
		if j != 2 {
			model = phaseBands(x[j], nominal)
		}
		y, _ := phaseRotate(x[j], ref, model, rot)
		x = append(x, kit.Sub(x[0], y))
	}
	return x, ref
}

func TestLowHarpListen(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" || os.Getenv("HARP_LISTEN") != "1" {
		t.Skip()
	}
	serveContactPanel(t, "127.0.0.1:8151", harpPanel(root), true, func(s lowStrike) []byte {
		x, ref := harpAudio(s)
		return pitchPacket(x, s.Key, func(i int) float64 { return harpPitchAt(ref, i, s.Key) })
	})
}

// Recording, wired output, raw difference, aligned difference,
// narrower pickup, aligned difference with narrower pickup.
func TestLowHarpInspect(t *testing.T) {
	root, dir := os.Getenv("LOW_ROOT"), os.Getenv("HARP_INSPECT")
	if root == "" || dir == "" {
		t.Skip()
	}
	kit.Check(os.Mkdir(dir, 0700))
	inspectSheets(dir, harpPanel(root), []int{0, 2, 5, 8, 3, 9}, func(s lowStrike) [][]float64 {
		x, _ := harpAudio(s)
		protectComparison(x)
		sign := 1.
		if s.Voice.m.Tine.Base.Orbit.Fields["both"].reversed {
			sign = -1
		}
		for i, v := range x[2] {
			if x[1][i] != sign*v || math.Abs(x[5][i]-(x[0][i]-v)) > 1e-12 || i < opening && math.Abs(x[8][i]-x[5][i]) > 1e-12 {
				t.Fatalf("invalid lane %d/%d at %d sign %g raw %g aligned %g", s.Key, s.Rank, i, x[1][i]-sign*v, x[5][i]-(x[0][i]-v), x[8][i]-x[5][i])
			}
		}
		return x
	})
}
