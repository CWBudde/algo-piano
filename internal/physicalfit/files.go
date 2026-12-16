//go:build pianofiles && !js && !wasip1

package physicalfit

import (
	"io/fs"
	"strings"

	"github.com/cwbudde/algo-piano/bankfiles"
)

var banks = newBanks(openFile, 48, 83)
var fullBanks = newBanks(openFile, 21, 108)

func openFile(name string) (fs.File, error) {
	stem := strings.TrimSuffix(name, ".json.gz")
	if stem == "modal" || stem == "dwg" {
		stem += "-steinway"
	}
	return bankfiles.Open(stem + ".bank")
}
