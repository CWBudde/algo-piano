package main

import (
	"encoding/csv"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/radiation"
)

func TestPositionBank(t *testing.T) {
	parent := bridgeBank(80, .4, .4, false)
	saved := slices.Clone(parent)
	for _, p := range positionTrials() {
		poles, factors := p.bank(parent)
		if !slices.Equal(parent, saved) {
			t.Fatal("modified field")
		}
		var positive, negative bool
		for j, pole := range poles {
			if !(pole.Hz > 0 && pole.Hz < 24000 && pole.T60 > 0) || pole.Action {
				t.Fatal("invalid pole")
			}
			if p.axis != "power" && p.axis != "signed" {
				continue
			}
			var peak float64
			for key := 25; key <= 101; key++ {
				if len(factors[key]) != len(poles) {
					t.Fatal("missing shape")
				}
				a := factors[key][j]
				if !(math.Abs(a) <= 1) || p.axis == "power" && !(a > 0) {
					t.Fatal("invalid factor")
				}
				peak = max(peak, a)
				positive = positive || a > 0
				negative = negative || a < 0
			}
			if p.axis == "power" && peak != 1 {
				t.Fatal("power normalization")
			}
		}
		if p.axis == "signed" && (!negative || !positive) {
			t.Fatal("missing sign change")
		}
	}
}

// Multiply the path before fitting and the gain after fitting. These
// operations must represent the same waveform.
func TestPositionProjection(t *testing.T) {
	k := calibration{Low: 50, High: 9000, Decay: 1}
	x := make([]float64, 1024)
	x[0], x[245] = 1, -2
	for _, axis := range []string{"signed", "power"} {
		p := positionTrial{axis: axis}
		poles, factors := p.bank(bridgeBank(80, .4, .4, false))
		w := make([]float64, len(poles))
		for j := range w {
			w[j] = 2 * math.Cos(float64(j))
		}
		for _, key := range []int{25, 40, 43, 53, 88, 101} {
			raw := radiation.Strike{Base: k.Radiate(x)}
			local := radiation.FieldMix(p.weights(key), w)
			body := bridgeBody{Poles: poles, Gains: local}
			for j, a := range factors[key] {
				y := poles[j].response(k, x, nil)
				for i := range y {
					y[i] *= a
				}
				raw.Modes = append(raw.Modes, y)
				local[j] *= a
			}
			got := body.mix(k, x, nil)
			for i, z := range raw.Base {
				for j, g := range w {
					z += g * raw.Modes[j][i]
				}
				if !(math.Abs(got[i]-z) < 1e-12) {
					t.Fatal("path/gain mismatch")
				}
			}
		}
	}
}

type positionScores struct {
	full, omitted [144]float64
	keys          [128]float64
	folds         [3]float64
}

func readPositionScores(t *testing.T, path string) map[string]*positionScores {
	t.Helper()
	data := kit.Must(os.ReadFile(path))
	rows := kit.Must(csv.NewReader(strings.NewReader(string(data))).ReadAll())
	if len(rows) < 2 || strings.Join(rows[0], ",") != "Shape,Key,Held,Solver,Fold,Full,Omitted" {
		t.Fatal(path)
	}
	profiles := map[string]*positionScores{}
	for j, r := range rows[1:] {
		i := j % 144
		if i == 0 {
			if profiles[r[0]] != nil {
				t.Fatal("duplicate profile")
			}
			profiles[r[0]] = &positionScores{}
		}
		if r[0] != rows[1+j-i][0] {
			t.Fatal("mixed profile")
		}
		p := profiles[r[0]]
		k, v := campaignPanels[i/36][(i/2)%6], grandGrid[i/12%3]
		fold := fieldOmit(k)
		if r[1] != strconv.Itoa(k) || r[2] != strconv.Itoa(v) || r[3] != []string{"modal", "dwg"}[i%2] || r[4] != strconv.Itoa(fold) {
			t.Fatal("wrong observation", r)
		}
		a, b := kit.Must(strconv.ParseFloat(r[5], 64)), kit.Must(strconv.ParseFloat(r[6], 64))
		if !(a > 0 && b > 0 && kit.Finite([]float64{a, b})) {
			t.Fatal("invalid measurement")
		}
		p.full[i], p.omitted[i] = a, b
		p.keys[k] += b / 6
		p.folds[fold] += b / 48
	}
	if (len(rows)-1)%144 != 0 {
		t.Fatal("incomplete set")
	}
	return profiles
}

