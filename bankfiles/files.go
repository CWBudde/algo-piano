// Package bankfiles locates sound resources for native builds using -tags pianofiles.
package bankfiles

import (
	"fmt"
	"io/fs"
)

// FS must be set by the host adapter before creating any instruments.
// Decoded banks are shared for the lifetime of the loaded module.
var FS fs.FS

func Open(name string) (fs.File, error) {
	if FS == nil {
		return nil, fmt.Errorf("no piano bank directory for %s", name)
	}
	return FS.Open(name)
}
func Read(name string) ([]byte, error) {
	if FS == nil {
		return nil, fmt.Errorf("no piano bank directory for %s", name)
	}
	return fs.ReadFile(FS, name)
}
