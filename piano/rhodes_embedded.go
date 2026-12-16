//go:build !pianofiles && !js && !wasip1

package piano

import "github.com/cwbudde/algo-piano/scripts"

func readRhodes() ([]byte, error) { return scripts.Rhodes, nil }
