//go:build !pianofiles

package compact

import (
	"embed"
)

//go:embed banks/*.bin.gz
var files embed.FS

func readBank(sound string, outer bool) ([]byte, error) {
	if !outer {
		return nil, nil
	}
	return files.ReadFile("banks/" + sound + ".bin.gz")
}
