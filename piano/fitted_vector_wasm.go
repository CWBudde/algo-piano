//go:build pianoweb && wasm

package piano

import "unsafe"

//go:wasmimport piano available
func vectorPresent() uint32

func vectorAvailable(width int) bool { return width%4 == 0 && vectorPresent() != 0 }

//go:wasmimport piano advance
func vectorAdvance(buf unsafe.Pointer, n, strings uint32, gains, out unsafe.Pointer, cross, bridge, drive float32) float32

func (g *ModalStringGroup) advanceVector(cross, bridge float32) float32 {
	sample := vectorAdvance(unsafe.Pointer(&g.soaBuf[0]), uint32(len(g.order)), uint32(len(g.gains)), unsafe.Pointer(&g.gains[0]), unsafe.Pointer(&g.stringOut[0]), cross*modalCrossfeedScale, bridge*modalCrossfeedScale, g.resonanceDrive)
	g.resonanceDrive = 0
	g.flushAge++
	if g.flushAge == modalFlushStride {
		g.flushDenormalModes()
		g.flushAge = 0
	}
	return sample
}
