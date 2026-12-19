package struck

import (
	"archive/zip"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestHarpSeparateLoss(t *testing.T) {
	for _, ratio := range []float64{.4, 1, 6} {
		m := fluxMotion{start: 2, linear: .23, tine: .2, quadratic: .05, logPitch: math.Log(ratio)}
		for _, law := range []fluxLoad{{}, {linearTilt: -.45}, {energyTilt: .2}, {linearTilt: .3, energyTilt: .3}} {
			// Evaluate the physical components separately. Bar and mount stay fixed.
			linear := .03 + .2*math.Pow(ratio, law.linearTilt)
			b := .05 * math.Pow(ratio, law.energyTilt)
			dt := 1.45
			r := math.Exp(-linear * dt)
			want := 2 * r / math.Sqrt(1+b*4*(1-r*r)/linear)
			if got := m.advance(m.start, dt, law); math.Abs(got-want) > 1e-12 {
				t.Fatalf("%v %g got %g want %g", law, ratio, got, want)
			}
		}
	}
}

func TestHarpTopKey(t *testing.T) {
	hz := kit.PitchHz(100)
	power := make([]float64, 8193)
	power[int(math.Round(hz*16384/sr))] = 1
	r := identMeasure(power, hz)
	if math.Abs(r.hz-hz) > 1 || r.low[0] != 1 || r.spectrum[11] != 0 {
		t.Fatal(r)
	}
}

func TestHarpFitSlopes(t *testing.T) {
	want := fluxLoad{linearTilt: -.37, energyTilt: .23}
	shared, split := fitHarpSlopes(syntheticHarpTargets(want))
	if shared.linearTilt != shared.energyTilt || math.Abs(split.linearTilt-want.linearTilt) > .002 || math.Abs(split.energyTilt-want.energyTilt) > .002 {
		t.Fatal(shared, split)
	}
}

func syntheticHarpTargets(want fluxLoad) []fluxTarget {
	var train []fluxTarget
	for _, ratio := range []float64{.4, 1, 5} {
		for _, a := range []float64{.2, 2, 4} {
			m := fluxMotion{start: a, linear: .13, tine: .11, quadratic: .04, logPitch: math.Log(ratio), offset: .3}
			s := fluxTarget{m: m}
			var norm float64
			for i := range s.low {
				v := harpVoltage(m.advance(a, .3+.2*float64(i), want), m.offset)
				if i == 0 {
					norm = kit.Norm(v[:5])
				}
				for k := range s.low[i] {
					s.low[i][k] = math.Abs(v[k]) / norm
				}
			}
			train = append(train, s)
		}
	}
	return train
}

// Search the same interval for both fits. Include the reference and the
// optimum shared slope in the two-dimensional search.
func fitHarpSlopes(train []fluxTarget) (fluxLoad, fluxLoad) {
	search := func(best fluxLoad, shared bool) fluxLoad {
		score := fluxObjective(train, best)
		for step := .15; step > .0001; step /= 4 {
			center := best
			radius := 4
			if step == .15 {
				center = fluxLoad{}
				radius = 10
			}
			for i := -radius; i <= radius; i++ {
				for j := -radius; j <= radius; j++ {
					if shared && i != j {
						continue
					}
					law := fluxLoad{linearTilt: center.linearTilt + float64(i)*step, energyTilt: center.energyTilt + float64(j)*step}
					if math.Abs(law.linearTilt) > 1.5 || math.Abs(law.energyTilt) > 1.5 {
						continue
					}
					if err := fluxObjective(train, law); err < score {
						score, best = err, law
					}
				}
			}
		}
		return best
	}
	shared := search(fluxLoad{}, true)
	return shared, search(shared, false)
}

func TestHarpSlopePanel(t *testing.T) {
	var n [4]int
	for _, s := range strikePanel(true) {
		switch s.Split {
		case "train":
			n[0]++
		case "key":
			n[1]++
		case "rank":
			n[2]++
		case "both":
			n[3]++
		}
		if s.Split == "train" && (rhodesPanelHold(s.Key) || s.Rank == 41) {
			t.Fatal(s.Key, s.Rank)
		}
	}
	if n != [4]int{588, 288, 245, 120} {
		t.Fatal(n)
	}
}

func TestLowHarpSlopes(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" || os.Getenv("HARP_SLOPES") != "1" {
		t.Skip()
	}
	train, held, loss, read := harpSlopeData(t, root)
	prior := loss.Slope
	shared, split := fitHarpSlopes(train)
	names := []string{"wired", "shared", "separate"}
	laws := []fluxLoad{{}, shared, split}
	fits := [][]string{strings.Fields("key rank method linear_exponent energy_exponent train_rms")}
	for i, law := range laws {
		row := phaseRow(0, 0, names[i], prior+law.linearTilt, prior+law.energyTilt, fluxObjective(train, law))
		t.Log(row)
		fits = append(fits, row)
	}
	rows := scoreHarpSlopes(root, held, read, names, laws)
	writeGapCSV(filepath.Join(root, "harp-slopes.csv"), rows)
	writeGapCSV(filepath.Join(root, "harp-slopes-fit.csv"), fits)
}

