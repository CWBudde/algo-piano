package cli

import "github.com/cwbudde/algo-piano/internal/lab/dataset"

const rate = 48000

func recording(path string, prepared bool) ([]float64, error) {
	return dataset.Recording(path, prepared)
}
