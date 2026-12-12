//go:build offline

package piano

import "fmt"

// ContactStats integrates a single isolated strike before the audio mix
// and before independent attack noise. The model force units are uncalibrated.
type ContactStats struct {
	DurationMS float64 `json:"duration_ms"`
	Impulse    float64 `json:"force_seconds"`
}

type contactState struct{ displacement float32 }
type contactStudy struct {
	steps int
	stats *ContactStats
}

// StudyContact enables an isolated DWG strike measurement before NoteOn.
// Zero observes the production contact law, 1, 2 and 4 include string motion.
func (p *Piano) StudyContact(steps int) (*ContactStats, error) {
	if steps != 0 && steps != 1 && steps != 2 && steps != 4 {
		return nil, fmt.Errorf("invalid contact substeps %d", steps)
	}
	if p.ringing.StringModel() == StringModelModal {
		return nil, fmt.Errorf("contact feedback requires DWG")
	}
	stats := &ContactStats{}
	p.hammerExciter.contactStudy = contactStudy{steps, stats}
	return stats, nil
}

func (h *HammerExciter) contactStep(bank *StringBank, ev *hammerStrike) float32 {
	hammer := ev.hammer
	if h.stats == nil {
		return hammer.Step(0)
	}
	if h.steps == 0 {
		force := hammer.Step(0)
		h.stats.DurationMS += 1000 / float64(h.sampleRate)
		h.stats.Impulse += float64(force) / float64(h.sampleRate)
		return force
	}
	if hammer.contactSamples == 0 {
		// Preserve the production duration bounds in seconds, including their
		// audio-rate rounding. Only the local update interval changes.
		hammer.sampleRate *= float32(h.steps)
		hammer.contactMaxSamples *= h.steps
		hammer.contactMinSamples *= h.steps
		hammer.releaseSamples *= h.steps
	}

	// Read the same slot that InjectForceAtPosition will update. Treat its
	// normalized amplitude as velocity, with the hammer load shared equally
	// across the unison. Hold the incoming wave during this audio frame.
	g := bank.Group(ev.note)
	if g == nil || len(g.strings) == 0 {
		hammer.inContact = false
		return 0
	}
	count := float32(len(g.strings))
	var incoming float32
	for _, s := range g.strings {
		pos := (s.writePos + s.injectionOffset(ev.strikePos)) % len(s.delayLine)
		incoming += s.delayLine[pos] / count
	}
	var sum float32
	for i := 0; i < h.steps && hammer.InContact(); i++ {
		force := hammer.Step(ev.displacement)
		// ProcessSample writes 0.2 * mean force to every guide once. The same
		// response integrated locally gives the next substep its indentation.
		ev.displacement += (incoming + hammerForceScale*force) / (count * hammer.sampleRate)
		sum += force
		h.stats.DurationMS += 1000 / float64(hammer.sampleRate)
		h.stats.Impulse += float64(force) / float64(hammer.sampleRate)
	}
	// A separation mid-frame contributes zero for all remaining substeps.
	return sum / float32(h.steps)
}
