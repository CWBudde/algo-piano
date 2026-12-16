//go:build pianofiles

package compact

import "github.com/cwbudde/algo-piano/bankfiles"

func readBank(sound string, outer bool) ([]byte, error) {
	prefix := "compact-"
	if outer {
		prefix += "outer-"
	}
	return bankfiles.Read(prefix + sound + ".bank")
}
