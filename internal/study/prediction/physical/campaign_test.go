package physical

import (
	"encoding/json"
	"math"
	"slices"
	"testing"
)

func TestCampaignSnapshot(t *testing.T) {
	for _, r := range contactPanel {
		k := fittedKey{}
		k.Key = r.key
		k.group = r.mechanics().group
		k.strength = r.strength
		k.hammer = slices.Index(hammers3(), r.hammer)
		if k.hammer < 0 {
			t.Fatal("unrepresentable hammer")
		}
		b := contactBoards[r.held]
		data, err := json.Marshal(campaignSnapshot([]fittedKey{k}, b, r.held)[0])
		if err != nil {
			t.Fatal(err)
		}
		var c CampaignKey
		if err = json.Unmarshal(data, &c); err != nil {
			t.Fatal(err)
		}
		if c.mechanics() != r.mechanics() || c.board() != b {
			t.Fatal("changed after reload", r.key)
		}
		if r.key == 60 && r.held == 80 {
			for j, x := range k.predict(r.held, b).Audio {
				dry, force := c.Driven(r.held, j == 1)
				if len(force) != rate || !(slices.Max(force) > 0) || !slices.Equal(dry, c.Drive(r.held, j == 1, rate)) || !slices.Equal(x, c.Radiate(dry)) {
					t.Fatal("invalid contact trace", j)
				}
				if !slices.Equal(x, c.Render(r.held, j == 1)) {
					t.Fatal("different render", j)
				}
				if excess := c.EnergyExcess(j == 1); excess > 1e-10 {
					t.Fatal("active contact", excess)
				}
			}
		}
	}
}

func TestCampaignActionMode(t *testing.T) {
	force := make([]float64, rate)
	force[100] = 1
	copyForce := slices.Clone(force)
	const mode = 3
	hz, t60 := boardFreq[mode], boardT60[mode]
	c := CampaignKey{Low: 55, High: 6000, Decay: 1}
	c.Weights[mode] = 1
	want := c.board().radiate(force, make([]float64, rate))
	if got := c.ActionMode(force, hz, t60); !slices.Equal(got, want) {
		t.Fatal("action mode differs from isolated board mode")
	}
	for _, k := range []CampaignKey{{}, c} {
		y := k.ActionMode(force, hz, t60)
		if !slices.Equal(force, copyForce) || !slices.Equal(y, k.ActionMode(force, hz, t60)) || !(y[100] > 0 && y[100] < .01) {
			t.Fatal("invalid impulse response")
		}
		for i, v := range y {
			if math.IsNaN(v) || math.IsInf(v, 0) || i < 100 && v != 0 || i > rate*3/4 && math.Abs(v) > 1e-7 {
				t.Fatal(i, v)
			}
		}
	}
}

func TestCampaignLegacyJSON(t *testing.T) {
	const legacy = `{"Key":60,"Held":32,"Count":3,"Hammer":0,"HalfSteps":0,"Lag":0,"Hz":0,"B":0,"Base":0,"Slope":0,"Stiffness":0,"Position":0,"Cents":0,"RateLoss":0,"Weight":0,"Strength":0,"Low":0,"High":0,"Decay":0,"Weights":[0,0,0,0,0,0,0,0],"Top":0,"Exponent":0,"Mass":0}`
	b, err := json.Marshal(CampaignKey{Key: 60, Held: 32, Count: 3})
	if err != nil || string(b) != legacy {
		t.Fatal("old checkpoint content changed", string(b), err)
	}
}

