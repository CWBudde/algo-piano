package main

import (
	"encoding/gob"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/coupling"
)

// Does the method also work on keys that did not shape it? All settings so
// far belong to the 24 development keys. The same recordings chose the
// models, the search and the soundboard.
//
// Take 13 plain keys between 43 and 88 that are neither development nor
// reserved keys. Each gets the present soundboard and the search of
// outer_keys_test.go with its three arms:
//
//	mf   hears pp and mf
//	ff   hears pp and ff
//	all  hears all three
//
// The keys are not entirely unknown. The first calibration of the campaign
// used all keys but the reserved ones to smooth the stiffness of the felt,
// and older studies did so before. No later fit and no soundboard has heard
// them.
//
// A fresh key has no calibration to start from. It gets one between those of
// the next plain development keys on both sides, by distance in semitones.
// The shape of the losses over frequency cannot be averaged. No search
// changes it, so the fit starts from the shapes of both neighbours. No
// recording of the key enters.
//
// The level limits compare the growth of the level with that of an earlier
// fit. A mixture of two hammers can grow quite differently from both. The
// limits therefore take the median of the present calibrations of the
// freshNear nearest plain development keys. The pitch may move by as much as
// above 88. Trials on development keys, without any fit, chose both.
//
// Six development keys go through the same steps as a control, as if they
// were fresh, but with one stream and only the arm all. Their soundboard has
// heard them. What they lose against their own earlier fits is the cost of
// the missing calibration, not of the unknown key.
//
// The rules were fixed before a recording of a fresh key was opened for this
// study.
//
//  1. The method works on fresh keys if the mean of all over the 13 keys,
//     three dynamics, fields and streams is at most freshGoal. This is the
//     goal of the campaign for strikes that were not heard, so it is
//     necessary but not sufficient.
//
// The control, the difference from the development keys and the strikes that
// mf and ff do not hear are reported and decide nothing. A fresh key can only
// be fresh once. The keys in freshLater stay closed for a later check.
const (
	freshGoal = .25
	freshNear = 4
)

var (
	freshKeys    = []int{45, 48, 51, 55, 58, 61, 65, 68, 72, 75, 79, 82, 87}
	freshLater   = []int{44, 47, 49, 54, 56, 63, 66, 71, 74, 77, 80, 83, 85}
	freshControl = []int{46, 53, 62, 67, 73, 81}
)

// freshSides are the keys that lend a calibration, with their weights.
func freshSides(key int) (lo, hi int, share float64) {
	i, _ := slices.BinarySearch(neighbourKeys, key)
	j := i
	if neighbourKeys[i] == key {
		j++
	}
	lo, hi = neighbourKeys[i-1], neighbourKeys[j]
	return lo, hi, float64(key-lo) / float64(hi-lo)
}

// freshSeed mixes two calibrations. The shape of the losses is that of from,
// with its lag kept per cycle.
func freshSeed(lo, hi, from feltSetting, key int, t float64) feltSetting {
	x := from
	k, a, b := &x.K, lo.K, hi.K
	k.Key = key
	cents := func(c calibration) float64 { return 1200 * math.Log2(c.Hz/kit.PitchHz(c.Key)) }
	k.Hz = kit.PitchHz(key) * math.Exp2(neighbourBlend(cents(a), cents(b), t, false)/1200)
	k.Lag = int(math.Round(float64(from.K.Lag) * from.K.Hz / k.Hz))
	k.B = neighbourBlend(a.B, b.B, t, true)
	k.Mass = neighbourBlend(a.Mass, b.Mass, t, true)
	k.Position = neighbourBlend(a.Position, b.Position, t, false)
	k.Cents = neighbourBlend(a.Cents, b.Cents, t, false)
	k.Skew = k.Cents * neighbourBlend(a.Skew/a.Cents, b.Skew/b.Cents, t, false)
	k.Strength = neighbourBlend(a.Strength, b.Strength, t, false)
	k.Corner = neighbourBlend(a.Corner, b.Corner, t, true)
	k.CouplingTilt = neighbourBlend(a.CouplingTilt, b.CouplingTilt, t, false)
	return heightsApply(omitBetween(lo, hi, key), omitPlain(x))
}

