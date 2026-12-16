//go:build (!pianoweb || !js) && !pianofiles

package physicalfit

import (
	"embed"
	"io/fs"

	"github.com/cwbudde/algo-piano/scripts/steinway-physical/full-range"
)

//go:embed dwg-rhodes.json.gz dwg.json.gz modal.json.gz dwg-salamander.json.gz modal-salamander.json.gz
var files embed.FS

var banks = newBanks(openWeb, 48, 83)

func openWeb(name string) (fs.File, error) {
	f, err := files.Open(name)
	if err != nil {
		return fullrange.OpenShared(name)
	}
	return f, nil
}
