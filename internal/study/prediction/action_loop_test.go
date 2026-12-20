package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

type actionSnapshot struct {
	Round  actionRound
	Digest string
}

func (d actionInput) measure(r actionRound) []observation {
	out := make([]observation, 2*len(r.Keys))
	kit.Parallel(len(out), runtime.GOMAXPROCS(0), func(j int) {
		i := j / 2
		k, a := r.Keys[i], d.Held[i]
		ref := d.Data.Targets[k.Key][slices.Index(grandGrid, k.Held)]
		out[j] = observeCampaign(k, j%2, ref, a.Pitch, a.Decay, func(v int, wave bool) []float64 { return r.Modes[i].render(k, v, wave) })
	})
	return out
}

func (r actionRound) validate(t *testing.T, base []calibration, ref actionRound, n int) {
	t.Helper()
	if len(r.Keys) != 72 || len(r.Modes) != 72 || len(r.Rows) != 144 || r.Summary != summarize(r.Rows) {
		t.Fatal("inconsistent action measurements", n)
	}
	if n == 0 {
		if !slices.Equal(r.Keys, base) || !slices.Equal(r.Modes, make([]actionMode, 72)) || math.Abs(r.Summary.Score-.462915566633094) > 1e-10 || r.Summary.MaxExcess > 1e-10 || len(r.GuardFailures) > 0 {
			t.Fatal("different starting calibration", r.Summary)
		}
		return
	}
	wins, reasons := decision(ref.Rows, r.Rows)
	if wins != r.ImprovedKeys || !slices.Equal(reasons, r.GuardFailures) || len(r.Before) != 72 || len(r.After) != 72 || kit.Mean(r.After) > kit.Mean(r.Before)+1e-12 {
		t.Fatal("invalid training or promotion decision", n)
	}
	cycle := (n - 1) / len(actionArms)
	for i, k := range r.Keys {
		if !multiBounds(k, base[i]) || r.Modes[i] != r.Modes[i-i%6] {
			t.Fatal("invalid mechanism", n, i)
		}
		if actionArms[(n-1)%len(actionArms)] == "radiation" {
			if k != ref.Keys[i] || !slices.Contains(actionGrid(ref.Modes[i], cycle), r.Modes[i]) {
				t.Fatal("invalid radiation", n, i)
			}
		} else if r.Modes[i] != ref.Modes[i] || !slices.Contains(actionProposals(ref.Keys[i], cycle), k) {
			t.Fatal("invalid move", n, i)
		}
	}
}

// ACTION_REPLAY re-renders every saved prediction and refuses to train.
// A normal restart also verifies its prefix before continuing.
func TestActionLoop(t *testing.T) {
	dir := os.Getenv("ACTION_RUN")
	if dir == "" {
		t.Skip("offline action loop")
	}
	replay := os.Getenv("ACTION_REPLAY") == "1"
	d := readAction(dir)
	train := d.training()
	input := campaignHash(d)
	var ref actionRound
	failures := 0
	for n, family := range actionStages() {
		start := time.Now()
		name := filepath.Join(dir, fmt.Sprintf("round-%02d.json", n))
		meta := campaignRound{Protocol: "steinway-action-1", Input: input, Parent: campaignHash(ref), Family: family}
		r := actionRound{campaignRound: meta}
		data, err := os.ReadFile(name)
		if err == nil {
			var s actionSnapshot
			kit.Check(json.Unmarshal(data, &s))
			r = s.Round
			if r.Protocol != meta.Protocol || r.Input != input || r.Parent != meta.Parent || r.Family != family || campaignHash(r) != s.Digest {
				t.Fatal("stale action checkpoint", name)
			}
			actionCompare(t, r.Rows, d.measure(r))
		} else {
			if replay || !os.IsNotExist(err) {
				t.Fatal(err)
			}
			if n == 0 {
				r.Keys = d.Base
				r.Modes = make([]actionMode, len(d.Base))
			} else {
				r.fit(ref, train, n)
			}
			r.Rows = d.measure(r)
			r.Summary = summarize(r.Rows)
			if n > 0 {
				r.ImprovedKeys, r.GuardFailures = decision(ref.Rows, r.Rows)
			}
			r.Seconds = time.Since(start).Seconds()
		}
		r.validate(t, d.Base, ref, n)
		if err != nil {
			b := kit.Must(json.Marshal(actionSnapshot{r, campaignHash(r)}))
			kit.Check(os.WriteFile(name+".tmp", b, 0600))
			kit.Check(os.Rename(name+".tmp", name))
		}
		if len(r.GuardFailures) == 0 {
			ref = r
			failures = 0
		} else {
			failures++
		}
		t.Logf("%02d %s %.8f wins %d guards %v incumbent %s streak %d %.1fs", n, family, r.Summary.Score, r.ImprovedKeys, r.GuardFailures, ref.Family, failures, r.Seconds)
		if reason := campaignStop(ref.Summary, failures, n); reason != "" {
			files := kit.Must(filepath.Glob(filepath.Join(dir, "round-*.json")))
			if len(files) != n+1 {
				t.Fatal("checkpoints past stop")
			}
			t.Log(reason)
			return
		}
	}
	t.Fatal("missing stop")
}
