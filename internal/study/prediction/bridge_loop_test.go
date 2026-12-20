package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

type bridgeTrial struct {
	Family               string
	Start                int // explicit research branch, independent of the promotion comparator
	Modes, Iterations    int
	T60, Offset, Penalty float64
	Action, Legacy       bool
	Arm                  string
	Steps, Paths         int
}

type bridgeCheckpoint struct {
	Round  bridgeRound
	Trial  bridgeTrial
	Digest string
}

func bridgeTarget(m metrics) bool {
	return campaignStop(m, 0, 0) != ""
}

func bridgeNext(history []bridgeRound, ref int) bridgeTrial {
	n := len(history)
	switch n {
	case 0:
		return bridgeTrial{Family: "baseline"}
	case 1:
		return bridgeTrial{Family: "reaction"}
	case 2:
		return bridgeTrial{Family: "body", Modes: 24, T60: .16, Penalty: .0001, Iterations: 32}
	case 3:
		return bridgeTrial{Family: "body-action", Modes: 24, T60: .16, Penalty: .0001, Iterations: 32, Action: true}
	case 4:
		return bridgeTrial{Family: "broad", Modes: 36, T60: .08, Penalty: .0001, Iterations: 40, Action: true}
	case 5:
		return bridgeTrial{Family: "long", Modes: 36, T60: .34, Penalty: .0001, Iterations: 40, Action: true}
	}
	// Choose the decay region from the broad versus long comparison.
	t60 := .075
	if history[5].Summary.Score < history[4].Summary.Score {
		t60 = .28
	}
	switch n {
	case 6:
		return bridgeTrial{Family: "dense", Modes: 56, T60: t60, Penalty: .000025, Iterations: 72}
	case 7:
		return bridgeTrial{Family: "dense-action", Modes: 56, T60: t60, Penalty: .000025, Iterations: 72, Action: true}
	case 8:
		return bridgeTrial{Family: "offset", Modes: 56, T60: t60, Offset: .5, Penalty: .000025, Iterations: 72}
	case 9:
		return bridgeTrial{Family: "legacy-control", Modes: 56, T60: t60, Penalty: .000025, Iterations: 72, Legacy: true}
	case 10:
		return bridgeTrial{Family: "narrow", Modes: 56, T60: .22, Penalty: .000025, Iterations: 72}
	}
	if n <= 14 {
		arm := []string{"wire", "decay", "contact", "joint"}[n-11]
		// Compare isolated changes against the same accepted body.
		start := ref
		for start > 10 || len(history[start].GuardFailures) > 0 {
			start--
		}
		return bridgeTrial{Family: arm, Start: start, Arm: arm, Steps: 48, Paths: 2}
	}
	// Refit the board around the winning wire geometry. Vary decay
	// and density without placing modes at recorded partials.
	switch n {
	case 15:
		return bridgeTrial{Family: "rebalance", Start: ref, Arm: "warm", Iterations: 56, Penalty: .000025}
	case 16:
		return bridgeTrial{Family: "overlap", Start: ref, Modes: 80, T60: .095, Iterations: 80, Penalty: .00002}
	case 17:
		return bridgeTrial{Family: "dual-decay", Start: ref, Modes: 80, T60: .07, Iterations: 80, Penalty: .00002, Arm: "mixed"}
	case 18:
		return bridgeTrial{Family: "wire-refit", Start: ref, Arm: "wire", Steps: 64, Paths: 3, Iterations: 48, Penalty: .00002}
	case 19:
		return bridgeTrial{Family: "joint-refit", Start: ref, Arm: "joint", Steps: 96, Paths: 3, Iterations: 64, Penalty: .00002}
	}
	return bridgeAdaptive(history, ref)
}

func (p bridgeTrial) run(history []bridgeRound, base []calibration, train [][]trainingPair) bridgeRound {
	r := bridgeRound{campaignRound: campaignRound{Keys: slices.Clone(base)}, Bodies: make([]bridgeBody, len(base)/6)}
	if len(history) > 0 {
		r = history[p.Start].copyState()
		if p.Steps > 0 {
			r.search(train, p.Arm, len(history), p.Steps, p.Paths)
		} else if p.Arm != "warm" {
			poles := bridgeBank(p.Modes, p.T60, p.Offset, p.Action)
			if p.Arm == "mixed" {
				// Interleave broad and narrow responses.
				for i := 1; i < p.Modes; i += 2 {
					poles[i].T60 = min(.85, 4*poles[i].T60)
				}
			}
			for i := range r.Bodies {
				r.Bodies[i] = bridgeBody{Reaction: !p.Legacy, Poles: poles, Gains: make([]float64, len(poles))}
			}
		}
		if p.Iterations > 0 {
			r.fitBoard(train, p.Iterations, p.Penalty)
		}
	}
	r.Training = r.training(train)
	r.TrainingRenders += 4 * len(base)
	return r
}

