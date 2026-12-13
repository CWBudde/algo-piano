//go:build !offline

package piano

type contactState struct{} //nolint:unused // Zero-size counterpart to the offline-only state.
type contactStudy struct{} //nolint:unused // Zero-size counterpart to the offline-only study.

func (*HammerExciter) contactStep(_ *StringBank, ev *hammerStrike) float32 {
	return ev.hammer.Step(0)
}
