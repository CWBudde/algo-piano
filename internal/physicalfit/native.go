//go:build !js && !wasip1

package physicalfit

import "github.com/cwbudde/algo-piano/scripts/steinway-physical/full-range"

var fullBanks = newBanks(fullrange.Open, 21, 108)
