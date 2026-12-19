package piano

import (
	"fmt"
	"math"
	"math/cmplx"

	"github.com/cwbudde/algo-piano/dynamics"
	"github.com/cwbudde/algo-piano/internal/physicalfit"
)

// NewFittedPiano builds the web instrument from the validated Steinway bank.
func NewFittedPiano(rate, voices int, p *Params, modes int) (*Piano, error) {
	return NewFittedPianoWithSound(rate, voices, p, modes, "steinway")
}

// NewFittedPianoWithSound selects "steinway", "salamander", "kawai-grand", "meta-upright" or "yamaha-c3".
// "rhodes" uses DWG with transposed outer keys.
// Native ranges extending beyond C3–B5 select the full A0–C8 calibration.
// Each engine owns its control-dependent copy of the modal coefficients.
func NewFittedPianoWithSound(rate, voices int, p *Params, modes int, sound string) (*Piano, error) {
	if p == nil || p.MinNote < 21 || p.MaxNote > 108 || p.MinNote > p.MaxNote || rate < 32000 {
		return nil, fmt.Errorf("the physical fit requires keys in A0–C8 and at least 32 kHz")
	}
	notes, err := physicalfit.Bank(string(p.StringModel), sound, modes, sound != "rhodes" && (p.MinNote < 48 || p.MaxNote > 83))
	if err != nil {
		return nil, err
	}
	cfg := *p
	cfg.fit = notes
	if sound != "rhodes" {
		cfg.Rhodes = nil
	} else {
		cfg.fit = make(map[int]*physicalfit.Note, 88)
		s := cfg.Rhodes
		if s == nil {
			s = &RhodesSettings{Attack: 1, Decay: 1, Release: 1}
		}
		if err := s.Validate(); err != nil {
			return nil, err
		}
		// Copy before editing. The cached DWG bank is shared by all engines.
		gain := math.Pow(10, s.BarkDB/20)
		for key := p.MinNote; key <= p.MaxNote; key++ {
			root := max(48, min(key, 83))
			v := *notes[root]
			if key != root {
				// Retune the three loops and their strike harmonics together.
				ratio := math.Exp2(float64(key-root) / 12)
				for i := range v.Loops {
					v.Loops[i][0] *= ratio
				}
				for i := range v.Hz {
					v.Hz[i] *= ratio
				}
			}
			for i := range v.Loops {
				v.Attack[i] *= s.Attack
				v.Loops[i][1] /= s.Decay
				// Each loop has 12 complex orders. Preserve its fundamental.
				for j := 2; j < 24; j++ {
					v.Force[2][24*i+j] *= gain
				}
			}
			cfg.fit[key] = &v
		}
	}
	switch cfg.BridgeMode {
	case "", BridgeParallel:
	case BridgePassive, BridgeUncoupled:
		cfg.ResonanceEnabled = false
		cfg.CouplingEnabled = false
		cfg.UnisonCrossfeed = 0
		cfg.BridgeCoupling = 0
		if cfg.BridgeMode == BridgePassive && cfg.boardFit.strength == 0 {
			cfg.boardFit = instrumentBridge(sound, cfg.StringModel)
		}
	default:
		return nil, fmt.Errorf("unknown fitted bridge %q", cfg.BridgeMode)
	}
	engine := NewPiano(rate, voices, &cfg)
	engine.Response = dynamics.New(sound, string(cfg.StringModel))
	return engine, nil
}

