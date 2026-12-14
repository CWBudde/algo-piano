//go:build !pianoweb || !wasm

package piano

func vectorAvailable() bool { return false }
func (g *ModalStringGroup) advanceVector(cross, bridge float32) float32 {
	return g.applyCrossfeed(g.advanceModes(), cross, bridge)
}
