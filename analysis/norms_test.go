package analysis

import (
	"math"
	"testing"
)

// TestLegacyNormsMatchFrozenConstants pins the legacy scales to the package
// constants. Those constants are what every tracked *.report.json and
// assets/thresholds/c4.json was measured against, so a change here silently
// rewrites recorded history rather than improving anything.
func TestLegacyNormsMatchFrozenConstants(t *testing.T) {
	n := LegacyNorms()
	cases := []struct {
		name      string
		got, want float64
	}{
		{"time", n.Time, 0.25},
		{"envelope", n.Envelope, 30.0},
		{"spectral", n.Spectral, 30.0},
		{"decay", n.Decay, 40.0},
		{"partial_level", n.PartialLevel, 12.0},
		{"partial_freq", n.PartialFreq, 50.0},
		{"tristimulus", n.Tristimulus, 0.5},
		{"attack_rise", n.AttackRise, 20.0},
		{"attack_centroid", n.AttackCentroid, 0.5},
		{"decay_segment", n.DecaySegment, 30.0},
	}
	for _, c := range cases {
		if c.got != c.want {
			t.Errorf("legacy norm %q = %v, want %v (frozen)", c.name, c.got, c.want)
		}
	}
}

// TestNormsResolveFillsUnsetFields covers the "name only what you change"
// contract: a profile that recalibrates one scale must inherit the rest rather
// than dividing by zero.
func TestNormsResolveFillsUnsetFields(t *testing.T) {
	legacy := LegacyNorms()

	if got := (Norms{}).resolve(); got != legacy {
		t.Fatalf("zero Norms resolved to %+v, want legacy %+v", got, legacy)
	}

	partial := Norms{Spectral: 80.0}.resolve()
	if partial.Spectral != 80.0 {
		t.Errorf("explicit spectral norm was overwritten: got %v, want 80", partial.Spectral)
	}
	if partial.Time != legacy.Time || partial.DecaySegment != legacy.DecaySegment {
		t.Errorf("unset fields did not fall back to legacy: %+v", partial)
	}

	// Negative and non-finite values are not meaningful divisors, so they are
	// treated as unset rather than propagated into a NaN score.
	for _, bad := range []float64{-1, math.NaN(), math.Inf(1)} {
		if got := (Norms{Spectral: bad}).resolve().Spectral; got != legacy.Spectral {
			t.Errorf("Norms{Spectral: %v} resolved to %v, want legacy %v", bad, got, legacy.Spectral)
		}
	}
}

// TestComponentsUseProfileNorms is the point of the whole indirection: the same
// metrics scored with a larger norm must yield a smaller normalized value, and
// a component that saturates against the legacy scale must stop saturating
// against a calibrated one.
func TestComponentsUseProfileNorms(t *testing.T) {
	m := Metrics{SpectralRMSEDB: 60.0}

	legacyProfile := Weights{Spectral: 1.0}
	legacySpectral := findComponent(t, Components(m, legacyProfile), ComponentSpectral)
	if legacySpectral.Norm != 1.0 || !legacySpectral.Saturated {
		t.Fatalf("60 dB against the legacy norm of 30 should saturate: norm=%v saturated=%v",
			legacySpectral.Norm, legacySpectral.Saturated)
	}

	calibrated := Weights{Spectral: 1.0, Norms: Norms{Spectral: 80.0}}
	got := findComponent(t, Components(m, calibrated), ComponentSpectral)
	if got.Saturated {
		t.Errorf("60 dB against a norm of 80 must not saturate")
	}
	if want := 60.0 / 80.0; math.Abs(got.Norm-want) > 1e-12 {
		t.Errorf("spectral norm = %v, want %v", got.Norm, want)
	}
	if got.Raw != 60.0 {
		t.Errorf("Raw must stay in its natural unit, got %v", got.Raw)
	}
}

// TestAttackNormUsesProfileNorms covers the composite component, whose halves
// are normalized inside attackNormOf rather than by the generic raw/scale path.
func TestAttackNormUsesProfileNorms(t *testing.T) {
	m := Metrics{
		AttackAvailable:       true,
		AttackRiseDiffMS:      40.0,
		AttackCentroidRMSEOct: 0,
	}
	if got := attackNormOf(m, LegacyNorms()); got != 0.5 {
		t.Fatalf("40 ms against the legacy 20 ms norm saturates its half: got %v, want 0.5", got)
	}
	relaxed := Norms{AttackRise: 80.0}.resolve()
	if want, got := 0.25, attackNormOf(m, relaxed); math.Abs(got-want) > 1e-12 {
		t.Errorf("40 ms against an 80 ms norm should give %v, got %v", want, got)
	}
}

// TestLegacyProfileKeepsFrozenNorms pins the half of the rule that must never
// bend: the legacy profile must never pick up a recalibrated scale, or every
// number recorded in a tracked *.report.json and in assets/thresholds/c4.json
// stops meaning what it says.
func TestLegacyProfileKeepsFrozenNorms(t *testing.T) {
	w, err := WeightsForProfile(ProfileLegacyV1)
	if err != nil {
		t.Fatalf("legacy profile: %v", err)
	}
	if got := w.Norms.resolve(); got != LegacyNorms() {
		t.Errorf("legacy-v1 resolved norms %+v, want %+v", got, LegacyNorms())
	}
}

