package summary

import (
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"gonum.org/v1/gonum/floats"
)

const (
	control = "control"
	joint   = "contact-joint"
	stereo  = "contact-stereo"
	both    = "contact-both"
)

type score [5]float64
type contactLog struct {
	scores map[trial]score
	fits   map[stageKey][]float64
	levels map[[2]string][]float64
	boards map[int]string
}

func readLog(path string, kk []int, stages ...string) contactLog {
	data := contactLog{map[trial]score{}, map[stageKey][]float64{}, map[[2]string][]float64{}, map[int]string{}}
	text := lines(path)
	require(text[0] == lines(archive("contact-refit.log.txt"))[0], path)
	for _, line := range text[1:] {
		a := strings.Split(line, ",")
		switch {
		case len(a) == 1:
			v, b, ok := strings.Cut(line, " ")
			require(ok && strings.HasPrefix(b, fmt.Sprint(kk)+" "), line)
			insert(data.boards, integer(v), b)
		case a[0] == "fit":
			require(len(a) == 13, line)
			insert(data.fits, stageKey{take{integer(a[2]), integer(a[3])}, a[1]}, kit.Map(a[4:], num))
		case a[0] == "bb4":
			x := kit.Map(a[3:], num)
			require(len(x) == 22 && slices.Min(x) > 0, line)
			insert(data.levels, [2]string{a[1], a[2]}, x)
		default:
			require(len(a) == 8 && a[0] != "strike" || len(a) == 9 && a[0] == "strike" && num(a[8]) > 0, line)
			x := kit.Map(a[4:8], num)
			require(slices.Min(x) >= 0, line)
			insert(data.scores, trial{prediction{take{integer(a[1]), integer(a[2])}, a[3]}, a[0]}, score{.5 * (x[0] + x[3]), x[0], x[3], x[1], x[2]})
		}
	}
	n := len(stages) * len(kk) * len(vel)
	nf, nb, nl := n, 3, 0
	if stages[0] == "strike" {
		nf = 0
		nb = 0
	} else if stages[0] == "refit" {
		nf = 0
	} else if slices.Contains(kk, 70) {
		nl = len(stages) * 2
	}
	require(len(data.scores) == 2*n && len(data.fits) == nf && len(data.levels) == nl && len(data.boards) == nb, path)
	if nb > 0 {
		for _, v := range vel {
			lookup(data.boards, v)
		}
	}
	for _, s := range stages {
		for _, m := range models {
			if nl > 0 {
				lookup(data.levels, [2]string{s, m})
			}
			for _, t := range takes(kk, vel) {
				lookup(data.scores, trial{prediction{t, m}, s})
				if nf > 0 {
					lookup(data.fits, stageKey{t, s})
				}
			}
		}
	}
	return data
}

func (d contactLog) merge(other contactLog) {
	maps.Copy(d.scores, other.scores)
	maps.Copy(d.fits, other.fits)
	maps.Copy(d.levels, other.levels)
}

func (d contactLog) avg(s string, ts []take, ms []string, i int) float64 {
	var x []float64
	for _, t := range ts {
		for _, m := range ms {
			x = append(x, d.scores[trial{prediction{t, m}, s}][i])
		}
	}
	return mean(x)
}

func (d contactLog) training(ts []take, a, b string) (float64, float64, int) {
	var x, y []float64
	wins := 0
	for _, t := range ts {
		old, next := d.fits[stageKey{t, a}], d.fits[stageKey{t, b}]
		require(old[4] == next[4] && old[6] == next[6] && old[7] == next[7] && next[8] <= old[8], t, a, b)
		x = append(x, old[8])
		y = append(y, next[8])
		if next[8] < old[8] {
			wins++
		}
	}
	return mean(x), mean(y), wins
}

func (d contactLog) bb4(s string) {
	fit := strings.Join(kit.Map(d.fits[stageKey{take{70, 127}, s}], kit.Repr), " ")
	if s == both {
		fmt.Print("combined Bb4 ff ", fit, " H1 dB at 427, 768, 939 ms")
	} else {
		fmt.Println("B-flat 4 ff wires, cents, bridge, loss, lag, shape, stiffness, position, train", fit)
		fmt.Print("fundamental dB at 427, 768 and 939 ms from first frame")
	}
	mag := func(j int) float64 { return d.levels[[2]string{s, "modal"}][j] + d.levels[[2]string{s, "dwg"}][j] }
	for _, j := range []int{9, 17, 21} {
		fmt.Print(" ", rounded(kit.DB20(mag(j)/mag(0)), 3))
	}
	fmt.Println()
}

