package main

import (
	"encoding/gob"
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/globalfit"
	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// One held measurement per seed, in campaign order. The worker needs
// spectra and scalar measurements only. No PCM goes into the pack.
type actionInput struct {
	Data multiInput
	Base []calibration
	Held []actionReference
}
type actionReference struct {
	Pitch, Decay float64
	Background   [2]float64
	Available    bool
}

const actionBins = (1200*4096 + frames - 1) / frames

func actionMeasure(c calibration, strike []float64) actionReference {
	l := slices.Index(grandGrid, c.Held)
	path := iowaPath(os.Getenv("IOWA_DIR"), os.Getenv("IOWA_CENTRAL"), c.Key, l)
	raw, mid, start := iowaStrike(path, c.Key, l)
	kit.Assert(slices.Equal(mid[start:start+frames], strike), "source mismatch")
	a := actionReference{Pitch: campaignPitch(strike, c.Key), Decay: campaignDecay(strike)}
	if start < 4096 {
		return a
	}
	a.Available = true
	left, right := make([]float64, 4096+9600), make([]float64, 4096+9600)
	for i := range left {
		n := 2 * (start - 4096 + i)
		left[i], right[i] = raw[n], raw[n+1]
	}
	gain := 1 / math.Sqrt(.5*(kit.Power(left[4096:])+kit.Power(right[4096:])))
	mono := globalfit.FrameSpectra(kit.Scaled(mid[start-4096:start], 1/kit.RMS(strike[:9600])))
	power := scaledChannelSpectra(left[:4096], right[:4096], gain)
	a.Background = [2]float64{kit.Energy(mono[0][:actionBins]), kit.Energy(power[0][:actionBins])}
	return a
}

func TestActionPrepare(t *testing.T) {
	dir := os.Getenv("ACTION_PREPARE")
	if dir == "" {
		t.Skip("offline input extraction")
	}
	d, a, refs := multiData(t)
	parent := campaignHash(d)
	var fit multiFit
	for n := 0; n <= slices.Index(fixedStages, "steps-248"); n++ {
		fit = fixedProtocol.load(os.Getenv("ACTION_FIXED"), n, parent)
		multiCheck(t, d.Seed, fit)
		parent = campaignHash(fit)
	}
	pack := actionInput{Data: d, Base: kit.Map(fit.Best, func(x multiChoice) calibration { return x.Key }), Held: make([]actionReference, len(d.Seed))}
	kit.Parallel(len(d.Seed), 4, func(i int) {
		c := d.Seed[i]
		pack.Held[i] = actionMeasure(c, a.At(c.Key - 21).Rows()[slices.Index(grandGrid, c.Held)][:frames])
	})
	for i, r := range pack.Held {
		if !r.Available {
			t.Log("no preceding frame", pack.Base[i].Key, pack.Base[i].Held)
		}
	}
	ref := checkLedger(t, "multistart/fixed/", fixedStages).incumbent
	rows := measureCampaign(pack.Base, a, refs)
	actionCompare(t, ref, rows)
	t.Logf("verified %d starting predictions, %.12f", len(rows), summarize(rows).Score)
	name := filepath.Join(dir, "input.gob")
	f := kit.Must(os.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600))
	kit.Check(gob.NewEncoder(f).Encode(pack))
	kit.Check(f.Close())
}

func actionCompare(t *testing.T, a, b []observation) {
	t.Helper()
	if len(a) != len(b) {
		t.Fatal("incomplete predictions")
	}
	for i, x := range a {
		y := b[i]
		x.RenderUS = y.RenderUS
		if x != y {
			t.Fatal("prediction mismatch", i, x, y)
		}
	}
}

func readAction(dir string) actionInput {
	f := kit.Must(os.Open(filepath.Join(dir, "input.gob")))
	var d actionInput
	kit.Check(gob.NewDecoder(f).Decode(&d))
	kit.Check(f.Close())
	return d
}
