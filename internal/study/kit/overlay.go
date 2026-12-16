package kit

import (
	"go/format"
	"os"
	"path/filepath"
	"strings"
)

// Overlay collects replacements for "go build -overlay", so that studies can
// measure variants of the engine without touching its sources.
type Overlay struct {
	root, out string
	replace   *Object
}

// NewOverlay replaces files of the checkout at root with files kept in out.
func NewOverlay(root, out string) *Overlay {
	return &Overlay{Must(filepath.Abs(root)), Must(filepath.Abs(out)), NewObject()}
}

// Patch edits a source file. Each pair holds a text that must occur exactly
// once and its substitute. The result is gofmt-formatted.
func (o *Overlay) Patch(name string, edits ...[2]string) {
	o.PatchFrom(name, filepath.Join(o.root, name), edits...)
}

// PatchFrom is Patch with the original text taken from another file.
func (o *Overlay) PatchFrom(name, source string, edits ...[2]string) {
	o.Put(name, Edited(string(Must(os.ReadFile(source))), edits...))
}

// Put provides the content of a file.
func (o *Overlay) Put(name, text string) {
	if strings.HasSuffix(name, ".go") {
		text = string(Must(format.Source([]byte(text))))
	}
	dest := filepath.Join(o.out, filepath.Base(name))
	WriteFile(dest, []byte(text))
	o.Add(name, dest)
}

// Add serves an existing file under a name in the checkout.
func (o *Overlay) Add(name, file string) {
	o.replace.Set(filepath.Join(o.root, name), Must(filepath.Abs(file)))
}

// Write stores overlay.json and returns its path.
func (o *Overlay) Write() string {
	path := filepath.Join(o.out, "overlay.json")
	WriteFile(path, Encode(NewObject("Replace", o.replace), false))
	return path
}

// Edited applies exact, unique substitutions to a text.
func Edited(text string, edits ...[2]string) string {
	for _, e := range edits {
		text = Replace(text, e[0], e[1])
	}
	return text
}

// OverlaySteps expose overlays to the shell drivers of the studies.
var OverlaySteps = map[string]func(args []string){
	"make": makeOverlay,
	"swap": swapOverlay,
}

func splitPair(s string) (name, file string) {
	name, file, ok := strings.Cut(s, "=")
	Assert(ok, "expected NAME=FILE, got %q", s)
	return name, file
}

// makeOverlay prints an overlay for files of the checkout at ROOT.
func makeOverlay(args []string) {
	Args(args, 2, -1, "overlay make ROOT NAME=FILE... > overlay.json")
	o := NewOverlay(args[0], ".")
	for _, a := range args[1:] {
		o.Add(splitPair(a))
	}
	Must(os.Stdout.Write(Encode(NewObject("Replace", o.replace), false)))
}

// swapOverlay prints an existing overlay with other replacement files for the
// entries whose path ends in /NAME.
func swapOverlay(args []string) {
	Args(args, 2, -1, "overlay swap OVERLAY.json NAME=FILE... > overlay.json")
	overlay := ReadObject(args[0])
	replace := overlay.Object("Replace")
	for _, a := range args[1:] {
		name, file := splitPair(a)
		found := false
		for _, k := range replace.Keys() {
			if strings.HasSuffix(k, "/"+name) {
				replace.Set(k, Must(filepath.Abs(file)))
				found = true
			}
		}
		Assert(found, "%s has no entry for %s", args[0], name)
	}
	Must(os.Stdout.Write(Encode(overlay, false)))
}
