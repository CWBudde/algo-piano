// Command hammer-ab isolates fitted contact time at three radiation taps.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/cwbudde/algo-piano/internal/hammerstudy"
)

func main() {
	dir := flag.String("out", "out/hammer-ab", "output directory for raw and matched stereo WAVs and onset.json")
	flag.Parse()
	if err := run(*dir); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(dir string) error {
	rig, err := hammerstudy.Load()
	if err != nil {
		return err
	}
	var takes []hammerstudy.Take
	for _, path := range []string{"dry", "body", "full"} {
		for _, variant := range []struct {
			name  string
			scale float32
		}{{"fit", rig.Contact()}, {"unit", 1}} {
			p, err := rig.Engine(path, variant.scale)
			if err != nil {
				return err
			}
			t, err := hammerstudy.Measure(path+"-"+variant.name, variant.scale, hammerstudy.Render(p, 118))
			if err != nil {
				return err
			}
			takes = append(takes, t)
		}
	}
	return hammerstudy.Save(dir, takes)
}
