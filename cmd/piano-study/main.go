// Command piano-study preserves the original standalone fitting interface.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"

	"github.com/cwbudde/algo-piano/internal/lab/fit/compact"
)

func main() {
	if err := compact.RunStandalone(os.Args[1:], os.Stdout); err != nil && !errors.Is(err, flag.ErrHelp) {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
