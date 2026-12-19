package physical

import (
	"math"
	"testing"
)

func TestWireSearchIsolation(t *testing.T) {
	base := keyMechanics{group: group{count: 3, cents: .85}, strength: 1}
	for _, stage := range []string{"tuning", "symmetric", "excitation", "coupling"} {
		same, _ := searchWires(base, stage, func(keyMechanics) float64 { return 1 })
		if same != base {
			t.Fatal("tie changed control", stage)
		}
		winner, _ := searchWires(base, stage, func(m keyMechanics) float64 {
			copy := m
			switch stage {
			case "tuning", "symmetric":
				if m.offset(0) >= m.offset(1) || m.offset(1) >= m.offset(2) {
					t.Fatal("unordered offsets")
				}
				copy.wires.shift = [3]float64{}
			case "excitation":
				if min(m.wires.gap[0], m.wires.gap[1], m.wires.gap[2]) != 0 {
					t.Fatal("no contact reference")
				}
				copy.wires.gap = [3]float64{}
			case "coupling":
				copy.strength = base.strength
				copy.wires.participation = [3]float64{}
			}
			if copy != base {
				t.Fatal("unrelated change", stage)
			}
			if m != base {
				return 0
			}
			return 1
		})
		if winner == base {
			t.Fatal("search skipped", stage)
		}
	}
}

func TestWireClearance(t *testing.T) {
	h := hammer3{gap: [3]float64{0, .00008, .00016}}
	var wire, prev [3]float64
	v, _, f := h.contact(felt{}, 4e9, .008, 1, .00012, &wire, &prev, 3)
	if !(f[0] > f[1] && f[1] > 0 && f[2] == 0 && math.Abs((1-v)*.008-(f[0]+f[1])/rate) < 1e-14) {
		t.Fatal(v, f)
	}
}

func TestBridgeProjection(t *testing.T) {
	b := bridgeGroup{count: 3, dim: 6}
	for j := range 3 {
		b.wires[j].dim = j + 1
	}
	w := wireFit{participation: [3]float64{.5, 1, 1.5}}
	p := w.projection(&b)
	var norm float64
	for j := range 3 {
		norm += p[j] * p[j] * float64(j+1)
	}
	if math.Abs(norm-6) > 1e-12 {
		t.Fatal(norm)
	}
	// For a projected impulse followed by silence, the reflected
	// coordinates cannot return more total energy than was injected.
	b.port = newPort(1325, 4, true, rate)
	var energy float64
	for i := range 512 {
		x := 0.
		if i == 0 {
			x = 1
		}
		d := b.port.feedback(x*p[0], b.dim)
		energy += x*x + 2*x*d*p[0] + d*d*norm
		if !(energy <= 1+1e-12) {
			t.Fatal(energy)
		}
	}
}

func TestWireStrikeStability(t *testing.T) {
	for _, wave := range []bool{false, true} {
		for _, w := range []wireFit{{shift: [3]float64{-2, .3, 1}}, {gap: [3]float64{.00016, 0, .00008}}, {participation: [3]float64{.5, 1, 1.5}}} {
			g := group{wires: w, count: 3, cents: .85, s: stringFit{1325, .0035, 1, 0, 2e9, .1275}}
			base := g
			base.wires = wireFit{}
			a := g.coupled(127, rate, wave, 4, hammers3()[3])
			b := base.coupled(127, rate, wave, 4, hammers3()[3])
			var diff float64
			for i, x := range a {
				if !(math.Abs(x) < 100) {
					t.Fatal("unstable", i, wave, w)
				}
				diff += math.Abs(x - b[i])
			}
			if diff == 0 {
				t.Fatal("inactive", wave, w)
			}
		}
	}
}

func TestSymmetricWires(t *testing.T) {
	m := keyMechanics{group: group{count: 3, cents: .85}}
	m.wires.shift = [3]float64{-.2, .5, .3}
	s := symmetricWires(m)
	sum := func(x keyMechanics) float64 { return x.offset(0) + x.offset(1) + x.offset(2) }
	span := func(x keyMechanics) float64 { return x.offset(2) - x.offset(0) }
	if math.Abs(sum(s)-sum(m)) > 1e-12 || math.Abs(span(s)-span(m)) > 1e-12 {
		t.Fatal("changed mean pitch or outer span", s)
	}
	for _, n := range []int{1, 2, 3} {
		base := keyMechanics{group: group{count: n, cents: .85}}
		score := func(x keyMechanics) float64 {
			return math.Abs(x.offset(0)+1.2) + math.Abs(x.offset(n-1)-1.6)
		}
		got, cost := searchWires(base, "symmetric", func(x keyMechanics) float64 {
			if n == 3 && math.Abs(x.offset(0)+x.offset(2)-2*x.offset(1)) > 1e-12 {
				t.Fatal("unequal intervals", x)
			}
			return score(x)
		})
		if n < 3 {
			want, _ := searchWires(base, "tuning", score)
			if got != want {
				t.Fatal("constraint changed a single wire or pair")
			}
		} else if cost >= .1 || got.offset(1) == 0 {
			t.Fatal("did not adjust spacing and pitch", got, cost)
		}
	}
}

