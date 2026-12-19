// Package harpsichord loads Combined Resonator Hybrid harpsichords.
package harpsichord

import (
	"fmt"
	"io"
	"strings"

	"github.com/cwbudde/algo-piano/keyboard"
)

type Bank = keyboard.Bank
type Engine = keyboard.Engine

func Decode(src io.Reader, sound string) (*Bank, error) {
	if !strings.HasPrefix(sound, "harpsi-") {
		return nil, fmt.Errorf("unknown harpsichord %q", sound)
	}
	data, err := io.ReadAll(io.LimitReader(src, 64<<20))
	if err != nil {
		return nil, err
	}
	return keyboard.Decode(data, "dwg", sound)
}