func (sb *StringBank) calibrate(p *Params) {
	sb.calibrated = true
	if p.ResonanceEnabled {
		sb.receivers = new([128]fittedReceiver)
	}
	sr := float64(sb.sampleRate)
	releaseLoss := 33.
	if p.Rhodes != nil {
		releaseLoss /= p.Rhodes.Release
	}
	for n, v := range p.fit {
		if n < sb.minNote || n > sb.maxNote {
			continue
		}
		sb.upper[n].scatter = 0
		sb.upper[n].n = 0
		if sb.stringModel == StringModelDWG {
			if sb.receivers != nil {
				sb.receivers[n].tune(v, sb.stringModel, sr, v.Hz[0])
			}
			for i, s := range sb.groups[n].strings {
				loop := v.Loops[i]
				freq, loss, treble, b := loop[0], loop[1], loop[2], loop[3]
				if p.BridgeMode == BridgePassive {
					loss *= p.boardFit.loss(n)
				}
				freq += (freq - v.Hz[0]) * float64(p.UnisonDetuneScale-1)
				treble *= float64(p.HighFreqDamping / float32(.05))
				s.f0 = float32(freq)
				s.dispersionCoeff = 0
				s.damperReflection = float32(math.Exp(-(loss + releaseLoss) / freq))
				// Match the group delay and loss of the one-pole filter across sample rates.
				ratio := sr / 48000
				z := treble * (ratio * ratio)
				a := 2 * z / (1 + 2*z + math.Sqrt(1+4*z))
				s.SetLoopLoss(float32(math.Exp(-loss/freq)), float32(a))
				s.fitShelf(freq, sr, v.Spread[i]*float64(p.HighFreqDamping/.05))
				s.fitDispersion(freq, sr, b, v.Dispersive)
			}
			continue
		}
		g := sb.modalGroups[n]
		for i := range g.gains {
			for j := g.modeStart[i]; j < g.modeStart[i+1]; j++ {
				a := &v.Poles[j]
				// Scale the spread of each unison around its group centre.
				offset := float64(i) - float64(len(g.gains)-1)*.5
				a.Hz *= math.Exp2(offset * float64(p.UnisonDetuneScale-1) * 1.8 / 1200)
				if p.BridgeMode == BridgePassive {
					a.Rate *= p.boardFit.loss(n)
				}
				a.Rate *= float64(p.ModalUndampedLoss)
				scale := float64(p.ModalExcitation) * math.Pow(max(1., a.Hz/float64(g.f0)), .5-float64(p.ModalGainExponent))
				for l := range a.X {
					a.X[l] *= scale
					a.Y[l] *= scale
				}
				w := 2 * math.Pi * a.Hz / sr
				g.cosW[j], g.sinW[j] = float32(math.Cos(w)), float32(math.Sin(w))
				g.decayUndamped[j] = float32(math.Exp(-a.Rate / sr))
				g.decayDamped[j] = float32(math.Exp(-(a.Rate + 33*float64(p.ModalDampedLoss)) / sr))
				g.gain[j] = 1 / math32sqrt(float32(max(1., a.Hz/float64(g.f0))))
				g.order[j] = max(1, int32(math.Round(a.Hz/float64(g.f0))))
			}
		}
		if sb.receivers != nil {
			sb.receivers[n].tune(v, sb.stringModel, sr, float64(g.f0))
		}
		g.fillShapeVector(g.shapeRes, modalResonanceStrikePos)
		g.fillShapeVector(g.shapeCoup, modalCouplingStrikePos)
		if len(g.order)%len(g.gains) == 0 && vectorAvailable(len(g.order)/len(g.gains)) {
			// The vector kernel owns the group storage directly. Reuse the
			// otherwise idle accumulator for precomputed resonance weights.
			sb.modalArena = nil
			g.vectorFit = true
			for i, order := range g.order {
				if p.BridgeMode == BridgePassive {
					// Undo the vector kernel's legacy 0.55 force scale.
					g.acc[i] = g.gain[i] / .55
				} else {
					g.acc[i] = g.shapeRes[i] / float32(order)
				}
			}
		}
		g.updateDamperState()
	}
}
func math32sqrt(x float32) float32 { return float32(math.Sqrt(float64(x))) }

