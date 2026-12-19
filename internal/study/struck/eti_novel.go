package struck

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"time"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

type etiNovelRow struct {
	etiDynamicRow
	Attack           float64
	Coverage, Middle etiCoverage
}

func etiNovelStrike(fits, adaptive, root string, key, rank int, prior []etiDynamicRow) []etiNovelRow {
	id := fmt.Sprintf("%d-%d-", key, rank)
	web := filepath.Join(root, "listening")
	read := func(name string) []byte { return kit.Must(os.ReadFile(filepath.Join(adaptive, "listening", id+name))) }
	save := func(name string, data []byte) { kit.Check(os.WriteFile(filepath.Join(web, id+name), data, 0600)) }
	wav := read("0.wav")
	raw := etiAdaptiveAudio(wav)
	gain := kit.RMS(raw[:opening])
	x := kit.Scaled(raw, 1/gain)
	save("0.wav", wav)
	save("0.bin", read("0.bin"))
	modes := loadGapRoot(key, kit.PitchHz(key), 0, filepath.Join(fits, id+"288.json")).modes
	kit.Assert(len(modes) == 288, "expected 288 independent poles")
	measure := etiDynamicMeasure(x, key, rank)
	ref := gapMeasure(x)
	var rows []etiNovelRow
	for _, model := range []string{"D", "B", "P", "H", "R", "W", "U"} {
		var y []float64
		row := etiNovelRow{}
		row.Model = model
		start := time.Now()
		switch model {
		case "D", "B":
			size := "1152"
			if model == "B" {
				size = "288"
			}
			for _, p := range prior {
				if p.Key == key && p.Rank == rank && p.Model == size {
					row.Params, row.Updates = p.Params, p.Updates
				}
			}
			kit.Assert(row.Params > 0, "missing reference")
			y = kit.Scaled(etiAdaptiveAudio(read(size+".wav")), 1/gain)
			for _, suffix := range []string{".wav", ".bin", "-fit.bin"} {
				save(model+suffix, read(size+suffix))
			}
		case "P":
			y, row.Params, row.Updates = etiNovelPickup(x, key, modes)
		case "H":
			y, row.Params, row.Updates = etiNovelHarmonic(x, key, modes)
		case "R":
			y, row.Params, row.Updates = etiNovelRidges(x, key, modes)
		case "W":
			patch := etiFitClock(x, key)
			path := filepath.Join(root, id+"clock.json")
			kit.Check(os.WriteFile(path, kit.Must(json.Marshal(patch)), 0600))
			var restored etiClockModel
			kit.Check(json.Unmarshal(kit.Must(os.ReadFile(path)), &restored))
			y, row.Params, row.Updates = restored.render()
		case "U":
			// Control: same atom budget with a uniform time base.
			atoms := etiClockFit(x, 1440)
			y = make([]float64, len(x))
			for _, atom := range atoms {
				row.Updates += atom.apply(y, nil)
			}
			row.Params = 5 * len(atoms)
		}
		row.Millis = float64(time.Since(start)) / 1e6
		kit.Assert(len(y) == len(x) && kit.Finite(y) && kit.Peak(y)*gain < 1, "nonfinite or clipping fit %s%s", id, model)
		residual := measure(&row.etiDynamicRow, y, 0)
		row.Attack = ref.compare(gapMeasure(y)).attack
		row.Coverage, row.Middle = etiCompareTones(x, y)
		if model != "D" && model != "B" && model != "U" {
			save(model+".wav", etiFloatWAV(y, gain))
			save(model+".bin", etiSpectrogram(residual))
			save(model+"-fit.bin", etiSpectrogram(y))
		}
		fmt.Printf("%s%s spectrum %.4f attack %.3f residual %.2f mid %.2f weak %d excess %d parameters %d\n", id, model, row.Spectrum, row.Attack, row.Residual, row.Mid, row.Middle.Weak, row.Middle.Extra, row.Params)
		rows = append(rows, row)
	}
	return rows
}

