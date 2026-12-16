package export

import "math"

// Room applies the listening study's 1.8 s stereo room at 48 kHz. The returned
// slice has the input length, so include silence for any desired tail.
// See scripts/kawai-dwg/listen/room.c for the original processor.
func Room(stereo []float32) []float32 {
	delay := [...]int{911, 1031, 1153, 1249, 1373, 1493, 1583, 1699, 1811, 1999, 2131, 2281, 2417, 2591, 2741, 2903}
	taps := [2][8]int{
		{509, 863, 1081, 1319, 1577, 1729, 2099, 2309},
		{613, 719, 1151, 1277, 1459, 1901, 2003, 2437},
	}
	amp := [...]float32{.104, .088, -.078, .067, -.058, .048, .042, -.035}
	var line [16][4096]float32
	var history [4096]float32
	var damp, gain, v [16]float32
	var low, air float32
	for i, d := range delay {
		gain[i] = float32(math.Pow(.001, float64(d)/(sampleRate*1.8)))
	}
	out := make([]float32, len(stereo))
	for n := range len(stereo) / 2 {
		x := .5 * (stereo[2*n] + stereo[2*n+1])
		low += .015 * (x - low)
		air += .65 * (x - low - air)
		history[n&4095] = air
		for i, d := range delay {
			a := line[i][(n-d)&4095]
			damp[i] += .665 * (a - damp[i])
			v[i] = gain[i] * damp[i]
		}
		// Hadamard mixing, normalized by 1/sqrt(16) in the feedback path.
		for k := 1; k < len(v); k *= 2 {
			for j := 0; j < len(v); j += 2 * k {
				for i := j; i < j+k; i++ {
					v[i], v[i+k] = v[i]+v[i+k], v[i]-v[i+k]
				}
			}
		}
		for c, channel := range taps {
			w := .044 * v[c+3]
			for j, t := range channel {
				w += amp[j] * history[(n-t)&4095]
			}
			out[2*n+c] = stereo[2*n+c] + 2.238721*w
		}
		for i, a := range v {
			x := history[(n-654-i*17)&4095]
			if i%3 == 0 {
				x = -x
			}
			line[i][n&4095] = .25*a + x
		}
	}
	return out
}
