package coupling

import (
	"math"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/prediction/physical"
)

func TestFlightBoundary(t *testing.T) {
	const gap, g = .002, 10.
	for _, u := range []float64{0, .1, math.Nextafter(.2, 0), .2} {
		f := Flight(u, gap, g)
		if f.Hit || f.Speed != 0 || f.Sensitivity != 0 || f.Time != u/g ||
			math.Abs(f.Rise-u*u/(2*g)) > 1e-18 {
			t.Fatalf("release %g, expected apex, got %+v", u, f)
		}
	}
	above := Flight(math.Nextafter(.2, 1), gap, g)
	if !above.Hit || !(above.Speed > 0 && above.Time < .02 && above.Sensitivity > 1) {
		t.Fatal("first release above threshold", above)
	}
	f := Flight(.25, gap, g)
	if !f.Hit || math.Abs(f.Speed-.15) > 1e-15 || math.Abs(f.Time-.01) > 1e-15 {
		t.Fatal(f)
	}
	noGravity := Flight(1, gap, 0)
	if noGravity != (FlightResult{Hit: true, Speed: 1, Time: gap, Rise: gap, Sensitivity: 1}) ||
		Flight(1, 0, g) != (FlightResult{Hit: true, Speed: 1, Sensitivity: 1}) ||
		Flight(0, gap, 0) != (FlightResult{}) {
		t.Fatal("degenerate flight")
	}
}

func TestFlightLedger(t *testing.T) {
	// Check the event in position, momentum and energy independently.
	const mass = .008
	var residual float64
	for _, g := range []float64{0, 9.81, 12} {
		for _, d := range []float64{0, .0254 / 32, .0012, .0254 / 16, .003} {
			threshold := ReleaseSpeed(0, d, g)
			if Flight(threshold, d, g).Hit {
				t.Fatal("threshold strike")
			}
			for j := range 7001 {
				u := float64(j) / 1000
				f := Flight(u, d, g)
				if f.Hit != (u > threshold) || f.Rise > d || f.Speed > u ||
					!(math.Abs(f.Rise-(u-.5*g*f.Time)*f.Time) <= 1e-16 &&
						math.Abs(f.Speed-(u-g*f.Time)) <= 2e-15) {
					t.Fatalf("g %g, gap %g, speed %g, result %+v", g, d, u, f)
				}
				if f.Hit && (f.Rise != d || math.Abs(ReleaseSpeed(f.Speed, d, g)-u) > 2e-15) {
					t.Fatal("inverse flight", f)
				}
				residual = max(residual, mass*math.Abs(.5*u*u-.5*f.Speed*f.Speed-g*f.Rise))
			}
		}
	}
	t.Logf("maximum flight energy residual %.4g J", residual)
	if !(residual < 1e-15) {
		t.Fatal("energy drift")
	}
}

func TestFlightSensitivity(t *testing.T) {
	const g, d, du, dd = 9.81, .0012, 1e-7, 1e-9
	for _, u := range []float64{.154, .16, .2, .5, 1, 3, 5} {
		f := Flight(u, d, g)
		h := Flight(u+du, d, g)
		l := Flight(u-du, d, g)
		speed := (h.Speed - l.Speed) / (2 * du)
		delay := (h.Time - l.Time) / (2 * du)
		gap := (Flight(u, d+dd, g).Speed - Flight(u, d-dd, g).Speed) / (2 * dd)
		if !f.Hit || !(math.Abs(speed/f.Sensitivity-1) < 1e-7 &&
			math.Abs(delay*f.Speed/f.Time+1) < 1e-7 && math.Abs(gap*f.Speed/g+1) < 1e-6) {
			t.Fatalf("release %g, speed %g, delay %g, gap %g", u, speed, delay, gap)
		}
	}
}

