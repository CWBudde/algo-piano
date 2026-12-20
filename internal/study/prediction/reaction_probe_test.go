package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Cross the choice of bridge signal with the 8 ms of pre-roll in
// the recording crop. Neither intervention changes the string states.
func reactionDelay(x []float64, n int) []float64 {
	if n == 0 {
		return x
	}
	y := make([]float64, len(x))
	copy(y[n:], x)
	return y
}

func TestReactionProbe(t *testing.T) {
	dir := os.Getenv("REACTION_PROBE")
	if dir == "" {
		t.Skip("offline bridge observation")
	}
	d := readAction(dir)
	var log strings.Builder
	fmt.Fprintln(&log, "path,key,held,solver,score,attack,sustain,cents,decay,dry_peak10,wet_peak10")
	for _, path := range []string{"original", "reaction", "original+8ms", "reaction+8ms"} {
		rows := make([]observation, 144)
		lines := make([]string, len(rows))
		kit.Parallel(len(rows), runtime.GOMAXPROCS(0), func(j int) {
			i := j / 2
			k, a := d.Base[i], d.Held[i]
			ref := d.Data.Targets[k.Key][slices.Index(grandGrid, k.Held)]
			dry, reaction, force := k.Reaction(k.Held, j%2 == 1)
			orig, load := k.Driven(k.Held, j%2 == 1)
			if !slices.Equal(orig, dry) || !slices.Equal(load, force) {
				t.Error("changed mechanics", i)
			}
			if strings.HasPrefix(path, "reaction") {
				dry = reaction
			}
			y := k.Radiate(dry)
			if strings.HasSuffix(path, "+8ms") {
				y = reactionDelay(y, 384)
			}
			obs := observeCampaign(k, j%2, ref, a.Pitch, a.Decay, func(int, bool) []float64 { return y })
			rows[j] = obs
			lines[j] = fmt.Sprintf("%s,%d,%d,%s,%.12g,%.12g,%.12g,%.12g,%.12g,%.12g,%.12g\n", path, k.Key, k.Held, obs.Solver, obs.Score, obs.Attack, obs.Sustain, obs.Cents, obs.Decay, reactionPeak(dry), reactionPeak(y))
		})
		t.Log(path, summarize(rows))
		for _, s := range lines {
			log.WriteString(s)
		}
	}
	kit.Check(os.WriteFile(filepath.Join(dir, "probe.csv"), []byte(log.String()), 0600))
}
func reactionPeak(x []float64) float64 {
	var peak, sum float64
	for i, v := range x[:9600] {
		sum += v * v
		if i >= 480 {
			sum -= x[i-480] * x[i-480]
		}
		peak = max(peak, sum)
	}
	return peak / kit.Energy(x[:9600])
}
