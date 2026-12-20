package reports

import (
	"archive/zip"
	"encoding/binary"
	"encoding/csv"
	"fmt"
	"github.com/cwbudde/algo-piano/internal/study/kit"
	"gonum.org/v1/gonum/dsp/fourier"
	"io"
	"math"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Niko Plath, CC BY 4.0, doi:10.5281/zenodo.3271370.
const zipSize int64 = 4611115433
const centralDir int64 = 4610921091

var trebleKeys = []int{81, 84, 88, 93, 98, 101}

func stem(stage, midi, take int) string {
	sep := "_"
	if stage == 7 {
		sep = "__"
	}
	return fmt.Sprintf("D1_PROD0%d_%d%s0000_M000%d", stage, midi-20, sep, take)
}
func fetchRange(file *os.File, start, end int64) {
	req := kit.Must(http.NewRequest("GET", "https://zenodo.org/api/records/3271370/files/Data.zip/content", nil))
	req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", start, end-1))
	client := http.Client{Timeout: 120 * time.Second}
	resp := kit.Must(client.Do(req))
	defer resp.Body.Close()
	check(resp.StatusCode == 206 && resp.Header.Get("Content-Range") == fmt.Sprintf("bytes %d-%d/%d", start, end-1, zipSize), resp.Status)
	data := kit.Must(io.ReadAll(io.LimitReader(resp.Body, end-start+1)))
	check(int64(len(data)) == end-start, start)
	kit.Must(file.WriteAt(data, start))
}

// The local headers aren't available until the sparse ranges are fetched.
// In this ZIP64 directory the only extended size field is the header offset.
func offsets(dir []byte) map[string]int64 {
	out := map[string]int64{}
	le := binary.LittleEndian
	for len(dir) >= 46 && le.Uint32(dir) == 0x02014b50 {
		n, m, c := int(le.Uint16(dir[28:])), int(le.Uint16(dir[30:])), int(le.Uint16(dir[32:]))
		check(46+n+m+c <= len(dir), "central entry")
		name := string(dir[46 : 46+n])
		off := int64(le.Uint32(dir[42:]))
		if off == math.MaxUint32 {
			extra := dir[46+n : 46+n+m]
			check(m >= 12 && le.Uint16(extra) == 1 && le.Uint16(extra[2:]) == 8, name)
			off = int64(le.Uint64(extra[4:]))
		}
		out[name] = off
		dir = dir[46+n+m+c:]
	}
	return out
}
func fetchPlath(path string) {
	f := kit.Must(os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600))
	defer f.Close()
	fetchRange(f, centralDir, zipSize)
	dir := make([]byte, zipSize-centralDir)
	kit.Must(f.ReadAt(dir, centralDir))
	pos := offsets(dir)
	archive := kit.Must(zip.NewReader(f, zipSize))
	files := map[string]*zip.File{}
	for _, z := range archive.File {
		files[z.Name] = z
	}
	for _, stage := range []int{7, 8} {
		for _, k := range trebleKeys {
			start := pos[stem(stage, k, 0)+".csv"]
			end := start
			for take := range 5 {
				for _, ext := range []string{".csv", ".txt"} {
					name := stem(stage, k, take) + ext
					item := files[name]
					check(item != nil && pos[name] == end && item.Flags == 0 && item.CompressedSize64 <= 27000000, name)
					end += 30 + int64(len(name)) + int64(item.CompressedSize64)
				}
			}
			check(start >= 0 && end <= centralDir && end-start <= 27000000, "range")
			fetchRange(f, start, end)
		}
	}
}
func writeNew(path string, rs rows) {
	f := kit.Must(os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644))
	defer f.Close()
	w := csv.NewWriter(f)
	cols := rs[0].Keys()
	kit.Check(w.Write(cols))
	for _, r := range rs {
		kit.Check(w.Write(kit.Map(cols, r.Text)))
	}
	w.Flush()
	kit.Check(w.Error())
}
func plath(args []string) {
	fetch := slices.Contains(args, "--fetch")
	args = slices.DeleteFunc(args, func(s string) bool { return s == "--fetch" })
	kit.Args(args, 2, 2, "prediction plath-treble [--fetch] archive output")
	if fetch {
		fetchPlath(args[0])
	}
	z := kit.Must(zip.OpenReader(args[0]))
	defer z.Close()
	var results rows
	for _, stage := range []int{7, 8} {
		for _, k := range trebleKeys {
			var takes [5][3][5]row
			for i := range takes {
				f := kit.Must(z.Open(stem(stage, k, i) + ".csv"))
				takes[i] = measurePlath(f, k)
				kit.Check(f.Close())
			}
			for b, band := range []string{"wide", "low", "h1"} {
				for c, ch := range strings.Fields("acceleration velocity left right ears") {
					r := kit.NewObject("stage", stage, "midi", k, "band", band, "channel", ch, "takes", 5)
					var values rows
					for _, t := range takes {
						x := t[b][c]
						for _, field := range strings.Fields("peak10_pct late_attack_db late_after_onset_db") {
							x.Set(field+"_vs_velocity", x.Float(field)-t[b][1].Float(field))
						}
						values = append(values, x)
					}
					for _, field := range values[0].Keys() {
						v := values.values(field)
						check(kit.Finite(v), field)
						r.Set(field, fmt.Sprintf("%.3f", kit.Median(v)))
					}
					for _, field := range strings.Fields("peak10_pct_vs_velocity late_attack_db_vs_velocity late_pre_db late_tail_db") {
						v := values.values(field)
						r.Set(field+"_min", fmt.Sprintf("%.3f", slices.Min(v)))
						r.Set(field+"_max", fmt.Sprintf("%.3f", slices.Max(v)))
					}
					results = append(results, r)
				}
			}
		}
	}
	writeNew(args[1], results)
}
func taper(x float64) float64 { return .5 - .5*math.Cos(math.Pi*kit.Clip(x, 0, 1)) }
func measurePlath(f io.Reader, key int) (out [3][5]row) {
	const n = 200000
	reader := csv.NewReader(f)
	reader.Comma = ';'
	reader.FieldsPerRecord = -1
	reader.ReuseRecord = true
	kit.Must(reader.Read())
	var last, trigger, force float64
	zero := 0
	var raw [3][]float64
	for i := 0; ; i++ {
		cells, err := reader.Read()
		if err == io.EOF {
			break
		}
		kit.Check(err)
		check(len(cells) == 5, i)
		var v [5]float64
		for j, s := range cells {
			v[j] = kit.Must(strconv.ParseFloat(strings.TrimSpace(s), 64))
		}
		check(kit.Finite(v[:]) && (i == 0 || closeTo(v[0]-last, 1./50000, 1e-9)), i)
		last = v[0]
		if math.Abs(v[1]) > force {
			zero, trigger, force = i, v[0], math.Abs(v[1])
		}
		for j := range raw {
			raw[j] = append(raw[j], v[j+2])
		}
	}
	check(math.Abs(trigger) <= .01 && zero >= 5000 && zero+195000 <= len(raw[0]), "trigger")
	fft := fourier.NewFFT(n)
	var spec [4][]complex128
	for i, ch := range raw {
		x := ch[zero-5000 : zero+195000]
		m := kit.Mean(x)
		for j := range x {
			x[j] = (x[j] - m) * taper(float64(min(j, n-1-j))/1000)
		}
		spec[[]int{0, 2, 3}[i]] = fft.Coefficients(nil, x)
	}
	spec[1] = make([]complex128, n/2+1)
	for i := 1; i < len(spec[1]); i++ {
		spec[1][i] = spec[0][i] / complex(0, 2*math.Pi*float64(i)/4)
	}
	h1 := 442 * math.Exp2(float64(key-69)/12)
	var wide [5]float64
	for b := range out {
		power := kit.Matrix(5, n)
		for c, s := range spec {
			filtered := make([]complex128, len(s))
			for i, z := range s {
				hz := float64(i) / 4
				hp := taper((hz - 60) / 40)
				gain := [3]float64{hp * taper((12500-hz)/1000), hp * taper((min(1200, .85*h1)+40-hz)/80), taper((.08 - math.Abs(hz/h1-1)) / .02)}[b]
				filtered[i] = z * complex(gain, 0)
			}
			fft.Sequence(power[c], filtered)
			for i, v := range power[c] {
				power[c][i] = (v / n) * (v / n)
				if c >= 2 {
					power[4][i] += power[c][i] / 2
				}
			}
		}
		for c, y := range power {
			mean := func(a, b int) float64 { return kit.Mean(y[(100+a)*50 : (100+b)*50]) }
			attack, late, pre := mean(-10, 190), mean(500, 1000), mean(-80, -30)
			if b == 0 {
				wide[c] = attack
			}
			cumulative := kit.Cumulative(y[4500:14500])
			peak, start, half := 0., 0, -1
			for i, v := range cumulative {
				if half < 0 && v >= cumulative[10000]/2 {
					half = i
				}
				if i >= 500 && v-cumulative[i-500] > peak {
					peak, start = v-cumulative[i-500], i-500
				}
			}
			out[b][c] = kit.NewObject("peak10_pct", 100*peak/cumulative[10000], "peak10_start_ms", float64(start)/50-10, "half_ms", float64(half)/50-10, "attack_pre_db", kit.DB10(attack/pre), "middle_attack_db", kit.DB10(mean(200, 500)/attack), "late_attack_db", kit.DB10(late/attack), "late_after_onset_db", kit.DB10(late/mean(100, 200)), "late_pre_db", kit.DB10(late/pre), "late_tail_db", kit.DB10(late/mean(2500, 3500)), "force_N", force, "attack_wide_db", kit.DB10(attack/wide[c]))
		}
	}
	return
}