// freshData returns inputs in which key has only the calibrations of its
// neighbours. The second list has the other shape of the losses.
func freshData(in lawInput, d multiInput, key int, targets []multiTarget) (lawInput, multiInput, map[int]feltSetting) {
	lo, hi, t := freshSides(key)
	a, b := keyIndices(in.s, lo), keyIndices(in.s, hi)
	factors := combinedProjection(in.s.Bodies[0].Poles)
	old := in
	in.s = old.s.fork()
	in.s.Keys, in.s.Bodies, in.x, in.pairs = nil, nil, nil, nil
	for i, k := range old.s.Keys {
		if k.Key != key {
			in.s.Keys, in.s.Bodies, in.x = append(in.s.Keys, k), append(in.s.Bodies, old.s.Bodies[i]), append(in.x, old.x[i])
		}
	}
	second := map[int]feltSetting{}
	for l, held := range grandGrid {
		x, y := old.x[a[l]], old.x[b[l]]
		near, far := x, y
		if t > .5 {
			near, far = y, x
		}
		seed := freshSeed(x, y, near, key, t)
		second[held] = freshSeed(x, y, far, key, t)
		body := old.s.Bodies[a[l]]
		body.Gains = combinedField{(combinedFit{Name: "combined", Held: held, Skip: -1}).load(in.dir), factors}.gains(key)
		in.s.Keys, in.s.Bodies, in.x = append(in.s.Keys, seed.K), append(in.s.Bodies, body), append(in.x, seed)
	}
	kit.Assert(len(in.s.Keys) == len(in.x) && (len(in.x) == 72 || len(in.x) == 75), "fresh state")
	return in, multiInput{Targets: map[int][]multiTarget{key: targets}}, second
}

// freshGrowth is the level of each dynamic of a calibration in dB, less that
// which the speed of the hammer explains.
func freshGrowth(in lawInput, key, held int) (g [3]float64) {
	i := keyIndices(in.s, key)[slices.Index(grandGrid, held)]
	p := in.seed(i)
	b := lawStrings(in.s, i, p).clone()
	defer b.close()
	for l, v := range grandGrid {
		g[l] = refitLevel(b.render(p.X, v)) - kit.DB20(oldSpeed(p.X.K, v))
	}
	for l := range g {
		g[l] -= g[len(g)-1]
	}
	return g
}

// freshClose lists the nearest plain development keys, the lower one first
// if two are equally far.
func freshClose(key int) []int {
	near := slices.DeleteFunc(slices.Clone(neighbourKeys), func(k int) bool { return k == key })
	slices.SortStableFunc(near, func(a, b int) int { return max(a-key, key-a) - max(b-key, key-b) })
	return near[:freshNear]
}

// freshLimits gives every key the growth of its neighbours.
func freshLimits(in lawInput, keys []int) map[int][3]float64 {
	type place struct{ key, held int }
	var all []place
	for _, key := range keys {
		for _, k := range freshClose(key) {
			for _, held := range heightsSplits {
				if p := (place{k, held}); !slices.Contains(all, p) {
					all = append(all, p)
				}
			}
		}
	}
	g := make([][3]float64, len(all))
	kit.Parallel(len(all), runtime.GOMAXPROCS(0), func(i int) { g[i] = freshGrowth(in, all[i].key, all[i].held) })
	out := map[int][3]float64{}
	for _, key := range keys {
		var m [3]float64
		for l := range m {
			var x []float64
			for i, p := range all {
				if slices.Contains(freshClose(key), p.key) {
					x = append(x, g[i][l])
				}
			}
			m[l] = kit.Median(x)
		}
		out[key] = m
	}
	return out
}

// freshFit is a fit with the inputs of its key.
type freshFit struct {
	*threeFit
	in lawInput
	d  multiInput
}

