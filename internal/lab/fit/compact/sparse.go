package compact

import (
	"container/heap"
	"math"
)

// Reduce measured trajectories to a global control-point budget. Prioritize
// complex interpolation error, weighted by elapsed time to preserve the tail.
type segment struct {
	mode, lo, hi, split int
	err                 float64
}
type segments []segment

func (s segments) Len() int           { return len(s) }
func (s segments) Less(i, j int) bool { return s[i].err > s[j].err }
func (s segments) Swap(i, j int)      { s[i], s[j] = s[j], s[i] }
func (s *segments) Push(x any)        { *s = append(*s, x.(segment)) }
func (s *segments) Pop() any          { n := len(*s) - 1; x := (*s)[n]; *s = (*s)[:n]; return x }

func (v *voice) sparse(points int, weight float64) {
	n := len(v.Modes[0].Controls)
	w := make([]float64, n)
	for i := range w {
		w[i] = math.Exp(min(5., weight*float64(i*v.Hop)/float64(v.Rate)))
	}
	var queue segments
	enqueue := func(m, lo, hi int) {
		x := v.Modes[m].Controls
		s := segment{mode: m, lo: lo, hi: hi}
		for i := lo + 1; i < hi; i++ {
			u := float64(i-lo) / float64(hi-lo)
			var e float64
			for j, a := range x[i] {
				d := float64(a) - (1-u)*float64(x[lo][j]) - u*float64(x[hi][j])
				e += d * d
			}
			if e *= w[i] * w[i]; e > s.err {
				s.err, s.split = e, i
			}
		}
		if s.err > 0 {
			heap.Push(&queue, s)
		}
	}
	keep := make([][]bool, len(v.Modes))
	for m := range v.Modes {
		keep[m] = make([]bool, n)
		keep[m][0], keep[m][n-1] = true, true
		enqueue(m, 0, n-1)
	}
	for remaining := points - 2*len(v.Modes); remaining > 0 && len(queue) > 0; remaining-- {
		s := heap.Pop(&queue).(segment)
		keep[s.mode][s.split] = true
		enqueue(s.mode, s.lo, s.split)
		enqueue(s.mode, s.split, s.hi)
	}
	for i := range v.Modes {
		m := &v.Modes[i]
		var controls [][2]float32
		for k, ok := range keep[i] {
			if ok {
				m.Index = append(m.Index, k)
				controls = append(controls, m.Controls[k])
			}
		}
		m.Controls = controls
	}
	v.compressNoise()
}