// Both engines use the 48 kHz calibration as the default at other rates.
func strikeAdjustment(v *physicalfit.Note, vel int, sr float64) float64 {
	if sr == 44100 && v.Adjust44[vel] > 0 {
		return v.Adjust44[vel]
	}
	if v.Adjust[vel] > 0 {
		return v.Adjust[vel]
	}
	return 1
}

func (ev *hammerStrike) prepareFit(h *HammerExciter, vel int, gain float64) {
	v := h.params.fit[ev.note]
	sr := float64(h.sampleRate)
	hammer := ev.hammer
	vel = max(1, min(127, vel))
	duration := .00095 * math.Pow(200/float64(midiNoteToFreq(ev.note)), .48) * (1.23 - .45*float64(vel)/127)
	if h.params.StringModel == StringModelDWG {
		duration = .00095 * math.Pow(200/v.Hz[0], .48) * (1.23 - .45*float64(vel)/127) * .72
	}
	makePulse := func(hammer *Hammer, duration float64) []float32 {
		hammer.contactMaxSamples = max(6, int(math.Ceil(duration*sr)))
		hammer.releaseSamples = 0
		pulse := make([]float32, hammer.contactMaxSamples)
		var sum float32
		for i := range pulse {
			t := min(1., max(0., 3*(1-float64(i+1)/(duration*sr))))
			pulse[i] = hammer.Step(0) * float32(t*t*(3-2*t))
			sum += pulse[i]
		}
		if sum <= 0 {
			return nil
		}
		for i := range pulse {
			pulse[i] /= sum
		}

		return pulse
	}
	pulse := makePulse(hammer, duration*float64(h.params.HammerContactTimeScale))
	// Apply dynamics after hammer normalization, leaving the reference pulse intact.
	if gain != 1 {
		for i := range pulse {
			pulse[i] *= float32(gain)
		}
	}
	if len(pulse) == 0 {
		return
	}
	if h.params.StringModel == StringModelDWG {
		ev.prepareSpatial(v, vel, sr, pulse)
		return
	}
	// Reference contact uses only the calibrated default hammer. Changes
	// to felt stiffness, hardness or velocity scale remain audible.
	nominal := makePulse(NewHammer(h.sampleRate, vel), duration)
	ev.pulse = pulse
	j := 0
	t := max(0., float64(vel-32)/48)
	if vel > 80 {
		j = 1
		t = float64(vel-80) / 47
	}
	level := min(1., float64(vel)/32) * strikeAdjustment(v, vel, sr)
	levels := [3]float64{.26, .55, 1}
	a, b := (1-t)*levels[j], t*levels[j+1]
	level *= (a + b) / math.Sqrt(a*a+b*b+2*a*b*v.Corr[j])
	ev.modalWeights = make([]complex64, len(v.Poles))
	for i, p := range v.Poles {
		// Rotate through the relative recording delay when interpolating.
		// The anchor layers recover exactly their measured complex phases.
		delta := 2 * math.Pi * p.Hz * (v.Shift[j+1] - v.Shift[j])
		c := (complex(p.X[j], p.Y[j])*cmplx.Rect(1-t, -t*delta) + complex(p.X[j+1], p.Y[j+1])*cmplx.Rect(t, (1-t)*delta)) * complex(level, 0)
		inv := cmplx.Rect(math.Exp(p.Rate/sr), -2*math.Pi*p.Hz/sr)
		var resp complex128
		for k := len(nominal) - 1; k >= 0; k-- {
			resp = resp*inv + complex(float64(nominal[k]), 0)
		}
		if cmplx.Abs(resp) > .0001 && p.Hz < .47*sr {
			ev.modalWeights[i] = complex64(c * inv / resp)
		}
	}
}
func (ev *hammerStrike) prepareSpatial(v *physicalfit.Note, vel int, sr float64, pulse []float32) {
	f := v.Hz[0]
	j := 0
	t := max(0., float64(vel-32)/48)
	if vel > 80 {
		j = 1
		t = float64(vel-80) / 47
	}
	level := min(1., float64(vel)/32) * strikeAdjustment(v, vel, sr)
	if v.Attack[j] > 0 || v.Attack[j+1] > 0 {
		seconds := func(a float64) float64 {
			if a > 0 {
				return a
			}
			return .021
		}
		ev.attackSamples = max(1, int(sr*((1-t)*seconds(v.Attack[j])+t*seconds(v.Attack[j+1]))))
	}
	// Spatial force distribution over one round trip. Zero mean rejects the
	// non-radiating rigid translation of the string.
	m := int(sr/f + .5)

	n := min(len(v.ExtraHz), physicalfit.MaxExtraOrders)
	var hz, rotation [12 + physicalfit.MaxExtraOrders]float64
	copy(hz[:], v.Hz[:])
	copy(rotation[:], v.Rotate[j][:])
	copy(hz[12:], v.ExtraHz[:n])
	// Align phases of additional orders using the same complex inner
	// product across strings as the offline solver uses for orders 1–12.
	stride := 2 * len(v.ExtraHz)
	pair := func(layer, q int) complex128 {
		a := v.ExtraForce[layer]
		if q+1 >= len(a) {
			return 0
		}
		return complex(a[q], a[q+1])
	}
	for k := range n {
		var z complex128
		for str := range 3 {
			q := str*stride + 2*k
			z += cmplx.Conj(pair(j, q)) * pair(j+1, q)
		}
		rotation[12+k] = cmplx.Phase(z)
	}
	for str := range 3 {
		var phases [12 + physicalfit.MaxExtraOrders]float64
		var weights [12 + physicalfit.MaxExtraOrders]float32
		for k := range 12 + n {
			q := str*24 + 2*k
			r := rotation[k]
			si, co := math.Sincos(t * r)
			sj, cj := math.Sincos((t - 1) * r)
			var u, z complex128
			if k < 12 {
				u = complex(v.Force[j][q], v.Force[j][q+1])
				z = complex(v.Force[j+1][q], v.Force[j+1][q+1])
			} else {
				q = str*stride + 2*(k-12)
				u, z = pair(j, q), pair(j+1, q)
			}
			a := level * ((1-t)*(co*real(u)-si*imag(u)) + t*(cj*real(z)-sj*imag(z)))
			b := level * ((1-t)*(co*imag(u)+si*real(u)) + t*(cj*imag(z)+sj*real(z)))
			phases[k] = math.Atan2(b, a)
			weights[k] = float32(math.Hypot(a, b))
		}
		kernel := make([]float32, m)
		projectStrike(kernel, hz[:12+n], phases[:12+n], weights[:12+n], sr)
		z := make([]float32, len(pulse)+m-1)
		for i, x := range pulse {
			for j, y := range kernel {
				z[i+j] += x * y
			}
		}
		ev.spatial[str] = z
	}
	ev.pulse = ev.spatial[0]
}
func (ev *hammerStrike) exciteFit(sb *StringBank) {
	x := ev.pulse[0]
	ev.pulse = ev.pulse[1:]
	n := ev.note
	if sb.stringModel == StringModelDWG {
		g := sb.groups[n]
		for i, s := range g.strings {
			s.InjectForceAtPosition(ev.spatial[i][0], ev.strikePos)
			ev.spatial[i] = ev.spatial[i][1:]
		}
		g.active = true
		g.quietBlocks = 0
		if sb.attackAge[n] == 0 {
			sb.attackAge[n] = 1
		}
		sb.markActive(n)
		return
	}
	g := sb.modalGroups[n]
	for i := range g.gains {
		f := x / g.gains[i]
		for j := g.modeStart[i]; j < g.modeStart[i+1]; j++ {
			y := f / g.gain[j]
			g.re[j] += y * real(ev.modalWeights[j])
			g.im[j] += y * imag(ev.modalWeights[j])
		}
	}
	if sb.attackAge[n] == 0 {
		sb.attackAge[n] = 1
	}
}

