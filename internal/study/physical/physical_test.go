package physical

import (
	"encoding/binary"
	"math"
	"math/cmplx"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestCloseAIFF(t *testing.T) {
	// A 16 bit stereo file of 1000 frames, downloaded up to the middle of a
	// frame.
	data := make([]byte, 106+4000)
	copy(data, "FORM")
	binary.BigEndian.PutUint32(data[4:], uint32(len(data)-8))
	data[21], data[27] = 2, 16
	binary.BigEndian.PutUint32(data[22:], 1000)
	copy(data[90:], "SSND")
	if got := closeAIFF(data, 1<<20); len(got) != len(data) {
		t.Error("changed a complete file")
	}
	got := closeAIFF(data[:106+4*10+3], 106+4*10+3)
	be := binary.BigEndian
	if len(got) != 106+40 || be.Uint32(got[4:]) != 98+40 || be.Uint32(got[22:]) != 10 || be.Uint32(got[94:]) != 8+40 {
		t.Errorf("%d bytes, sizes %d %d %d", len(got), be.Uint32(got[4:]), be.Uint32(got[22:]), be.Uint32(got[94:]))
	}
	if err := kit.Run(func() { closeAIFF(data[:500], 1000) }); err == nil {
		t.Error("accepted a file shorter than requested")
	}
}

func TestTargetsUseNearestRecording(t *testing.T) {
	t.Chdir(t.TempDir())
	var page strings.Builder
	for _, level := range []string{"pp", "mf", "ff"} {
		for octave := range 8 {
			for _, n := range strings.Fields("C Db D Eb E F Gb G Ab A Bb B") {
				if level == "pp" && octave == 1 && n == "E" {
					continue
				}
				page.WriteString(`<a href="sound files/MIS/Piano.` + level + "." + n + string(rune('0'+octave)) + `.aiff">`)
			}
		}
	}
	page.WriteString(`<a href="sound files/MIS/Piano.pp.C8.aiff"><a href="sound files/MIS/Piano.mf.C8.aiff"><a href="sound files/MIS/Piano.ff.C8.aiff">`)
	kit.WriteFile("index", []byte(page.String()))
	_, keys := targets("I")
	for take, n := range keys {
		if take.layer == 0 && take.anchor == 27 && (len(n) != 2 || n[1] != 28) {
			t.Errorf("recording %d serves %v, want the missing key as well", take.anchor, n)
		}
		if take.layer == 1 && take.anchor == 107 && (!strings.HasSuffix(take.url, "mf.C8.aiff") || len(n) != 2) {
			t.Errorf("mislabeled %s serves %v", take.url, n)
		}
		if strings.Contains(take.url, " ") {
			t.Errorf("unquoted URL %q", take.url)
		}
	}
}

func TestSeedLoopsKeepsSlowLoop(t *testing.T) {
	pole := func(hz, rate, x float64) any {
		return kit.NewObject("Hz", hz, "Rate", rate, "X", []float64{x}, "Y", []float64{0.})
	}
	loops := seedLoops([][]float64{{2000, 9, .004, 0}, {2001, 1, .004, 0}, {2002, 5, .001, 0}}, 2000,
		[]any{pole(2010, 10, 1), pole(2011, 12, .9), pole(1990, 20, .5), pole(2000, 1, 9), pole(2100, 10, 9)})
	if loops[1][0] != 2001 || loops[1][1] != 1 {
		t.Errorf("slow loop moved: %v", loops[1])
	}
	// The strongest resonance takes the next loop. Its close neighbor is
	// skipped.
	if loops[2][0] != 2010 || loops[0][0] != 1990 || loops[0][2] != .002 || loops[2][2] != .001 {
		t.Errorf("unexpected loops %v", loops)
	}
}

func TestSelection(t *testing.T) {
	results := map[string]map[int]summary{"a": {60: {2}}, "b": {60: {1}, 61: {3}}, "c": {60: {1}}}
	if got := best([]string{"a", "b", "c"}, results, 60, total); got != "b" {
		t.Errorf("key 60 from %s, want the first of two equal runs", got)
	}
	if got := best([]string{"a", "b", "c"}, results, 61, total); got != "b" {
		t.Errorf("key 61 from %s", got)
	}
}

func TestReadEvaluationDropsFallingLevels(t *testing.T) {
	dir := t.TempDir()
	var metrics, sweep strings.Builder
	for _, n := range []string{"60", "61"} {
		for _, l := range []string{"0", "1", "2"} {
			metrics.WriteString(n + " " + l + strings.Repeat(" 0.5", 14) + "\n")
		}
		rise := "0.1"
		if n == "61" {
			rise = "-0.1"
		}
		sweep.WriteString("sweep " + n + " 44100 0.2 x\nsweep " + n + " 48000 " + rise + " x\n")
	}
	kit.WriteFile(filepath.Join(dir, "metrics.csv"), []byte(metrics.String()))
	kit.WriteFile(filepath.Join(dir, "sweep.log"), []byte(sweep.String()))
	e := readEvaluation(dir, []int{60, 61})
	if _, ok := e[61]; ok || len(e) != 1 {
		t.Errorf("kept %d keys", len(e))
	}
	if err := kit.Run(func() { readEvaluation(dir, []int{60, 61, 62}) }); err == nil {
		t.Error("accepted an incomplete evaluation")
	}
}

func TestConditioningOfOrthogonalModes(t *testing.T) {
	var poles []any
	for i := range 144 {
		// Whole periods in the window of 95232 samples, and almost no decay.
		poles = append(poles, kit.NewObject("Hz", float64(100*(i+1))*48000/95232, "Rate", 1e-9, "X", []float64{1.}, "Y", []float64{0.}))
	}
	for _, v := range conditioning(poles) {
		if math.Abs(v-1) > 1e-6 {
			t.Fatalf("relative singular value %v, want 1", v)
		}
	}
}

func TestExpm1(t *testing.T) {
	for _, z := range []complex128{1 + 2i, -3 + .5i, 1e-3i} {
		if d := cmplx.Abs(expm1(z) - (cmplx.Exp(z) - 1)); d > 1e-14 {
			t.Errorf("expm1(%v) is off by %v", z, d)
		}
	}
	if z := complex(1e-12, -1e-12); cmplx.Abs(expm1(z)-z) > 1e-23 {
		t.Errorf("expm1(%v) = %v", z, expm1(z))
	}
}

// The fitters patch the revision e3c02ff. Its templates are unchanged, so most
// stages can be tested here.
func TestStagesApply(t *testing.T) {
	for _, contrasts := range []bool{false, true} {
		work := t.TempDir()
		for _, name := range []string{waveguide, waveguideStudy, modes} {
			kit.MakeDir(work, filepath.Dir(name))
			kit.WriteFile(filepath.Join(work, name), kit.Must(os.ReadFile(kit.Root(name))))
		}
		t.Chdir(work)
		for _, stage := range []string{"dwg", "modal", "middle", "refine", "balance", "force", "polish", "attack"} {
			args := []string{stage}
			if stage == "refine" && contrasts {
				args = append(args, "contrasts")
			}
			if err := kit.Run(func() { patchStep(args) }); err != nil {
				t.Fatalf("%v: %v", args, err)
			}
		}
		if got := strings.Contains(read(waveguide), "tuningShifts(n"); got != contrasts {
			t.Errorf("reduced search %v, want %v", got, contrasts)
		}
	}
}
