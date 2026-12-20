package reports

import (
	"cmp"
	"fmt"
	"github.com/cwbudde/algo-piano/internal/study/kit"
	"maps"
	"slices"
	"strings"
)

func compareChoices(dir string, train, held rows) {
	choices := read(dir, "choices")
	control := read(root("multistart/fixed"), "campaign-scores")
	winners := map[string]string{}
	for _, r := range train {
		if r.Text("family") != "baseline" {
			winners[tag(r, "family", "key", "fold")] = r.Text("winning_path")
		}
	}
	var changed rows
	for _, r := range choices {
		k := tag(r, "family", "key", "fold")
		choice, ok := winners[k]
		check(ok && choice == r.Text("chosen_path") && r.Int("minimum_path") >= 0 && r.Int("minimum_path") < 4, k)
		delete(winners, k)
		nonnegative(r, strings.Fields("previous_train minimum_move minimum_held chosen_held"))
		p, a, b := r.Float("previous_train"), r.Float("minimum_train"), r.Float("chosen_train")
		d, e := r.Float("minimum_move"), r.Float("chosen_move")
		check(a > 0 && a <= b && b <= min(p, 1.0025*a)+1e-12 && e >= 0 && e <= d, k)
		if choice == "4" {
			check(b == p && e == 0, k)
		}
		if e < d {
			check(choice != r.Text("minimum_path"), k)
			changed = append(changed, r)
		} else {
			check(a == b && r.Text("minimum_held") == r.Text("chosen_held"), k)
		}
	}
	check(len(winners) == 0, "choice coverage")
	fmt.Println("Paired held scores, positive gain favors regularization")
	ref := control.where("Family", "steps-248")
	for _, name := range stages {
		base, test := control.where("Family", name), held.where("Family", name)
		for _, rs := range []rows{base, test, ref} {
			check(len(heldIndex(rs)) == 144, name)
		}
		idx, reference := heldIndex(base), heldIndex(ref)
		for _, r := range test {
			check(idx[heldID(r)] != nil && reference[heldID(r)] != nil, name)
		}
		fmt.Print(name, " gain % overall/pp/mf/ff")
		for _, v := range append([]string{"all"}, velocities...) {
			a, b := test, base
			if v != "all" {
				a, b = test.where("Held", v), base.where("Held", v)
			}
			fmt.Print(" ", rounded(gain(a.mean("Score"), b.mean("Score")), 3))
		}
		fmt.Println()
		var gains []float64
		for _, key := range test.labels("Key") {
			gains = append(gains, gain(except(test, key).mean("Score"), except(ref, key).mean("Score")))
		}
		fmt.Println("vs fixed 248 gain %", rounded(gain(test.mean("Score"), ref.mean("Score")), 4), "omit one key", rounded(slices.Min(gains), 4), rounded(slices.Max(gains), 4))
		for _, key := range []string{"88", "98", "101"} {
			soft := func(rs rows) string { return rounded(rs.where("Key", key).where("Held", "32").mean("Score"), 6) }
			fmt.Println(key, "soft", soft(base), soft(test))
		}
	}
	fmt.Println("Local choices before shared updates, smaller held distance is better")
	for _, label := range append([]string{"all", "32", "80", "127"}, stages[1:]...) {
		var part rows
		byKey := map[string]float64{}
		for _, r := range changed {
			if label == "all" || label == r.Text("fold") || label == r.Text("family") {
				part = append(part, r)
				byKey[r.Text("key")] += r.Float("chosen_held") - r.Float("minimum_held")
			}
		}
		if len(part) == 0 {
			fmt.Println(label, "no changes")
			continue
		}
		delta := kit.Sub(part.values("chosen_held"), part.values("minimum_held"))
		neg := func(x float64) bool { return x < 0 }
		fmt.Println(label, "changed", len(part), "kept prior", len(part.where("chosen_path", "4")), "wins", count(delta, neg), "means", rounded(part.mean("minimum_held"), 6), rounded(part.mean("chosen_held"), 6), "median change", rounded(kit.Median(delta), 6))
		if label != "all" {
			continue
		}
		total := kit.Sum(delta)
		fmt.Println("Immediate change per decision", rounded(total/float64(len(choices)), 6), "improved keys", count(slices.Collect(maps.Values(byKey)), neg), "of", len(byKey))
		keys := slices.SortedFunc(maps.Keys(byKey), func(a, b string) int { return cmp.Or(cmp.Compare(byKey[a], byKey[b]), cmp.Compare(a, b)) })
		describe := func(ks []string) string {
			return "[" + strings.Join(kit.Map(ks, func(k string) string { return fmt.Sprintf("('%s', %g)", k, byKey[k]) }), ", ") + "]"
		}
		n := min(3, len(keys))
		fmt.Println("Largest net reductions by key", describe(keys[:n]), "increases", describe(keys[len(keys)-n:]))
		omitted := kit.Map(keys, func(k string) float64 { return (total - byKey[k]) / float64(len(choices)-3*(len(stages)-1)) })
		fmt.Println("Immediate change per decision omitting one affected key", rounded(slices.Min(omitted), 6), rounded(slices.Max(omitted), 6))
	}
}