func harpReader(t *testing.T) func(lowStrike) []float64 {
	z := kit.Must(zip.OpenReader(os.Getenv("LOW_ZIP")))
	t.Cleanup(func() { kit.Check(z.Close()) })
	ix := etiCatalog(&z.Reader)
	return func(s lowStrike) []float64 {
		if lowPanelKey(s.Key) {
			return kit.ReadF32(s.path())
		}
		x := ix[s.Key][s.Rank-1].decode(os.TempDir(), sr)
		return x[:min(len(x), 6*sr)]
	}
}

func harpSlopeData(t *testing.T, root string) ([]fluxTarget, []lowStrike, modeLoss, func(lowStrike) []float64) {
	read := harpReader(t)
	var training, held []lowStrike
	for _, s := range harpStrikes(root, strikePanel(true)) {
		if s.Split == "train" {
			training = append(training, s)
		} else {
			held = append(held, s)
		}
	}
	train := make([]fluxTarget, len(training))
	kit.Parallel(len(train), 5, func(i int) {
		s := training[i]
		tr, _ := lowMechanical(s, 0)
		train[i] = measureFluxTarget(fluxParameters(s, tr.Handoff), s.Key, read(s), etiPowerWindow(8192, 16384))
	})
	return train, held, training[0].Loss, read
}

func scoreHarpSlopes(root string, held []lowStrike, read func(lowStrike) []float64, names []string, laws []fluxLoad) [][]string {
	old := map[[2]int]float64{}
	for _, a := range lowReadCSV(root, "harp-loading.csv") {
		if a[2] == "wired" {
			old[[2]int{int(lowFloat(a[0])), int(lowFloat(a[1]))}] = lowFloat(a[3])
		}
	}
	batch := make([][][]string, len(held))
	kit.Parallel(len(held), 5, func(i int) {
		s := held[i]
		rec := read(s)
		tr, o := lowMechanical(s, len(rec))
		m := fluxParameters(s, tr.Handoff)
		fund := lowFundamental(tr, s.Voice.v)
		fft := etiPowerWindow(8192, 16384)
		target := []fluxTarget{measureFluxTarget(m, s.Key, rec, fft)}
		analyze := panelAnalyzer(decayStarts...)
		ref := analyze(rec)
		bands := func(y []float64, observed bool) []float64 {
			frames := decayFrames(y, s.Key, observed, fft)
			var levels []float64
			p := kit.Power(y[:opening])
			for _, w := range []int{0, 2, 3} {
				for _, v := range frames[w][:3] {
					levels = append(levels, 10*math.Log10(max(1e-20, v/p)))
				}
			}
			return levels
		}
		observed := bands(rec, true)
		for j, law := range laws {
			y := harpRead(o, fluxProject(tr.x, fund, m, law), 1)
			z := decayMetric(ref, analyze(y))
			score := stageSpectral(z)
			if prev, ok := old[[2]int{s.Key, s.Rank}]; ok && names[j] == "wired" {
				kit.Assert(math.Abs(score-prev) < 1e-7, "baseline drift %d/%d %g %g", s.Key, s.Rank, score, prev)
			}
			vals := []float64{fluxObjective(target, law), score, z.Attack, z.Late}
			vals = append(vals, observed...)
			vals = append(vals, bands(y, false)...)
			row := phaseRow(s.Key, s.Rank, s.Split, vals...)
			batch[i] = append(batch[i], append(append(row[:3:3], names[j]), row[3:]...))
		}
	})
	header := strings.Fields("key rank split method early_rms broadband attack late")
	for _, src := range []string{"rec", "model"} {
		for _, w := range []string{"05", "39", "55"} {
			for _, b := range []string{"low", "h6_12", "h13_24"} {
				header = append(header, src+"_"+b+"_"+w)
			}
		}
	}
	rows := [][]string{header}
	for _, b := range batch {
		rows = append(rows, b...)
	}
	return rows
}

