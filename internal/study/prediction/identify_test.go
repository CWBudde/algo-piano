package main

import (
	"os"
	"testing"
)

const identificationProtocol = "steinway-identification-2"
const firstCampaignInput = "f254a2fa58123985ccf51928e1480a6d502084c0663466dacb8df491b55342e7"

var identificationStages = []string{"baseline", "early", "loss", "sequential", "joint-register", "joint-pooled"}

// These are predeclared ablations. The training algorithm can use outputs
// of earlier stages irrespective of their scores. It never sees the scores.
func identifyStage(family string, h [][]calibration, train [][]trainingPair) ([]calibration, int) {
	switch family {
	case "early":
		return identifyAttack(h[0], train)
	case "loss":
		return identifyLoss(h[0], train)
	case "sequential":
		return identifyLoss(h[1], train)
	case "joint-register", "joint-pooled":
		return identifyJoint(h[0], h[1], h[3], train, family == "joint-pooled")
	default:
		panic("unexpected identification stage")
	}
}
func TestIdentification(t *testing.T) {
	dir := os.Getenv("IDENTIFY_RUN")
	if dir == "" {
		t.Skip("offline identification")
	}
	runRounds(t, dir, os.Getenv("IDENTIFY_BASE"), identificationProtocol)
}

func checkIdentificationSplit(keys []calibration, train [][]trainingPair) {
	if len(train) != len(keys) {
		panic("missing training rows")
	}
	for i, c := range keys {
		prev := 0
		for _, x := range train[i] {
			if x.velocity == c.Held {
				panic("held dynamic in training")
			}
			if x.velocity <= prev || x.velocity > 127 {
				panic("invalid training grid")
			}
			prev = x.velocity
		}
		if len(train[i]) < 2 {
			panic("need at least two strikes")
		}
	}
}