func TestPositionArchive(t *testing.T) {
	base := readPositionScores(t, "spatial-transfer.csv")
	archive := readPositionScores(t, "position_transfer.csv")
	if len(archive) != len(positionTrials()) {
		t.Fatal("incorrect trial count")
	}
	keys := slices.Concat(campaignPanels...)
	wins := func(a, b *positionScores) int {
		n := 0
		for _, k := range keys {
			if a.keys[k] < b.keys[k] {
				n++
			}
		}
		return n
	}
	for _, p := range positionTrials() {
		a := archive[p.name]
		if a == nil {
			t.Fatal("missing trial", p.name)
		}
		if dir := os.Getenv("POSITION_CHECK"); dir != "" {
			orig := readPositionScores(t, filepath.Join(dir, "position-"+p.name+".csv"))
			if len(orig) != 1 || orig[p.name] == nil || *orig[p.name] != *a {
				t.Fatal("archive differs", p.name)
			}
		}
		ref := base[[]string{"uniform-down2", "uniform-center2", "uniform-up2"}[p.shift+1]]
		if p.name == "control" && *ref != *a {
			t.Fatal("failed uniform replay")
		}
		mean := kit.Mean(a.omitted[:])
		t.Logf("%s full %.5f omitted %.5f F3 %.5f others %.5f wins vs uniform %d vs arc %d folds %.5f", p.name, kit.Mean(a.full[:]), mean, a.keys[53], (24*mean-a.keys[53])/23, wins(a, ref), wins(a, base["arc-width2"]), a.folds)
	}
	t.Logf("signed beats flat plate on %d keys", wins(archive["signed"], archive["plate"]))
	var gap [2]float64
	for i, x := range archive["signed"].omitted {
		gap[i%2] += (x - archive["plate"].omitted[i]) / 72
	}
	delta := kit.Mean(gap[:])
	cs := archive["signed"].keys[73] - archive["plate"].keys[73]
	t.Logf("signed minus uniform by solver %.5f, C#5 delta %.5f, excluding C#5 %.5f", gap, cs, (delta*24-cs)/23)
	var shape, uniform positionScores
	var full float64
	var dynamics [3]float64
	var ranges [2][24]float64
	for j, name := range []string{"down", "width", "up"} {
		ref := base[[]string{"uniform-down2", "uniform-center2", "uniform-up2"}[j]]
		full += kit.Mean(archive[name].full[:]) / 3
		for i, b := range archive[name].omitted {
			dynamics[i/12%3] += (b - ref.omitted[i]) / 144
		}
		for _, k := range keys {
			shape.keys[k] += archive[name].keys[k] / 3
			uniform.keys[k] += ref.keys[k] / 3
		}
	}
	for i, k := range keys {
		for j, trio := range [][3]float64{
			{archive["down"].keys[k], archive["width"].keys[k], archive["up"].keys[k]},
			{base["uniform-down2"].keys[k], base["uniform-center2"].keys[k], base["uniform-up2"].keys[k]},
		} {
			ranges[j][i] = slices.Max(trio[:]) - slices.Min(trio[:])
		}
	}
	for j := range ranges {
		slices.Sort(ranges[j][:])
	}
	t.Logf("width and uniform median ranges %.5f %.5f", (ranges[0][11]+ranges[0][12])/2, (ranges[1][11]+ranges[1][12])/2)
	t.Logf("width minus uniform, by dynamic %.5f, F3 %.5f C6 %.5f", dynamics, shape.keys[53]-uniform.keys[53], shape.keys[84]-uniform.keys[84])
	t.Logf("width full across three grids %.5f", full)
	t.Logf("width vs uniform across three grids %.5f %.5f, %d wins", kit.Sum(shape.keys[:])/24, kit.Sum(uniform.keys[:])/24, wins(&shape, &uniform))
}
