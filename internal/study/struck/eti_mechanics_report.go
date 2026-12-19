package struck

import (
	"encoding/json"
	"fmt"
	"math"
	"math/cmplx"
	"os"
	"path/filepath"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Frequencies are candidate parents from pickup audio. A close match to
// an integer partial or a mixing product does not establish its source.
const forkTolerance = 3.0

type forkParent struct {
	Hz, MedianDB float64
	Support      int
	Sidebands    []forkSide
}
type forkSide struct {
	Order, Eligible, HarmonicOverlap, Matches int
	PhaseLock                                 float64
}
type forkCoverage struct {
	StartMS                   int
	F0                        float64
	Peaks, HarmonicPeaks      int
	HarmonicPeakPowerFraction float64
}
type forkSummary struct {
	Key     int
	Parents []forkParent
	Middle  []forkCoverage
}

func forkMedian(v []float64) float64 {
	slices.Sort(v)
	return .5 * (v[len(v)/2] + v[(len(v)-1)/2])
}

// One vote per strike, so rich spectra have equal weight with sparse ones.
func forkDiscover(frames []forkFrame, lo, hi float64) (forkParent, bool) {
	var votes []forkLine
	for _, f := range frames {
		if f.StartMS != 0 || f.LengthMS != 200 || f.Rank < 1 || f.Rank > 14 || f.F0 <= 0 {
			continue
		}
		var best forkLine
		for _, p := range f.Lines {
			if p.Hz >= lo*f.F0 && p.Hz <= hi*f.F0 && (best.Hz == 0 || p.DB > best.DB) {
				best = p
			}
		}
		if best.Hz > 0 {
			votes = append(votes, best)
		}
	}
	var out forkParent
	for _, center := range votes {
		var hz, db []float64
		for _, p := range votes {
			if math.Abs(p.Hz-center.Hz) <= forkTolerance {
				hz = append(hz, p.Hz)
				db = append(db, p.DB)
			}
		}
		m := forkMedian(hz)
		hz, db = hz[:0], db[:0]
		for _, p := range votes {
			if math.Abs(p.Hz-m) <= forkTolerance {
				hz = append(hz, p.Hz)
				db = append(db, p.DB)
			}
		}
		if len(hz) > 0 && (len(hz) > out.Support || len(hz) == out.Support && forkMedian(db) > out.MedianDB) {
			out = forkParent{Hz: m, Support: len(hz), MedianDB: forkMedian(db)}
		}
	}
	return out, out.Support >= 3
}

func forkNearest(f forkFrame, target float64) (forkLine, bool) {
	var best forkLine
	gap := math.Inf(1)
	for _, p := range f.Lines {
		if d := math.Abs(p.Hz - target); d < gap {
			best, gap = p, d
		}
	}
	return best, gap <= forkTolerance
}

// Phase-locking value of phi(side) - phi(parent) - order*phi(f0)
// over independent louder attacks. Absolute phase offsets are immaterial.
// One observation always gives unity, so always report the sample count.
func forkSideband(frames []forkFrame, hz float64, n int) forkSide {
	s := forkSide{Order: n}
	var z complex128
	for _, f := range frames {
		if f.StartMS != 0 || f.LengthMS != 200 || f.Rank <= 14 || f.F0 <= 0 {
			continue
		}
		parent, ok := forkNearest(f, hz)
		fund, found := forkNearest(f, f.F0)
		if !ok || !found {
			continue
		}
		target := parent.Hz + float64(n)*f.F0
		if target < 15 || target > 12000 {
			continue
		}
		if math.Abs(math.Remainder(target, f.F0)) <= 2*forkTolerance {
			s.HarmonicOverlap++
			continue
		}
		s.Eligible++
		if line, ok := forkNearest(f, target); ok {
			s.Matches++
			z += cmplx.Rect(1, line.Phase-parent.Phase-float64(n)*fund.Phase)
		}
	}
	if s.Matches > 0 {
		s.PhaseLock = cmplx.Abs(z) / float64(s.Matches)
	}
	return s
}

// Count visible peak observations in the problem band, not FFT bins or
// unique modes. Peak power fractions exclude unresolved spectral energy.
func forkMiddle(f forkFrame) forkCoverage {
	c := forkCoverage{StartMS: f.StartMS, F0: f.F0}
	var total, harm float64
	for _, p := range f.Lines {
		if p.Hz < 300 || p.Hz > 1500 {
			continue
		}
		c.Peaks++
		w := math.Pow(10, p.DB/10)
		total += w
		if f.F0 > 0 && math.Abs(math.Remainder(p.Hz, f.F0)) <= forkTolerance {
			c.HarmonicPeaks++
			harm += w
		}
	}
	if total > 0 {
		c.HarmonicPeakPowerFraction = harm / total
	}
	return c
}

func forkReport(root string) map[int][]float64 {
	modes := map[int][]float64{}
	var report []forkSummary
	for _, k := range etiDiagnosisKeys {
		var frames []forkFrame
		kit.Check(json.Unmarshal(kit.Must(os.ReadFile(filepath.Join(root, fmt.Sprintf("%d.json", k)))), &frames))
		row := forkSummary{Key: k}
		for _, band := range [][2]float64{{6, 8}, {18, 23}, {35, 45}, {55, 70}} {
			p, ok := forkDiscover(frames, band[0], band[1])
			if !ok {
				continue
			}
			for _, n := range []int{-3, -2, -1, 1, 2, 3} {
				p.Sidebands = append(p.Sidebands, forkSideband(frames, p.Hz, n))
			}
			modes[k] = append(modes[k], p.Hz)
			row.Parents = append(row.Parents, p)
		}
		for _, f := range frames {
			if f.Rank == 41 && f.StartMS >= 2000 && f.LengthMS == 400 {
				row.Middle = append(row.Middle, forkMiddle(f))
			}
		}
		report = append(report, row)
	}
	data := kit.Must(json.MarshalIndent(report, "", "  "))
	file := kit.Must(os.OpenFile(filepath.Join(root, "mechanical-report.json"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600))
	_, err := file.Write(data)
	closeErr := file.Close()
	kit.Check(err)
	kit.Check(closeErr)
	return modes
}