func TestCampaignWireGeometry(t *testing.T) {
	c := CampaignKey{Count: 3, Cents: 1.5, Skew: .25, GapLeft: -20e-6, GapRight: 30e-6, Corner: 650, LossTilt: .6, CouplingTilt: -.6, Hz: 260, Held: 32, Hammer: 4, B: .0003, Base: 1, Slope: .04, Stiffness: 4e9, Position: .115, RateLoss: .25, Strength: 2}
	data, err := json.Marshal(c)
	var saved CampaignKey
	if err != nil || json.Unmarshal(data, &saved) != nil || c != saved {
		t.Fatal("lost wire settings")
	}
	m := c.mechanics()
	if m.offset(0) != -1.25 || m.offset(1) != -.5 || m.offset(2) != 1.75 || m.bridgeCorner != 650 || m.wires.gap[0] != 0 || m.wires.gap[1] != 20e-6 || math.Abs(m.wires.gap[2]-50e-6) > 1e-18 {
		t.Fatal(m)
	}
	pair := c
	pair.Count = 2
	pair.GapLeft, pair.GapRight = 40e-6, 10e-6
	two := pair.mechanics()
	if two.offset(0) != -1.5 || two.offset(1) != 1.5 || two.wires.gap[1] != 0 || math.Abs(two.wires.gap[0]-30e-6) > 1e-18 {
		t.Fatal(two)
	}
	pair.Count = 1
	if pair.mechanics().wires != (wireFit{}) {
		t.Fatal("single wire geometry")
	}
	for _, wave := range []bool{false, true} {
		raw, _, load := c.Reaction(c.Held, wave)
		dry, force := c.Driven(c.Held, wave)
		solo, event := m.repeat(board3{}, wave, 0, c.Held, approach)
		if !slices.Equal(raw, dry) || !slices.Equal(load, force) || !slices.Equal(solo[approach:], raw[:after]) {
			t.Fatal("wire strike mismatch", wave)
		}
		var p EnergyProbe
		if got := m.repeatAt(wave, 0, c.Held, approach, 1, nil, &p); got != event || !(p.BridgeLoss > 0 && p.Out+p.End <= p.In) {
			t.Fatal("meter mismatch", wave, p)
		}
		if !(c.EnergyExcess(wave) <= 1e-10) {
			t.Fatal("active strike", wave)
		}
		for i := range 5 {
			alt := c
			switch i {
			case 0:
				alt.Skew = 0
			case 1:
				alt.GapLeft, alt.GapRight = 0, 0
			case 2:
				alt.Corner = 0
			case 3:
				alt.LossTilt = 0
			case 4:
				alt.CouplingTilt = 0
			}
			if slices.Equal(alt.Drive(c.Held, wave, after), raw[:after]) {
				t.Fatal("inactive wire parameter", wave, i)
			}
			var q EnergyProbe
			alt.mechanics().repeatAt(wave, 0, c.Held, approach, 1, nil, &q)
			if p == q {
				t.Fatal("inactive audit parameter", wave, i)
			}
		}
	}
}

func TestCampaignWireTilt(t *testing.T) {
	for _, n := range []int{2, 3} {
		c := CampaignKey{Count: n, Hz: 360, Base: 2, Slope: .08, Position: .12, B: .001, Cents: 1}
		plain := c.mechanics()
		if plain.wires != (wireFit{}) {
			t.Fatal("zero tilt altered geometry")
		}
		c.LossTilt, c.CouplingTilt = .4, -.3
		m := c.mechanics()
		for _, wave := range []bool{false, true} {
			b := m.ports(wave, 1, 0)
			var norm float64
			for j := range n {
				pos := float64(j - 1)
				if j == n-1 {
					pos = 1
				}
				want := plain.bridgeWire(j)
				want.loss *= math.Exp(c.LossTilt * pos)
				if got := m.bridgeWire(j); got != want {
					t.Fatal("incorrect loss", n, j, got, want)
				}
				if math.Abs(b.weights[j]/b.weights[0]-math.Exp(c.CouplingTilt*(pos+1))) > 1e-12 {
					t.Fatal("incorrect coupling", n, j, b.weights)
				}
				norm += float64(b.wires[j].dim) * b.weights[j] * b.weights[j]
			}
			if math.Abs(norm-float64(b.dim)) > 1e-12 {
				t.Fatal("projection normalization", n, wave, norm)
			}
		}
	}
}
