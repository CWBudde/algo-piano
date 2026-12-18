package hybrid

import "fmt"

// Render adds a single unlayered fitted response at the bank rate, off the audio thread.
func Render(dst []float64, delay, count int, poles []Pole) error {
	if delay < 8 || delay > 2048 || count < 1 || count > maxBins || len(poles) != count+corrections {
		return fmt.Errorf("invalid hybrid dimensions")
	}
	for _, p := range poles {
		if !(p.Hz > 0 && p.Hz < Rate/2 && p.Loss > 0 && p.Loss < 10000) {
			return fmt.Errorf("invalid hybrid pole")
		}
	}
	l := layer{delay: delay}
	l.prepare(poles, count)
	var s stream
	s.start(&l, 1)
	for len(dst) > 0 {
		n := min(len(dst), quantum)
		s.add(dst[:n])
		dst = dst[n:]
	}
	return nil
}
