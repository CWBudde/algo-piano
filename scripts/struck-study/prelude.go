package main

import (
	"encoding/binary"
	"io"
	"os"

	"github.com/cwbudde/algo-piano/internal/lab/performance"
)

// Preserve the old raw audio interface for scripts that supply their own score.
func prelude(path, events string, out io.Writer) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	inst, err := performance.New(path, "measured", data)
	if err != nil {
		return err
	}
	f, err := os.Open(events)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	audio, err := inst.Prelude(f)
	if err != nil {
		return err
	}
	return binary.Write(out, binary.LittleEndian, audio)
}
