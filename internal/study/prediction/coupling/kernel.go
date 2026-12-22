package coupling

import "github.com/cwbudde/algo-piano/internal/study/prediction/physical"

// Kernel caches a linear mechanical system for fitting ONLY hammer
// parameters. Each force has its own input port. All strings and modes
// remain connected, including during feedback from previous samples.
// The pressure calculation belongs to the caller. Re-run the direct
// integrator for the energy audit and to exclude any late recontacts.
type Kernel struct {
	Reaction [][]float64
	velocity [3][][3]float64
	key      physical.CampaignKey
	h        float64
}

// NewKernel strikes each wire with a one-sample unit force. Save a
// second of support response, and up to 24 ms of midpoint velocities.
func NewKernel(keys []physical.CampaignKey, source int, modes []Mode, shape [][]float64, loss float64, mass []float64) *Kernel {
	return WireLoss{}.NewKernel(keys, source, modes, shape, loss, mass)
}

// NewKernel rebuilds the linear response for this damping distribution.
func (wire WireLoss) NewKernel(keys []physical.CampaignKey, source int, modes []Mode, shape [][]float64, loss float64, mass []float64) *Kernel {
	k := &Kernel{key: keys[source]}
	for j := range wireCount(k.key.Key) {
		s, start, count := wire.panel(keys, source, modes, shape, loss, true, mass)
		k.h = s.h
		off := 0
		for _, key := range keys {
			n := wireCount(key.Key)
			s.connectLoad(key, off, n)
			off += n
		}
		f, v := make([]float64, len(s.wires)), make([]float64, len(s.wires))
		f[start+j] = 1
		r := make([]float64, 48000)
		k.velocity[j] = make([][3]float64, 1152)
		for t := range r {
			s.Step(f, v)
			f[start+j] = 0
			if t < len(k.velocity[j]) {
				copy(k.velocity[j][t][:], v[start:start+count])
			}
			for i := range count {
				r[t] += s.Reaction(start + i)
			}
		}
		k.Reaction = append(k.Reaction, r)
	}
	return k
}

// InputWork returns the work in joules delivered by prescribed wire forces
// in newtons. This uses the same midpoint velocities as the contact solve.
// It makes no assumption that a passive hammer can produce those forces.
func (k *Kernel) InputWork(forces [][]float64) float64 {
	if len(forces) != len(k.Reaction) || len(forces) == 0 {
		panic("force ports")
	}
	n := len(forces[0])
	for j, f := range forces {
		if len(f) != n || n > len(k.velocity[j]) {
			panic("force duration")
		}
	}
	var work float64
	for t := range n {
		for i, out := range forces {
			if out[t] == 0 {
				continue
			}
			var speed float64
			for j, in := range forces {
				for l, v := range in[:t+1] {
					speed += v * k.velocity[j][t-l][i]
				}
			}
			work += 2 * k.h * out[t] * speed
		}
	}
	return work
}

// Forces returns a short force history or nil when the hammer has
// not retreated sufficiently within the kernel. A proposal may only
// alter fields absent from Wires and connectLoad.
func (k *Kernel) Forces(key physical.CampaignKey, s Surface, speed, g, gap float64) [][]float64 {
	check := key
	check.Mass, check.Stiffness, check.HalfSteps, check.RateLoss, check.GapLeft, check.GapRight = k.key.Mass, k.key.Stiffness, k.key.HalfSteps, k.key.RateLoss, k.key.GapLeft, k.key.GapRight
	// The launch reaches the solver only as an explicit speed.
	check.Top, check.Exponent = k.key.Top, k.key.Exponent
	if check != k.key || !(speed > 0 && g >= 0 && gap > 0) {
		panic("changed panel")
	}
	n := len(k.Reaction)
	c := bareContact(k.h, key, n, 127, speed)
	c.configure(s)
	forces := make([][]float64, n)
	for j := range n {
		forces[j] = make([]float64, 0, 320)
		for i := range n {
			c.mobility[i][j] = k.velocity[j][0][i] + k.h/c.mass
		}
	}
	var height float64
	last := 0
	for t := range k.velocity[0] {
		var velocity [3]float64
		for j, trace := range forces {
			ir := k.velocity[j]
			for l, x := range trace {
				if x == 0 {
					continue
				}
				y := ir[t-l]
				velocity[0] += x * y[0]
				velocity[1] += x * y[1]
				velocity[2] += x * y[2]
			}
		}
		var free [3]float64
		for i := range n {
			free[i] = c.speed - k.h*g - velocity[i]
		}
		load, _ := c.solve(free)
		total := load[0] + load[1] + load[2]
		if total > 0 {
			last = t + 1
		}
		for i := range n {
			rel := free[i]
			for j := range n {
				rel -= c.mobility[i][j] * load[j]
			}
			c.depth[i] += 2 * k.h * rel
			forces[i] = append(forces[i], load[i])
		}
		height += 2 * k.h * (c.speed - k.h*g - k.h*total/c.mass)
		c.speed -= 2 * k.h * total / c.mass
		c.speed -= 2 * k.h * g
		if height <= -gap && c.speed < 0 {
			g = 0
		}
		if height < -.00025 && c.speed < 0 && t >= last+16 {
			for i := range n {
				forces[i] = forces[i][:last]
			}
			return forces
		}
	}
	return nil
}