func (r bridgeRound) validate(t *testing.T, base []calibration, ref bridgeRound, n int) {
	t.Helper()
	if len(r.Keys) != 72 || len(r.Bodies) != 12 || len(r.Rows) != 144 || len(r.Training) != 72 || r.Summary != summarize(r.Rows) || !kit.Finite(r.Training) {
		t.Fatal("invalid bridge round", n)
	}
	if n == 0 {
		if !slices.Equal(base, r.Keys) || math.Abs(r.Summary.Score-.462915566633094) > 1e-10 || len(r.GuardFailures) > 0 {
			t.Fatal("changed baseline")
		}
	} else {
		wins, guards := decision(ref.Rows, r.Rows)
		if wins != r.ImprovedKeys || !slices.Equal(guards, r.GuardFailures) {
			t.Fatal("wrong promotion", n)
		}
	}
	for i, k := range r.Keys {
		if !multiBounds(k, base[i]) || k.Hz != base[i].Hz || k.B != base[i].B {
			t.Fatal("invalid mechanism", n, i)
		}
		if math.Abs(k.LossTilt) > .6 || math.Abs(k.CouplingTilt) > .6 || math.Abs(k.Skew) > .32*k.Cents || math.Abs(k.GapLeft) > .00015 || math.Abs(k.GapRight) > .00015 || k.Corner != 0 && (k.Corner < 180 || k.Corner > 5200) {
			t.Fatal("unbounded wire parameter", n, i)
		}
		c := base[i]
		if k.Weights != c.Weights || k.Low != c.Low || k.High != c.High || k.Decay != c.Decay || k.Top != c.Top || k.Exponent != c.Exponent {
			t.Fatal("changed shared calibration")
		}
	}
	for _, b := range r.Bodies {
		if len(b.Poles) != len(b.Gains) || !kit.Finite(b.Gains) {
			t.Fatal("invalid board")
		}
		for j, p := range b.Poles {
			if p.Hz < 60 || p.Hz > 12000 || p.T60 < .03 || p.T60 > 1 || math.Abs(b.Gains[j]) > 3 {
				t.Fatal("invalid mode", p)
			}
		}
	}
}
func TestBridgeLoop(t *testing.T) {
	dir := os.Getenv("BRIDGE_RUN")
	if dir == "" {
		t.Skip("offline bridge search")
	}
	replay := os.Getenv("BRIDGE_REPLAY") == "1"
	files := kit.Must(filepath.Glob(filepath.Join(dir, "round-*.json")))
	limit := len(files) - 1
	if !replay {
		limit = kit.Must(strconv.Atoi(os.Getenv("BRIDGE_LIMIT")))
	}
	if limit < 0 || limit > 99 || len(files) > limit+1 {
		t.Fatal("wrong round limit")
	}
	var until time.Time
	if raw := os.Getenv("BRIDGE_UNTIL"); raw != "" && !replay {
		until = kit.Must(time.Parse(time.RFC3339, raw))
	}
	d := readAction(dir)
	if !bridgeGroups(d.Base) {
		t.Fatal("mixed board or fold")
	}

	train := d.Data.training()
	hash := campaignHash(d)
	var hist []bridgeRound
	var ref bridgeRound
	best := 0
	parent := ""
	for n := 0; n <= limit; n++ {
		p := bridgeNext(hist, best)
		name := filepath.Join(dir, fmt.Sprintf("round-%02d.json", n))
		var s bridgeCheckpoint
		if n < len(files) {
			if files[n] != name {
				t.Fatal("gap in checkpoints")
			}
			kit.Check(json.Unmarshal(kit.Must(os.ReadFile(name)), &s))
			r := s.Round
			if s.Trial != p || r.Family != p.Family || r.Protocol != "steinway-bridge-1" || r.Input != hash || r.Parent != parent || s.Digest != campaignHash(r) {
				t.Fatal("inconsistent checkpoint", n)
			}
			if replay {
				actionCompare(t, r.Rows, r.measure(d))
				if !slices.Equal(r.Training, r.training(train)) {
					t.Fatal("training drift", n)
				}
			}
		} else {
			if replay {
				t.Fatal("missing checkpoint")
			}
			if !until.IsZero() && time.Until(until) < bridgeReserve(p, hist) {
				t.Log("insufficient remaining server time for next round", p.Family)
				return
			}
			start := time.Now()
			r := p.run(hist, d.Base, train)
			r.Family, r.Protocol, r.Input, r.Parent = p.Family, "steinway-bridge-1", hash, parent
			r.Rows = r.measure(d)
			r.Summary = summarize(r.Rows)
			if n > 0 {
				r.ImprovedKeys, r.GuardFailures = decision(ref.Rows, r.Rows)
			}
			r.Seconds = time.Since(start).Seconds()
			s = bridgeCheckpoint{r, p, campaignHash(r)}
		}
		r := s.Round
		r.validate(t, d.Base, ref, n)
		if n >= len(files) {
			kit.Check(os.WriteFile(name+".tmp", kit.Must(json.Marshal(s)), 0600))
			kit.Check(os.Rename(name+".tmp", name))
		}
		parent = s.Digest
		hist = append(hist, r)
		if len(r.GuardFailures) == 0 {
			ref = r
			best = n
		}
		t.Logf("%02d %s from %d train %.6f held %.7f attack %.5f sustain %.5f pitch %.3f decay %.3f wins %d guards %v accepted %d %.1fs", n, p.Family, p.Start, kit.Mean(r.Training), r.Summary.Score, r.Summary.Attack, r.Summary.Sustain, r.Summary.Cents, r.Summary.Decay, r.ImprovedKeys, r.GuardFailures, best, r.Seconds)
		if bridgeTarget(ref.Summary) {
			if n+1 < len(files) {
				t.Fatal("continued past target")
			}
			t.Log("development goal reached")
			return
		}
	}
}
