//go:build !purego

package piano

import "golang.org/x/sys/cpu"

func vectorAvailable(width int) bool { return cpu.X86.HasAVX2 && width%8 == 0 }

//go:noescape
func advanceAVX2(buf, weights, out *float32, n, widthBytes, strings int, cross, bridge, drive float32) float32

func (g *ModalStringGroup) advanceVector(cross, bridge float32) float32 {
	n, strings := len(g.order), len(g.gains)
	sample := advanceAVX2(&g.soaBuf[0], &g.gains[0], &g.stringOut[0],
		n, 4*int(g.modeStart[1]), strings,
		cross*modalCrossfeedScale, bridge*modalCrossfeedScale, g.resonanceDrive)
	g.resonanceDrive = 0
	g.flushAge++
	if g.flushAge == modalFlushStride {
		g.flushDenormalModes()
		g.flushAge = 0
	}
	return sample
}
