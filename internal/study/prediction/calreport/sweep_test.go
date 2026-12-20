package calreport

import (
	"math"
	"slices"
	"testing"
)

func TestTravelBounds(t *testing.T) {
	for _, tc := range []struct {
		v    []samples
		want []int
	}{
		{[]samples{{0}, {3}, {6}, {9}}, []int{3, 2, 1, 1}},
		{[]samples{{1}, {4.0001}}, []int{2, 1}},
		{[]samples{{0}, {-10}, {0}}, []int{7, 4, 1}},
		{[]samples{{0, 0}, {7, 0}, {7, 7}}, []int{5, 3, 1}},
	} {
		if got := minSteps(tc.v); !slices.Equal(got, tc.want) {
			t.Errorf("got %v, want %v", got, tc.want)
		}
	}
	reject(t, "unequal columns", func() { minSteps([]samples{{0}, {1, 1}}) })
	v := make(samples, 125)
	v[7] = 4
	q := spans(v, 4)
	if len(q) != 31 || q[1] != 4 || q.sum() != 4 {
		t.Fatal(q)
	}
}
func TestLaunchControl(t *testing.T) {
	for h, a := range map[int]float64{32: 4. * 32 / 127, 127: 5 * math.Pow(32./127, 1.25)} {
		for _, c := range []controller{{220, .6}, {435, .2}} {
			m := float64(c.mm) / 1000
			v := curve(a, h, m, c.initial)
			if !equal(v[31], a) || !equal(math.Hypot(v[0], math.Sqrt(19.62*.0012)), m) || !slices.IsSorted(v) || v.steps().min() <= 0 {
				t.Fatal(v)
			}
		}
		if curve(a, h, .4, 4) != nil {
			t.Fatal("nonmonotone curve")
		}
	}
}

func TestVelocityBoundaries(t *testing.T) {
	v := make(samples, 127)
	v[15] = 7
	for i := 16; i < len(v); i++ {
		v[i] = 4
	}
	got := stepMetrics(v)
	want := []any{7., 3., 16, 1, 0, 3., 1}
	if !slices.Equal(got[:7], want) {
		t.Fatal(got)
	}
	dir := root("mobility-diagnostics")
	diagnostics([]string{dir})
	rs := read(dir, "output", "Trial Key Held Channel "+stepCols+" MaxResidual")
	var soft, rest samples
	for _, r := range rs {
		if r["Trial"] == "level" && r["Channel"] == "Fundamental" {
			soft = append(soft, r.f("Below16Max"))
			rest = append(rest, r.f("MaxStep"))
		}
	}
	if len(soft) != 72 || soft.max() <= 3 || rest.max() >= 3 {
		t.Fatal("unexpected threshold")
	}
}
func TestFeltRegulation(t *testing.T) {
	dir := root("felt-study")
	c, _ := attacks(dir, "direct-final", 127, false)
	v := c.stats()
	if max(v[0].(float64), v[1].(float64)) >= 2.75 || v[2] != 0 || v[3] != 0 {
		t.Fatal(v)
	}
	for _, name := range fields("untuned regulation") {
		const header = "Run Gap Channel Span Key Held From Over3 MedianRise"
		tab := newTable(header)
		regulation(dir, name, nil, 0, &tab)
		rs := decode(tab.bytes(), header)
		if len(rs) != 18 || (rs.col("Over3").max() > 0) != (name == "untuned") {
			t.Fatal(name)
		}
		if name == "regulation" && rs[9].f("MedianRise") <= 20 {
			t.Fatal(rs[9])
		}
	}
}

func TestShrinkAndAttribution(t *testing.T) {
	var ramp, falling, half, bowl, interaction samples
	for i := range 17 {
		x := float64(i)
		ramp = append(ramp, x)
		falling = append(falling, 16-x)
		half = append(half, x/2)
		bowl = append(bowl, abs(x-3))
		if i < 16 {
			interaction = append(interaction, float64(flag(i&3 == 3)))
		}
	}
	for _, tc := range []struct {
		a, b           samples
		best, selected int
	}{{ramp, ramp, 0, 0}, {falling, falling, 16, 16}, {falling, half, 16, 0}, {bowl, bowl, 3, 3}} {
		a, b, _ := shrinkChoice([]samples{tc.a, tc.b})
		if a != tc.best || b != tc.selected {
			t.Fatal(a, b)
		}
	}
	if v := attribution(interaction); !slices.Equal(v, samples{.5, .5, 0, 0}) {
		t.Fatal(v)
	}
}

func TestCalibrationTradeoff(t *testing.T) {
	data := predictions(root("combined-study"))
	dir := root("matched-study")
	c := corners(dir, data)
	var train, soft samples
	for _, r := range read(dir, "c6-map", "Left Right Train Peak Rise Quiet Soft") {
		if r.f("Peak") <= 2.85 && r.f("Quiet") <= 3 {
			train = append(train, r.f("Train"))
			soft = append(soft, r.f("Soft"))
		}
	}
	if len(train) != 58 || soft.min() <= c[pair{0, 32}].f("Score")+.04 || train.min() >= (c[pair{15, 80}].f("Score")+c[pair{15, 127}].f("Score"))/2 {
		t.Fatal("changed tradeoff")
	}
	level := map[pair]float64{}
	var scores samples
	for _, r := range read(root("mobility-study"), "scores", mobilityScoreHeader) {
		if r["Trial"] == "balance-03" && r["Pass"] == "after" {
			level[r.pair()] = r.f("Score")
			scores = append(scores, r.f("Score"))
		}
	}
	for i, a := range fields("contact joint") {
		var changes samples
		wins := 0
		for _, k := range keys {
			var delta samples
			for _, h := range dynamics {
				delta = append(delta, data[a][strike{k, h, h}].f("Score")-level[pair{k, h}])
			}
			changes = append(changes, delta.mean())
			wins += flag(delta.mean() < 0)
		}
		if wins != 18+i || abs(-100*changes.mean()/scores.mean()-[]float64{1.01071, .86684}[i]) > 5e-6 || keys[slices.Index(changes, changes.max())] != 84 {
			t.Fatal(a, wins, changes)
		}
	}
	totals := map[string]int{}
	for _, r := range read(root("combined-study"), "steps", "Arm Region Gap Channel Count Max Key Held From Over3 MedianRise MaxReplayResidual") {
		totals[r["Arm"]+r["Channel"]+r["Region"]] += r.i("Count")
	}
	for _, a := range fields("hammer combined contact joint") {
		for _, ch := range channels {
			if totals[a+ch+"quiet"] != 20088 || totals[a+ch+"full"] != 9072 {
				t.Fatal(a, ch)
			}
		}
	}
}

func TestPairedBootstrap(t *testing.T) {
	g := verifyMobility(root("mobility-study"))
	var delta samples
	for _, k := range keys {
		var means samples
		for _, name := range fields("wire-fixed-best wire-plate-best") {
			var scores samples
			for _, r := range g[trial{name, "after"}] {
				if r.i("Key") == k {
					scores = append(scores, r.f("Score"))
				}
			}
			means = append(means, scores.mean())
		}
		delta = append(delta, means[1]-means[0])
	}
	if got := estimate(delta, resamples()); got != "-0.018654 [-0.047711, +0.004435]" {
		t.Fatal(got)
	}
}

func TestEvidence(t *testing.T) {
	feltEvidence(nil)
	x, y := regression(samples{0, 1, 2}, samples{3, 5, 7})
	if x != 2 || y != 3 {
		t.Fatal(x, y)
	}
}
