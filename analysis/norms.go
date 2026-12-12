package analysis

// Norms carries the normalization scale of every scoring component: the value
// of the raw metric, in its natural unit, that maps to a normalized 1.0.
//
// Norms are per-profile rather than global because the legacy scale and a
// well-calibrated scale are different things and both must exist at once. The
// legacy-v1 profile has to keep the exact constants every tracked report was
// produced with, or those numbers stop meaning anything; a profile that is
// meant to steer an optimizer has to use a scale the observed population
// actually spans, or its largest component saturates and contributes no
// gradient. See the calibration note in weights.go.
//
// The zero value resolves to LegacyNorms, and so does any individual field
// left at zero, so a profile only has to name the scales it deliberately
// changes.
type Norms struct {
	Time, Envelope, Spectral, Decay float64

	PartialLevel, PartialFreq, Tristimulus float64

	// AttackRise and AttackCentroid are the two halves of the composite attack
	// component; see attackNormOf.
	AttackRise, AttackCentroid float64

	DecaySegment float64
}

// LegacyNorms returns the frozen legacy-v1 scales. These are the package-level
// Norm* constants, and they must not change: every score in a tracked
// *.report.json and in assets/thresholds/c4.json was produced with them.
func LegacyNorms() Norms {
	return Norms{
		Time:           NormTime,
		Envelope:       NormEnvelope,
		Spectral:       NormSpectral,
		Decay:          NormDecay,
		PartialLevel:   NormPartialLevel,
		PartialFreq:    NormPartialFreq,
		Tristimulus:    NormTristimulus,
		AttackRise:     NormAttackRise,
		AttackCentroid: NormAttackCentroid,
		DecaySegment:   NormDecaySegment,
	}
}

// CalibratedNorms uses the complete 12-preset C4 population, including
// the clean modal calibration. Render with piano-distance --velocity 118
// --release-after 3.5 at 48 kHz. The eight presets under assets/presets
// and four historical pass outputs (attack, sustain, sustain-constrained,
// inharmonicity, all with zero bridge coupling) gave the following ranges
// before revoicing the DWG fits on 2026-12-12.
//
// time .091–.139, envelope 10.87–30.98 dB, spectral 21.26–37.12 dB,
// decay .486–25.23 dB/s, partial level 10.05–39.57 dB, frequency
// 32.60–53.23 cents, tristimulus .042–1.047, segmented decay 6.34–21.85,
// attack rise .018–10.84 ms and centroid .155–1.675 octaves.
// Retain legacy scales where they give useful headroom, with rounded
// divisors for formerly saturated or overly compressed components.
func CalibratedNorms() Norms {
	return Norms{
		Time: NormTime, Envelope: 40, Spectral: 45, Decay: 30,
		PartialLevel: 50, PartialFreq: 65, Tristimulus: 1.25,
		AttackRise: 15, AttackCentroid: 2, DecaySegment: NormDecaySegment,
	}
}

func calibratedAugustNorms() Norms {
	return Norms{
		Time:           NormTime,
		Envelope:       NormEnvelope,
		Spectral:       80.0,
		Decay:          20.0,
		PartialLevel:   35.0,
		PartialFreq:    70.0,
		Tristimulus:    NormTristimulus,
		AttackRise:     50.0,
		AttackCentroid: 2.0,
		DecaySegment:   NormDecaySegment,
	}
}

// Norm generations. A profile name alone does not determine the score formula:
// the norms a profile carries can be recalibrated, and when they are, a name
// like "decay-v1" silently means something new. Two reports both stamped
// decay-v1 would then look comparable while resting on different scales.
//
// Every scored Metrics therefore records which generation of norms produced it
// alongside the profile name, and the pair - not the name alone - is what makes
// two numbers comparable. A report with no ScoreNorms at all predates this and
// was produced under NormsLegacy for legacy-v1, or under the pre-calibration
// scales for any other profile; either way, re-measure rather than compare.
//
// Recalibrating again means adding a generation, not editing one.
const (
	// NormsLegacy is the frozen legacy-v1 scale. It must never be redefined.
	NormsLegacy = "legacy"
	// NormsCalibrated includes the corrected attack and modal voice.
	NormsCalibrated = "calibrated-2026-12-12"
	NormsAugust     = "calibrated-2026-08-21"
	// NormsCustom marks norms that match no named generation, which happens
	// when a caller builds Weights by hand rather than via WeightsForProfile.
	NormsCustom = "custom"
)

// NormsGeneration names the generation a resolved Norms belongs to.
func NormsGeneration(n Norms) string {
	switch n.resolve() {
	case LegacyNorms():
		return NormsLegacy
	case calibratedAugustNorms():
		return NormsAugust
	case CalibratedNorms():
		return NormsCalibrated
	default:
		return NormsCustom
	}
}

// resolve fills every unset field from LegacyNorms. A norm is a divisor, so a
// zero (or negative, or non-finite) value is never a meaningful setting -
// treating it as "unset" lets a profile name only the scales it changes and
// removes any way to accidentally divide by zero.
func (n Norms) resolve() Norms {
	legacy := LegacyNorms()
	fields := []struct {
		dst *float64
		def float64
	}{
		{&n.Time, legacy.Time},
		{&n.Envelope, legacy.Envelope},
		{&n.Spectral, legacy.Spectral},
		{&n.Decay, legacy.Decay},
		{&n.PartialLevel, legacy.PartialLevel},
		{&n.PartialFreq, legacy.PartialFreq},
		{&n.Tristimulus, legacy.Tristimulus},
		{&n.AttackRise, legacy.AttackRise},
		{&n.AttackCentroid, legacy.AttackCentroid},
		{&n.DecaySegment, legacy.DecaySegment},
	}
	for _, f := range fields {
		if !isFinite(*f.dst) || *f.dst <= 0 {
			*f.dst = f.def
		}
	}
	return n
}
