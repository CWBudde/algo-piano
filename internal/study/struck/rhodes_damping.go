package struck

import (
	"archive/zip"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const dampingFrames = 35 // Centers at 0.4 through 3.8 seconds.

type dampingTrack struct {
	kind string
	hz   float64
	db   [dampingFrames]float64
}

// Integrate the main lobe with room for small pitch changes. Reject
// frames dominated by nearby noise or a peak outside the target band.
func dampingBand(power []float64, hz float64) float64 {
	center := int(math.Round(hz / etiResBin))
	band := power[center-10 : center+11]
	skirt := max(kit.Sum(power[center-28:center-17]), kit.Sum(power[center+18:center+29]))
	energy := kit.Sum(band)
	if energy < 10*skirt || kit.Peak(band[4:17]) < kit.Peak(band) {
		return etiFloorDB
	}
	return etiPowerDB(energy)
}

func dampingTracks(x []float64, k int) []dampingTrack {
	kit.Assert(len(x) >= 4*sr, "expected four seconds of audio")
	x = kit.Scaled(x[:4*sr], 1/kit.RMS(x[:opening]))
	hz := gapPitch(x, k)
	tracks := []dampingTrack{{kind: "H1", hz: hz}, {kind: "H2", hz: 2 * hz}, {kind: "H3", hz: 3 * hz}}
	fft := etiPowerWindow(4*etiHopSamples, etiResFFT)
	var ridges []*etiRidge
	for i := range dampingFrames {
		power := fft(x[opening+i*etiHopSamples:])
		for j := range tracks {
			tracks[j].db[i] = dampingBand(power, tracks[j].hz)
		}
		ridges = etiFollow(ridges, etiTones(power), i)
	}
	// Do not call a harmonic of the pickup an independent mechanical mode.
	// Require a resolved ridge at least 12 Hz from the nearest harmonic
	// throughout its measured lifetime, with a margin for pitch drift.
	for _, r := range ridges {
		t := dampingTrack{kind: "offgrid"}
		var freqs []float64
		valid := true
		for i := range dampingFrames {
			a := r.points[i]
			t.db[i] = etiFloorDB
			if a.hz == 0 || a.db < -50 {
				continue
			}
			h := math.Round(a.hz / hz)
			if a.hz < 1.3*hz || math.Abs(a.hz-h*hz) < max(12, .005*a.hz) {
				valid = false
				break
			}
			t.db[i] = a.db
			if i < 9 {
				freqs = append(freqs, a.hz)
			}
		}
		if valid && len(freqs) >= 7 {
			t.hz = kit.Median(freqs)
			tracks = append(tracks, t)
		}
	}
	return tracks
}

func rhodesDamping(args []string) {
	kit.Args(args, 2, 2, "rhodes-damping ZIP NEWDIR")
	z := kit.Must(zip.OpenReader(args[0]))
	defer z.Close()
	ix := etiCatalog(&z.Reader)
	root := workspace(args[1])
	kit.Check(os.Mkdir(root, 0700))
	ranks := etiTrain[2]
	records := make([][][]string, 73*len(ranks))
	kit.Parallel(73, 6, func(i int) {
		k := i + 28
		for j, r := range ranks {
			x := ix[k][r-1].decode(os.TempDir(), sr)
			for _, t := range dampingTracks(x, k) {
				row := []string{fmt.Sprint(k), fmt.Sprint(r), fmt.Sprint(rhodesPanelHold(k)), t.kind, fmt.Sprintf("%.6f", t.hz)}
				for _, v := range t.db {
					row = append(row, fmt.Sprintf("%.6f", v))
				}
				records[i*len(ranks)+j] = append(records[i*len(ranks)+j], row)
			}
		}
	})
	header := strings.Fields("key rank held kind hz")
	for i := range dampingFrames {
		header = append(header, fmt.Sprintf("db_%dms", 400+100*i))
	}
	rows := [][]string{header}
	for _, r := range records {
		rows = append(rows, r...)
	}
	writeGapCSV(filepath.Join(root, "tracks.csv"), rows)
}
