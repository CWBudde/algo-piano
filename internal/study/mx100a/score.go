package mx100a

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// event is a line of the listening score: a pedal move for key -1, otherwise a
// strike or, with velocity 0, a release.
type event struct{ frame, key, velocity int }

func prelude() []event {
	var out []event
	for _, line := range strings.Split(string(kit.Must(os.ReadFile(kit.Root("scripts/kawai-dwg/listen/prelude.txt")))), "\n") {
		line, _, _ = strings.Cut(line, "#")
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		kit.Assert(len(f) == 3, "unexpected score line %q", line)
		n := kit.Map(f, func(s string) int { return int(kit.Number(s)) })
		out = append(out, event{n[0], n[1], n[2]})
	}
	return out
}

// held is a strike with the frame at which its string is damped or restruck.
type held struct{ start, key, velocity, end int }

func (h held) seconds() float64 { return float64(h.end-h.start) / kit.SampleRate }

// heldNotes follows keys and pedal. A strike ends with the release without
// sustain, the pedal lift after the release or the next attack on its pitch.
func heldNotes() []held {
	var out []held
	active := map[int]int{}
	down := map[int]bool{}
	sustain := false
	for _, e := range prelude() {
		switch {
		case e.key < 0:
			sustain = e.velocity >= 64
		case e.velocity > 0:
			if i, ok := active[e.key]; ok {
				out[i].end = e.frame
			}
			active[e.key] = len(out)
			out = append(out, held{start: e.frame, key: e.key, velocity: e.velocity})
			down[e.key] = true
		default:
			delete(down, e.key)
		}
		if sustain {
			continue
		}
		for k, i := range active {
			if !down[k] {
				out[i].end = e.frame
				delete(active, k)
			}
		}
	}
	kit.Assert(len(out) == 302 && len(active) == 0, "unexpected score: %d strikes, %d open", len(out), len(active))
	return out
}

// heldLosses measures the loss from 0-100 to 300-400 ms of each strike, one
// isolated note at a time, without note-off, pedal, room or encoding.
func heldLosses(exe string, b bank, score []held) []float64 {
	var jobs []kit.Job
	index := map[int][]int{}
	for i, s := range score {
		index[s.key] = append(index[s.key], i)
	}
	for k := low; k <= high; k++ {
		if len(index[k]) > 0 {
			jobs = append(jobs, kit.Job{Key: b[k], Model: "modal", Note: k, Samples: 19200, Rate: kit.SampleRate,
				Vel: kit.Map(index[k], func(i int) int { return score[i].velocity })})
		}
	}
	out := make([]float64, len(score))
	for j, strikes := range kit.Render(exe, jobs) {
		for n, x := range strikes {
			a, z := kit.RMS(x[:4800]), kit.RMS(x[14400:])
			kit.Assert(a > 0 && z > 0, "silent strike of key %d", jobs[j].Note)
			out[index[jobs[j].Note][n]] = kit.DB20(a / z)
		}
	}
	return out
}

func chosen(x []float64, score []held, keep func(held) bool) []float64 {
	var out []float64
	for i, s := range score {
		if keep(s) {
			out = append(out, x[i])
		}
	}
	return out
}

func countAbove(x []float64, limit float64) int {
	n := 0
	for _, v := range x {
		if v >= limit {
			n++
		}
	}
	return n
}

// studyScore measures isolated held notes at the velocities of the listening
// test.
func studyScore(args []string) {
	kit.Args(args, 1, 1, "mx100a score SCRATCH")
	exe := filepath.Join(args[0], "render")
	score := heldNotes()
	measured := func(s held) bool { return measuredKey(s.key) }
	near := func(s held) bool { return s.key >= 56 && s.key <= 77 && !measuredKey(s.key) }
	long := func(f func(held) bool) func(held) bool {
		return func(s held) bool { return s.seconds() >= .4 && f(s) }
	}
	count := func(f func(held) bool) int { return len(chosen(make([]float64, len(score)), score, f)) }
	all := func(held) bool { return true }
	fmt.Println("counts measured, predicted neighbors, all", count(measured), count(near), len(score))
	fmt.Println(">=400ms", count(long(measured)), count(long(near)), count(long(all)))
	fmt.Println("held losses at score velocities, median dB")
	for _, name := range append([]string{target}, libraries...) {
		b := bank(nil)
		if name == target {
			b = load(here("modal.json.gz"))
		} else {
			b = libraryBank(name)
		}
		loss := heldLosses(exe, b, score)
		fmt.Print(name)
		for _, f := range []func(held) bool{measured, near, long(measured), long(near)} {
			fmt.Print(" ", kit.Decimals(kit.Median(chosen(loss, score, f)), 2))
		}
		fmt.Println()
		if name != target && name != upright {
			continue
		}
		fmt.Println("losses 1st chord", kit.Map(loss[:3], func(v float64) float64 { return kit.Decimals(v, 2) }))
		fmt.Print("by pitch")
		for _, k := range observedKeys {
			fmt.Print(" ", k, ":", kit.Decimals(kit.Median(chosen(loss, score, func(s held) bool { return s.key == k })), 1))
		}
		fmt.Println()
		fmt.Println(">=20dB loss over long measured", countAbove(chosen(loss, score, long(measured)), 20))
		fmt.Println(">=20dB loss over long neighbors", countAbove(chosen(loss, score, long(near)), 20))
	}
}

