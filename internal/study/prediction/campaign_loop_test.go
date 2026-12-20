package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Two of the twenty investigation slots are the independent D7 diagnostic
// and dense velocity comparison. Only these 18 challenger rounds can promote
// a calibration. A full scoring pass is also run on the reference.
const maxRounds = 18
const protocol = "steinway-campaign-1"

type campaignRound struct {
	Protocol, Input, Parent, Family string
	TrainingRenders, ImprovedKeys   int
	Seconds                         float64
	GuardFailures                   []string
	Summary                         metrics
	Rows                            []observation
	Keys                            []calibration
}

func campaignHash(x any) string { return fmt.Sprintf("%x", sha256.Sum256(kit.Must(json.Marshal(x)))) }
func campaignSeeds(dir string) []calibration {
	var keys []calibration
	for i := range 12 {
		var panel []calibration
		kit.Check(json.Unmarshal(kit.Must(os.ReadFile(filepath.Join(dir, fmt.Sprintf("seed-%02d.json", i)))), &panel))
		if len(panel) != 6 {
			panic("incomplete seed")
		}
		for j, k := range panel {
			if k.Key != campaignPanels[i/3][j] || k.Held != grandGrid[i%3] || campaignExclude(k.Key) {
				panic("seed mismatch")
			}
		}
		keys = append(keys, panel...)
	}
	return keys
}

func queue(m metrics, attempted []string) string {
	// Cover all three primary hypotheses, then revisit the weakest window.
	// Interleave distinct mechanisms to avoid drilling into one symptom.
	names := []string{"launch", "joint", "radiation"}
	attack := []string{"felt", "position", "width", "mass", "stiffness"}
	sustain := []string{"damping", "detuning", "slope", "bridge", "loss-shape"}
	body := []string{"body-decay", "body-bass", "body-treble"}
	if m.Cents > 3 {
		names = append(names, "tuning")
	}
	if m.Sustain >= m.Attack || m.Decay > 3 {
		attack, sustain = sustain, attack
	}
	for i := range attack {
		names = append(names, attack[i], sustain[i])
		if i < len(body) {
			names = append(names, body[i])
		}
	}
	names = append(names, "tuning", "stretch")
	for _, name := range names {
		if !slices.Contains(attempted, name) {
			return name
		}
	}
	return ""
}
func campaignStop(m metrics, failures, round int) string {
	switch {
	case m.Score <= .25 && m.Cents <= 3 && m.Decay <= 3 && m.MaxExcess <= 1e-10:
		return "development targets reached, independent validation required"
	case failures >= 5:
		return "five consecutive rejected rounds"
	case round >= maxRounds:
		return "campaign budget reached"
	}
	return ""
}

// Reject stale, partially copied or edited checkpoints before restoring a
// reference. The digest covers parameter values and the complete row set.
type savedRound struct {
	Round  campaignRound
	Digest string
}

func validRound(r campaignRound, seed, parent []calibration) bool {
	if len(r.Keys) != len(seed) || len(r.Rows) != 2*len(seed) || r.Summary != summarize(r.Rows) {
		return false
	}
	for i, c := range r.Keys {
		if c.Key != seed[i].Key || c.Held != seed[i].Held {
			return false
		}
		if r.Family == "baseline" {
			if c != seed[i] {
				return false
			}
		} else if r.Protocol == identificationProtocol {
			if c.Hz != seed[i].Hz || c.B != seed[i].B || c.Count != seed[i].Count || c.Position != seed[i].Position || c.Strength != seed[i].Strength {
				return false
			}
			b := r.Keys[i-i%6]
			if c.Weights != b.Weights || c.High != b.High || c.Low != b.Low || c.Decay != b.Decay {
				return false
			}
		} else if !slices.Contains(variants(parent[i], r.Family), c) {
			return false
		}
		for j, solver := range []string{"modal", "dwg"} {
			x := r.Rows[2*i+j]
			if x.Key != c.Key || x.Held != c.Held || x.Solver != solver || x.Score != .5*(x.Mono+x.Power) {
				return false
			}
		}
	}
	return true
}