func freshPath(dir, set string) string { return filepath.Join(dir, "fresh-"+set+".gob") }

func freshTargets(dir, set string) map[int][]multiTarget {
	var out map[int][]multiTarget
	f := kit.Must(os.Open(freshPath(dir, set)))
	defer f.Close()
	kit.Check(gob.NewDecoder(f).Decode(&out))
	return out
}

// freshLoad prepares the fits that keep selects by their number. The control
// comes first, so it needs no fresh recording.
func freshLoad(in lawInput, d multiInput, keep func(n int) bool) []freshFit {
	type job struct {
		control           bool
		key, held, stream int
		arm               string
	}
	var jobs []job
	for _, held := range heightsSplits {
		for _, key := range freshControl {
			jobs = append(jobs, job{true, key, held, 0, "all"})
		}
	}
	for stream := range lawStreams {
		for _, held := range heightsSplits {
			for _, key := range freshKeys {
				for _, arm := range outerArms {
					jobs = append(jobs, job{false, key, held, stream, arm})
				}
			}
		}
	}
	var own []job
	var keys []int
	for n, j := range jobs {
		if keep(n) {
			own = append(own, j)
			if !slices.Contains(keys, j.key) {
				keys = append(keys, j.key)
			}
		}
	}
	limits := freshLimits(in, keys)
	var fits []freshFit
	var fresh map[int][]multiTarget
	for _, j := range own {
		name, targets := "control-", d.Targets[j.key]
		if !j.control {
			if fresh == nil {
				fresh = freshTargets(in.dir, "keys")
			}
			name, targets = "fresh-", fresh[j.key]
		}
		kit.Assert(len(targets) == len(grandGrid), "fresh targets")
		mine, data, second := freshData(in, d, j.key, targets)
		f, o := outerSecond(mine, data, j.key, j.held, j.stream)
		o.fresh = true
		for l, v := range grandGrid {
			f.run.target.level[l] = limits[j.key][l] + kit.DB20(oldSpeed(f.run.target.base.K, v))
		}
		for h := range o.base {
			p := jointPoint{X: second[h], Loss: coupling.WireLoss{1, 1, 1}}
			o.base[h] = append(o.base[h], f.run.blank(0, lawFrom([]feltSetting{p.X}), p))
		}
		g := outerNew(data, f, o, j.arm)
		g.name = name + j.arm
		fits = append(fits, freshFit{g, mine, data})
	}
	return fits
}

// TestFreshKeysPrepare opens the recordings. FRESH_SET=control repeats the
// known spectra of the control, FRESH_SET=keys opens the 13 fresh keys.
func TestFreshKeysPrepare(t *testing.T) {
	set := os.Getenv("FRESH_SET")
	keys, ok := map[string][]int{"control": freshControl, "keys": freshKeys}[set]
	if !ok {
		t.Skip("offline extraction")
	}
	in, d := lawData(t)
	kit.Assert(!kit.Exists(freshPath(in.dir, set)), "opened before")
	rows := make([][]multiTarget, len(keys))
	kit.Parallel(len(keys), 4, func(i int) {
		key := keys[i]
		kit.Assert(!campaignExclude(key) && !slices.Contains(freshLater, key), "closed key")
		for l := range grandGrid {
			mono := make([]float64, 2*frames)
			power := iowaTake(iowaPath(os.Getenv("IOWA_DIR"), os.Getenv("IOWA_CENTRAL"), key, l), key, l, mono, keys)
			rows[i] = append(rows[i], multiTarget{decaySpectra(mono[:frames]), power})
		}
		if own := d.Targets[key]; own != nil {
			kit.Assert(campaignHash(own) == campaignHash(rows[i]), "known spectra")
		}
	})
	out := map[int][]multiTarget{}
	for i, key := range keys {
		out[key] = rows[i]
	}
	f := kit.Must(os.OpenFile(freshPath(in.dir, set), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600))
	kit.Check(gob.NewEncoder(f).Encode(out))
	kit.Check(f.Close())
}