// Compare the same strikes for every law. A band has to clear
// the floor in the recording and wired reference at both endpoints.
type slopeResult struct {
	key, rank int
	split     string
	rows      [][]string
}

func (s slopeResult) changes(band, window int) ([]float64, bool) {
	out := make([]float64, len(s.rows))
	rec, model := 8+band, 17+band
	end := window * 3
	a := s.rows[0]
	if !(min(lowFloat(a[rec]), lowFloat(a[rec+end]), lowFloat(a[model]), lowFloat(a[model+end])) >= -60) {
		return out, false
	}
	change := lowFloat(a[rec+end]) - lowFloat(a[rec])
	for j, r := range s.rows {
		out[j] = lowFloat(r[model+end]) - lowFloat(r[model]) - change
	}
	return out, true
}

func slopeSummary(t *testing.T, name string, group []slopeResult) {
	n := len(group[0].rows)
	score, attack, late := make([][]float64, n), make([][]float64, n), make([][]float64, n)
	rms := make([]float64, n)
	wins := make([]int, n-1)
	byKey := map[int][]float64{}
	for _, s := range group {
		for j, r := range s.rows {
			e := lowFloat(r[4])
			rms[j] += e * e
			score[j] = append(score[j], lowFloat(r[5]))
			attack[j] = append(attack[j], lowFloat(r[6]))
			late[j] = append(late[j], lowFloat(r[7]))
		}
		last := lowFloat(s.rows[n-1][5])
		d := last - lowFloat(s.rows[0][5])
		byKey[s.key] = append(byKey[s.key], d)
		for i := range wins {
			if last < lowFloat(s.rows[i][5]) {
				wins[i]++
			}
		}
	}
	var keyWins int
	for _, d := range byKey {
		if kit.Mean(d) < 0 {
			keyWins++
		}
	}
	med, a, l, mean := make([]float64, n), make([]float64, n), make([]float64, n), make([]float64, n)
	for j := range rms {
		rms[j] = math.Sqrt(rms[j] / float64(len(group)))
		med[j], a[j], l[j], mean[j] = kit.Median(score[j]), kit.Median(attack[j]), kit.Median(late[j]), kit.Mean(score[j])
	}
	t.Logf("%s n %d rms %.5f broadband median %.3f mean %.3f attack %.3f late %.3f last method wins vs earlier %v key means vs wired %d/%d",
		name, len(group), rms, med, mean, a, l, wins, keyWins, len(byKey))
}

