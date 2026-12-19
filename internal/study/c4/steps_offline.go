//go:build offline

package c4

import (
	"github.com/cwbudde/algo-piano/internal/study/c4/bridge"
	"github.com/cwbudde/algo-piano/internal/study/c4/contact"
	"github.com/cwbudde/algo-piano/internal/study/c4/radiation"
)

func init() {
	Steps["bridge"] = bridge.Run
	Steps["contact"] = contact.Run
	Steps["radiation"] = radiation.Run
}