func floorDB(power float64) float64 { return kit.DB10(max(power, 1e-16)) }

// scoreStrikes checks the listening score and prints its coverage.
func scoreStrikes() []event {
	down, ringing := map[int]bool{}, map[int]bool{}
	pedal := false
	most, pedals, last := 0, 0, 0
	score := prelude()
	var notes []event
	for _, e := range score {
		kit.Assert(e.frame >= last, "score runs backwards at frame %d", e.frame)
		last = e.frame
		switch {
		case e.key == -1:
			pedal = e.velocity != 0
			if pedal {
				pedals++
			} else {
				ringing = map[int]bool{}
				for k := range down {
					ringing[k] = true
				}
			}
		case e.velocity > 0:
			kit.Assert(!down[e.key] && e.key >= low && e.key <= high, "key %d struck twice", e.key)
			down[e.key], ringing[e.key] = true, true
			notes = append(notes, e)
		default:
			kit.Assert(down[e.key], "key %d released twice", e.key)
			delete(down, e.key)
			if !pedal {
				delete(ringing, e.key)
			}
		}
		most = max(most, len(ringing))
	}
	kit.Assert(len(down) == 0 && len(ringing) == 0, "score ends with sounding notes")
	pitches := map[int]bool{}
	observed, loud, groups, mixed, pure := 0, 0, 0, 0, 0
	var velocity []float64
	for i := 0; i < len(notes); {
		n, own := 0, 0
		for first := true; i < len(notes) && (first || float64(notes[i].frame-notes[i-1].frame) <= kit.SampleRate*.05); i++ {
			first = false
			n++
			pitches[notes[i].key] = true
			velocity = append(velocity, float64(notes[i].velocity))
			if notes[i].velocity > 80 {
				loud++
			}
			if measuredKey(notes[i].key) {
				own++
			}
		}
		groups++
		observed += own
		if own == n {
			pure++
		} else if own > 0 {
			mixed++
		}
	}
	fmt.Println("events, attacks, observed, pitches, peak held+pedaled, pedal downs",
		len(score), len(notes), observed, len(pitches), most, pedals)
	fmt.Println("groups, mixed, observed only", groups, mixed, pure)
	fmt.Println("velocity quartiles, above 80", percentiles(velocity, 0, 25, 50, 75, 100), loud)
	return notes
}

func percentiles(x []float64, at ...float64) []float64 {
	return kit.Map(at, func(p float64) float64 { return kit.Percentile(x, p) })
}

