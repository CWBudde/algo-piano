//go:build pianofiles

package piano

import "github.com/cwbudde/algo-piano/bankfiles"

func readRhodes() ([]byte, error) { return bankfiles.Read("modal-rhodes.bank") }