// A bilinear low shelf with unity DC gain and exp(-spread/freq) at
// Nyquist provides a second damping shape in addition to the loop pole.
func (s *StringWaveguide) fitShelf(freq, sr, spread float64) {
	if spread <= 0 {
		return
	}
	k := math.Tan(math.Pi * math.Min(3*freq/sr, .2))
	g := math.Exp(-spread / freq)
	s.shelfB0 = float32((k + g) / (k + 1))
	s.shelfB1 = float32((k - g) / (k + 1))
	s.shelfA1 = float32((k - 1) / (k + 1))
}

// For k-th mode the loop must delay k cycles at f_k. Solve the phase delay
// at three modes using a delay line and a cascade of identical stable
// second-order allpasses. D and C parameterize the denominator via
// 1+D*u+C*u² with u=(1-z^-1)/(1+z^-1). Positive D,C ensure stability.
func (s *StringWaveguide) fitDispersion(freq, sr, b float64, dispersive bool) {
	// Low DC blocker corner reduces the excess phase lead on low fundamentals.
	s.dcBlockPole = 1 - 2*math.Pi*.1/s.sampleRate
	s.dcBlockGain = (1 + s.dcBlockPole) / 2
	p, a := float64(s.dcBlockPole), float64(s.lowpassCoeff)
	const count = 6.
	type anchor struct{ delay, t, g float64 }
	makeAnchor := func(k float64) anchor {
		r := math.Sqrt(1 + b*(k*k-1))
		w := 2 * math.Pi * freq * k * r / sr
		sn, cs := math.Sincos(w)
		phase := math.Atan2(a*sn, 1-a*cs) - (math.Pi-w)/2 + math.Atan2(p*sn, 1-p*cs)
		if s.shelfB0 != 0 {
			phase += math.Atan2(float64(s.shelfB1)*sn, float64(s.shelfB0)+float64(s.shelfB1)*cs) - math.Atan2(float64(s.shelfA1)*sn, 1+float64(s.shelfA1)*cs)
		}
		return anchor{sr/freq/r - phase/w, math.Tan(w * .5), 2 * count / w}
	}
	last := min(11., .205*sr/freq)
	lo, mid, hi := makeAnchor(1), makeAnchor(.55*last), makeAnchor(last)
	period := sr / freq
	D := math.Cbrt(6 * b * (period * period * period) / (math.Pi * math.Pi * count))
	C := .25 * D * D
	residual := func(v anchor) (delay, dD, dC float64) {
		x, y := 1-C*v.t*v.t, D*v.t
		g := v.g * v.t / (x*x + y*y)
		return v.delay - v.g*math.Atan2(y, x), g * x, g * y * v.t
	}
	// Newton iteration on two relative delays. The absolute delay is
	// recovered at the fundamental after solving for the phase curvature.
	for range 8 {
		r0, x0, y0 := residual(lo)
		r1, x1, y1 := residual(mid)
		r2, x2, y2 := residual(hi)
		r1, x1, y1 = r1-r0, x1-x0, y1-y0
		r2, x2, y2 = r2-r0, x2-x0, y2-y0
		if math.Abs(r1)+math.Abs(r2) < 1e-10 {
			break
		}
		det := x1*y2 - x2*y1
		D += (r1*y2 - r2*y1) / det
		C += (r2*x1 - r1*x2) / det
	}
	delay, _, _ := residual(lo)
	if !(D > 0 && C > 0 && delay >= 5 && delay < sr/freq+1) {
		D, C = 0, 0
		delay = lo.delay
		if dispersive {
			// A pair of first-order allpasses fits shorter loops. Search
			// their individual delay at the fundamental, compensating the
			// remainder with the same fractional delay used below.
			best := math.Inf(1)
			for i := 0; i <= 256; i++ {
				// One sample per section is equivalent to i=0 with two
				// more delay slots. A zero coefficient bypasses the pair.
				if i == 64 {
					continue
				}
				d := float64(i) / 64
				rest := lo.delay - 2*d
				if rest < minIntDelay+.04 {
					break
				}
				m := math.Floor(rest - .04)
				a := math.Tan(d*math.Pi*freq/sr) / lo.t
				f := math.Tan((rest-m)*math.Pi*freq/sr) / lo.t
				err := func(v anchor) float64 {
					return m + (2*math.Atan(a*v.t)+math.Atan(f*v.t))*v.g/count - v.delay
				}
				if score := math.Hypot(err(mid), err(hi)); score < best {
					best, delay = score, rest
					if i > 0 {
						s.dispersionCoeff = float32((a - 1) / (a + 1))
					}
				}
			}
		}
	} else {
		s.dispersionAPA = float32(2 * (1 - C) / (1 + C + D))
		s.dispersionAPB = float32((1 + C - D) / (1 + C + D))
	}
	m := int(delay - .04)
	frac := math.Tan((delay-float64(m))*math.Pi*freq/sr) / lo.t
	s.delayLine = make([]float32, m+delayHeadroom)
	s.delayLength = float32(m)
	s.thiran = true
	s.phaseA = float32((1 - frac) / (1 + frac))
}