// reportStrikes compares level, loss, brightness and pitch of measured keys
// with their neighbors.
func reportStrikes(exe string, b bank, notes []event) {
	const first, last = 48, 83
	levels := []int{32, 60, 80, 127}
	requests := map[int]map[int]bool{}
	for k := low; k <= high; k++ {
		requests[k] = map[int]bool{}
		if k >= first && k <= last {
			for _, v := range levels {
				requests[k][v] = true
			}
		}
	}
	for _, n := range notes {
		requests[n.key][n.velocity] = true
	}
	var jobs []kit.Job
	for k := low; k <= high; k++ {
		if len(requests[k]) == 0 {
			continue
		}
		j := kit.Job{Model: "modal", Note: k, Key: b[k], Rate: kit.SampleRate, Samples: kit.SampleRate}
		for v := range 128 {
			if requests[k][v] {
				j.Vel = append(j.Vel, v)
			}
		}
		jobs = append(jobs, j)
	}
	audio := map[[2]int][]float64{}
	for i, strikes := range kit.Render(exe, jobs) {
		for n, x := range strikes {
			audio[[2]int{jobs[i].Note, jobs[i].Vel[n]}] = x
		}
	}
	own, sum := 0.0, 0.0
	var opening []float64
	for i, n := range notes {
		p := kit.Power(audio[[2]int{n.key, n.velocity}][:9600])
		sum += p
		if measuredKey(n.key) {
			own += p
		}
		if i < 9 {
			opening = append(opening, floorDB(p))
		}
	}
	fmt.Println("observed fraction of summed attack energy", own/sum)
	fmt.Println("first nine attacks dBFS", opening)
	const count = last - first + 1
	level, loss, bright, pitch := kit.Matrix(count, 4), kit.Matrix(count, 4), kit.Matrix(count, 4), kit.Matrix(count, 4)
	kit.Parallel(count, 8, func(i int) {
		k := first + i
		for j, v := range levels {
			x := audio[[2]int{k, v}]
			level[i][j] = floorDB(kit.Power(x[:9600]))
			loss[i][j] = level[i][j] - floorDB(kit.Power(x[28800:38400]))
			power := kit.Spectrum(x[:9600], kit.Hann(9600))
			bright[i][j] = floorDB(kit.Sum(power[400:2400]) / kit.Sum(power[:2400]))
			f := kit.PitchHz(k)
			lo, hi := kit.Round(.96*f*8), kit.Round(1.04*f*8)
			spectrum := kit.PaddedSpectrum(x, kit.Hann(kit.SampleRate), 8*kit.SampleRate)
			pitch[i][j] = 1200 * math.Log2(float64(lo+kit.ArgMax(spectrum[lo:hi]))/(8*f))
		}
	})
	seam := func(i int) bool { return measuredKey(first+i+1) != measuredKey(first+i) }
	seams := 0
	for i := range count - 1 {
		seams += int(kit.Number(seam(i)))
	}
	fmt.Println("edge counts", seams, count-1-seams)
	for _, f := range []struct {
		name string
		y    [][]float64
	}{{"level", level}, {"loss", loss}, {"high", bright}, {"pitch", pitch}} {
		jumps := func(at bool) []float64 {
			return kit.Map(kit.Range(0, 4), func(j int) float64 {
				var d []float64
				for i := range count - 1 {
					if seam(i) == at {
						d = append(d, math.Abs(f.y[i+1][j]-f.y[i][j]))
					}
				}
				return kit.Decimals(kit.Median(d), 3)
			})
		}
		fmt.Println(f.name, "median edge jumps at 32/60/80/127, seam vs rest", jumps(true), jumps(false))
		fmt.Println("  signed vs neighbors v60", kit.Map(observedKeys, func(k int) float64 {
			i := k - first
			return kit.Decimals(f.y[i][1]-(f.y[i-1][1]+f.y[i+1][1])/2, 3)
		}))
	}
	var measured, rest []float64
	for i := range count {
		d := level[i][3] - level[i][0]
		if measuredKey(first + i) {
			measured = append(measured, d)
		} else {
			rest = append(rest, d)
		}
	}
	fmt.Println("median 127-32 dB observed, rest", kit.Median(measured), kit.Median(rest))
}

// studyPlayback audits the listened-to bank numerically, see playback.md.
func studyPlayback(args []string) {
	demo := len(args) == 2 && args[1] == "--demo"
	kit.Assert(len(args) == 1 || demo, "usage: studies mx100a playback SCRATCH [--demo]")
	notes := scoreStrikes()
	if demo {
		tmp := kit.Must(os.MkdirTemp("", "mx100a-playback"))
		defer func() { _ = os.RemoveAll(tmp) }()
		playDemo(tmp)
	}
	current, donor := load(here("modal.json.gz")), libraryBank(upright)
	sparse := load("out/pnc-dynamics/Disk2/banks/modal.json.gz")
	roots := readSources(here("sources.json"))[upright].roots
	kit.Assert(len(current) == keyCount && slices.Equal(sparse.keys(), observedKeys), "unexpected keys")
	for k, n := range current {
		ref := donor[k]
		if measuredKey(k) {
			ref = sparse[k]
		}
		kit.Assert(slices.Equal(roots[k], []int{k, k, k}), "key %d is transposed", k)
		a, b := modesOf(n), modesOf(ref)
		kit.Assert(len(a.hz) == poleCount && slices.Equal(a.hz, b.hz), "key %d: frequencies differ", k)
		kit.Assert(!measuredKey(k) || slices.Equal(a.rate, b.rate), "key %d: rates differ", k)
	}
	for i, b := range []bank{current, donor} {
		fmt.Println([]string{"MX", "Meta"}[i])
		reportStrikes(filepath.Join(args[0], "render"), b, notes)
	}
}
