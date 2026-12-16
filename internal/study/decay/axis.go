package decay

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/globalfit"
	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// goTool runs the Go toolchain in the repository.
func goTool(env []string, args ...string) {
	cmd := exec.Command("go", args...)
	cmd.Dir = kit.Root()
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	cmd.Env = append(os.Environ(), env...)
	kit.Check(cmd.Run())
}

// axis describes a renderer with a second polarization.
type axis struct {
	exchange, loss float64
	// variable lets every job choose exchange and loss.
	variable bool
}

// build writes the overlay and renderer to a folder in dir.
func (a axis) build(dir, folder string) {
	out := kit.MakeDir(dir, folder)
	o := kit.NewOverlay(kit.Root(), out)
	o.Patch("piano/ringing.go", [2]string{
		"type RingingStringGroup struct {",
		"type RingingStringGroup struct {\n secondAxis *RingingStringGroup\n exchangeFraction [3]float32",
	})
	_, code, ok := strings.Cut(readText(here("coupling_axis.go.in")), "func connectAxes")
	kit.Assert(ok, "coupling_axis.go.in lost connectAxes")
	code = strings.NewReplacer("primaryAxis = nil", "g.secondAxis = nil", "primaryAxis = g", "",
		"secondAxis", "g.secondAxis", "exchangeFraction", "g.exchangeFraction").Replace("func connectAxes" + code)
	o.Put("piano/fitted.go", kit.Edited(readText(kit.Root("piano/fitted.go")), [2]string{
		"g.reflectIncident(cross, bridge, sample, 0)",
		"g.reflectIncident(cross, bridge, sample, 0)\n if g.secondAxis != nil {exchangeAxes(g)}",
	})+code)

	params, values, call := "", fmt.Sprintf("%g, %g", a.exchange, a.loss), ""
	render := [][2]string{}
	if a.variable {
		params, values, call = ", rate, loss float64", "rate, loss", ", job.Exchange, job.Loss"
		render = append(render, [2]string{"type Job struct {", "type Job struct {\n Exchange, Loss float64"})
	}
	o.Put("piano/global_study.go", globalfit.Template("globalfit/access.go.in")+
		fmt.Sprintf("\nfunc SetStudyAxis(p *Piano, n int%s) { connectAxes(p.ringing.bank.groups[n], %s) }\n", params, values))
	render = append(render, [2]string{"p.Reset()", "p.Reset()\n piano.SetStudyAxis(p, n" + call + ")"})
	o.Put("global_render.go", kit.Edited(globalfit.Template("globalfit/render.go.in"), render...))
	overlay := o.Write()
	goTool(nil, "build", "-tags", "asm", "-overlay="+overlay, "-o", kit.Must(filepath.Abs(filepath.Join(out, "render"))), "./global_render.go")
	for _, sound := range []string{c3, kawai} {
		if kit.Exists(filepath.Join(dir, sound)) && !kit.Exists(filepath.Join(out, sound)) {
			kit.Check(os.Symlink(kit.Must(filepath.EvalSymlinks(kit.Must(filepath.Abs(filepath.Join(dir, sound))))), filepath.Join(out, sound)))
		}
	}
}

// studyAxis builds the second polarization, or fits one note with it.
func studyAxis(args []string) {
	kit.Args(args, 1, 3, "decay axis DIR [SOUND KEY | variable]")
	switch len(args) {
	case 1:
		axis{exchange: .45, loss: .1}.build(args[0], "axis")
	case 2:
		kit.Assert(args[1] == "variable", "expected SOUND KEY or variable")
		axis{variable: true}.build(args[0], "axis")
	default:
		jointFit(filepath.Join(args[0], "axis"), args[1], kit.Must(strconv.Atoi(args[2])), 10, args[0], nil)
	}
}

// approvedBank is the fit that was approved by listening.
func approvedBank() *kit.Object { return kit.ReadObject(here("results/dwg-yamaha-c3.json.gz")) }

func approved(n int) *kit.Object { return approvedBank().Object(strconv.Itoa(n)) }

// exchanges names the folders of the compared polarizations by their rate.
var exchanges = []string{"0", "0.2", "0.45", "0.9"}

// exchangeDir is the folder with the renderer and fits for an exchange rate.
func exchangeDir(dir, exchange string) string {
	if exchange == "0" {
		return dir
	}
	return filepath.Join(dir, exchange)
}

// focusFit compares equal optimization budgets, all starting at the approved
// fit.
func focusFit(args []string) {
	kit.Args(args, 1, 3, "decay focus DIR [KEY EXCHANGE]")
	if len(args) == 1 {
		for _, e := range exchanges[1:] {
			axis{exchange: kit.Number(e), loss: .1}.build(args[0], e)
		}
		return
	}
	kit.Args(args, 3, 3, "decay focus DIR [KEY EXCHANGE]")
	n := kit.Must(strconv.Atoi(args[1]))
	exchange := strconv.FormatFloat(kit.Number(args[2]), 'f', -1, 64)
	fmt.Println("exchange", exchange, "note", n)
	jointFit(exchangeDir(args[0], exchange), c3, n, 10, args[0], approved(n))
}
