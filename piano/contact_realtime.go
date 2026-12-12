//go:build !offline

package piano

type contactState struct{}
type contactStudy struct{}

func (*HammerExciter) contactStep(_ *StringBank, ev *hammerStrike) float32 {
	return ev.hammer.Step(0)
}
