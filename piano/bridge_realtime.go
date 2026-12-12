//go:build !offline

package piano

// No storage or callback work in ordinary builds.
type offlineBridge struct{}

func (offlineBridge) radiateBridge(x float32) float32 { return x }
