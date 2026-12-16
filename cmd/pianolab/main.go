// Command pianolab fits and auditions instruments offline.
package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/cwbudde/algo-piano/internal/lab/cli"
	"github.com/cwbudde/algo-piano/internal/lab/diagnostic"
)

func main() {
	if err := cli.Run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "pianolab:", err)
		if errors.Is(err, diagnostic.ErrGate) {
			os.Exit(2)
		}
		os.Exit(1)
	}
}
