package fullrange

import (
	"embed"
	"io/fs"
)

//go:embed banks/dwg-kawai-grand.json.gz banks/modal-kawai-grand.json.gz banks/dwg-meta-upright.json.gz banks/modal-meta-upright.json.gz
//go:embed banks/dwg-yamaha-c3.json.gz banks/modal-yamaha-c3.json.gz
var shared embed.FS

// OpenShared opens the Kawai, Meta and Yamaha C3 fits used by both native and web instruments.
func OpenShared(name string) (fs.File, error) { return shared.Open("banks/" + name) }
