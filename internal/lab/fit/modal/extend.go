package modal

import "fmt"

// Extend adds modes to an existing single-strike basis without moving
// its poles. Input amplitudes use Fit's opening-RMS convention. Callers
// can re-solve amplitudes across the whole basis after each expansion.
func Extend(x []float64, seed []Pole, count int, minHz float64) ([]Pole, error) {
	if len(x) < sr/5 || count <= len(seed) || !(minHz > 0 && minHz < maxHz) {
		return nil, fmt.Errorf("invalid basis extension")
	}
	s := solver{layers: 1, searchHz: minHz, minHz: minHz}
	if err := s.initialize([][]float64{x}, len(x)); err != nil {
		return nil, err
	}
	poles := make([]Pole, 0, count)
	for _, p := range seed {
		if len(p.X) != 1 || len(p.Y) != 1 || !(p.Hz > 0 && p.Hz < sr/2 && p.Rate > 0) {
			return nil, fmt.Errorf("invalid seed pole")
		}
		s.add(p, -1)
		poles = append(poles, p)
	}
	for len(poles) < count {
		batch, err := s.pick(min(7, count-len(poles)))
		if err != nil {
			return nil, err
		}
		if len(batch) == 0 {
			return nil, fmt.Errorf("no peaks after %d modes", len(poles))
		}
		for _, p := range batch {
			s.improve(&p, 6)
			poles = append(poles, p)
		}
	}
	return poles, nil
}
