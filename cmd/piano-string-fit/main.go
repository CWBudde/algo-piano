// Command piano-string-fit preserves the original standalone diagnostic.
package main

import (
	"os"

	"github.com/cwbudde/algo-piano/internal/lab/diagnostic"
)

func main() {
	os.Exit(diagnostic.Legacy("piano-string-fit"))
}
