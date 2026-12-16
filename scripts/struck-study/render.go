// The historical comparison scripts pass multiple layers as JSON and expect
// concatenated mono float64 samples. Regular exports use cmd/pianolab.
package main

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"

	"github.com/cwbudde/algo-piano/internal/lab/fit/modal"
	"github.com/cwbudde/algo-piano/internal/lab/performance"
)

func main() {
	if len(os.Args) > 1 {
		if len(os.Args) != 3 {
			panic("expected instrument bank and score")
		}
		if err := prelude(os.Args[1], os.Args[2], os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	var bank struct{ Poles []modal.Pole }
	if err := json.NewDecoder(os.Stdin).Decode(&bank); err != nil {
		panic(err)
	}
	for i := range bank.Poles[0].X {
		x := performance.RenderLayer(bank.Poles, i, 480000)
		if err := binary.Write(os.Stdout, binary.LittleEndian, x); err != nil {
			panic(err)
		}
	}
}