// Project the strike onto the actual stiff-string resonances. Harmonic
// sine weights cease to be orthogonal when f_k differs from k*sr/m.
// On the centered grid, even and odd components have zero cross term.
// Solve the two small Gram systems separately and constrain DC to zero.
func projectStrike(kernel []float32, hz, phases []float64, weights []float32, sr float64) {
	const N = 13 + physicalfit.MaxExtraOrders // DC and partials
	m := float64(len(kernel))
	var omega, even, odd [N]float64
	var cc, ss [N][N]float64
	// Short treble loops need one sample for DC and two per partial.
	// Match the bandwidth and rank limits used during calibration.
	used := 1
	for i := range hz {
		f := hz[i]
		if f >= .44*math.Min(44100, sr) || 2*(i+1)+1 > len(kernel) {
			break
		}
		used++
		w := 2 * math.Pi * f / sr
		omega[i+1] = w
		si, co := math.Sincos(.5*w*m + phases[i])
		even[i+1] = si * float64(weights[i])
		odd[i+1] = co * float64(weights[i])
	}
	dirichlet := func(w float64) float64 {
		if w == 0 {
			return 1
		}
		return math.Sin(.5*m*w) / (m * math.Sin(.5*w))
	}
	for i, w := range omega[:used] {
		for j := 0; j <= i; j++ {
			sum, diff := dirichlet(w+omega[j]), dirichlet(w-omega[j])
			cc[i][j], cc[j][i] = diff+sum, diff+sum
			ss[i][j], ss[j][i] = diff-sum, diff-sum
		}
	}
	solve := func(a *[N][N]float64, x *[N]float64, start int) {
		for i := start; i < used; i++ {
			for j := i + 1; j < used; j++ {
				c := a[j][i] / a[i][i]
				for k := i + 1; k < used; k++ {
					a[j][k] -= c * a[i][k]
				}
				x[j] -= c * x[i]
			}
		}
		for i := used - 1; i >= start; i-- {
			for j := i + 1; j < used; j++ {
				x[i] -= a[i][j] * x[j]
			}
			x[i] /= a[i][i]
		}
	}
	solve(&cc, &even, 0)
	solve(&ss, &odd, 1)
	for k, w := range omega[:used] {
		s, c := math.Sincos(w)
		y, x := math.Sincos(.5 * (1 - m) * w)
		for i := range kernel {
			kernel[i] += float32(x*even[k] + y*odd[k])
			x, y = c*x-s*y, s*x+c*y
		}
	}
}

