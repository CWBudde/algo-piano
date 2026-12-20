package main

import (
	"math"
	"runtime"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/radiation"
)

// Every six-key panel observes the same set of damped velocity modes.
// Frequency placement follows a log grid independent of recorded partials.
// Both the bridge and hammer signals are generated afresh for every strike.
type bridgePole struct {
	Hz, T60 float64
	Action  bool
}
type bridgeBody struct {
	Reaction bool
	Poles    []bridgePole
	Gains    []float64
	Impact   *impactLaw `json:",omitempty"`
}

func bridgeBank(n int, t60, offset float64, action bool) []bridgePole {
	var p []bridgePole
	add := func(count int, low, high float64, hammer bool) {
		for i := range count {
			hz := low * math.Pow(high/low, (float64(i)+offset)/float64(count))
			duration := kit.Clip(t60*math.Pow(400/hz, .35), .035, .85)
			p = append(p, bridgePole{hz, duration, hammer})
		}
	}
	add(n, 75, 8200, false)
	if action {
		add(8, 145, 1050, true)
	}
	return p
}

func (b bridgeBody) drives(k calibration, v int, wave bool) ([]float64, []float64) {
	if b.Reaction {
		_, f, h := k.Reaction(v, wave)
		if b.Impact != nil {
			b.Impact.apply(k, v, h, f)
		}
		return f, h
	}
	return k.Driven(v, wave)
}
func (p bridgePole) response(k calibration, dry, load []float64) []float64 {
	if p.Action {
		return k.ActionMode(load, p.Hz, p.T60)
	}
	return k.ActionMode(dry, p.Hz, p.T60)
}
func (b bridgeBody) render(k calibration, v int, wave bool) []float64 {
	if !b.Reaction && len(b.Poles) == 0 {
		return k.Render(v, wave)
	}
	dry, load := b.drives(k, v, wave)
	return b.mix(k, dry, load)
}
func (b bridgeBody) mix(k calibration, dry, load []float64) []float64 {
	y := k.Radiate(dry)
	for j, p := range b.Poles {
		if b.Gains[j] == 0 {
			continue
		}
		for i, x := range p.response(k, dry, load) {
			y[i] += b.Gains[j] * x
		}
	}
	return y
}

func (b bridgeBody) strike(k calibration, v int, wave bool) radiation.Strike {
	dry, load := b.drives(k, v, wave)
	s := radiation.Strike{Base: k.Radiate(dry)}
	for _, p := range b.Poles {
		s.Modes = append(s.Modes, p.response(k, dry, load))
	}
	return s
}

type bridgeRound struct {
	campaignRound
	Bodies   []bridgeBody
	Training []float64
	Search   string // reserved in the version 1 checkpoint digest
}

func (r bridgeRound) copyState() bridgeRound {
	return bridgeRound{campaignRound: campaignRound{Keys: slices.Clone(r.Keys)}, Bodies: slices.Clone(r.Bodies)}
}
func (r bridgeRound) measure(d actionInput) []observation {
	return r.measureWith(d, func(i int) bridgeBody { return r.Bodies[i/6] })
}
func (r bridgeRound) measureWith(d actionInput, body func(int) bridgeBody) []observation {
	out := make([]observation, len(r.Keys)*2)
	kit.Parallel(len(out), runtime.GOMAXPROCS(0), func(j int) {
		i := j / 2
		k, a := r.Keys[i], d.Held[i]
		ref := d.Data.Targets[k.Key][slices.Index(grandGrid, k.Held)]
		out[j] = observeCampaign(k, j%2, ref, a.Pitch, a.Decay, func(v int, wave bool) []float64 { return body(i).render(k, v, wave) })
	})
	return out
}
func bridgeCost(b bridgeBody, k calibration, pair []trainingPair) float64 {
	if len(pair) != 2 || pair[0].velocity >= pair[1].velocity {
		panic("wrong fold")
	}
	var cost float64
	for _, x := range pair {
		if x.velocity == k.Held {
			panic("held dynamic in search")
		}
		for j := range 2 {
			y := b.render(k, x.velocity, j == 1)
			cost += .25 * (actionLoss{}).score(actionTake{trainingPair: x}, y)
		}
	}
	if math.IsNaN(cost) || math.IsInf(cost, 0) {
		panic("invalid bridge cost")
	}
	return cost
}

func (r bridgeRound) training(train [][]trainingPair) []float64 {
	costs := make([]float64, len(r.Keys))
	kit.Parallel(len(costs), runtime.GOMAXPROCS(0), func(i int) {
		costs[i] = bridgeCost(r.Bodies[i/6], r.Keys[i], train[i])
	})
	return costs
}

func (r *bridgeRound) fitBoard(train [][]trainingPair, steps int, penalty float64) {
	checkIdentificationSplit(r.Keys, train)
	strikes := make([]radiation.Strike, 4*len(r.Keys))
	kit.Parallel(len(strikes), runtime.GOMAXPROCS(0), func(n int) {
		i := n / 4
		b, k := r.Bodies[i/6], r.Keys[i]
		x := train[i][n/2%2]
		s := b.strike(k, x.velocity, n%2 == 1)
		s.Mono, s.Power = x.ref.mono, x.ref.power
		strikes[n] = s
	})
	kit.Parallel(len(r.Bodies), runtime.GOMAXPROCS(0), func(i int) {
		b := &r.Bodies[i]
		b.Gains = radiation.Fit(strikes[24*i:24*(i+1)], slices.Clone(b.Gains), 3, penalty, steps)
	})
	r.TrainingRenders += len(strikes)
}
