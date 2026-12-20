package calreport

import (
	"fmt"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// The published bootstrap used MT19937 with a single-word integer seed.
// Preserve that sequence so the percentile estimates remain comparable.
type mt19937 struct {
	state [624]uint32
	index int
}

func seeded(seed uint32) *mt19937 {
	r := &mt19937{index: 624}
	s := r.state[:]
	s[0] = 19650218
	for i := 1; i < len(s); i++ {
		s[i] = 1812433253*(s[i-1]^(s[i-1]>>30)) + uint32(i)
	}
	i := 1
	for j := range 1247 {
		prev := s[i-1] ^ (s[i-1] >> 30)
		if j < 624 {
			s[i] = (s[i] ^ (prev * 1664525)) + seed
		} else {
			s[i] = (s[i] ^ (prev * 1566083941)) - uint32(i)
		}
		i++
		if i == 624 {
			s[0] = s[623]
			i = 1
		}
	}
	s[0] = 1 << 31
	return r
}

func (r *mt19937) next() uint32 {
	if r.index == 624 {
		s := r.state[:]
		for i := range s {
			y := s[i]&0x80000000 | s[(i+1)%624]&0x7fffffff
			s[i] = s[(i+397)%624] ^ (y >> 1)
			if y&1 == 1 {
				s[i] ^= 0x9908b0df
			}
		}
		r.index = 0
	}
	y := r.state[r.index]
	r.index++
	y ^= y >> 11
	y ^= (y << 7) & 0x9d2c5680
	y ^= (y << 15) & 0xefc60000
	return y ^ (y >> 18)
}

func resamples() [][24]uint8 {
	rng := seeded(20261220)
	out := make([][24]uint8, 50000)
	for i := range out {
		for j := range out[i] {
			u := (float64(rng.next()>>5)*67108864 + float64(rng.next()>>6)) / 9007199254740992
			out[i][j] = uint8(u * 24)
		}
	}
	return out
}

func estimate(values samples, idx [][24]uint8) string {
	dist := make(samples, len(idx))
	for i, rs := range idx {
		var sum, c float64
		for _, j := range rs {
			x := values[j]
			t := sum + x
			if abs(sum) >= abs(x) {
				c += (sum - t) + x
			} else {
				c += (x - t) + sum
			}
			sum = t
		}
		dist[i] = (sum + c) / 24
	}
	slices.Sort(dist)
	return fmt.Sprintf("%+.6f [%+.6f, %+.6f]", values.mean(), dist[1250], dist[len(dist)-1251])
}

func mobilityPairs(args []string) {
	kit.Assert(len(args) == 1, "expected archive")
	g := verifyMobility(args[0])
	idx := resamples()
	for _, names := range [][2]string{{"wire-fixed-best", "wire-plate-best"},
		{"fixed-best", "plate-best"},
		{"fixed-best", "wire-plate-best"},
		{"wire-plate-00", "wire-plate-best"},
		{"wire-plate-00", "transferred-00"},
		{"wire-plate-best", "balance-02"},
		{"wire-plate-best", "balance-03"},
		{"wire-plate-best", "wire-plate-extended"},
		{"fixed-extended", "wire-plate-extended"},
		{"fixed-best", "balance-02"},
		{"fixed-best", "balance-03"}} {
		fmt.Println(names[1], "minus", names[0])
		for _, metric := range fields("Score Train") {
			get := func(name string, k int) float64 {
				var v samples
				for _, r := range g[trial{name, "after"}] {
					if r.i("Key") == k {
						v = append(v, r.f(metric))
					}
				}
				return v.mean()
			}
			var delta, subset samples
			wins := 0
			for _, k := range keys {
				v := get(names[1], k) - get(names[0], k)
				wins += flag(3*v < -1e-10)
				delta = append(delta, v)
				if k != 88 && k != 93 {
					subset = append(subset, v)
				}
			}
			fmt.Printf("%s %s %d key wins median %+.6f\n", metric, estimate(delta, idx), wins, delta.median())
			if metric == "Score" {
				fmt.Print("Consecutive sets of six")
				for j := 0; j < 24; j += 6 {
					fmt.Printf(" %+.6f", delta[j:j+6].mean())
				}
				fmt.Printf("\nWithout 88 and 93 %+.6f without top four %+.6f\n", subset.mean(), delta[:20].mean())
			}
		}
	}
}
