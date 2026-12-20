package coupling

import "math"

// FlightResult describes the end of upward hammer travel, either at the
// first stationary wire or at the apex of a missed strike.
type FlightResult struct {
	Hit         bool
	Speed       float64 // impact speed in m/s, zero on a miss
	Time        float64 // seconds since let-off
	Rise        float64 // hammer head travel in metres
	Sensitivity float64 // impact speed derivative w.r.t. release speed, zero sentinel on misses
}

func flightBarrier(speed, gap, gravity float64) float64 {
	if !(speed >= 0 && gap >= 0 && gravity >= 0) || math.IsInf(speed+gap+gravity, 1) {
		panic("invalid hammer flight")
	}
	return 2 * gravity * gap
}

// Flight predicts a grand hammer's free flight from release speed in m/s,
// distance to the nearest wire in metres and constant effective downward
// acceleration in m/s². Touching the wire at zero speed counts as a miss.
// With zero speed and zero acceleration a stationary miss is immediate.
// On a hit, feed only the remaining kinetic energy to the contact solver.
func Flight(speed, gap, gravity float64) FlightResult {
	barrier := flightBarrier(speed, gap, gravity)
	if speed == 0 {
		return FlightResult{}
	}
	if speed <= math.Sqrt(barrier) {
		t := speed / gravity
		return FlightResult{Time: t, Rise: min(gap, 0.5*speed*t)}
	}
	impact := math.Sqrt(math.FMA(speed, speed, -barrier))
	// Average speed avoids subtractive cancellation at high speeds and
	// remains valid with no deceleration.
	return FlightResult{
		Hit:         true,
		Speed:       impact,
		Time:        2 * gap / (speed + impact),
		Rise:        gap,
		Sensitivity: speed / impact,
	}
}

// ReleaseSpeed gives the launch speed required for a requested nonnegative
// impact speed, in the same SI units as Flight. Zero returns the threshold
// for contact. A positive launch margin is needed for a sounding strike.
func ReleaseSpeed(impact, gap, gravity float64) float64 {
	return math.Sqrt(math.FMA(impact, impact, flightBarrier(impact, gap, gravity)))
}