// TestNonLegacyProfilesUseCalibratedNorms covers the other half of the rule
// recorded in the calibration note: a profile meant to steer an optimizer must
// ship recalibrated norms rather than inheriting the frozen ones.
func TestNonLegacyProfilesUseCalibratedNorms(t *testing.T) {
	for _, name := range Profiles() {
		if name == ProfileLegacyV1 {
			continue
		}
		w, err := WeightsForProfile(name)
		if err != nil {
			t.Fatalf("profile %q: %v", name, err)
		}
		if got := w.Norms.resolve(); got != CalibratedNorms() {
			t.Errorf("profile %q resolved norms %+v, want calibrated %+v", name, got, CalibratedNorms())
		}
	}
}

// The maxima include the re-fitted modal voice.
func TestCalibratedNormsCoverObservedPopulation(t *testing.T) {
	worst := Metrics{
		TimeRMSE: .139, EnvelopeRMSEDB: 30.98, SpectralRMSEDB: 37.12,
		DecayDiffDBPerS: 25.23, PartialLevelRMSEDB: 39.57, PartialFreqRMSECents: 53.24,
		TristimulusDistance: 1.047, DecaySegmentRMSEDBPerS: 21.85,
		AttackAvailable: true, AttackRiseDiffMS: 10.84, AttackCentroidRMSEOct: 1.675,
	}
	for _, name := range Profiles() {
		if name == ProfileLegacyV1 {
			continue // deliberately frozen and known to saturate
		}
		w, err := WeightsForProfile(name)
		if err != nil {
			t.Fatalf("profile %q: %v", name, err)
		}
		for _, c := range Components(worst, w) {
			if c.Weight == 0 {
				continue
			}
			if c.Saturated {
				t.Errorf("profile %q: component %q saturates at its worst observed value %v (norm gives no gradient)",
					name, c.Name, c.Raw)
			}
			t.Logf("profile %-18s %-14s raw=%-9.4g norm=%.3f", name, c.Name, c.Raw, c.Norm)
		}
	}
}

func TestSpectralSaturationAfterRevoice(t *testing.T) {
	if NormsGeneration(calibratedAugustNorms()) != NormsAugust {
		t.Fatal("historical generation lost")
	}
	for _, raw := range []float64{21.256, 31.453, 37.116} {
		m := Metrics{SpectralRMSEDB: raw}
		for _, profile := range []string{ProfileLegacyV1, ProfileDecayV1, ProfileAttackV1} {
			w, err := WeightsForProfile(profile)
			if err != nil {
				t.Fatal(err)
			}
			got := findComponent(t, Components(m, w), ComponentSpectral)
			want := profile == ProfileLegacyV1 && raw >= 30
			if got.Saturated != want {
				t.Errorf("%s at %f dB: saturated=%v, want %v", profile, raw, got.Saturated, want)
			}
		}
	}
}

// TestScoreNormsDistinguishesRecalibratedProfiles is the guard against the
// failure mode that makes a profile name untrustworthy: recalibrating the norms
// behind a name like "decay-v1" changes what its score means while every report
// keeps claiming the same profile. Metrics carries the norm generation as well,
// so the two are distinguishable after the fact.
func TestScoreNormsDistinguishesRecalibratedProfiles(t *testing.T) {
	ref, cand := normsProbeSignals()

	for _, tc := range []struct {
		profile string
		want    string
	}{
		{ProfileLegacyV1, NormsLegacy},
		{ProfileBalancedV2, NormsCalibrated},
		{ProfileAttackV1, NormsCalibrated},
		{ProfileDecayV1, NormsCalibrated},
		{ProfileInharmonicityV1, NormsCalibrated},
	} {
		w, err := WeightsForProfile(tc.profile)
		if err != nil {
			t.Fatalf("profile %q: %v", tc.profile, err)
		}
		m := CompareWithWeights(ref, cand, 48000, w)
		if m.ScoreProfile != tc.profile {
			t.Errorf("profile %q: ScoreProfile = %q", tc.profile, m.ScoreProfile)
		}
		if m.ScoreNorms != tc.want {
			t.Errorf("profile %q: ScoreNorms = %q, want %q", tc.profile, m.ScoreNorms, tc.want)
		}
	}

	// Hand-built weights that match no named generation must say so rather
	// than borrowing a label they did not earn.
	custom := DefaultWeights()
	custom.Norms = Norms{Spectral: 55.0}
	if got := NormsGeneration(custom.Norms); got != NormsCustom {
		t.Errorf("hand-built norms reported generation %q, want %q", got, NormsCustom)
	}
}

// normsProbeSignals returns a reference/candidate pair that is good enough to
// score - the values do not matter here, only the stamped labels do.
func normsProbeSignals() (ref, cand []float64) {
	const n = 48000
	ref = make([]float64, n)
	cand = make([]float64, n)
	for i := range ref {
		t := float64(i) / 48000.0
		env := math.Exp(-3.0 * t)
		ref[i] = env * math.Sin(2*math.Pi*261.63*t)
		cand[i] = env * math.Sin(2*math.Pi*263.0*t) * 0.9
	}
	return ref, cand
}

func findComponent(t *testing.T, comps []Component, name string) Component {
	t.Helper()
	for _, c := range comps {
		if c.Name == name {
			return c
		}
	}
	t.Fatalf("component %q not found", name)
	return Component{}
}
