package struck

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Preserve the exact D listening control. Infer its common playback scale
// from the recording and reject accidentally mismatched study directories.
func etiReductionGain(x []float64, wav []byte) float64 {
	kit.Assert(len(wav) == 56+len(x)*4 && bytes.Equal(wav[:56], etiFloatWAV(make([]float64, len(x)), 1)[:56]), "unexpected reference WAV format")
	y := make([]float64, len(x))
	for i := range y {
		y[i] = float64(math.Float32frombits(binary.LittleEndian.Uint32(wav[56+4*i:])))
	}
	gain := kit.Dot(x, y) / kit.Energy(x)
	kit.Assert(gain > 0 && kit.Peak(kit.Sub(y, kit.Scaled(x, gain))) < 1e-7, "recording does not match dynamic study")
	return gain
}

func etiReduction(args []string) {
	kit.Args(args, 4, 4, "eti-reduction ZIP CAPACITY_FITS DYNAMIC NEWDIR")
	z := kit.Must(zip.OpenReader(args[0]))
	defer func() { kit.Check(z.Close()) }()
	ix := etiCatalog(&z.Reader)
	var prior []etiDynamicRow
	kit.Check(json.Unmarshal(kit.Must(os.ReadFile(filepath.Join(args[2], "results.json"))), &prior))
	root := workspace(args[3])
	kit.Check(os.Mkdir(root, 0700))
	web := filepath.Join(root, "listening")
	kit.Check(os.Mkdir(web, 0700))
	var rows []etiDynamicRow
	for _, key := range etiDiagnosisKeys {
		for _, rank := range etiCapacityRanks {
			id := fmt.Sprintf("%d-%d-", key, rank)
			raw := ix[key][rank-1].decode(root, sr)
			kit.Assert(len(raw) >= 6*sr, "short strike")
			x := kit.Scaled(raw[:6*sr], 1/kit.RMS(raw[:opening]))
			copyFile := func(src, dst string) []byte {
				data := kit.Must(os.ReadFile(filepath.Join(args[2], "listening", id+src)))
				kit.Check(os.WriteFile(filepath.Join(web, id+dst), data, 0600))
				return data
			}
			gain := etiReductionGain(x, copyFile("0.wav", "0.wav"))
			copyFile("0.bin", "0.bin")
			measure := etiDynamicMeasure(x, key, rank)
			for _, count := range etiCounts {
				name := strconv.Itoa(count)
				if count == 1152 {
					row := etiDynamicRow{}
					for _, v := range prior {
						if v.Key == key && v.Rank == rank && v.Model == "D" {
							row = v
							break
						}
					}
					kit.Assert(row.Model == "D", "missing D reference")
					row.Model = name
					copyFile("D.wav", name+".wav")
					copyFile("D.bin", name+".bin")
					rows = append(rows, row)
					continue
				}
				modes := loadGapRoot(key, kit.PitchHz(key), 0, filepath.Join(args[1], id+name+".json")).modes
				kit.Assert(len(modes) == count, "incorrect mode count")
				start := time.Now()
				base := gapRender(modes, len(x), false)
				c, pc, oc := etiDynamicTrack(x, base, modes)
				d, pd, od := etiDynamicAttack(x, c, modes)
				row := etiDynamicRow{Model: name, Params: pc + pd, Updates: oc + od, Millis: float64(time.Since(start)) / 1e6}
				kit.Assert(kit.Finite(d) && kit.Peak(d)*gain < 1, "invalid or clipping reduction")
				residual := measure(&row, d, count)
				path := filepath.Join(web, id+name)
				kit.Check(os.WriteFile(path+".wav", etiFloatWAV(d, gain), 0600))
				kit.Check(os.WriteFile(path+".bin", etiSpectrogram(residual), 0600))
				rows = append(rows, row)
			}
			fmt.Println("analyzed", key, rank)
		}
	}
	etiDynamicWrite(root, web, rows, true, etiCapacityPage(true))
}