func TestWireSearchChain(t *testing.T) {
	base := keyMechanics{group: group{count: 3, cents: .85}, strength: 1}
	stages := []string{"tuning", "excitation", "coupling"}
	score := func(m keyMechanics) float64 {
		cost := 0.
		if m.wires.shift == [3]float64{} {
			cost++
		}
		if m.wires.gap == [3]float64{} {
			cost++
		}
		if m.wires.participation == [3]float64{} {
			cost++
		}
		return cost
	}
	for _, chain := range []bool{false, true} {
		study := "unison"
		if chain {
			study = "interaction"
		}
		got := wireSearches(base, study, score)
		if len(got) != 3 {
			t.Fatal(len(got))
		}
		for i, r := range got {
			want, name := 2., stages[i]
			if chain {
				want -= float64(i)
				name = []string{"tuning", "tuned_contact", "interaction"}[i]
				if r.m.wires.shift != got[0].m.wires.shift || i == 2 && r.m.wires.gap != got[1].m.wires.gap {
					t.Fatal("lost prior fit", i)
				}
			}
			if r.cost != want || r.stage != name {
				t.Fatal(chain, i, r)
			}
		}
	}
}

func TestTunedBridge(t *testing.T) {
	base := keyMechanics{group: group{count: 3, cents: .85}, strength: 1}
	base.wires.gap[0] = .00016
	score := func(m keyMechanics) float64 {
		if m.wires.gap != [3]float64{} {
			t.Fatal("nonzero clearance")
		}
		cost := math.Abs(m.offset(0)+1.3) + math.Abs(m.offset(2)-2.1)
		if m.wires.participation != [3]float64{} {
			if cost > 1e-10 {
				t.Fatal("bridge search changed tuning")
			}
			return cost
		}
		return cost + 1
	}
	got := wireSearches(base, "tuned-bridge", score)
	if len(got) != 2 || got[0].stage != "tuning" || got[1].stage != "tuned_bridge" ||
		got[0].m.wires.shift != got[1].m.wires.shift || got[1].cost >= got[0].cost {
		t.Fatal(got)
	}
}

func TestBridgeRange(t *testing.T) {
	base := keyMechanics{group: group{count: 3, cents: .85}, strength: 2}
	score := func(m keyMechanics) float64 {
		if m.wires.gap != [3]float64{} || m.offset(0) >= m.offset(1) || m.offset(1) >= m.offset(2) ||
			m.strength < 0 || m.strength > 12 {
			t.Fatal("invalid bridge state", m)
		}
		p := m.wires.participation
		if p == [3]float64{} {
			p = [3]float64{1, 1, 1}
		}
		if p[1] != 1 || min(p[0], p[2]) < .5 || max(p[0], p[2]) > 2 {
			t.Fatal(p)
		}
		return math.Abs(m.strength-9) + math.Abs(p[2]-1.875) + math.Abs(m.offset(1)-.15)
	}
	r := wireSearches(base, "bridge-range", score)
	if len(r) != 4 || r[1].m.strength != 4 || r[1].m.wires.participation[2] != 1.5 ||
		r[2].m.strength != 8 || r[2].m.wires.shift != r[1].m.wires.shift ||
		r[3].cost >= r[2].cost || r[3].m.wires.shift == r[2].m.wires.shift || r[3].m.strength != 9 {
		t.Fatal(r)
	}
	for i := 1; i < len(r); i++ {
		if r[i].cost > r[i-1].cost {
			t.Fatal("training loss increased")
		}
	}
}

func TestBoundedBeats(t *testing.T) {
	base := keyMechanics{group: group{count: 3, cents: .85}, strength: 4}
	base.wires.participation = [3]float64{1.5, 1, .5}
	score := func(m keyMechanics) float64 {
		p := m.wires.participation
		if m.strength < 0 || m.strength > 4 || min(p[0], p[2]) < .5 || max(p[0], p[2]) > 1.5 || m.wires.gap != [3]float64{} {
			t.Fatal(m)
		}
		return m.strength + p[0] - p[2] + m.offset(1)
	}
	first := true
	r := compareBeats(base, score, func(m keyMechanics) float64 {
		if first && m != base {
			t.Fatal("second search inherited first fit")
		}
		first = false
		return -score(m)
	})
	if first || r[0].m.strength >= 4 || r[1].m.strength != 4 || r[0].m.offset(1) >= 0 || r[1].m.offset(1) <= 0 {
		t.Fatal(r)
	}
}