func extremes[T any](ids []T, x []float64) string {
	lo, hi := 0, 0
	for i, v := range x {
		if v < x[lo] {
			lo = i
		}
		if v >= x[hi] {
			hi = i
		}
	}
	return fmt.Sprintf("(%s, %v) (%s, %v)", kit.Repr(x[lo]), ids[lo], kit.Repr(x[hi]), ids[hi])
}

func negative(v float64) bool { return v < 0 }

func compareScores(frozen, refit string) {
	d := readLog(frozen, keys, "strike")
	stages := words("previous strike")
	if refit != "" {
		d.merge(readLog(refit, keys, "refit"))
		stages = append(stages, "refit")
	}
	for p, r := range controls("hammer-feedback", "native") {
		if slices.Contains(keys, p.k) {
			a, b := r.Float("spectrum"), r.Float("stereo_error")
			d.scores[trial{p, "previous"}] = score{.5 * (a + b), a, b, r.Float("attack"), r.Float("sustain")}
		}
	}
	require(len(d.scores) == len(stages)*36, "score controls")
	for _, m := range append(models, "all") {
		var ids []prediction
		ms := models
		if m != "all" {
			ms = []string{m}
		}
		for _, t := range takes(keys, vel) {
			for _, s := range ms {
				ids = append(ids, prediction{t, s})
			}
		}
		fmt.Println(m, "spectrum, attack, sustain")
		for _, s := range stages {
			label := s
			if s == "strike" {
				label = "frozen"
			}
			printValues(label, kit.Map([]int{0, 3, 4}, func(i int) float64 { return d.avg(s, takes(keys, vel), ms, i) }), 7)
			current := stages[len(stages)-1]
			if s == current {
				continue
			}
			diff := kit.Map(ids, func(p prediction) float64 { return d.scores[trial{p, current}][0] - d.scores[trial{p, s}][0] })
			fmt.Println("spectrum improved vs", label, count(diff, negative), "of", len(ids))
			fmt.Println("largest decrease and increase", extremes(ids, diff))
		}
		if refit != "" {
			fmt.Println("spectrum by velocity, previous / frozen / refit")
			for _, v := range vel {
				printValues(v, kit.Map(stages, func(s string) float64 { return d.avg(s, takes(keys, []int{v}), ms, 0) }), 7)
			}
		}
	}
}

func byAxis(kk []int, show func(string, int, []take)) {
	for _, k := range kk {
		show("key", k, takes([]int{k}, vel))
	}
	for _, v := range vel {
		show("velocity", v, takes(kk, []int{v}))
	}
}

func contactExperiments(args []string) {
	pos, flags := options(args, map[string]int{"--joint": 1, "--stereo": 1, "--energy": 2})
	kit.Args(pos, 0, 0, "contact-experiments [--joint LOG --stereo LOG --energy CSV CSV]")
	path := func(name string) string {
		if x := flags["--"+name]; len(x) > 0 {
			return x[0]
		}
		return archive("contact-" + name + ".log.txt")
	}
	d := readLog(path("joint"), keys, control, joint)
	d.merge(readLog(path("stereo"), keys, stereo))
	ref := readLog(archive("contact-refit.log.txt"), keys, "refit")
	require(maps.Equal(d.boards, ref.boards), "boards")
	for id, x := range ref.scores {
		id.stage = control
		require(d.scores[id] == x, id)
	}
	ts := takes(keys, vel)
	a, b, n := d.training(ts, control, joint)
	stages := []string{control, joint, stereo}
	fmt.Println("stage, solver, combined, mono, power, attack, sustain")
	for _, s := range stages {
		for _, m := range append(models, "both") {
			ms := models
			if m != "both" {
				ms = []string{m}
			}
			printValues(s+" "+m, kit.Map(kit.Range(0, 5), func(i int) float64 { return d.avg(s, ts, ms, i) }), 7)
		}
		d.bb4(s)
	}
	fmt.Println("mean balanced training error, control and joint", a, b)
	fmt.Println("joint strict training wins", n)
	fmt.Println("recording, control, joint, stereo")
	pool := func(s string, t take) float64 { return d.avg(s, []take{t}, models, 0) }
	for _, t := range ts {
		printValues(fmt.Sprint(t.k, t.v), kit.Map(stages, func(s string) float64 { return pool(s, t) }), 6)
	}
	group := func(label any, g []take) {
		base := mean(kit.Map(g, func(t take) float64 { return pool(control, t) }))
		fmt.Println(label, "n", len(g), "baseline", rounded(base, 7))
		for _, s := range stages[1:] {
			x := kit.Map(g, func(t take) float64 { return pool(s, t) - pool(control, t) })
			fmt.Println(s, rounded(base+mean(x), 7), pct(100*mean(x)/base), "wins", count(x, negative), "median delta", rounded(kit.Median(x), 6))
			if label == "all" {
				fmt.Println("extremes", extremes(g, x))
				for _, k := range []int{70, 88} {
					var sum float64
					for i, t := range g {
						if t.k == k {
							sum += x[i]
						}
					}
					part := "undefined"
					if floats.SumCompensated(x) != 0 {
						part = kit.Repr(sum / floats.SumCompensated(x))
					}
					fmt.Println("fraction of net gain from MIDI", k, part)
				}
			}
		}
	}
	group("all", ts)
	group("without loud Bb4", selectRows(ts, func(t take) bool { return t != (take{70, 127}) }))
	group("without Bb4", selectRows(ts, func(t take) bool { return t.k != 70 }))
	group("without Bb4 and E6", selectRows(ts, noBbE))
	byAxis(keys, func(_ string, val int, g []take) { group(val, g) })
	for i, file := range flags["--energy"] {
		fmt.Println(stages[i+1], "energy")
		checkEnergy(file, nil)
	}
}

