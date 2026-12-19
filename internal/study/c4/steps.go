// Package c4 holds the experiments that started from a single recorded C4.
package c4

import (
	"github.com/cwbudde/algo-piano/internal/study/c4/bandwidth"
	"github.com/cwbudde/algo-piano/internal/study/c4/hammerab"
	"github.com/cwbudde/algo-piano/internal/study/c4/prior"
)

// Steps are the commands of the study. The offline build tag adds the ones
// that need hooks inside the piano engine.
var Steps = map[string]func(args []string){
	"bandwidth":   bandwidth.Run,
	"hammer-ab":   hammerab.Run,
	"modal-prior": prior.Run,
}
