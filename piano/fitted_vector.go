//go:build (!pianoweb || !wasm) && (!amd64 || purego)

package piano

func vectorAvailable(width int) bool { return false }
func (g *ModalStringGroup) advanceVector(cross, bridge float32) float32 {
	return g.applyCrossfeed(g.advanceModes(), cross, bridge)
}
