// Package summary audits and aggregates the Steinway prediction studies.
package summary

import (
	"fmt"
	"math"
	"math/big"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Steps exposes the prediction report commands to cmd/studies.
var Steps = map[string]func([]string){
	"g6":                    g6,
	"bass-audit":            bassAudit,
	"treble-summary":        trebleSummary,
	"bb4-summary":           bb4Summary,
	"g6-joint-summary":      func(a []string) { foldSummary(a, false) },
	"g6-radiation-summary":  func(a []string) { foldSummary(a, true) },
	"g6-profile-summary":    profileSummary,
	"g6-wires-summary":      wiresSummary,
	"shared-poles-summary":  sharedPoles,
	"beat-profile-summary":  beatSummary,
	"mic-fir-summary":       func(a []string) { micSummary(a, false) },
	"mic-radiation-summary": func(a []string) { micSummary(a, true) },
	"feedback-summary":      feedbackSummary,
	"restrike-summary":      restrikeSummary,
	"energy-summary":        energySummary,
	"contact-experiments":   contactExperiments,
	"contact-validation":    contactValidation,
	"contact-geometry":      func(a []string) { contactStudy(a, false) },
	"contact-mechanisms":    func(a []string) { contactStudy(a, true) },
}

var (
	vel    = []int{32, 80, 127}
	models = []string{"modal", "dwg"}
	keys   = []int{33, 39, 40, 60, 70, 88}
	top    = []int{85, 87, 88, 89, 90, 91, 92}
	fresh  = []int{28, 43, 57, 67, 81, 98}
	panel  = slices.Sorted(slices.Values(slices.Concat(keys, fresh)))
)

type take struct{ k, v int }

func (t take) String() string { return fmt.Sprintf("(%d, %d)", t.k, t.v) }

type prediction struct {
	take
	model string
}

func (p prediction) String() string { return fmt.Sprintf("(%d, %d, '%s')", p.k, p.v, p.model) }

func takes(kk, vv []int) (out []take) {
	for _, k := range kk {
		for _, v := range vv {
			out = append(out, take{k, v})
		}
	}
	return
}

func selectRows[T any](rows []T, keep func(T) bool) (out []T) {
	for _, r := range rows {
		if keep(r) {
			out = append(out, r)
		}
	}
	return
}

func count[T any](rows []T, keep func(T) bool) (n int) {
	for _, r := range rows {
		if keep(r) {
			n++
		}
	}
	return
}

func archive(name string) string { return kit.Root("internal/study/prediction", name) }

func lines(path string) []string {
	return strings.Split(strings.TrimSpace(string(kit.Must(os.ReadFile(path)))), "\n")
}

func num(x string) float64 {
	v := kit.Must(strconv.ParseFloat(x, 64))
	kit.Assert(!math.IsNaN(v) && !math.IsInf(v, 0), "nonfinite %q", x)
	return v
}

func integer(x string) int { return kit.Must(strconv.Atoi(x)) }

func fixed(v float64, d int) string { return strconv.FormatFloat(v, 'f', d, 64) }

func rounded(v float64, d int) string { return kit.Repr(num(fixed(v, d))) }

func pct(v float64) string { return fmt.Sprintf("%+.3f%%", v) }

func words(s string) []string { return strings.Fields(s) }

func csvLine(fields ...string) { fmt.Println(strings.Join(fields, ",")) }

func addValues(fields []string, x []float64, d int) {
	csvLine(append(fields, kit.Map(x, func(v float64) string { return fixed(v, d) })...)...)
}

func printValues(label any, x []float64, d int) {
	fmt.Print(label)
	for _, v := range x {
		fmt.Print(" ", rounded(v, d))
	}
	fmt.Println()
}

func require(ok bool, ctx ...any) {
	if !ok {
		kit.Assert(false, "invalid study data: %s", fmt.Sprint(ctx...))
	}
}

func has[T comparable](v T, values ...T) bool { return slices.Contains(values, v) }

func insert[K comparable, V any](m map[K]V, k K, v V) {
	_, found := m[k]
	require(!found, "duplicate ", k)
	m[k] = v
}

func lookup[K comparable, V any](m map[K]V, k K) V {
	v, found := m[k]
	require(found, "missing ", k)
	return v
}

// Keep the final rounding of the arithmetic mean independent of row order.
// Some archived CSVs round a tie at the seventh decimal.
func mean(x []float64) float64 {
	require(len(x) > 0, "empty group")
	if len(x) == 2 {
		return (x[0] + x[1]) / 2
	}
	var sum, y big.Float
	sum.SetPrec(160)
	for _, z := range x {
		sum.Add(&sum, y.SetFloat64(z))
	}
	v, _ := sum.Quo(&sum, y.SetInt64(int64(len(x)))).Float64()
	return v
}

type row map[string]float64

func numeric(r *kit.Object, skip ...string) row {
	x := row{}
	for _, k := range r.Keys() {
		if !slices.Contains(skip, k) && r.Text(k) != "" {
			x[k] = num(r.Text(k))
		}
	}
	return x
}

func (r row) get(field string) float64 { return lookup(r, field) }

func equalFields(a, b row, fields string) {
	for _, f := range words(fields) {
		require(a.get(f) == b.get(f), f)
	}
}

func column(rows []row, k string) []float64 {
	return kit.Map(rows, func(r row) float64 { return r.get(k) })
}

func averages(rows []row, fields []string) []float64 {
	return kit.Map(fields, func(k string) float64 { return mean(column(rows, k)) })
}

func record(r *kit.Object) take { return take{r.Int("midi"), r.Int("velocity")} }

func pred(r *kit.Object) prediction {
	m := "solver"
	if r.Has("model") {
		m = "model"
	}
	return prediction{record(r), r.Text(m)}
}

func archived(name string) []*kit.Object { return kit.ReadCSV(archive(name + ".csv")) }

func controls(name string, stages ...string) map[prediction]*kit.Object {
	data := map[prediction]*kit.Object{}
	for _, r := range archived(name) {
		if slices.Contains(stages, r.Text("stage")) {
			insert(data, pred(r), r)
		}
	}
	return data
}