func checkpoint(name string, r campaignRound) {
	data := kit.Must(json.Marshal(savedRound{r, campaignHash(r)}))
	kit.Check(os.WriteFile(name+".tmp", data, 0600))
	kit.Check(os.Rename(name+".tmp", name))
}

func TestCampaignLoop(t *testing.T) {
	dir := os.Getenv("CAMPAIGN_RUN")
	if dir == "" {
		t.Skip("offline investigation")
	}
	runRounds(t, dir, dir, protocol)
}

func runRounds(t *testing.T, dir, source, version string) {
	seed := campaignSeeds(source)
	a, refs, hash := campaignInput(os.Getenv("IOWA_DIR"), os.Getenv("IOWA_CENTRAL"), false)
	input := campaignHash([]string{hash, campaignHash(refs), campaignHash(seed)})
	train := make([][]trainingPair, len(seed))
	for i, k := range seed {
		for l, v := range grandGrid {
			if v != k.Held {
				train[i] = append(train[i], trainingPair{v, view{decaySpectra(a.At(k.Key - 21).Rows()[l][:frames]), refs[k.Key][l]}})
			}
		}
	}
	limit := maxRounds
	var history [][]calibration
	if version == identificationProtocol {
		limit = len(identificationStages) - 1
		if input != firstCampaignInput {
			t.Fatal("different baseline or inputs", input)
		}
	}
	var ref campaignRound
	var attempted []string
	failures := 0
	for n := 0; n <= limit; n++ {
		family := "baseline"
		if version == identificationProtocol {
			family = identificationStages[n]
		} else if n > 0 {
			family = queue(ref.Summary, attempted)
			attempted = append(attempted, family)
		}
		name := filepath.Join(dir, fmt.Sprintf("round-%02d.json", n))
		parent := campaignHash(ref.Keys)
		if version == identificationProtocol {
			parent = campaignHash(history)
		}
		r := campaignRound{Protocol: version, Input: input, Parent: parent, Family: family}
		data, err := os.ReadFile(name)
		if err == nil {
			var snapshot savedRound
			kit.Check(json.Unmarshal(data, &snapshot))
			saved := snapshot.Round
			if saved.Protocol != version || saved.Input != input || saved.Parent != parent || saved.Family != family || snapshot.Digest != campaignHash(saved) || !validRound(saved, seed, ref.Keys) {
				t.Fatal("inconsistent checkpoint", name)
			}
			r = saved
		} else {
			if !os.IsNotExist(err) {
				t.Fatal(err)
			}
			start := time.Now()
			r.Keys = seed
			if version == identificationProtocol && n > 0 {
				r.Keys, r.TrainingRenders = identifyStage(family, history, train)
			} else if n > 0 {
				r.Keys, r.TrainingRenders = searchCampaign(ref.Keys, train, family)
			}
			r.Rows = measureCampaign(r.Keys, a, refs)
			r.Summary = summarize(r.Rows)
			r.Seconds = time.Since(start).Seconds()
		}
		if n > 0 {
			r.ImprovedKeys, r.GuardFailures = decision(ref.Rows, r.Rows)
		} else if r.Summary.MaxExcess > 1e-10 {
			t.Fatal("baseline energy violation", r.Summary)
		}
		if err != nil {
			if !validRound(r, seed, ref.Keys) {
				t.Fatal("invalid campaign output")
			}
			checkpoint(name, r)
		}
		history = append(history, r.Keys)
		if len(r.GuardFailures) == 0 {
			ref = r
			failures = 0
		} else {
			failures++
		}
		t.Logf("%02d %s %.6f attack %.5f sustain %.5f pitch %.3f decay %.3f excess %.3g wins %d guards %v reference %s %.1fs", n, family, r.Summary.Score, r.Summary.Attack, r.Summary.Sustain, r.Summary.Cents, r.Summary.Decay, r.Summary.MaxExcess, r.ImprovedKeys, r.GuardFailures, ref.Family, r.Seconds)
		reason := campaignStop(ref.Summary, failures, n)
		if reason == "" && n == limit {
			reason = "all planned stages completed"
		}
		if reason != "" {
			t.Log(reason)
			return
		}
	}
}
