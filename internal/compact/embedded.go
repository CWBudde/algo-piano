//go:build (!pianoweb || !js) && !pianofiles

package compact

import (
	_ "embed"
	"sync"
)

// Web banks cover MIDI 48–83. Native builds share these same rows.
// See web/README.md for recording credits.
var (
	//go:embed steinway.bin.gz
	steinwayData []byte
	//go:embed salamander.bin.gz
	salamanderData []byte
	//go:embed kawai-grand.bin.gz
	kawaiData []byte
	//go:embed meta-upright.bin.gz
	metaData []byte
	//go:embed yamaha-c3.bin.gz
	headroomData []byte
	//go:embed rhodes.bin.gz
	rhodesData []byte

	steinway   = binaryWebBank("steinway", steinwayData)
	salamander = binaryWebBank("salamander", salamanderData)
	rhodes     = binaryWebBank("rhodes", rhodesData)
)

var webBanks = map[string]func() *bank{
	"steinway":     steinway,
	"salamander":   salamander,
	"rhodes":       rhodes,
	"kawai-grand":  binaryWebBank("kawai-grand", kawaiData),
	"meta-upright": binaryWebBank("meta-upright", metaData),
	"yamaha-c3":    binaryWebBank("yamaha-c3", headroomData),
}

func binaryWebBank(sound string, data []byte) func() *bank {
	return sync.OnceValue(func() *bank {
		b, err := decodeWebBank(sound, data)
		if err != nil {
			panic(err)
		}
		return b
	})
}
