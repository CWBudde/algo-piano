package convolution

import algofft "github.com/cwbudde/algo-fft"

// The first late tap has exactly one large block of delay. While the early
// lane renders block n, we can play the result computed at the end of n-1.
// Thus even a one-sample callback needs no lookahead or padding.
const lateSize = 1024

type lateConvolver struct {
	plan             *algofft.PlanReal[float32, complex64]
	kernels, history [][]complex64
	sum              []complex64
	input, output    []float32
	overlap          []float32
	pos, newest      int
}

func newLateConvolver(ir []float32) (*lateConvolver, error) {
	plan, err := algofft.NewPlanReal32(2 * lateSize)
	if err != nil {
		return nil, err
	}
	n := (len(ir) + lateSize - 1) / lateSize
	l := &lateConvolver{
		plan:    plan,
		kernels: make([][]complex64, n),
		history: make([][]complex64, n),
		sum:     make([]complex64, lateSize+1),
		input:   make([]float32, 2*lateSize),
		output:  make([]float32, 2*lateSize),
		overlap: make([]float32, lateSize),
	}
	for i := range n {
		l.kernels[i] = make([]complex64, lateSize+1)
		l.history[i] = make([]complex64, lateSize+1)
		clear(l.input)
		copy(l.input[:lateSize], ir[i*lateSize:])
		if err := plan.Forward(l.kernels[i], l.input); err != nil {
			return nil, err
		}
	}
	return l, nil
}

func (l *lateConvolver) reset() {
	l.pos, l.newest = 0, 0
	clear(l.output)
	clear(l.overlap)
	for _, h := range l.history {
		clear(h)
	}
}

// add consumes the previous output as it collects the next input. The
// second half of input stays zero to avoid circular wrap in the FFT.
func (l *lateConvolver) add(dst, src []float32) {
	for len(src) > 0 {
		n := min(len(src), lateSize-l.pos)
		copy(l.input[l.pos:l.pos+n], src[:n])
		for i, v := range l.output[l.pos : l.pos+n] {
			dst[i] += v
		}
		dst, src = dst[n:], src[n:]
		l.pos += n
		if l.pos == lateSize {
			l.advance()
			l.pos = 0
		}
	}
}

// A frequency-domain delay line lets all late partitions share one forward
// and one inverse transform per block. Partition k uses input block n-k.
func (l *lateConvolver) advance() {
	if err := l.plan.Forward(l.history[l.newest], l.input); err != nil {
		panic(err) // All transform lengths are fixed at construction.
	}
	clear(l.sum)
	idx := l.newest
	for _, kernel := range l.kernels {
		h := l.history[idx]
		for k, v := range kernel {
			l.sum[k] += v * h[k]
		}
		idx--
		if idx < 0 {
			idx = len(l.history) - 1
		}
	}
	l.newest = (l.newest + 1) % len(l.history)
	if err := l.plan.Inverse(l.output, l.sum); err != nil {
		panic(err)
	}
	for i, v := range l.overlap {
		l.output[i] += v
	}
	copy(l.overlap, l.output[lateSize:])
}
