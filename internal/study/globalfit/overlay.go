package globalfit

import (
	"os"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Template reads a Go source template kept next to the study notes.
func Template(name string) string {
	return string(kit.Must(os.ReadFile(kit.Root("scripts/steinway-physical", name))))
}

// writeOverlay adds the study renderer, its access to single notes and two
// rate-specific strike scales per velocity. Shipped structures stay untouched.
func writeOverlay(args []string) {
	kit.Args(args, 1, 1, "global overlay OUT")
	bank := string(kit.Must(os.ReadFile(kit.Root("internal/physicalfit/bank.go"))))
	kit.Assert(strings.Contains(bank, "Dispersive"), "the fallback experiment requires the Kawai DWG extension")
	const study = "scripts/steinway-physical/globalfit/"
	o := kit.NewOverlay(kit.Root(), args[0])
	o.Add("piano/global_study.go", kit.Root(study+"access.go.in"))
	o.Add("piano/global_performance_test.go", kit.Root(study+"performance_test.go.in"))
	// "go build" names the program by file, which has to end in .go.
	kit.WriteFile(args[0]+"/render.go", []byte(Template("globalfit/render.go.in")))
	o.Add("global_render.go", args[0]+"/render.go")
	o.Patch("internal/physicalfit/bank.go",
		[2]string{"type Note struct {", "type Note struct {\n StudyGain [2][128]float64"})
	// Both kinds of notes compute their level alike.
	const level = "level := min(1., float64(vel)/32) * strikeAdjustment(v, vel, sr)"
	fitted := string(kit.Must(os.ReadFile(kit.Root("piano/fitted.go"))))
	kit.Assert(strings.Count(fitted, level) == 2, "expected two level computations in fitted.go")
	o.Put("piano/fitted.go", strings.ReplaceAll(fitted, level, level+`
	rateIndex := 0
	if sr == 44100 {
		rateIndex = 1
	}
	if g := v.StudyGain[rateIndex][vel]; g > 0 {
		level *= g
	}`))
	o.Write()
}