func etiNovel(args []string) {
	kit.Args(args, 4, 4, "eti-novel CAPACITY_FITS REDUCTION ADAPTIVE NEWDIR")
	var prior []etiDynamicRow
	kit.Check(json.Unmarshal(kit.Must(os.ReadFile(filepath.Join(args[1], "results.json"))), &prior))
	root := workspace(args[3])
	kit.Check(os.Mkdir(root, 0700))
	web := filepath.Join(root, "listening")
	kit.Check(os.Mkdir(web, 0700))
	groups := make([][]etiNovelRow, 9)
	kit.Parallel(len(groups), 2, func(i int) {
		key, rank := etiDiagnosisKeys[i%3], etiCapacityRanks[2-i/3]
		groups[i] = etiNovelStrike(args[0], args[2], root, key, rank, prior)
	})
	var rows []etiNovelRow
	for _, g := range groups {
		rows = append(rows, g...)
	}
	etiNovelFinish(root, rows)
}

//go:embed eti_novel.html
var etiNovelReport string

func etiNovelFinish(root string, rows []etiNovelRow) {
	web := filepath.Join(root, "listening")
	for _, w := range rows {
		if w.Model != "W" {
			continue
		}
		rows = append(rows, etiNovelCombined(root, w))
	}
	kit.Check(os.WriteFile(filepath.Join(root, "results.json"), kit.Must(json.Marshal(rows)), 0600))
	var b bytes.Buffer
	kit.Check(kit.Must(template.New("novel").Parse(etiNovelReport)).Execute(&b, rows))
	kit.Check(os.WriteFile(filepath.Join(web, "results.html"), b.Bytes(), 0600))
	kit.Check(os.WriteFile(filepath.Join(web, "index.html"), etiDynamicPage(true), 0600))
}

func etiNovelCombined(root string, w etiNovelRow) etiNovelRow {
	id := fmt.Sprintf("%d-%d-", w.Key, w.Rank)
	path := filepath.Join(root, "listening", id)
	raw := etiAdaptiveAudio(kit.Must(os.ReadFile(path + "0.wav")))
	gain := kit.RMS(raw[:opening])
	x := kit.Scaled(raw, 1/gain)
	var patch etiClockModel
	kit.Check(json.Unmarshal(kit.Must(os.ReadFile(filepath.Join(root, id+"clock.json"))), &patch))
	base, p, u := patch.render()
	m := etiFitRepair(x, base, w.Key)
	data := kit.Must(json.Marshal(m))
	kit.Check(os.WriteFile(filepath.Join(root, id+"harmonics.json"), data, 0600))
	var restored etiRepair
	kit.Check(json.Unmarshal(data, &restored))
	y, pr, ur := restored.render(base)
	kit.Assert(kit.Finite(y) && kit.Peak(y)*gain < 1, "invalid combined fit")
	row := etiNovelRow{}
	row.Model = "X"
	row.Params, row.Updates = p+pr, u+ur
	residual := etiDynamicMeasure(x, w.Key, w.Rank)(&row.etiDynamicRow, y, 0)
	row.Attack = gapMeasure(x).compare(gapMeasure(y)).attack
	row.Coverage, row.Middle = etiCompareTones(x, y)
	kit.Check(os.WriteFile(path+"X.wav", etiFloatWAV(y, gain), 0600))
	kit.Check(os.WriteFile(path+"X.bin", etiSpectrogram(residual), 0600))
	kit.Check(os.WriteFile(path+"X-fit.bin", etiSpectrogram(y), 0600))
	fmt.Printf("%sX spectrum %.4f attack %.3f residual %.2f mid %.2f weak %d excess %d parameters %d\n", id, row.Spectrum, row.Attack, row.Residual, row.Mid, row.Middle.Weak, row.Middle.Extra, row.Params)
	return row
}
