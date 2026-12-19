package studyvoice

import (
	"math"

	"github.com/cwbudde/algo-piano/dynamics"
	"github.com/cwbudde/algo-piano/internal/compact"
)

// The existing Compact engine owns all partials and dynamics. The fitted
// voice supplies only action sounds and shares the selected output effects.
type Compact struct {
	*Live
	Engine      *compact.Engine
	Harp, Pedal bool
}

func (c *Compact) DynamicsResponse() *dynamics.Response { return &c.Engine.Response }

func (c *Compact) NoteOn(key, v int) {
	if v <= 0 || key < c.first || key > c.last {
		return
	}
	gain := .045
	if c.Harp {
		v = 80
	} else {
		gain = 3000. / 32768 * math.Pow(10, c.Engine.DynamicsDB(key, v)/20)
	}
	c.Live.Hold(key, gain)
	c.Engine.NoteOn(key, v)
}

func (c *Compact) NoteOff(key int) {
	c.Engine.NoteOff(key)
	c.Live.NoteOff(key)
}

func (c *Compact) Sustain(depth float64) {
	if !c.Pedal {
		c.Engine.Sustain(0)
		return
	}
	c.Live.Sustain(depth)
	c.Engine.Sustain(depth)
}

func (c *Compact) Render(out []float32) {
	c.Engine.Render(out)
	c.Live.Mix(out)
}

func (c *Compact) Reset()                          { c.Live.Reset(); c.Engine.Reset(); c.Engine.Sustain(0) }
func (c *Compact) Set(name string, v float64) bool { return c.Engine.Set(name, v) }