// Read all incident string waves before reflecting any back through
// their delay lines. InjectForceNext incurs a full sample plus fractional
// delay, which can turn either dissipation term into positive feedback.
func (g *RingingStringGroup) fittedScatter(cross, bridge float32) float32 {
	sample := g.incident()
	g.reflectIncident(cross, bridge, sample, 0)
	return sample
}
func (g *RingingStringGroup) incident() float32 {
	var sample float32
	for i, s := range g.strings {
		x := s.delayLine[(s.writePos+delayHeadroom)%len(s.delayLine)]
		y := s.phaseX + s.phaseA*(x-s.phaseY)
		s.phaseX, s.phaseY = x, y
		g.stringOut[i] = y
		sample += y * g.stringGain(i)
	}
	return sample
}
func (g *RingingStringGroup) reflectIncident(cross, bridge, sample, change float32) {
	for i, s := range g.strings {
		y := g.stringOut[i] - change*g.stringGain(i)
		if len(g.strings) > 1 {
			y += g.stringGain(i) * (cross*(sample-y) - bridge*sample)
		}
		s.delayLine[s.writePos] = s.processDCBlock(s.processLoopLoss(s.processDispersion(y)))
		s.writePos = (s.writePos + 1) % len(s.delayLine)
	}
}

// A retrigger adds a fresh excitation to an already ringing group.
// Preserve the old motion at full amplitude during the new radiation rise.
// Advance an independent copy of the old strings for just that interval.
// Neither the copy nor the rise feeds back into the bridge.
type fittedRelease struct {
	active bool
	saved  ringingGroup
}

