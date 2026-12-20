package calreport

import (
	"fmt"
	"math"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const feltPower = 3.95

type law struct {
	power, loss float64
	name        string
}

type motion struct{ x, v, memory float64 }

func (a motion) advance(b motion, h float64) motion {
	return motion{a.x + h*b.x, a.v + h*b.v, a.memory + h*b.memory}
}

func (l law) rates(a motion, scale float64) motion {
	const epsilon, tau = .992, .002
	x := max(a.x, 0)
	switch l.name {
	case "memory":
		z := math.Pow(x, feltPower)
		return motion{a.v, -scale * (z - epsilon*a.memory), (z - a.memory) / tau}
	case "tangent":
		force := math.Pow(x, feltPower-1) * ((1-epsilon)*a.x + epsilon*tau*feltPower*a.v)
		return motion{a.v, -scale * force, 0}
	default:
		force := math.Pow(x, l.power) * (1 + l.loss*a.v/(1+abs(a.v)))
		return motion{a.v, -scale * force, 0}
	}
}

type pulse struct{ duration, depth, rebound float64 }

// Integrate the rigid hammer until release using fourth-order Runge-Kutta.
// Distances are mm, times ms and stiffness is normalized by mass.
func (l law) pulse(scale, speed, step float64) pulse {
	a := motion{v: speed}
	var depth float64
	for i := range int(100 / step) {
		b := l.rates(a, scale)
		c := l.rates(a.advance(b, step/2), scale)
		d := l.rates(a.advance(c, step/2), scale)
		e := l.rates(a.advance(d, step), scale)
		a.x += step * (b.x + 2*c.x + 2*d.x + e.x) / 6
		a.v += step * (b.v + 2*c.v + 2*d.v + e.v) / 6
		a.memory += step * (b.memory + 2*c.memory + 2*d.memory + e.memory) / 6
		depth = max(depth, a.x)
		if a.v < 0 && l.rates(a, scale).v >= 0 {
			return pulse{float64(i+1) * step, depth, -a.v / speed}
		}
	}
	kit.Assert(false, "no release within 100 ms")
	return pulse{}
}

func (l law) calibrate() float64 {
	low, high := .01, 1e5
	for range 24 {
		scale := math.Sqrt(low * high)
		if l.pulse(scale, 1, .0005).duration > 2 {
			low = scale
		} else {
			high = scale
		}
	}
	return math.Sqrt(low * high)
}

func feltEvidence(args []string) {
	kit.Assert(len(args) <= 1, "expected optional sensor folder")
	for _, p := range []float64{2, 2.5, 3} {
		x := math.Pow((p+1)/2, 1/(p+1))
		t := 2 * x * math.Sqrt(math.Pi) * math.Gamma(1+1/(p+1)) / math.Gamma(.5+1/(p+1))
		v := law{power: p}.pulse(1, 1, .0005)
		kit.Assert(abs(v.duration-t) <= .00051 && abs(v.depth-x) < 1e-6 && abs(v.rebound-1) < 1e-9, "elastic check failed")
	}
	memory := law{name: "memory"}
	anchor := memory.calibrate()
	for _, l := range []law{{2, .5, ""}, {2.5, .5, ""}, {3, .5, ""}, {feltPower, .5, ""}, memory, {name: "tangent"}} {
		scale, name := anchor, l.name
		if name == "" {
			scale = l.calibrate()
			name = "(" + str(l.power) + ", 0.5)"
		}
		fmt.Printf("%s scale %.6g\n", name, scale)
		for i, speed := range []float64{.74, 1, 1.31, .2, .1, .03} {
			observed := []string{"2.5", "2.0", "1.7", "None", "None", "None"}[i]
			a, b := l.pulse(scale, speed, .0005), l.pulse(scale, speed, .00025)
			kit.Assert(abs(a.duration-b.duration) <= .00051 &&
				abs(a.depth-b.depth) <= 1e-6 &&
				abs(a.rebound-b.rebound) <= 1e-6 &&
				b.rebound > 0 &&
				b.rebound <= 1, "unresolved pulse")
			if l.name == "tangent" {
				ref := memory.pulse(scale, speed, .00025)
				kit.Assert(abs(b.duration/ref.duration-1) <= .005 &&
					abs(b.depth/ref.depth-1) <= .0005 &&
					abs(b.rebound/ref.rebound-1) <= .0005, "unexpected approximation error")
			} else if speed == 1 {
				kit.Assert(abs(b.duration-2) <= .001, "anchor mismatch")
			}
			fmt.Printf("  %.2f m/s  %.5f ms  %.5f mm  rebound %.4f  observed ms %s\n", speed, b.duration, b.depth, b.rebound, observed)
		}
	}
	if len(args) == 1 {
		feltAction(args[0])
	}
}

func width(hammer samples, i, ms int, baseline float64) float64 {
	n := 20 * ms
	area := make(samples, 2*n+1)
	var sum float64
	for j, a := range hammer[i-n : i+n+1] {
		sum += max(0, a-baseline)
		area[j] = sum
	}
	crossing := func(f float64) float64 {
		target := f * sum
		last := 0.
		for j, x := range area {
			if x >= target {
				return (float64(j) + (target-last)/(x-last)) / 20
			}
			last = x
		}
		kit.Assert(false, "no crossing")
		return 0
	}
	return crossing(.9) - crossing(.1)
}

func feltAction(dir string) {
	var usable []samples
	for run := 1; run <= 4; run++ {
		key, hammer, hits := sensors(dir, run)
		n := 0
		for _, i := range hits {
			v := hammer[i-100 : i+101]
			if max(abs(v.min()), v.max()) > 491 {
				continue
			}
			n++
			usable = append(usable, samples{stroke(key, hammer, i, 50, 6500, true)[1], hammer[i], width(hammer, i, 4, 0), width(hammer, i, 3, 0), width(hammer, i, 5, 0), width(hammer, i, 4, 9.81)})
		}
		fmt.Println("run, pulses, within nominal range", run, len(hits), n)
	}
	slices.SortFunc(usable, func(a, b samples) int { return slices.Compare(a, b) })
	fmt.Println("medians: velocity, peak, width (±4 ms, ±3 ms, ±5 ms, ±4 ms minus g)")
	half := len(usable) / 2
	for _, g := range [][]samples{usable[:half], usable[half:]} {
		fmt.Println(len(g), medians(g, 4))
	}
}
