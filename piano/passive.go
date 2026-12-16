package piano

import "math"

// BridgeMode selects how fitted instruments exchange energy across notes.
// The zero value keeps the existing parallel receiver bank.
type BridgeMode string

const (
	BridgeParallel  BridgeMode = "parallel"
	BridgeUncoupled BridgeMode = "uncoupled"
	BridgePassive   BridgeMode = "passive"
)

type bridgeFit struct {
	strength             float64
	bassLoss, trebleLoss float64
}

func (f bridgeFit) loss(n int) float64 {
	x := min(1., max(0., float64(n-36)/48))
	return f.bassLoss*(1-x) + f.trebleLoss*x
}

func instrumentBridge(sound string, model StringModel) bridgeFit {
	// Shared per instrument, fitted with scripts/bridge-study.
	if model == StringModelModal {
		if sound == "meta-upright" || sound == "yamaha-c3" {
			return bridgeFit{.0012, 1, 1}
		}
		return bridgeFit{.0006, 1, 1}
	}
	return bridgeFit{.0006, 1, 1}
}

type soundboard struct {
	mobility     float64
	drag         [128]float32
	pole, state  [8]complex128
	weight, norm [128]float64
}

func newSoundboard(sb *StringBank, f bridgeFit) *soundboard {
	b := new(soundboard)
	sr := float64(sb.sampleRate)
	// A real admittance represents the continuum of unresolved board
	// modes. Scale the instantaneous part inversely with the squared
	// transformer ratio so the loading is invariant with sample rate.
	const shared = .0035
	if sb.stringModel == StringModelDWG {
		b.mobility = shared / (2 * f.strength * f.strength) * sr / 48000
	} else {
		ratio := .0006 / f.strength
		b.mobility = 1500 * (ratio * ratio) * sr / 48000
	}
	for j, hz := range [...]float64{91, 149, 263, 387, 529, 796, 1054, 1589} {
		t60 := [...]float64{.75, .64, .55, .42, .39, .32, .24, .18}[j]
		if sb.stringModel == StringModelDWG {
			t60 *= .25
		}
		s, c := math.Sincos(2 * math.Pi * hz / sr)
		b.pole[j] = complex(c, s) * complex(math.Exp(-math.Log(1000)/(sr*t60)), 0)
	}
	for n := sb.minNote; n <= sb.maxNote; n++ {
		hz := float64(sb.noteFundamental(n))
		// Fixed transformer ratios, independent of how many keys are open.
		w := f.strength * math.Sqrt(48000/sr)
		var norm float64
		if sb.stringModel == StringModelModal {
			// Modal coordinates advance every sample, travelling waves once
			// per round trip. A real wave has two conjugate components.
			w *= math.Pow(220/hz, .25) * math.Sqrt(2*hz/sr)
			g := sb.modalGroups[n]
			for i, a := range g.gains {
				for _, v := range g.gain[g.modeStart[i]:g.modeStart[i+1]] {
					norm += float64(a*v) * float64(a*v)
				}
			}
		} else {
			b.drag[n] = dwgResidualLoss(b.pole[:], w, hz, sr, shared)
			for _, a := range sb.groups[n].gains {
				norm += float64(a) * float64(a)
			}
		}
		b.weight[n], b.norm[n] = w, w*w*norm
	}
	return b
}

// Midpoint exchange between incoming string coordinates x and board
// velocities q. Let u=wᵀx, norm=wᵀw. For each mode Δq=wᵀ(x+x')
// and x'=x-w sum(q+q'). Eliminating the unknowns gives one scalar
// solve. With positive mobility R, add R*force to the motion. The change
// in total squared norm from the exchange alone is then -R*force².
func (b *soundboard) scatter(u, norm float64) float64 {
	var velocity float64
	for i, p := range b.pole {
		b.state[i] *= p
		velocity += real(b.state[i])
	}
	k := float64(len(b.state)) + b.mobility
	motion := 2 * (velocity + k*u) / (1 + k*norm)
	force := 2*u - norm*motion
	for i := range b.state {
		b.state[i] += complex(force, 0)
	}
	return motion
}

func (b *soundboard) exchange(sb *StringBank) {
	var u, norm float64
	for _, n := range sb.activeNotes {
		u += b.weight[n] * float64(sb.sampleOut[n])
		norm += b.norm[n]
	}
	motion := b.scatter(u, norm)
	for _, n := range sb.activeNotes {
		change := float32(motion * b.weight[n])
		if sb.stringModel == StringModelDWG {
			sb.groups[n].reflectDWGBoard(change, b.drag[n])
		} else {
			g := sb.modalGroups[n]
			if g.vectorFit {
				// Fuse the impulse with the next rotation's input load.
				// No state propagation occurs between these two operations.
				g.resonanceDrive = -change
				continue
			}
			for i, a := range g.gains {
				delta := change * a
				for j := g.modeStart[i]; j < g.modeStart[i+1]; j++ {
					g.re[j] -= delta * g.gain[j]
				}
			}
		}
	}
}