func slopeBandSummary(t *testing.T, name string, group []slopeResult, window int) {
	n := len(group[0].rows)
	for k, label := range []string{"H1–5", "H6–12", "H13–24"} {
		abs, signed := make([][]float64, n), make([][]float64, n)
		wins, slower := 0, 0
		for _, s := range group {
			d, ok := s.changes(k, window)
			if !ok {
				continue
			}
			for j, e := range d {
				signed[j] = append(signed[j], e)
				abs[j] = append(abs[j], math.Abs(e))
			}
			if math.Abs(d[n-1]) < math.Abs(d[0]) {
				wins++
			}
			if d[n-1] > 0 {
				slower++
			}
		}
		if len(abs[0]) == 0 {
			continue
		}
		mae, med := make([]float64, n), make([]float64, n)
		for j := range abs {
			mae[j], med[j] = kit.Mean(abs[j]), kit.Median(signed[j])
		}
		t.Logf("%s %s %s n %d/%d MAE %.3f signed median %.3f wins vs wired %d last method slower %d", name, []string{"", "3.9s", "5.5s"}[window], label, len(abs[0]), len(group), mae, med, wins, slower)
	}
}

func TestLowHarpSlopesReport(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" || os.Getenv("HARP_SLOPES") != "1" {
		t.Skip()
	}
	reportHarpSlopes(t, root, false)
}

func reportHarpSlopes(t *testing.T, root string, joint bool) {
	fit := lowReadCSV(root, "harp-slopes-fit.csv")
	rows := lowReadCSV(root, "harp-slopes.csv")
	if len(fit) != 3 || len(rows) != 653*3 {
		t.Fatal("incomplete slope results")
	}
	methods := []string{"wired", "shared", "separate"}
	var extra [][]string
	if joint {
		methods = append(methods, "joint")
		extra = lowReadCSV(root, "harp-joint.csv")
		fit = append(fit, lowReadCSV(root, "harp-joint-fit.csv")...)
		if len(extra) != 653 || len(fit) != 4 {
			t.Fatal("incomplete joint results")
		}
	}
	for _, row := range fit {
		t.Log(row[2:])
	}
	var all, keys, both, soft, loud, bass, first, second, upper, controls []slopeResult
	for _, s := range strikePanel(true) {
		if s.Split == "train" {
			continue
		}
		a := slopeResult{s.Key, s.Rank, s.Split, rows[:3:3]}
		rows = rows[3:]
		if joint {
			a.rows = append(a.rows, extra[len(all)])
		}
		for j, method := range methods {
			r := a.rows[j]
			if len(r) != 26 || r[0] != strconv.Itoa(a.key) || r[1] != strconv.Itoa(a.rank) || r[2] != a.split || r[3] != method || fit[j][2] != method || !slices.Equal(r[8:17], a.rows[0][8:17]) {
				t.Fatal("unexpected slope row", r)
			}
			if !kit.Finite([]float64{lowFloat(r[4]), lowFloat(r[5]), lowFloat(r[6]), lowFloat(r[7])}) {
				t.Fatal("invalid score", r)
			}
		}
		all = append(all, a)
		if rhodesPanelHold(a.key) {
			keys = append(keys, a)
		}
		if a.split == "both" {
			both = append(both, a)
		}
		if a.rank < 30 {
			soft = append(soft, a)
			continue
		}
		if a.key >= 52 {
			upper = append(upper, a)
			if lowPanelKey(a.key) {
				controls = append(controls, a)
			}
		} else {
			bass = append(bass, a)
			if a.key < 40 {
				first = append(first, a)
				if a.rank >= 39 {
					loud = append(loud, a)
				}
			} else {
				second = append(second, a)
			}
		}
	}
	for _, g := range []struct {
		name  string
		group []slopeResult
	}{
		{"all", all}, {"held keys", keys}, {"held both", both}, {"soft", soft}, {"loud lowest", loud}, {"hard bass", bass}, {"hard first", first}, {"hard second", second}, {"hard upper", upper}, {"prior upper", controls},
	} {
		slopeSummary(t, g.name, g.group)
	}
	slopeBandSummary(t, "loud lowest", loud, 1)
	slopeBandSummary(t, "loud lowest", loud, 2)
	slopeBandSummary(t, "hard first", first, 1)
	slopeBandSummary(t, "hard second", second, 1)
	if joint {
		jointBandLevels(t, loud)
	}
}
