package measured

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"math/cmplx"
	"sort"
	"sync"

	"github.com/cwbudde/algo-piano/dynamics"
	"github.com/cwbudde/algo-piano/internal/lab/fit/modal"
)

// The EP203W study stores [poles, velocities] per root. Each velocity
// has its own pitch map, so a strike can blend two different roots.
type WurlitzerBank struct {
	layers [4][128]Zone
	at48k  *[128][4]preparedLayer

	// Only the most recently used alternate rate is cached. Existing voices
	// retain their immutable table when another rate replaces the cache.
	altMu     sync.Mutex
	altRate   int
	alternate *[128][4]preparedLayer
}

var wurliVelocities = [...]int{19, 52, 78, 109}

func DecodeWurlitzer(data []byte) (*WurlitzerBank, error) {
	gz, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer gz.Close()
	raw, err := io.ReadAll(gz)
	if err != nil {
		return nil, err
	}
	var roots map[int][]json.RawMessage
	if err = json.Unmarshal(raw, &roots); err != nil {
		return nil, err
	}
	var b WurlitzerBank
	for root, pair := range roots {
		var poles []modal.Pole
		var velocities []float64
		if len(pair) != 2 || json.Unmarshal(pair[0], &poles) != nil || json.Unmarshal(pair[1], &velocities) != nil || len(poles) > 144 {
			return nil, fmt.Errorf("invalid Wurlitzer root %d", root)
		}
		z := Zone{Root: root, High: root, Poles: poles, Release: 10 * 1750. / sr}
		if err := (Bank{Velocities: velocities, Zones: []Zone{z}}).Validate(); err != nil {
			return nil, err
		}
		for j, v := range velocities {
			i := sort.SearchInts(wurliVelocities[:], int(v))
			if i == 4 || float64(wurliVelocities[i]) != v {
				return nil, fmt.Errorf("unexpected Wurlitzer velocity %g", v)
			}
			layer := z
			layer.Poles = make([]modal.Pole, len(poles))
			for k, p := range poles {
				p.X, p.Y = p.X[j:j+1], p.Y[j:j+1]
				layer.Poles[k] = p
			}
			for key := 21; key <= 108; key++ {
				old := b.layers[i][key].Root
				d, prev := math.Abs(float64(key-root)), math.Abs(float64(key-old))
				if old == 0 || d < prev || d == prev && root < old {
					b.layers[i][key] = layer
				}
			}
		}
	}
	for i := range b.layers {
		if b.layers[i][60].Root == 0 {
			return nil, fmt.Errorf("missing Wurlitzer layer %d", i)
		}
	}
	// Prepare the default web rate while the bank is loading, before the first key.
	b.at48k = b.prepare(sr)
	return &b, nil
}

// Each neighboring pair needs only its signed correlation to reproduce
// the study's polarity-aligned, RMS-normalized blend at any velocity.
type preparedLayer struct {
	root        int
	modes       []oscillator
	correlation float64
}

func (b *WurlitzerBank) prepare(rate int) *[128][4]preparedLayer {
	layers := new([128][4]preparedLayer)
	for key := 21; key <= 108; key++ {
		var prev, attack [800]float64
		for i := range b.layers {
			z := b.layers[i][key]
			layer := &layers[key][i]
			layer.root = z.Root
			layer.modes = make([]oscillator, 0, len(z.Poles))
			ratio := math.Exp2(float64(key-z.Root) / 12)
			clear(attack[:])
			for _, p := range z.Poles {
				hz := p.Hz * ratio
				if hz >= float64(rate)/2 {
					continue
				}
				c := complex(p.X[0], p.Y[0])
				step := func(r float64) complex128 { return cmplx.Rect(math.Exp(-p.Rate*ratio/r), 2*math.Pi*hz/r) }
				layer.modes = append(layer.modes, newOscillator(c, step(float64(rate))))
				// Same first-200-ms normalization grid as the other measured voices.
				probe := newOscillator(c, step(4000))
				probe.add(attack[:])
			}
			power := 0.
			for j, x := range attack {
				if j < 64 {
					x *= rise(float64(j+1) / 64)
					attack[j] = x
				}
				power += x * x
			}
			scale := 1 / math.Sqrt(max(power, 1e-12))
			for j, x := range attack {
				x *= scale
				layer.correlation += prev[j] * x
				prev[j] = x
			}
			for j := range layer.modes {
				layer.modes[j].x *= scale
				layer.modes[j].y *= scale
			}
		}
	}
	return layers
}

func (b *WurlitzerBank) layersAt(rate int) *[128][4]preparedLayer {
	if rate == sr {
		return b.at48k
	}
	b.altMu.Lock()
	defer b.altMu.Unlock()
	if b.alternate == nil || b.altRate != rate {
		b.alternate = b.prepare(rate)
		b.altRate = rate
	}
	return b.alternate
}

func (b *WurlitzerBank) NewLive(rate int) *Live {
	layers := b.layersAt(rate)
	l := &Live{Response: dynamics.New("wurlitzer", "modal"), wurli: layers, rate: rate, attack: .016}
	for i := range l.voices {
		l.voices[i].modes = make([]oscillator, 0, 288)
	}
	return l
}

func (l *Live) startWurlitzer(n *liveNote, key, velocity int, gain float64) {
	v := wurliVelocities[:]
	hi := min(sort.SearchInts(v, velocity), len(v)-1)
	lo := max(0, hi-1)
	t := 0.
	if hi != lo {
		t = min(1., float64(velocity-v[lo])/float64(v[hi]-v[lo]))
	}
	lower, upper := &l.wurli[key][lo], &l.wurli[key][hi]
	a, b := 1-t, math.Copysign(t, upper.correlation)
	// Jointly fitted layers share the same poles at a common root. Mix
	// their initial states once instead of running both sets of modes.
	if a != 0 {
		for _, o := range lower.modes {
			o.x *= a
			o.y *= a
			n.modes = append(n.modes, o)
		}
	}
	if b != 0 {
		for i, o := range upper.modes {
			if a != 0 && lower.root == upper.root {
				n.modes[i].x += o.x * b
				n.modes[i].y += o.y * b
			} else {
				o.x *= b
				o.y *= b
				n.modes = append(n.modes, o)
			}
		}
	}
	energy := a*a + b*b + 2*a*b*upper.correlation
	n.release = 10 * 1750. / sr
	n.gain = gain * .08 * math.Pow(float64(velocity)/127, 1.05) * math.Sqrt(800/energy)
}
