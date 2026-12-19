package physical

import "math"

// Nominal time is when an unloaded hammer passes the resting wire plane.
// Start it far enough back that even the soft launch has 10 mm of travel.
const (
	approach   = rate / 100
	attackSpan = 80 * rate / 1000
	after      = attackSpan + approach
)

type RestrikeProbe struct {
	Key, First, Second, BaseMS, Phase, Delay, Shift, Episodes, SoloEpisodes       int
	Solver                                                                        string
	Hz, Impulse, SoloImpulse, Peak, SoloPeak, MixDB, AddedDB, Difference, Aligned float64
}

type contactEvent struct {
	onset, last, episodes int
	impulse, peak         float64
}

// Use one set of wires and one causal board for the entire note. The action
// supplies the next launch after separation. It never resets the strings.
// first=0 gives a silent lead-in for the isolated control.
func (m keyMechanics) repeat(board board3, wave bool, first, second, delay int) ([]float64, contactEvent) {
	raw := make([]float64, delay+after)
	event := m.repeatAt(wave, first, second, delay, 1, raw, nil)
	return board.apply(raw), event
}

// Keep event times locked to the original sample grid even at higher
// rates. Energy runs omit the downstream board and stop after clearance.
func (m keyMechanics) repeatAt(wave bool, first, second, delay, factor int, raw []float64, audit *EnergyProbe) contactEvent {
	if m.axis.exchange != 0 || m.moderator != 0 || delay < approach {
		panic("expected single-axis wires, ordinary hammer and sufficient travel")
	}
	h := m.hammer
	h.gap = m.wires.gap
	fs := rate * factor
	delay *= factor
	lead := approach * factor
	end := delay + after*factor
	var meter energyMeter
	var meters *[3]wireMeter
	if audit != nil {
		meters = &meter.wires
		// The short audit leaves 20 ms for contact and 10 ms for
		// clearance. If a single wire period exceeds that contact
		// window, use the full restrike observation for every phase.
		if 2*float64(lead)*m.s.hz >= float64(fs) {
			end = delay + 3*lead
		}
	}
	b := m.meteredPorts(wave, m.strength, h.width, float64(fs), meters)
	mass := h.massAt(m.s.hz)
	speed, hammer := m.curve.speed(first), 0.
	var wire [3]float64
	var event contactEvent
	active := false
	for i := range end {
		if i == delay-lead {
			if first != 0 {
				for j := range b.count {
					if active || speed >= 0 || hammer > wire[j]+h.gap[j] {
						panic("first hammer has not cleared")
					}
				}
			}
			speed = m.curve.speed(second)
			if audit != nil {
				meter.begin(b, audit, speed, mass)
			}
			// Relaxation continues during free flight. Re-anchor the
			// ballistic path to avoid roundoff at nominal contact.
		}
		if i >= delay-lead && event.episodes == 0 {
			hammer = speed * float64(i-delay) / float64(fs)
		}
		var force, elastic [3]float64
		var split *[3]float64
		if audit != nil && i >= delay-lead {
			split = &elastic
		}
		before := speed
		speed, hammer, force = h.coupledContact(m.law, m.s.stiffness, mass, speed, hammer, &wire, b, fs, split)
		load := force[0] + force[1] + force[2]
		if i >= delay-lead && load > 0 {
			if event.episodes == 0 {
				event.onset = i
			}
			if !active {
				event.episodes++
			}
			event.last = i
			event.peak = max(event.peak, load)
			event.impulse += load / float64(fs)
		}
		active = load > 0
		if split != nil {
			meter.step(b, force, elastic, &wire, .5*(before+speed), float64(fs))
		} else {
			y := b.step(force, &wire)
			if raw != nil {
				raw[i] = y
			}
		}
	}
	err := event.impulse - mass*(m.curve.speed(second)-speed)
	if !(event.onset > delay-lead && event.onset < delay+lead && event.last < end-lead &&
		event.impulse > 0 && speed < 0 && math.Abs(err) < 1e-10) {
		panic("invalid second strike or insufficient observation window")
	}
	if audit != nil {
		meter.finish(b, audit, speed, mass, event.impulse)
	}
	return event
}

// Compare the pair to the coherent sum at identical nominal timing.
// Subtract the undisturbed first tail to measure the incremental response.
// Align by the first nonzero load only for the last diagnostic.
func (p *RestrikeProbe) measure(pair, tail, solo []float64, event, ref contactEvent) {
	p.Impulse, p.SoloImpulse = event.impulse, ref.impulse
	p.Peak, p.SoloPeak = event.peak, ref.peak
	p.Episodes, p.SoloEpisodes = event.episodes, ref.episodes
	p.Shift = event.onset - p.Delay - (ref.onset - approach)
	var mix, sum, added, alone, diff, aligned, base float64
	for j := range approach + attackSpan {
		i := p.Delay - approach + j
		x, y := pair[i]-tail[i], solo[j]
		mix += pair[i] * pair[i]
		sum += (tail[i] + y) * (tail[i] + y)
		added += x * x
		alone += y * y
		diff += (x - y) * (x - y)
	}
	for j := range attackSpan {
		i := event.onset + j
		y := solo[ref.onset+j]
		d := pair[i] - tail[i] - y
		aligned += d * d
		base += y * y
	}
	p.MixDB = 10 * math.Log10(mix/sum)
	p.AddedDB = 10 * math.Log10(added/alone)
	p.Difference = math.Sqrt(diff / alone)
	p.Aligned = math.Sqrt(aligned / base)
}

func traceRestrike(key int, m keyMechanics, board board3, target int, train []int, observe func(RestrikeProbe)) {
	for j, name := range []string{"modal", "dwg"} {
		wave := j == 1
		solo, ref := m.repeat(board, wave, 0, target, approach)
		for _, first := range []int{train[0], train[1], target} {
			load := make([]float64, rate)
			tail := board.apply(m.coupledTrace(first, rate, wave, m.strength, m.hammer, load))
			for _, f := range load[rate/10:] {
				if f != 0 {
					panic("first hammer still in contact")
				}
			}
			repeatTimings(m.s.hz, func(ms, phase, delay int) {
				p := RestrikeProbe{Key: key, First: first, Second: target, Solver: name, Hz: m.s.hz, BaseMS: ms, Phase: phase, Delay: delay}
				pair, event := m.repeat(board, wave, first, target, delay)
				p.measure(pair, tail, solo, event, ref)
				observe(p)
			})
		}
	}
}

// Both repeat studies schedule nominal impacts on this same 48 kHz grid.
func repeatTimings(hz float64, visit func(ms, phase, delay int)) {
	for _, ms := range []int{125, 250, 500} {
		for phase := range 16 {
			delay := ms*rate/1000 + int(math.Round(float64(phase)*rate/(16*hz)))
			visit(ms, phase, delay)
		}
	}
}
