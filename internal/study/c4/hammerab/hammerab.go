// Package hammerab isolates fitted contact time at three radiation taps.
package hammerab

import (
	"flag"

	"github.com/cwbudde/algo-piano/internal/hammerstudy"
	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Run executes the study step with its own flags.
func Run(args []string) {
	fs := flag.NewFlagSet("studies c4 hammer-ab", flag.ExitOnError)
	dir := fs.String("out", "out/hammer-ab", "output directory for raw and matched stereo WAVs and onset.json")
	_ = fs.Parse(args) // ExitOnError
	kit.Check(run(*dir))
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
