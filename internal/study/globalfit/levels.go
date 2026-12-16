package globalfit

import (
	"fmt"
	"math"
	"path/filepath"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// velocityLaw holds target RMS levels per key and velocity 1..127.
type velocityLaw struct {
	name string
	goal [][]float64
}

// velocityLaws interpolates calibrated attack levels between the layers for
// velocities 32, 80 and 127. The layer for 56 has no influence.
func velocityLaws(x [][][]float64) []velocityLaw {
	anchors := kit.Matrix(len(x), 3)
	for i, k := range x {
		for a, j := range []int{0, 2, 3} {
			anchors[i][a] = kit.DB20(kit.RMS(k[j][:min(9600, len(k[j]))]))
		}
	}
	// The source changes its quiet layer at C7. Do not mix the two groups.
	trends := kit.Transpose(kit.Map(kit.Transpose(anchors), func(y []float64) []float64 { return curve(y, 2, nil, held) }))
	velocities := kit.Map(allVel, func(v int) float64 { return float64(max(v, 32)) })
	var laws []velocityLaw
	for _, l := range []struct {
		name  string
		local float64
	}{{"shared", 0}, {"local", .75}, {"independent", 1}} {
		goal := make([][]float64, len(x))
		loudest := math.Inf(-1)
		for i := range goal {
			db := make([]float64, 3)
			for a, t := range trends[i] {
				db[a] = t + l.local*(anchors[i][a]-t)
			}
			db[1] = min(db[1], db[2]-.5)
			db[0] = min(db[0], db[1]-.5)
			goal[i] = kit.PCHIP([]float64{32, 80, 127}, db, velocities)
			loudest = max(loudest, slices.Max(goal[i]))
		}
		for _, row := range goal {
			for v := range row {
				row[v] = kit.FromDB(row[v]-loudest) * Headroom * min(float64(v+1)/32, 1)
			}
		}
		laws = append(laws, velocityLaw{l.name, goal})
	}
	return laws
}

func lawNamed(laws []velocityLaw, name string) [][]float64 {
	return laws[slices.IndexFunc(laws, func(l velocityLaw) bool { return l.name == name })].goal
}

// corrections returns the gains, starting with an unused velocity 0, that lead
// from measured power to the goal.
func corrections(goal []float64, measured [][]float64) []float64 {
	out := []float64{0}
	for v, g := range goal {
		out = append(out, g/math.Sqrt(measured[v][0]))
	}
	return out
}

// checkSweep compares measured levels with the goal and returns the largest
// deviation and the smallest velocity step in dB, and the peak.
func checkSweep(name string, goal [][]float64, y [][][][]float64) (deviation, step, peak float64) {
	step = math.Inf(1)
	for _, rate := range y {
		for i, rows := range rate {
			last := math.Inf(-1)
			for v, m := range rows {
				db := kit.DB10(m[0])
				deviation = max(deviation, math.Abs(db-kit.DB20(goal[i][v])))
				step, last = min(step, db-last), db
				peak = max(peak, m[1])
			}
		}
	}
	kit.Assert(deviation < .01 && step > 0 && peak < 1, "%s: deviation %g dB, step %g dB, peak %g", name, deviation, step, peak)
	return deviation, step, peak
}

// fitLevels measures the calibrated attack levels, then verifies every note
// and velocity.
func fitLevels(args []string) {
	kit.Args(args, 1, 1, "global levels DIR")
	dir := args[0]
	ref := reference(dir)
	laws := velocityLaws(ref)
	for _, l := range laws {
		diff := make([]float64, held)
		for i := range diff {
			diff[i] = kit.DB20(l.goal[i][55]) - kit.DB20(attackRMS(ref[i][1]))
		}
		middle := kit.Median(diff)
		fmt.Println(l.name, "median dB centered at held median",
			kit.Median(kit.Map(diff, func(v float64) float64 { return math.Abs(v - middle) })))
	}
	goal := lawNamed(laws, "local")
	for _, m := range models {
		notes := Bank(m, "meta-upright")
		if m == "dwg" {
			notes = kit.Map(notes, refreshed)
		}
		before := sweep(dir, m, notes)
		kit.SaveNPY(filepath.Join(dir, m+"-before.npy"), flatSweep(before))
		for i, n := range notes {
			notes[i] = n.With("StudyGain", [][]float64{corrections(goal[i], before[0][i]), corrections(goal[i], before[1][i])})
		}
		after := sweep(dir, m, notes)
		kit.SaveNPY(filepath.Join(dir, m+"-after.npy"), flatSweep(after))
		deviation, step, peak := checkSweep(m, goal, after)
		fmt.Println(m, "max dB error / min dB step / peak", deviation, step, peak)
		kit.WriteJSON(filepath.Join(dir, m+"-study.json.gz"), PackNotes(notes))
	}
}

var metrics = []string{"Score", "Spectrum", "Attack", "Late"}

// layerMeans averages the fit measures over the velocity layers.
func layerMeans(layers []any) []float64 {
	return kit.Map(metrics, func(k string) float64 {
		return kit.Mean(kit.Map(layers, func(v any) float64 { return v.(*kit.Object).Float(k) }))
	})
}

// adopt packs and replays the approved 24-order bass and Meta dynamics fits.
func adopt(args []string) {
	kit.Args(args, 2, 2, "global adopt DIR RECORDINGS_DIR")
	dir := args[0]
	kit.MakeDir(dir, "banks")
	meta := lawNamed(velocityLaws(reference(args[1])), "local")
	header := []string{"sound", "midi"}
	for _, order := range []string{"12", "24"} {
		for _, m := range []string{"score", "spectrum", "attack", "late_db"} {
			header = append(header, m+order)
		}
	}
	var table [][]any
	for _, sound := range []string{"meta-upright", "kawai-grand", "steinway", "salamander", "yamaha-c3"} {
		table = append(table, adoptBank(dir, sound, "dwg", meta)...)
	}
	adoptBank(dir, "meta-upright", "modal", meta)
	kit.WriteTable(filepath.Join(dir, "bass.csv"), header, table)
}

func adoptBank(dir, sound, model string, meta [][]float64) (table [][]any) {
	const bass = 27 // A0 to B2
	notes := Bank(model, sound)
	count, goal := bass, meta
	if sound == "meta-upright" {
		count = KeyCount
	} else {
		fixed := kit.Map(allVel, func(v int) float64 {
			return kit.Interp(float64(v), []float64{0, 32, 80, 127}, []float64{0, .26, .55, 1}) * Headroom
		})
		goal = slices.Repeat([][]float64{fixed}, bass)
	}
	if model == "dwg" {
		for i := range bass {
			n := Low + i
			kit.Assert(!notes[i].Has("ExtraHz") || len(notes[i].List("ExtraHz")) == 0, "use the original 12-order input")
			log := kit.ReadObject(noteFile(dir, sound, n))
			trial := log.Object("trial")
			a, b := layerMeans(log.List("original")), layerMeans(trial.List("Measures"))
			kit.Assert(b[0] < a[0] && b[1] < a[1], "%s %d got worse: %v %v", sound, n, a, b)
			row := []any{sound, n}
			for _, v := range append(a, b...) {
				row = append(row, v)
			}
			table = append(table, row)
			fit := trial.Object("Note")
			notes[i] = notes[i].With("ExtraHz", fit.Get("ExtraHz"), "ExtraForce", fit.Get("ExtraForce"))
			kit.Assert(len(fit.List("ExtraHz")) == 12, "%s %d: expected 12 further orders", sound, n)
		}
		if sound == "meta-upright" {
			notes = kit.Map(notes, refreshed)
		}
	}
	for i := range count {
		notes[i] = notes[i].Clone()
		notes[i].Delete("Adjust")
		notes[i].Delete("Adjust44")
	}
	before := sweep(filepath.Join(dir, "rendering"), model, notes[:count])
	for i := range count {
		notes[i].Set("Adjust", corrections(goal[i], before[0][i]))
		notes[i].Set("Adjust44", corrections(goal[i], before[1][i]))
	}
	name := filepath.Base(BankPath(model, sound))
	path := filepath.Join(dir, "banks", name)
	kit.WriteJSON(path, PackNotes(notes))
	after := sweep(filepath.Join(dir, "rendering"), model, notesOf(kit.ReadObject(path))[:count])
	deviation, step, peak := checkSweep(sound, goal, after)
	fmt.Println(sound, model, "min step, max deviation, peak", step, deviation, peak)
	kit.SaveNPY(filepath.Join(dir, name[:len(name)-len(".json.gz")]+"-sweep.npy"), flatSweep(after))
	return table
}