// TestFreshKeysFit runs the fits. REFIT_SHARD=i/n assigns every nth to one
// process. Finished stages are kept.
func TestFreshKeysFit(t *testing.T) {
	in, d := lawData(t)
	shard, shards := 0, 1
	if v := os.Getenv("REFIT_SHARD"); v != "" {
		kit.Must(fmt.Sscanf(v, "%d/%d", &shard, &shards))
	}
	for _, f := range freshLoad(in, d, func(n int) bool { return n%shards == shard }) {
		f.fit(t, in.dir)
	}
}

// TestFreshKeysVerify is the only step that measures the strikes that mf and
// ff do not hear. It solves the best chain of every fit directly.
func TestFreshKeysVerify(t *testing.T) {
	in, d := lawData(t)
	control := 2 * len(freshControl)
	set := os.Getenv("FRESH_SET")
	if set != "control" && set != "keys" {
		t.Skip("offline scores")
	}
	fits := freshLoad(in, d, func(n int) bool { return n < control == (set == "control") })
	ledger, scores := make([]string, len(fits)), make([]string, len(fits))
	kit.Parallel(len(fits), runtime.GOMAXPROCS(0), func(n int) {
		ledger[n], scores[n] = fits[n].rows(fits[n].in, fits[n].d)
	})
	name := map[string]string{"control": "control", "keys": "fresh"}[set]
	feltWrite(in.dir, name+"-chains", threeColumns, ledger)
	feltWrite(in.dir, name+"-scores", threeScores, scores)
}

func TestFreshKeys(t *testing.T) {
	var all []int
	for key := 43; key <= 88; key++ {
		if !campaignExclude(key) && !slices.Contains(neighbourKeys, key) {
			all = append(all, key)
		}
	}
	split := slices.Concat(freshKeys, freshLater)
	slices.Sort(split)
	if !slices.Equal(all, split) || len(freshKeys) != 13 || len(freshLater) != 13 {
		t.Fatal(all, split)
	}
	for _, key := range freshControl {
		if !slices.Contains(neighbourKeys, key) {
			t.Fatal(key)
		}
	}
	for key, want := range map[int][2]int{45: {43, 46}, 87: {84, 88}, 46: {43, 50}, 81: {76, 84}} {
		if lo, hi, x := freshSides(key); [2]int{lo, hi} != want || !(x > 0 && x < 1) {
			t.Fatal(key, lo, hi, x)
		}
	}
	if x, y := freshClose(45), freshClose(81); !slices.Equal(x, []int{46, 43, 50, 53}) || !slices.Equal(y, []int{84, 76, 88, 73}) {
		t.Fatal(x, y)
	}
	// A mixture of a calibration with itself stays the same.
	x := feltSetting{K: calibration{Key: 60, Hz: 262, B: 3e-4, Mass: .01, Position: .12, Cents: 1, Skew: .2, Strength: .5, Corner: 500, Stiffness: 2e9, RateLoss: .5, Top: 5, Exponent: 1.2, Lag: 20, Weight: .4, Base: 2}}
	x.S.RateSpeed = .1
	x = heightsApply(lawFrom([]feltSetting{x}), x)
	y := x
	y.K.Key, y.K.Hz = 72, 2*x.K.Hz
	z := freshSeed(x, y, y, 66, .5)
	if z.K.Key != 66 || z.K.Lag != 28 || math.Abs(z.K.Hz/x.K.Hz-math.Sqrt2) > 1e-9 {
		t.Fatal(z.K)
	}
	numbers := func(x feltSetting) []float64 {
		k := x.K
		return []float64{k.B, k.Mass, k.Position, k.Cents, k.Skew, k.Strength, k.Corner, k.Stiffness, k.RateLoss, k.Top, k.Exponent, k.Weight, k.Base, x.S.RateSpeed}
	}
	b := numbers(z)
	for i, a := range numbers(x) {
		if math.Abs(a-b[i]) > 1e-9*math.Abs(a) {
			t.Fatal(i, a, b[i])
		}
	}
}
