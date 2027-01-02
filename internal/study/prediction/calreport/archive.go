// Package calreport verifies and exports the calibration study archives.
package calreport

import (
	"bytes"
	"crypto/sha256"
	"encoding/csv"
	"fmt"
	"maps"
	"math"
	"math/big"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Steps exposes the calibration commands to cmd/studies.
var Steps = map[string]func([]string){
	"c6-contrast-report":      archive(contrast, ""),
	"c6-dual-report":          archive(dual, ""),
	"c6-excitation-report":    archive(excitationStudy, ""),
	"c6-forecast-report":      archive(forecast, ""),
	"c6-inverse-report":       archive(inverse, ""),
	"c6-joint-report":         archive(joint, ""),
	"c6-law-report":           archive(hammerLaw, ""),
	"c6-omit-report":          archive(omit, ""),
	"c6-partial-report":       archive(partial, ""),
	"c6-refit-report":         archive(refit, ""),
	"c6-response-report":      archive(response, ""),
	"combined-report":         archive(combined, "Verified coupled calibration"),
	"felt-evidence":           feltEvidence,
	"felt-report":             archive(felt, "Verified felt study"),
	"field-report":            fieldReport,
	"launch-evidence":         launchEvidence,
	"launch-report":           launchReport,
	"matched-report":          matchedReport,
	"mobility-diagnostics":    diagnostics,
	"mobility-pairs":          mobilityPairs,
	"mobility-report":         mobilityReport,
	"spacing-report":          archive(func(src string) files { return unison(src, true) }, ""),
	"unison-report":           archive(func(src string) files { return unison(src, false) }, ""),
	"wire-heights-report":     archive(heights, ""),
	"field-refit-report":      archive(board, ""),
	"treble-limits-report":    archive(limits, ""),
	"treble-tones-report":     archive(tones, ""),
	"middle-field-report":     archive(middle, ""),
	"middle-law-report":       archive(middleLaw, ""),
	"hammer-pull-report":      archive(pull, ""),
	"string-search-report":    archive(stringSearch, ""),
	"middle-direction-report": archive(middleDirection, ""),
	"top-field-report":        archive(topField, ""),
	"background-report":       archive(background, ""),
	"shared-knock-report":     archive(sharedKnock, ""),
	"wide-knock-report":       archive(wideKnock, ""),
	"knock-refit-report":      archive(knockRefit, ""),
	"three-dynamics-report":   archive(threeDynamics, ""),
	"own-strings-report":      archive(ownStrings, ""),
	"loud-pitch-report":       archive(loudPitch, ""),
	"uneven-report":           archive(uneven, ""),
	"neighbour-keys-report":   archive(neighbourKeys, ""),
	"outer-keys-report":       archive(outerKeys, ""),
	"fresh-keys-report":       archive(freshKeys, ""),
	"shared-board-report":     archive(sharedBoard, ""),
	"smooth-plate-report":     archive(smoothPlate, ""),
	"bare-plate-report":       archive(barePlate, ""),
	"own-board-report":        archive(ownBoard, ""),
	"recorded-limits-report":  archive(recordedLimits, ""),
	"every-board-report":      archive(everyBoard, ""),
	"faster-fade-report":      archive(fasterFade, ""),
}

var keys = []int{25, 28, 31, 33, 39, 40, 43, 46, 50, 53, 57, 60, 62, 64, 67, 70, 73, 76, 81, 84, 88, 93, 98, 101}
var dynamics = []int{32, 80, 127}

type pair struct{ k, h int }
type strike struct{ k, h, v int }

var pairs []pair

func init() {
	for _, k := range keys {
		for _, h := range dynamics {
			pairs = append(pairs, pair{k, h})
		}
	}
}

func root(name string) string {
	for _, base := range []string{"internal/study/prediction", ".", ".."} {
		p := filepath.Join(base, name)
		if exists(p) {
			return p
		}
	}
	kit.Check(fmt.Errorf("cannot find %s", name))
	return ""
}

func exists(p string) bool { _, err := os.Stat(p); return err == nil }

func flag(b bool) int {
	if b {
		return 1
	}
	return 0
}

func fields(s string) []string { return strings.Fields(s) }

func str(v any) string {
	if f, ok := v.(float64); ok {
		format := byte('f')
		if math.Abs(f) >= 1e16 || (f != 0 && math.Abs(f) < 1e-4) {
			format = 'e'
		}
		s := strconv.FormatFloat(f, format, -1, 64)
		if format == 'f' && !strings.Contains(s, ".") {
			s += ".0"
		}
		return s
	}
	return fmt.Sprint(v)
}

func abs(x float64) float64 { return math.Abs(x) }

func square(x float64) float64 { return x * x }

func equal(a, b float64) bool { return abs(a-b) <= 1e-10*max(1, abs(a), abs(b)) }

type samples []float64

// Round the sum only once, matching the archived fmean values.
func (s samples) mean() float64 { return s.sum() / float64(len(s)) }

func (s samples) sum() float64 {
	kit.Assert(len(s) > 0, "empty mean")
	var sum, tmp big.Float
	sum.SetPrec(2200)
	for _, x := range s {
		sum.Add(&sum, tmp.SetFloat64(x))
	}
	f, _ := sum.Float64()
	return f
}

func (s samples) rms() float64 {
	v := make(samples, len(s))
	for i, x := range s {
		v[i] = square(x)
	}
	return math.Sqrt(v.mean())
}

func (s samples) median() float64 {
	v := slices.Clone(s)
	slices.Sort(v)
	return (v[(len(v)-1)/2] + v[len(v)/2]) / 2
}

func (s samples) min() float64 { return slices.Min(s) }

func (s samples) max() float64 { return slices.Max(s) }

func (s samples) over(x float64) int {
	n := 0
	for _, y := range s {
		n += flag(y > x)
	}
	return n
}

func (s samples) steps() samples {
	var v samples
	for i := 1; i < len(s); i++ {
		v = append(v, abs(s[i]-s[i-1]))
	}
	return v
}

type row map[string]string

func (r row) i(k string) int { return kit.Must(strconv.Atoi(r[k])) }

func (r row) f(k string) float64 {
	x := kit.Must(strconv.ParseFloat(r[k], 64))
	kit.Assert(!math.IsNaN(x) && !math.IsInf(x, 0), "nonfinite %s", k)
	return x
}

func (r row) pair() pair { return pair{r.i("Key"), r.i("Held")} }

func (r row) values(names string) samples {
	var s samples
	for _, k := range fields(names) {
		s = append(s, r.f(k))
	}
	return s
}

func (r row) compare(other row, names string, tol float64) {
	for _, k := range fields(names) {
		kit.Assert(abs(r.f(k)-other.f(k)) < tol, "changed %s", k)
	}
}

type rows []row

func (rs rows) col(k string) samples {
	v := make(samples, len(rs))
	for i, r := range rs {
		v[i] = r.f(k)
	}
	return v
}

func decode(raw []byte, header string) rows {
	data := kit.Must(csv.NewReader(bytes.NewReader(raw)).ReadAll())
	kit.Assert(len(data) > 0 && slices.Equal(data[0], fields(header)), "expected %s", header)
	out := make(rows, 0, len(data)-1)
	for _, v := range data[1:] {
		r := row{}
		for j, k := range data[0] {
			r[k] = v[j]
		}
		out = append(out, r)
	}
	return out
}

func read(src, name, header string) rows { return decode(load(src, name), header) }

func load(src, name string) []byte { return kit.Must(os.ReadFile(filepath.Join(src, name+".csv"))) }

type table [][]string

func newTable(header string) table { return table{fields(header)} }

func (t *table) add(args ...any) {
	v := []string{}
	for _, a := range args {
		switch x := a.(type) {
		case samples:
			for _, y := range x {
				v = append(v, str(y))
			}
		case []string:
			v = append(v, x...)
		default:
			v = append(v, str(a))
		}
	}
	kit.Assert(len(v) == len((*t)[0]), "column count %v", v)
	*t = append(*t, v)
}

func (t table) bytes() []byte {
	var b bytes.Buffer
	w := csv.NewWriter(&b)
	kit.Check(w.WriteAll(t))
	return b.Bytes()
}

type files map[string][]byte

func raw(src, names string) files {
	f := files{}
	for _, n := range fields(names) {
		f[n] = load(src, n)
	}
	return f
}

func (f files) manifest() []byte {
	var b bytes.Buffer
	for _, n := range slices.Sorted(maps.Keys(f)) {
		fmt.Fprintf(&b, "%x  %s.csv\n", sha256.Sum256(f[n]), n)
	}
	return b.Bytes()
}

func (f files) write(dest string) {
	kit.Check(os.Mkdir(dest, 0755))
	f.save(dest)
}

func (f files) save(dest string) {
	for n, v := range f {
		kit.Check(os.WriteFile(filepath.Join(dest, n+".csv"), v, 0644))
	}
	kit.Check(os.WriteFile(filepath.Join(dest, "SHA256SUMS"), f.manifest(), 0644))
}

func (f files) verify(dest string) {
	kit.Assert(len(kit.Must(os.ReadDir(dest))) == len(f)+1, "unexpected archive contents")
	for n, v := range f {
		actual := load(dest, n)
		kit.Assert(bytes.Equal(actual, v), "changed %s.csv", n)
	}
	kit.Assert(bytes.Equal(f.manifest(), kit.Must(os.ReadFile(filepath.Join(dest, "SHA256SUMS")))), "checksum mismatch")
}

func archive(build func(string) files, message string) func([]string) {
	return func(args []string) {
		src := ""
		if len(args) == 3 {
			if args[0] == "--export-from" {
				args = []string{args[2], args[0], args[1]}
			}
			kit.Assert(args[1] == "--export-from", "expected --export-from")
			src = args[2]
			args = args[:1]
		}
		kit.Assert(len(args) == 1, "expected archive [--export-from directory]")
		dest := args[0]
		if src != "" {
			build(src).write(dest)
		}
		build(dest).verify(dest)
		if message == "" {
			fmt.Println("Verified", dest)
		} else {
			fmt.Println(message)
		}
	}
}
