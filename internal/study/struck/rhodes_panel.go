package struck

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Reserve four whole keys per E-to-D# octave. Rotate the offset
// between octaves to avoid systematically selecting one chord.
// E7 is an additional calibration endpoint. No audio enters this split.
func rhodesPanelHold(k int) bool {
	i := k - 28
	return i < 72 && i%3 == 2-(i/12)%3
}

func rhodesPanel(args []string) {
	kit.Args(args, 4, 4, "rhodes-panel MEASUREMENTS.csv MK2 JRHODES_MONO NEW.csv")
	f := kit.Must(os.Open(args[0]))
	rows := kit.Must(csv.NewReader(f).ReadAll())
	kit.Check(f.Close())
	kit.Assert(len(rows) == 73*42+1 && len(rows[0]) == 20 && rows[0][10] == "t20_s" && rows[0][14] == "modulation_db", "expected eti-measure table")
	var kahn, learman [101]int
	notes := kit.Must(os.ReadFile(filepath.Join(args[1], "notes.tsv")))
	for _, line := range strings.Split(strings.TrimSpace(string(notes)), "\n") {
		var k, id int
		kit.Must(fmt.Sscan(line, &k, &id))
		kit.Assert(k >= 28 && k <= 100, "out-of-range Kahn key")
		kit.Must(os.Stat(filepath.Join(args[1], "fit", fmt.Sprintf("%d.raw", id))))
		kahn[k]++
	}
	for _, path := range kit.Must(filepath.Glob(filepath.Join(args[2], "A_???_*.flac"))) {
		k := kit.Must(strconv.Atoi(filepath.Base(path)[2:5]))
		kit.Assert(k >= 28 && k <= 100, "out-of-range Learman key")
		learman[k]++
	}
	names := strings.Fields("C C# D D# E F F# G G# A A# B")
	table := [][]string{strings.Fields("midi note eti_role eti_takes median_t20_s median_modulation_db under_6s censored_t20 kahn_takes learman_takes")}
	for k := 28; k <= 100; k++ {
		role := "calibration"
		if rhodesPanelHold(k) {
			role = "whole-key test"
		}
		var t20, mod []float64
		short, censored := 0, 0
		for r := 1; r <= 42; r++ {
			row := rows[(k-28)*42+r]
			kit.Assert(row[0] == strconv.Itoa(k) && row[1] == strconv.Itoa(r), "unexpected ETI key/rank at %d/%d", k, r)
			if kit.Must(strconv.ParseFloat(row[7], 64)) < 6 {
				short++
			}
			if strings.Contains(row[19], "censored20") {
				censored++
			} else {
				t20 = append(t20, kit.Must(strconv.ParseFloat(row[10], 64)))
			}
			mod = append(mod, kit.Must(strconv.ParseFloat(row[14], 64)))
		}
		table = append(table, []string{strconv.Itoa(k), fmt.Sprintf("%s%d", names[k%12], k/12-1), role, "42", fmt.Sprintf("%.2f", kit.NaNMedian(t20)), fmt.Sprintf("%.3f", kit.NaNMedian(mod)), strconv.Itoa(short), strconv.Itoa(censored), strconv.Itoa(kahn[k]), strconv.Itoa(learman[k])})
	}
	writeGapCSV(args[3], table)
}
