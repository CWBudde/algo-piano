//go:build !js && !wasip1

// Package fullrange embeds the A0–C8 calibration data for native instruments.
package fullrange

import (
	"embed"
	"io/fs"
)

//go:embed banks/dwg.json.gz banks/modal.json.gz banks/dwg-salamander.json.gz banks/modal-salamander.json.gz
var files embed.FS

// Open returns a compressed fit by filename.
func Open(name string) (fs.File, error) { return files.Open("banks/" + name) }
