package decay

import (
	"os"
	"path/filepath"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// adaptive edits a fresh batch-overlay directory. Only the scratch sources
// change.
func adaptive(args []string) {
	kit.Args(args, 1, 1, "decay adaptive DIR")
	d := args[0]
	kit.Assert(filepath.IsAbs(d) && kit.Exists(filepath.Join(d, "batch.json")), "expected the absolute path of a freshly generated batch overlay")
	checks := string(kit.Must(os.ReadFile(here("adaptive_test.go.in"))))
	// In this isolated overlay the existing cheap slot runs adaptive processing.
	// Keep a fixed proxy for the matched comparison.
	edit := func(file string, pairs ...string) {
		dir := filepath.Join(d, filepath.Dir(file))
		name := filepath.Base(file)
		text := string(kit.Must(os.ReadFile(filepath.Join(dir, name))))
		for i := 0; i < len(pairs); i += 2 {
			text = kit.Replace(text, pairs[i], pairs[i+1])
		}
		if name == "batch_cpu_compare_test.go" {
			text += "\n" + checks
		}
		kit.NewOverlay(dir, dir).Put(name, text)
	}
	edit("batch_ringing.go",
		"type RingingStringGroup struct {", "type RingingStringGroup struct {\n fixedProxy, promoted bool",
		"injectResonance(energy float32) {", "injectResonance(energy float32) {\n g.observeDrive(energy,2e-6)",
		"func (g *RingingStringGroup) injectCouplingForce(force float32) {", "func (g *RingingStringGroup) injectCouplingForce(force float32) {\n g.observeDrive(force,1e-6)",
		"g.retireAxis()", "g.promoted=false;g.retireAxis()")
	edit("cpu/reset.go", "case *RingingStringGroup:", "case *RingingStringGroup:\n g.promoted=false")
	edit("batch_cpu_axis.go",
		"return g.age != nil && *g.age == 0 && !g.keyDown }", `return g.age != nil && !g.promoted && *g.age == 0 && !g.keyDown }
 // Latch before depositing a strong drive. Never switch down during a beat minimum.
 func(g *RingingStringGroup)observeDrive(x,limit float32){
 if !g.fixedProxy && !g.promoted && (x>limit || x< -limit) && g.proxy(){g.promoted=true}
 }`,
		"return g.scale * y", "sample:=g.scale*y; g.observeDrive(sample,8e-6); return sample")
	edit("batch_cpu_compare_test.go",
		`if mode == "batch" || mode == "cheap" {`, `if mode == "batch" || mode == "cheap" || mode=="fixed" {`,
		`if mode == "cheap" {`, `if mode=="cheap" || mode=="fixed" {g.fixedProxy=mode=="fixed"`)
	edit("batch_live_matched_test.go", `"both", "batch", "cheap"`, `"both", "fixed", "cheap"`,
		"var signal, diff float64", "var signal, diff, fixed float64",
		"if v != buf[1][j] {\n\t\t\t\tt.Fatalf(\"divergent kernel %d\", b)\n\t\t\t}", "delta:=float64(v)-float64(buf[1][j]);fixed+=delta*delta",
		"t.Logf(\"relative RMS", "t.Logf(\"fixed RMS %.3f dB\",10*math.Log10(fixed/signal)); t.Logf(\"relative RMS")

	// Reuse the live report's native and browser aggregators. The browser
	// retains its exact batching control for the 60-second hash comparison.
	report := kit.NewOverlay(kit.Root(), kit.MakeDir(d, "report"))
	report.Patch("internal/study/decay/live_report.go",
		[2]string{`native = []string{"before", "batch", "cheap"}`, `native = []string{"both", "fixed", "cheap"}`},
		[2]string{`matched = []string{"both", "batch", "cheap"}`, `matched = []string{"both", "fixed", "cheap"}`})
	report.Write()
}