func TestFlightInvalid(t *testing.T) {
	for _, bad := range []float64{-1, math.Inf(1), math.NaN()} {
		for i := range 3 {
			x := [3]float64{.2, .001, 9.81}
			x[i] = bad
			func() {
				defer func() {
					if recover() == nil {
						t.Errorf("accepted %v", x)
					}
				}()
				Flight(x[0], x[1], x[2])
			}()
		}
	}
}

func TestFlightContact(t *testing.T) {
	const g, gap, mass = 9.81, .0012, .008
	k := physical.CampaignKey{Key: 60, Count: 3, Hz: 262, B: .0003, Base: 1,
		Position: .12, Stiffness: 16e9, RateLoss: .5, Mass: mass, Top: 4, Exponent: 1}
	for _, u := range []float64{.154, .18, .5, 1, 4} {
		f := Flight(u, gap, g)
		if !f.Hit {
			t.Fatal("expected contact at", u)
		}
		input := .5 * mass * u * u
		rise := mass * g * gap
		for _, collisionG := range []float64{0, g} {
			_, _, a := ImpactPanel([]physical.CampaignKey{k}, 0, f.Speed, collisionG, gap,
				Pilot(2.56)[:2], [][]float64{{.6, .3}}, 0, []float64{ScaleMass(k.Key)}, true)
			// Potential is relative to first contact. The rebound can recover
			// the energy spent on the initial rise when gravity stays active.
			residual := input - rise - a.Potential - a.Rebound - a.FeltLoss - a.FeltStored - a.Stored - a.Lost
			if !(math.Abs(input-rise-a.Input) < 1e-15 && math.Abs(residual) < 1e-10 &&
				a.Work > 0 && a.FeltStored == 0 && a.MaxResidual < 1e-10 &&
				(collisionG == 0 || a.Potential <= -rise)) {
				t.Fatal(u, collisionG, residual, a)
			}
			t.Logf("release %.3f m/s, collision g %.2f m/s², kinetic %.9g J, rise %.9g J, contact %.9g J, residual %.3g J",
				u, collisionG, input, rise, a.Input, residual)
		}
	}
}

func TestFlightReport(t *testing.T) {
	const g = 9.81
	for _, d := range []float64{.0254 / 32, .0012, .0254 / 16} {
		threshold := ReleaseSpeed(0, d, g)
		t.Logf("gap %.5f mm, threshold %.6f m/s, apex %.3f ms", d*1000, threshold, 1000*threshold/g)
		for _, u := range []float64{.15, .18, .2, .5, 1, 2, 4} {
			f := Flight(u, d, g)
			t.Logf("release %.2f m/s, hit %t, impact %.4f m/s, %.3f ms, %.2f%% kinetic",
				u, f.Hit, f.Speed, f.Time*1000, 100*f.Speed*f.Speed/(u*u))
		}
	}
	// Published Steinway regressions in Goebl et al. (2005), Table I.
	// Assume release at maximum hammer speed for this timing comparison.
	for _, u := range []float64{2, 3, 4} {
		for _, ms := range []float64{1.63 * math.Pow(u, -1.403), 3.04 * math.Pow(u, -1.581)} {
			time := ms * .001
			d := (u - .5*g*time) * time
			if math.Abs(Flight(u, d, g).Time-time) > 1e-15 {
				t.Fatal("timing inversion")
			}
			t.Logf("peak %.0f m/s, regression %.3f ms, implied gap %.3f mm", u, ms, d*1000)
		}
	}
	// Margin for a hypothetical MIDI 1 strike at top speed 4 m/s.
	const gap = .0012
	for _, exp := range []float64{.75, 1, 1.25} {
		v := 4 * math.Pow(1./127, exp)
		u := ReleaseSpeed(v, gap, g)
		margin := v * v / (2 * g)
		if !Flight(u, gap+.999*margin, g).Hit || Flight(u, gap+1.001*margin, g).Hit {
			t.Fatal("regulation sensitivity")
		}
		t.Logf("exponent %.2f, target %.6f m/s, release %.6f m/s, margin %.2f µm",
			exp, v, u, margin*1e6)
	}
}
