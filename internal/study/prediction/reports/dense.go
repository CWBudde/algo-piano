package reports

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/csv"
	"flag"
	"fmt"
	"github.com/cwbudde/algo-piano/internal/study/kit"
	"gonum.org/v1/gonum/dsp/fourier"
	"math"
	"math/cmplx"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

func auditDisk(dir string) {
	const n = 1 << 18
	fft := fourier.NewFFT(n)
	digest := sha256.New()
	hashes := map[[32]byte]bool{}
	var ranges []float64
	var peak float64
	cross := make([]complex128, n/2+1)
	dot := make([]float64, n)
	for _, note := range strings.Fields("A2 C3 E3 A3 C4 E4") {
		a := kit.LoadNPZ(filepath.Join(dir, note+".npz"))
		check(slices.Equal(a["v"].Data, []float64{30, 40, 50, 60, 70, 80, 90}) && slices.Equal(a["x"].Shape, []int{7, 96000}) && kit.Finite(a["x"].Data), note)
		var spectra [][]complex128
		var energy [][]float64
		var levels []float64
		for i, x := range a["x"].Rows() {
			raw := make([]byte, 0, len(x)*8)
			scaled := make([]byte, 0, len(x)*4)
			for _, v := range x {
				raw = binary.LittleEndian.AppendUint64(raw, math.Float64bits(v))
				scaled = binary.LittleEndian.AppendUint32(scaled, uint32(kit.Round(v*1e5)))
			}
			hashes[sha256.Sum256(raw)] = true
			digest.Write(scaled)
			level := kit.DB10(kit.Power(x))
			check(i == 0 || level > levels[i-1], note)
			levels = append(levels, level)
			spectra = append(spectra, kit.RFFT(x, n))
			energy = append(energy, kit.Cumulative(kit.Map(x, func(v float64) float64 { return v * v })))
			// Normalize each lag over just the overlapping samples.
			for j := range i {
				for k := range cross {
					cross[k] = spectra[i][k] * cmplx.Conj(spectra[j][k])
				}
				fft.Sequence(dot, cross)
				for lag := -2400; lag <= 2400; lag++ {
					a, b := max(0, lag), max(0, -lag)
					ei, ej := energy[i], energy[j]
					peak = max(peak, math.Abs(dot[(lag+n)%n])/n/math.Sqrt((ei[len(x)-b]-ei[a])*(ej[len(x)-a]-ej[b])))
				}
			}
		}
		ranges = append(ranges, levels[6]-levels[0])
	}
	sum := fmt.Sprintf("%x", digest.Sum(nil))
	check(len(hashes) == 42 && peak < .99999 && sum == "0175049e29f21dd5f3d18bade40b1572521c9048ccdf302cf1ec021c5f9625e4", sum)
	fmt.Printf("Source digest %s\n42 unique takes, level range %.2f–%.2f dB, max correlation %.6f\n", sum, slices.Min(ranges), slices.Max(ranges), peak)
}

var denseFields = strings.Fields("midi held solver layers spectrum attack sustain decay_db bright_db wires cents strength stiffness position base weight lag")
var notes = strings.Fields("57 60 64 69 72 76")

func denseTable(rs rows) map[string]row {
	check(len(rs) == 48 && slices.Equal(rs[0].Keys(), denseFields), "dense columns")
	table := rs.index(denseFields[:4]...)
	for _, k := range notes {
		for _, v := range []string{"40", "80"} {
			for _, s := range []string{"modal", "dwg"} {
				for _, a := range []string{"3", "6"} {
					id := strings.Join([]string{k, v, s, a}, "/")
					r := table[id]
					check(r != nil, id)
					held := v
					if a == "3" {
						held = "40"
					}
					ref := table[k+"/"+held+"/modal/"+a]
					check(ref != nil, id)
					for i, f := range denseFields[4:] {
						x := r.Float(f)
						check(!math.IsNaN(x) && !math.IsInf(x, 0) && ((i < 5 && x >= 0) || (i >= 5 && r.Text(f) == ref.Text(f))), id)
					}
				}
			}
		}
	}
	return table
}
func denseLog(file string) map[string]row {
	f := kit.Must(os.Open(file))
	defer f.Close()
	c := csv.NewReader(f)
	c.FieldsPerRecord = -1
	boards := map[string]string{}
	var data rows
	for _, cells := range kit.Must(c.ReadAll()) {
		switch cells[0] {
		case "board":
			check(len(cells) == 5 && cells[3] == "5184", cells)
			id := cells[1] + "/" + cells[2]
			_, seen := boards[id]
			check(!seen, cells)
			boards[id] = cells[4]
		case "held":
			check(len(cells) == len(denseFields)+1, cells)
			r := kit.NewObject()
			for i, k := range denseFields {
				r.Set(k, cells[i+1])
			}
			data = append(data, r)
		}
	}
	for _, k := range strings.Fields("40/3 40/6 80/3 80/6") {
		_, ok := boards[k]
		check(ok, k)
	}
	check(len(boards) == 4 && boards["40/3"] == boards["80/3"], boards)
	return denseTable(data)
}
func dense(args []string) {
	fs := flag.NewFlagSet("dense", flag.ContinueOnError)
	disk := fs.String("disk2", "", "Disk2 source directory")
	log := fs.String("log", "", "go test -v output")
	kit.Check(fs.Parse(args))
	kit.Args(fs.Args(), 0, 0, "prediction dense [--disk2 dir] [--log file]")
	if *disk != "" {
		auditDisk(*disk)
	}
	rs := read(root("dense"), "scores")
	table := denseTable(rs)
	// Match the reference reduction order at decimal rounding boundaries.
	rs = nil
	for _, k := range notes {
		for _, v := range []string{"40", "80"} {
			for _, s := range []string{"modal", "dwg"} {
				for _, a := range []string{"3", "6"} {
					rs = append(rs, table[k+"/"+v+"/"+s+"/"+a])
				}
			}
		}
	}
	if *log != "" {
		fresh := denseLog(*log)
		for k, r := range table {
			for _, field := range denseFields[4:] {
				x := r.Float(field)
				check(closeTo(fresh[k].Float(field), x, 2e-6+1e-8*math.Abs(x)), k)
			}
		}
	}
	fmt.Println("Window            spectrum attack sustain decay_dB brightness_dB")
	for _, label := range append(strings.Fields("All 40 80 Modal DWG"), notes...) {
		group := rs
		switch label {
		case "All":
		case "40", "80":
			group = rs.where("held", label)
		case "Modal", "DWG":
			group = rs.where("solver", strings.ToLower(label))
		default:
			group = rs.where("midi", label)
		}
		for i, a := range []string{"3", "6"} {
			arm := group.where("layers", a)
			fmt.Printf("%-6s %-5s", label, []string{"three", "six"}[i])
			for _, f := range denseFields[4:9] {
				fmt.Printf(" %.5f", arm.mean(f))
			}
			fmt.Println()
		}
	}
	wins := 0
	for _, k := range notes {
		for _, v := range []string{"40", "80"} {
			g := rs.where("midi", k).where("held", v)
			if g.where("layers", "6").mean("spectrum") < g.where("layers", "3").mean("spectrum") {
				wins++
			}
		}
	}
	fmt.Println("Improved recordings", wins)
	for _, k := range append([]string{"None"}, notes...) {
		var g rows
		for _, r := range rs {
			if r.Text("midi") != k {
				g = append(g, r)
			}
		}
		fmt.Printf("Omit %s %+.2f%%\n", k, 100*(g.where("layers", "6").mean("spectrum")/g.where("layers", "3").mean("spectrum")-1))
	}
}
