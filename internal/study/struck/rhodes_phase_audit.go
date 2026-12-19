package struck

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func phaseChannels(dir, capacity string, k, r int) [][]float64 {
	id := fmt.Sprintf("%d-%d-", k, r)
	var tracks [][]float64
	for _, name := range subNames[:6] {
		tracks = append(tracks, subRead(filepath.Join(dir, id+name+".wav")))
	}
	if slices.Contains(etiDiagnosisKeys, k) {
		tracks = append(tracks, etiAdaptiveAudio(kit.Must(os.ReadFile(filepath.Join(capacity, id+"1152.wav")))))
	}
	return tracks
}

func phaseRow(k, r int, name string, values ...float64) []string {
	row := []string{fmt.Sprint(k), fmt.Sprint(r), name}
	for _, v := range values {
		row = append(row, fmt.Sprintf("%.10g", v))
	}
	return row
}

func phaseRate(t phaseTrack, lo, hi float64) float64 {
	var hz []float64
	for i := range t.lines[0] {
		if sec := phaseTime(i); sec >= lo && sec <= hi {
			if f := t.hzAt(i); !math.IsNaN(f) {
				hz = append(hz, f)
			}
		}
	}
	if len(hz) < int(.75*(hi-lo)*100) {
		return math.NaN()
	}
	return kit.Median(hz)
}

// Modal energy proxy in simulation units. No recorded level enters the
// predictor. Include energy-dependent decay from the frozen baseline.
func phaseEnergy(h mountHandoff, strain, t float64) float64 {
	m := h.state[0]
	elapsed := t - h.TimeMS/1000
	a := m.omega * m.q
	b := m.v + m.decay*m.q
	initial := a*a + b*b
	frac := -math.Expm1(-2 * m.decay * elapsed)
	return strain * initial * (1 - frac) / (1 + m.energyLoss*initial*frac/m.decay)
}

type phaseObservation struct {
	key, rank                  int
	early, late, glide, energy float64
}

// Fit a single cents-per-energy coefficient, excluding all ranks of
// the key under test. Differencing times cancels the static tuning.
func phaseFit(rows []phaseObservation, exclude int) float64 {
	var xx, xy float64
	for _, v := range rows {
		if v.key == exclude || math.IsNaN(v.glide) {
			continue
		}
		xx += v.energy * v.energy
		xy += v.energy * v.glide
	}
	kit.Assert(xx > 0, "no pitch training data")
	return xy / xx
}

func rhodesPhaseAudit(args []string) {
	kit.Args(args, 5, 5, "rhodes-phase-audit SUBSTITUTIONS CAPACITY_LISTENING REGISTER.json SELECTED.json NEWDIR")
	var base registerParams
	var law modeLoss
	kit.Check(json.Unmarshal(kit.Must(os.ReadFile(args[2])), &base))
	kit.Check(json.Unmarshal(kit.Must(os.ReadFile(args[3])), &law))
	p := tunedDecode(base, make([]float64, tunedDim))
	root := workspace(args[4])
	kit.Check(os.Mkdir(root, 0700))
	keys := subKeys()
	type result struct {
		observations               []phaseObservation
		pitch, coherence, residual [][]string
	}
	results := make([]result, len(keys))
	kit.Parallel(len(keys), 5, func(j int) {
		k := keys[j]
		out := &results[j]
		v, m, q, _ := p.voice(k, 48)
		for _, rank := range etiCapacityRanks {
			tracks := phaseChannels(args[0], args[1], k, rank)
			ref := phaseAnalyze(tracks[0], k)
			var tr mountTrace
			v.renderLoss(m, rank, opening, q, &tr, &law)
			early, late := phaseRate(ref, .3, .6), phaseRate(ref, 1., 1.3)
			energy := func(t float64) float64 { return phaseEnergy(tr.Handoff, v.modes[0].strain.Tine, t) }
			out.observations = append(out.observations, phaseObservation{k, rank, early, late, 1200 * math.Log2(late/early), energy(1.15) - energy(.45)})
			for i := range ref.lines[0] {
				hz := ref.hzAt(i)
				out.pitch = append(out.pitch, phaseRow(k, rank, "recording", phaseTime(i), hz, 1200*math.Log2(hz/kit.PitchHz(k)), ref.db(1, i), energy(phaseTime(i))))
			}
			for h := 2; h <= min(6, len(ref.lines)); h++ {
				var raw, corrected []float64
				for i := 22; i < len(ref.lines[0]); i += 10 {
					valid := true
					for a := i - 10; a <= i; a++ {
						if math.IsNaN(ref.hzAt(a)) || ref.db(h, a) < -40 {
							valid = false
							break
						}
					}
					if !valid {
						continue
					}
					before, after := ref.drift(h, i)
					raw = append(raw, math.Abs(before)*180/math.Pi)
					corrected = append(corrected, math.Abs(after)*180/math.Pi)
				}
				out.coherence = append(out.coherence, phaseRow(k, rank, fmt.Sprintf("H%d", h), float64(len(raw)), kit.Median(raw), kit.Median(corrected)))
			}
			x := kit.Scaled(tracks[0], 1/kit.RMS(tracks[0][:opening]))
			for idx, track := range tracks[1:] {
				y := kit.Scaled(track, 1/kit.RMS(track[:opening]))
				aligned, fixed := phaseAlign(y, ref, phaseAnalyze(y, k))
				score := func(a []float64) float64 { return etiResidualDB(x[opening:], kit.Sub(x[opening:], a[opening:])) }
				out.residual = append(out.residual, phaseRow(k, rank, subNames[idx+1], score(y), score(fixed), score(aligned)))
			}
		}
	})
	pitch := [][]string{strings.Fields("key rank signal time_s hz cents h1_relative_db tine_energy")}
	coherence := [][]string{strings.Fields("key rank harmonic intervals raw_deg relative_deg")}
	residual := [][]string{strings.Fields("key rank stage raw_db fixed_db tracked_db")}
	var obs []phaseObservation
	for _, r := range results {
		pitch = append(pitch, r.pitch...)
		coherence = append(coherence, r.coherence...)
		residual = append(residual, r.residual...)
		obs = append(obs, r.observations...)
	}
	glide := [][]string{strings.Fields("key rank signal early_hz late_hz delta_cents delta_energy heldout_coefficient predicted_cents")}
	for _, v := range obs {
		c := phaseFit(obs, v.key)
		glide = append(glide, phaseRow(v.key, v.rank, "recording", v.early, v.late, v.glide, v.energy, c, c*v.energy))
	}
	for name, data := range map[string][][]string{"pitch": pitch, "coherence": coherence, "residual": residual, "glide": glide} {
		writeGapCSV(filepath.Join(root, name+".csv"), data)
	}
}
