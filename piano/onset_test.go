package piano

import (
	"math"
	"testing"

	"github.com/cwbudde/algo-piano/analysis"
)

func TestC4AttackRise(t *testing.T) {
	// The tracked C4 reference rises from 10% to 90% in 25.5 ms.
	const referenceMS = 25.5
	for _, rate := range []int{44100, 48000} {
		for _, model := range []StringModel{StringModelDWG, StringModelModal} {
			cfg := defaultCoreRenderConfig()
			cfg.sampleRate, cfg.model, cfg.velocity = rate, model, 118
			cfg.blocks = (rate + 127) / 128
			x := renderCoreMono(cfg)
			m := analysis.Compare(x, x, rate)
			t.Logf("%v at %d Hz rises in %.2f ms", model, rate, m.CandRiseTimeMS)
			if !m.AttackAvailable || math.Abs(m.CandRiseTimeMS-referenceMS) > 6 {
				t.Errorf("%v at %d Hz rise = %.2f ms, want near %.1f ms", model, rate, m.CandRiseTimeMS, referenceMS)
			}
		}
	}
}

func TestAttackPreservesRingingNote(t *testing.T) {
	params := NewDefaultParams()
	params.CouplingEnabled = false
	bank := NewStringBank(48000, params)
	bank.SetKeyDown(60, true)
	bank.InjectHammerForce(60, 1, 0.18)
	for range 32 {
		bank.Process(128, nil)
	}

	// Neither a new note nor a restrike may duck a ringing string.
	bank.SetKeyDown(64, true)
	bank.InjectHammerForce(64, 1, 0.18)
	bank.InjectHammerForce(60, 1, 0.18)
	bank.Process(64, nil)
	if bank.attackAge[60] != -1 || bank.attackAge[64] <= 0 {
		t.Fatalf("unexpected attack states after restrike: C4=%d E4=%d", bank.attackAge[60], bank.attackAge[64])
	}

	bank.SetKeyDown(60, false)
	for i := 0; i < 1000 && bank.active[60]; i++ {
		bank.Process(128, nil)
	}
	bank.SetKeyDown(60, true)
	bank.InjectHammerForce(60, 1, 0.18)
	if bank.attackAge[60] != 1 {
		t.Errorf("damped note did not start a fresh attack, age=%d", bank.attackAge[60])
	}
}
