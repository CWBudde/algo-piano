//go:build !js && !wasip1

// Package fullrange embeds the native Steinway B and Yamaha C5 A0–C8 fits.
package fullrange

import (
	"embed"
	"io/fs"
)

//go:embed banks/dwg.json.gz banks/modal.json.gz banks/dwg-salamander.json.gz banks/modal-salamander.json.gz
var files embed.FS

// Open returns a compressed fit by filename.
func Open(name string) (fs.File, error) {
	f, err := files.Open("banks/" + name)
	if err != nil {
		return OpenShared(name)
	}
	return f, nil
}
