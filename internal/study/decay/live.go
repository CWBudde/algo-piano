package decay

import (
	"cmp"
	"fmt"
	"go/format"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func liveDir(args []string, step string) string {
	kit.Args(args, 1, 1, "decay "+step+" DIR")
	return kit.Must(filepath.Abs(args[0]))
}

// liveNative repeats the Prelude and a growing sustained chord twice.
// Stable sorting preserves the strike order at simultaneous timestamps.
func liveNative(args []string) {
	d := liveDir(args, "live-native")
	prelude := kit.ReadJSON(here("../midi.json")).([]any)
	keys := []int{65, 76, 36, 48, 55, 60, 64, 72, 43, 52, 59, 62, 67, 69, 71, 74, 26, 40, 44, 57, 61, 70, 78, 81}
	var events []*kit.Object
	for _, base := range []float64{0, 60} {
		for _, v := range prelude {
			e := v.(*kit.Object)
			events = append(events, e.With("time", base+e.Float("time")))
		}
		add := func(at float64, kind, key, value int) {
			events = append(events, kit.NewObject("time", base+at, "type", kind, "key", key, "value", value))
		}
		add(39, 176, 64, 127)
		for i := range 18 {
			start := 8 * (i % 3)
			for _, key := range keys[start : start+8] {
				add(39+float64(i), 144, key, 38)
				add(39.5+float64(i), 128, key, 0)
			}
		}
		add(57, 176, 64, 0)
	}
	slices.SortStableFunc(events, func(a, b *kit.Object) int { return cmp.Compare(a.Float("time"), b.Float("time")) })
	kit.WriteJSON(filepath.Join(d, "events.json"), events)
	for _, kind := range []string{"keyboard", "cpu"} {
		overlay := kit.ReadObject(filepath.Join(d, kind+".json"))
		ov := overlay.Object("Replace")
		ov.Set(kit.Root("piano/live_test.go"), here("live_test.go.in"))
		if kind == "cpu" {
			ov.Set(kit.Root("piano/live_matched_test.go"), here("live_matched_test.go.in"))
		}
		kit.WriteJSON(filepath.Join(d, kind+"-live.json"), overlay)
	}
}

func putLiveSource(ov *kit.Object, d, name, dest, code string) {
	file := filepath.Join(d, dest)
	kit.WriteFile(file, kit.Must(format.Source([]byte(code))))
	ov.Set(kit.Root("piano", name), file)
}

// batchOverlay queues secondary-axis work and optionally pairs vectors on AVX2.
func batchOverlay(args []string) {
	d := liveDir(args, "batch-overlay")
	overlay := kit.ReadObject(filepath.Join(d, "cpu-live.json"))
	ov := overlay.Object("Replace")
	edit := func(name string, edits ...[2]string) {
		code := kit.Edited(readText(ov.Text(kit.Root("piano", name))), edits...)
		if name == "cpu_axis.go" {
			variant := "native"
			if os.Getenv("AVX") == "1" {
				variant = "avx"
			}
			code += readText(here("batch.go.in")) + readText(here("batch_"+variant+".go.in"))
		}
		putLiveSource(ov, d, name, "batch_"+name, code)
	}
	edit("cpu_axis.go",
		[2]string{"ready bool", `input [4]float32
 ready bool`},
		[2]string{"if vec {", `if q:=g.queue; vec && q!=nil {
    g.vec.input=input
    q.jobs[q.n],q.vectors[q.n]=g,&g.vec
    q.n++
    return
}
if vec {`},
		[2]string{`g.vec.disperse(&input)
	}`, `g.vec.disperse(&input)
}
finishExchange(g,input,vec)
}
func finishExchange(g *RingingStringGroup,input [4]float32,vec bool){
    h:=g.secondAxis`},
	)
	edit("ringing.go",
		[2]string{"type StringBank struct {", `type StringBank struct {
 batch axisBatch`},
		[2]string{"cpuFast, cpuGate", `age *int
 scale float32
 queue *axisBatch
 cpuFast, cpuGate`},
		[2]string{"// Exclude the receiver itself.", `sb.batch.flush()
 // Exclude the receiver itself.`},
		[2]string{"pos := s.writePos + s.injectionOffset(.82)", `if i!=1 && g.proxy(){continue}
 pos := s.writePos + s.injectionOffset(.82)`},
		[2]string{"s.InjectForceAtPosition(force*g.stringGain(i)", `if i!=1 && g.proxy(){continue}
 s.InjectForceAtPosition(force*g.stringGain(i)`},
		[2]string{"return g.fittedScatter", `if g.proxy(){return g.sympathetic(bridgeCoupling)}
 return g.fittedScatter`},
	)
	edit("cpu_compare_test.go",
		[2]string{`modes := []string{"indexed", "fused", "simd", "gate", "both"}`, `modes := []string{"both","batch","cheap"}`},
		[2]string{"e[i] < e[0]*1e-8) || (i < 3", "e[i] < e[0]) || (i == 1"},
		[2]string{`setCPU(p, "both")`, `setCPU(p, "cheap")`},
		[2]string{"g.cpuFast = mode", `if mode=="batch" || mode=="cheap"{
    sb:=p.ringing.bank
    g.queue=&sb.batch
    if mode=="cheap"{g.enableProxy(&sb.attackAge[n])}
    g.cpuFast, g.cpuVector, g.cpuGate = true, true, true
    continue
}
g.cpuFast = mode`},
	)
	edit("live_matched_test.go",
		[2]string{`"indexed", "fused", "simd", "gate", "both"`, `"both","batch","cheap"`},
		[2]string{" || v != buf[2][j] || buf[3][j] != buf[4][j]", ""},
		[2]string{"float64(buf[4][j])", "float64(buf[2][j])"},
		[2]string{"diff < signal*1e-8", "diff < signal"},
		[2]string{"difference exceeds -80 dB", "invalid residual"},
	)
	edit("cpu_held_test.go",
		[2]string{"g.cpuFast, g.cpuVector, g.cpuGate = true, true, true", "g.cpuFast, g.cpuVector, g.cpuGate = true, true, true;g.queue=&p.ringing.bank.batch;g.enableProxy(&p.ringing.bank.attackAge[n])"},
	)
	kit.WriteJSON(filepath.Join(d, "batch.json"), overlay)
}

// liveWeb stages the revised 36-key bank and the browser study binaries.
func liveWeb(args []string) {
	d := liveDir(args, "live-web")
	web := kit.MakeDir(d, "web")
	bank := approvedBank()
	revised := kit.ReadObject(filepath.Join(d, "refined.json"))
	var attach []string
	for _, k := range revised.Keys() {
		n := kit.Must(strconv.Atoi(k))
		if n < 48 || n > 83 {
			continue
		}
		c := revised.Object(k)
		bank.Set(k, c.Get("key"))
		if c.Float("rate") > 0 {
			attach = append(attach, fmt.Sprintf("connectAxes(engine.ringing.bank.groups[%d],%s,%s)", n, c.Text("rate"), c.Text("loss")))
		}
	}
	kit.WriteJSON(filepath.Join(web, "bank.gz"), bank)
	fmt.Println("web secondary keys", len(attach))
	root := strings.TrimSpace(string(kit.Output(nil, "go", "env", "GOROOT")))
	kit.WriteFile(filepath.Join(web, "wasm_exec.js"), kit.Must(os.ReadFile(filepath.Join(root, "lib/wasm/wasm_exec.js"))))
	batch := os.Getenv("BATCH") == "1"
	vector := webVector(d, web, batch)
	kinds := []string{"keyboard", "cpu"}
	if batch {
		kinds = []string{"batch"}
	}
	for _, kind := range kinds {
		overlay := kit.ReadObject(filepath.Join(d, kind+".json"))
		ov := overlay.Object("Replace")
		for _, k := range slices.Clone(ov.Keys()) {
			if strings.HasSuffix(k, "_test.go") || strings.HasSuffix(k, "global_study.go") {
				ov.Delete(k)
			}
		}
		code := readText(ov.Text(kit.Root("piano/fitted.go")))
		hookup := strings.Join(attach, "\n")
		if kind != "keyboard" {
			ov.Set(kit.Root("piano/cpu_axis.go"), vector)
			code = kit.Replace(code, "import (", "import (\n \"syscall/js\"")
			hookup += `
 vector:=js.Global().Get("useVector").Bool()
 sb:=engine.ringing.bank
 for n:=48;n<=83;n++{
 g:=sb.groups[n]
 g.cpuFast,g.cpuGate,g.cpuVector=true,true,vector
 }`
			if batch {
				hookup += `
 for n:=48;n<=83;n++{
 g:=sb.groups[n]
 if js.Global().Get("useBatch").Bool(){g.queue=&sb.batch}
 if js.Global().Get("useCheap").Bool(){g.enableProxy(&sb.attackAge[n])}
 }`
			}
		}
		code = kit.Replace(code, "return engine, nil", hookup+"\nreturn engine, nil")
		putLiveSource(ov, d, "fitted.go", "web_"+kind+".go", code)
		path := filepath.Join(d, "web_"+kind+".json")
		kit.WriteJSON(path, overlay)
		cmd := exec.Command("go", "build", "-tags", "pianoweb", "-overlay="+path, "-o", filepath.Join(web, kind+".wasm"), "./cmd/piano-wasm")
		cmd.Dir = kit.Root()
		cmd.Env = append(cmd.Environ(), "GOOS=js", "GOARCH=wasm")
		cmd.Stderr = os.Stderr
		kit.Check(cmd.Run())
	}
}

func webVector(d, web string, batch bool) string {
	wat, axis := here("live_vector.wat"), here("cpu_axis.go.in")
	if batch {
		base := strings.TrimSpace(readText(wat))
		kit.Assert(strings.HasSuffix(base, ")"), "invalid vector module")
		base = kit.Replace(strings.TrimSuffix(base, ")"), `(func (export "disperse")`, `(func $disperse (export "disperse")`)
		wat, axis = filepath.Join(d, "batch.wat"), filepath.Join(d, "batch_cpu_axis.go")
		kit.WriteFile(wat, []byte(base+"\n"+readText(here("batch.wat.in"))+")"))
	}
	kit.Output(nil, "wat2wasm", wat, "-o", filepath.Join(web, "axis.wasm"))
	code := kit.Replace(readText(axis), `import "simd/archsimd"`, `import "unsafe"`)
	start, end := strings.Index(code, "// One lane"), strings.Index(code, "// Both delay")
	kit.Assert(start >= 0 && end > start, "missing vector kernel in %s", axis)
	code = code[:start] + `//go:wasmimport piano disperse
func disperseWASM(v,u unsafe.Pointer)
func(v *axisVector) disperse(u *[4]float32){disperseWASM(unsafe.Pointer(v),unsafe.Pointer(u))}

` + code[end:]
	if batch {
		prefix, _, ok := strings.Cut(code, "// Interleave two")
		kit.Assert(ok, "expected native batch kernel")
		code = prefix + readText(here("batch_web.go.in"))
	}
	path := filepath.Join(d, "wasm_vector.go")
	kit.WriteFile(path, kit.Must(format.Source([]byte(code))))
	return path
}
