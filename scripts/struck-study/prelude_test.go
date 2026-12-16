package main

import (
	"io"
	"testing"
)

// Score, pedal and velocity tests live with the shared performance package.
func TestMissingBank(t *testing.T) {
	if err := prelude("missing.json.gz", "../kawai-dwg/listen/prelude.txt", io.Discard); err == nil {
		t.Fatal("missing bank accepted")
	}
}
