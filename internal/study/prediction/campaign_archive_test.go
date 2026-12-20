package main

import (
	"encoding/csv"
	"math"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Recompute the ledger, promotion sequence and termination from the small
// numeric archive. This check needs neither source recordings nor banks.
func TestCampaignArchive(t *testing.T) {
	checkLedger(t, "", nil)
}

func TestIdentificationArchive(t *testing.T) {
	checkLedger(t, "identification/", identificationStages)
}

type campaignArchive struct {
	incumbent []observation
	rounds    [][]observation
}

func checkLedger(t *testing.T, prefix string, stages []string) campaignArchive {
	t.Helper()
	return replayLedger(t, prefix, stages, campaignStop)
}

func replayLedger(t *testing.T, prefix string, stages []string, stop func(metrics, int, int) string) campaignArchive {
	t.Helper()
	read := func(name string) [][]string {
		f := kit.Must(os.Open(prefix + name))
		defer func() { kit.Check(f.Close()) }()
		return kit.Must(csv.NewReader(f).ReadAll())[1:]
	}
	number := func(v string) float64 {
		x := kit.Must(strconv.ParseFloat(v, 64))
		if math.IsNaN(x) || math.IsInf(x, 0) {
			t.Fatal(v)
		}
		return x
	}
	ledger := read("campaign-ledger.csv")
	scores := read("campaign-scores.csv")
	if len(ledger) == 0 || len(scores) != 144*len(ledger) || stages != nil && len(ledger) > len(stages) {
		t.Fatal("incomplete archive")
	}
	var rounds [][]observation
	var ref []observation
	var tried []string
	incumbent := "baseline"
	failures := 0
	for n, line := range ledger {
		family := "baseline"
		if stages != nil {
			family = stages[n]
		} else if n > 0 {
			family = queue(summarize(ref), tried)
			tried = append(tried, family)
		}
		if line[0] != strconv.Itoa(n) || line[1] != family || line[2] != incumbent {
			t.Fatal(line)
		}
		var rows []observation
		for i, r := range scores[144*n : 144*(n+1)] {
			k, v := campaignPanels[i/36][(i/2)%6], grandGrid[(i/12)%3]
			if r[0] != line[0] || r[1] != family || r[2] != strconv.Itoa(k) || r[3] != strconv.Itoa(v) || r[4] != []string{"modal", "dwg"}[i%2] {
				t.Fatal("wrong strike", r)
			}
			x := observation{k, v, r[4], int64(number(r[5])), number(r[6]), number(r[7]), number(r[8]), number(r[9]), number(r[10]), number(r[11]), number(r[12]), number(r[13])}
			if x.Score != .5*(x.Mono+x.Power) {
				t.Fatal("inconsistent score", r)
			}
			rows = append(rows, x)
		}
		rounds = append(rounds, rows)
		m := summarize(rows)
		for i, v := range []float64{m.Score, m.Mono, m.Power, m.Attack, m.Sustain, m.Cents, m.Decay, m.MaxExcess} {
			if math.Abs(v-number(line[5+i])) > 1e-12 {
				t.Fatal("summary", line)
			}
		}
		if n == 0 {
			ref = rows
		} else {
			wins, reasons := decision(ref, rows)
			change := 100 * (1 - m.Score/summarize(ref).Score)
			if wins != int(number(line[4])) || strings.Join(reasons, " / ") != line[16] || math.Abs(change-number(line[3])) > 5.1e-6 {
				t.Fatal("guards", line)
			}
			if len(reasons) == 0 {
				if line[15] != "accept" {
					t.Fatal(line)
				}
				incumbent, ref, failures = family, rows, 0
			} else {
				if line[15] != "reject" {
					t.Fatal(line)
				}
				failures++
			}
		}
		if (stop(summarize(ref), failures, n) != "" || n == len(stages)-1) != (n == len(ledger)-1) {
			t.Fatal("wrong stop", line)
		}
	}
	return campaignArchive{ref, rounds}
}