func (sb *StringBank) fittedRetrigger(note int) {
	// Impacts within the same rise share that ongoing attack.
	if sb.attackAge[note] != -1 {
		return
	}
	t := sb.fittedTails[note]
	if t == nil {
		t = &fittedRelease{}
		sb.fittedTails[note] = t
	}
	switch src := sb.activeGroup(note).(type) {
	case *RingingStringGroup:
		dst, _ := t.saved.(*RingingStringGroup)
		if dst == nil {
			dst = &RingingStringGroup{strings: make([]*StringWaveguide, len(src.strings)), stringOut: make([]float32, len(src.stringOut))}
			for i, s := range src.strings {
				dst.strings[i] = &StringWaveguide{delayLine: make([]float32, len(s.delayLine))}
			}
			t.saved = dst
		}
		strings, out := dst.strings, dst.stringOut
		*dst = *src
		dst.strings, dst.stringOut = strings, out
		for i, s := range src.strings {
			line := dst.strings[i].delayLine
			*dst.strings[i] = *s
			dst.strings[i].delayLine = line
			copy(line, s.delayLine)
		}
	case *ModalStringGroup:
		dst, _ := t.saved.(*ModalStringGroup)
		if dst == nil {
			dst = &ModalStringGroup{soaBuf: make([]float32, len(src.soaBuf)), stringOut: make([]float32, len(src.stringOut))}
			t.saved = dst
		}
		buf, out := dst.soaBuf, dst.stringOut
		*dst = *src
		dst.soaBuf, dst.stringOut = buf, out
		dst.restoreOwnSlices()
		// The group may be in an arena. Its current state is then in
		// the live slices, not necessarily in its backing array.
		copy(dst.re, src.re)
		copy(dst.im, src.im)
		copy(dst.cosW, src.cosW)
		copy(dst.sinW, src.sinW)
		copy(dst.decay, src.decay)
		copy(dst.gain, src.gain)
		copy(dst.decayDamped, src.decayDamped)
		copy(dst.decayUndamped, src.decayUndamped)
		copy(dst.acc, src.acc)
	default:
		return
	}
	t.active = true
	sb.attackAge[note] = 1
}

func (t *fittedRelease) advance(live ringingGroup, unison, bridge float32) float32 {
	if amount := live.damperAmount(); amount != t.saved.damperAmount() {
		t.saved.setKeyDown(false)
		t.saved.setSustainAmount(1 - amount)
	}
	return t.saved.processSample(unison, bridge)
}
