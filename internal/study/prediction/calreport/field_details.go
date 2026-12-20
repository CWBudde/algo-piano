package calreport

import (
	"fmt"
	"math"
	"path/filepath"
	"slices"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const energyCols = "Input Work Stored Lost Rebound FeltLoss Residual MaxTrainingResidual"
const bodyHeader = "Body Readout Key Held Score Mono Power Attack Sustain Cents Decay " + energyCols
const transferHeader = "Shape Key Held Solver Fold Full Omitted"
const trebleHeader = "Name Key Held Solver Peak10 Power Low H1 AttackLowDB MiddleLowDB LateLowDB"

func verifyBody(name string, rs rows) {
	rigid := slices.Contains(fields("rigid port-rigid refit-rigid"), name) || strings.HasPrefix(name, "matched-rigid-")
	seen := map[instrument]bool{}
	audits := map[pair]row{}
	train := map[int]float64{}
	for _, r := range rs {
		p, path := r.pair(), r["Readout"]
		x := instrument{p, path}
		kit.Assert(valid(p) && !seen[x] && (path == "support" || !rigid && path == "velocity"), "duplicate or unexpected body strike")
		seen[x] = true
		kit.Assert(r.values("Score Mono Power Attack Sustain Cents Decay "+energyCols).min() >= 0 &&
			r.f("Score") == .5*(r.f("Mono")+r.f("Power")), "body measurement")
		if a := audits[p]; a != nil {
			r.compare(a, energyCols, math.SmallestNonzeroFloat64)
		}
		audits[p] = r
		peak := r.f("MaxTrainingResidual")
		old, ok := train[p.h]
		kit.Assert((!ok || old == peak) && (!rigid || name == "refit-rigid" || peak == 0), "training residual")
		train[p.h] = peak
		hammer := r.f("Rebound") + r.f("FeltLoss") + r.f("Work") - r.f("Input")
		mechanical := r.f("Stored") + r.f("Lost") - r.f("Work")
		kit.Assert(r.f("Input") > 0 &&
			r.f("Work") > 0 &&
			max(abs(hammer), abs(mechanical), abs(hammer+mechanical)) <= r.f("Residual") &&
			max(peak, r.f("Residual")) <= 1e-10, "energy imbalance")
	}
	kit.Assert(len(rs) == 144-72*flag(rigid), "missing body observations")
}

func (fs fieldSet) verifyTransfer(name string, rs rows) {
	seen := map[instrument]bool{}
	kit.Assert(fs[name] != nil && len(rs) == 144, "missing transfer")
	for _, r := range rs {
		x := r.instrument()
		kit.Assert(!seen[x] && fs[name].index[x] != nil && r.i("Fold") == slices.Index(keys, x.p.k)%3, "transfer split")
		seen[x] = true
		kit.Assert(r.f("Full") == fs[name].index[x].f("Score") && r.f("Omitted") >= 0, "changed full score")
	}
}

func (fs fieldSet) treble(rs rows) {
	seen := map[string]map[instrument]bool{}
	for _, r := range rs {
		n, x := r["Name"], r.instrument()
		if n == "start" {
			n = "inherited-000"
		}
		if seen[n] == nil {
			seen[n] = map[instrument]bool{}
		}
		kit.Assert(x.p.k >= 93 && fs[n] != nil && fs[n].index[x] != nil && !seen[n][x], "incorrect treble row")
		seen[n][x] = true
		kit.Assert(r.f("Power") == fs[n].index[x].f("Power") &&
			r.f("Peak10") > 0 &&
			r.f("Peak10") <= 1 &&
			min(r.f("Low"), r.f("H1")) >= 0 &&
			r.f("Low")+r.f("H1") <= r.f("Power")+1e-10, "invalid treble values")
		r.values("AttackLowDB MiddleLowDB LateLowDB")
	}
	kit.Assert(len(rs) > 0 && len(rs) == 18*len(seen), "incomplete treble grid")
}

func (fs fieldSet) diagnostics(dir, src string) {
	base := src
	if src == "" {
		base = dir
	}
	if exists(filepath.Join(base, "treble.csv")) {
		rs := read(base, "treble", trebleHeader)
		fs.treble(rs)
		if src != "" {
			writeRows(dir, "treble", trebleHeader, rs)
		} else {
			fmt.Printf("Verified %d treble measurements\n", len(rs))
		}
	}
	for _, name := range fields("body transfer") {
		header := bodyHeader
		if name == "transfer" {
			header = transferHeader
		}
		key := fields(header)[0]
		var all rows
		if src != "" {
			for _, n := range names(src, name, ".csv") {
				batch := read(src, name+"-"+n, header)
				kit.Assert(len(batch) > 0, "empty group")
				for _, r := range batch {
					kit.Assert(r[key] == n, "mixed group")
				}
				all = append(all, batch...)
			}
			if len(all) == 0 {
				continue
			}
		} else if exists(filepath.Join(dir, name+".csv")) {
			all = read(dir, name, header)
		} else {
			continue
		}
		count, last := 0, ""
		for rs := all; len(rs) > 0; {
			n := rs[0][key]
			kit.Assert(n > last, "unsorted group")
			last = n
			count++
			j := 1
			for j < len(rs) && rs[j][key] == n {
				j++
			}
			if name == "body" {
				verifyBody(n, rs[:j])
			} else {
				fs.verifyTransfer(n, rs[:j])
			}
			rs = rs[j:]
		}
		kit.Assert(count > 0, "empty groups")
		if src != "" {
			writeRows(dir, name, header, all)
		} else {
			fmt.Printf("Verified %d %s groups\n", count, name)
		}
	}
}
