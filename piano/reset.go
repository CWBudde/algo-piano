package piano

// Reset silences all notes, pedals, pending strikes and convolution tails.
// It retains the instrument's calibration, IRs and render buffers.
func (p *Piano) Reset() {
	*p.keys = keyStateTracker{}
	p.softPedal = false
	p.sustainAmount = 0
	h := p.hammerExciter
	h.softPedal = false
	h.pending = 0
	for i, strikes := range h.active {
		clear(strikes)
		h.active[i] = strikes[:0]
	}
	p.keyOffNoise = newMechanicalBurst(p.sampleRate, .025, 2200, 0x729ea182)
	p.pedalNoise = newMechanicalBurst(p.sampleRate, .060, 500, 0x51d4a961)
	p.bodyConvolver.Reset()
	p.roomConvolver.Reset()
	if r := p.resonance; r != nil {
		r.dcPrevIn, r.dcPrevOut, r.lpState = 0, 0, 0
	}
	p.ringing.bank.reset()
}

func (sb *StringBank) reset() {
	if sb.hybrid != nil {
		for _, n := range sb.activeNotes {
			sb.hybrid[n].level, sb.hybrid[n].tail = 0, 0
		}
	}
	sb.activeNotes = sb.activeNotes[:0]
	sb.resonancePending = false
	sb.prevMix = 0
	if sb.board != nil {
		clear(sb.board.state[:])
	}
	for note := sb.minNote; note <= sb.maxNote; note++ {
		sb.active[note] = false
		sb.sampleOut[note] = 0
		if sb.receivers != nil {
			sb.receivers[note].clear()
		}
		sb.attackAge[note] = 0
		sb.fittedAttack[note] = 0
		sb.upper[note].stop()
		if tail := sb.fittedTails[note]; tail != nil {
			tail.active = false
		}
		var filters []noteResonator
		switch g := sb.activeGroup(note).(type) {
		case *RingingStringGroup:
			g.keyDown, g.sustainAmount, g.active, g.quietBlocks, g.resonanceEnergized = false, 0, false, 0, false
			g.updateDamperState()
			filters = g.resFilters
			clear(g.stringOut)
			for _, s := range g.strings {
				clear(s.delayLine)
				s.writePos, s.loopState = 0, 0
				s.shelfState = 0
				s.phaseX, s.phaseY = 0, 0
				clear(s.dispersionAPX[:])
				clear(s.dispersionAPY[:])
				s.dispersionX1, s.dispersionX2, s.dispersionY1, s.dispersionY2 = 0, 0, 0, 0
				s.dcBlockX1, s.dcBlockY1 = 0, 0
			}
		case *ModalStringGroup:
			g.keyDown, g.sustainAmount, g.active, g.quietBlocks, g.resonanceEnergized = false, 0, false, 0, false
			g.updateDamperState()
			filters = g.resFilters
			clear(g.stringOut)
			clear(g.re)
			clear(g.im)
			// The fitted vector kernel stores calibration weights in acc.
			if !g.vectorFit {
				clear(g.acc)
			}
			g.resonanceDrive, g.flushAge = 0, 0
		}
		for i := range filters {
			filters[i].y1, filters[i].y2 = 0, 0
		}
	}
}