func noBbE(t take) bool { return !has(t.k, 70, 88) }

func validationPanel(kk []int, j, s, b string) {
	d := readLog(j, kk, control, joint)
	paired := readLog(b, kk, stereo, both)
	single := readLog(s, kk, stereo)
	require(maps.Equal(single.boards, paired.boards), "stereo boards")
	for id, x := range single.scores {
		require(x == paired.scores[id], id)
	}
	for id, x := range single.fits {
		require(slices.Equal(x, paired.fits[id]), id)
	}
	for id, x := range single.levels {
		require(slices.Equal(x, paired.levels[id]), id)
	}
	d.merge(paired)
	ts := takes(kk, vel)
	for _, p := range [][2]string{{control, joint}, {stereo, both}} {
		x, y, n := d.training(ts, p[0], p[1])
		fmt.Println("training", p[0], "to", p[1], rounded(x, 7), rounded(y, 7), "improved", n)
	}
	stages := []string{control, joint, stereo, both}
	fmt.Println("group", strings.Join(stages, " "))
	show := func(label string, g []take, ms []string, i int) {
		printValues(label, kit.Map(stages, func(s string) float64 { return d.avg(s, g, ms, i) }), 7)
	}
	for i, f := range words("overall mono power attack sustain") {
		show(f, ts, models, i)
	}
	for _, m := range models {
		show(m, ts, []string{m}, 0)
	}
	byAxis(kk, func(name string, v int, g []take) { show(fmt.Sprint(name, " ", v), g, models, 0) })
	for _, t := range ts {
		show(fmt.Sprint(t.k, t.v), []take{t}, models, 0)
	}
	for _, p := range [][2]string{{control, joint}, {control, stereo}, {control, both}, {joint, both}, {stereo, both}} {
		a, b := p[0], p[1]
		x := kit.Map(ts, func(t take) float64 { return d.avg(b, []take{t}, models, 0) - d.avg(a, []take{t}, models, 0) })
		change := func(g []take) float64 { return 100 * (d.avg(b, g, models, 0)/d.avg(a, g, models, 0) - 1) }
		leave := kit.Map(kk, func(k int) float64 { return change(selectRows(ts, func(t take) bool { return t.k != k })) })
		wins := count(x, negative)
		ties := count(x, func(v float64) bool { return v == 0 })
		fmt.Println(a, "to", b, pct(change(ts)), "wins/ties/losses", wins, ties, len(x)-wins-ties, "median", rounded(kit.Median(x), 7), "extremes", extremes(ts, x))
		fmt.Println("omit one key from scoring (%)", extremes(kk, leave))
		if slices.Contains(kk, 70) {
			fmt.Println("excluding Bb4 and E6 (%)", change(selectRows(ts, noBbE)))
		}
	}
	if slices.Contains(kk, 70) {
		d.bb4(both)
	}
}

func contactValidation(args []string) {
	pos, flags := options(args, map[string]int{"--work": 1})
	kit.Args(pos, 0, 0, "contact-validation [--work DIR]")
	work := ""
	if len(flags) > 0 {
		work = flags["--work"][0]
	}
	log := func(name string) string {
		if work != "" {
			return filepath.Join(work, name+".log")
		}
		return archive("contact-" + name + ".log.txt")
	}
	fmt.Println("original")
	validationPanel(keys, archive(joint+".log.txt"), archive(stereo+".log.txt"), log("both"))
	fmt.Println("fresh")
	validationPanel(fresh, log("fresh-joint"), log("fresh-stereo"), log("fresh-both"))
	if work != "" {
		fmt.Println("original combined energy")
		checkEnergy(filepath.Join(work, "both.csv"), nil)
		ref := freshTimings(filepath.Join(work, "fresh-joint.csv"))
		for _, s := range words("joint stereo both") {
			fmt.Println("fresh", s, "energy")
			checkEnergy(filepath.Join(work, "fresh-"+s+".csv"), ref)
		}
	}
}
