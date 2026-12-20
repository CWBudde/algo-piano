package keyboard

import (
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"flag"
	"fmt"
	"github.com/cwbudde/algo-piano/internal/study/kit"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

type object = *kit.Object
type packer struct {
	root, sound string
	harp        bool
}

func (p packer) path(name string) string { return filepath.Join(p.root, name) }
func (p packer) inputs(mode string) object {
	cmd := exec.Command("python3", "-B", kit.Root("scripts/keyboard-web/actions.py"), p.sound, mode)
	cmd.Dir = p.root
	cmd.Stderr = os.Stderr
	return kit.Decode(kit.Must(cmd.Output())).(*kit.Object)
}
func (p packer) compact() string {
	switch p.sound {
	case "harpsi-french":
		return "french/french.bin.gz"
	case "harpsi-english-lute":
		return "lute/lute.bin.gz"
	}
	prefix := "banks/" + p.sound
	return prefix + kit.ReadObject(p.path(prefix+".json")).Text("m") + ".bin.gz"
}
func pcm(x []float64) string {
	kit.Assert(kit.Finite(x), "invalid action or attack")
	return base64.StdEncoding.EncodeToString(kit.EncodeF32(x))
}
func (p packer) modal(bank object, name string, key, velocity, n int) object {
	if p.harp {
		z := kit.Must(gzip.NewReader(bytes.NewReader(kit.Must(os.ReadFile(p.path("research/modal/banks/" + name + ".gz"))))))
		defer z.Close()
		raw := kit.Must(io.ReadAll(z))
		kit.Assert(len(raw) >= 8 && string(raw[:4]) == "MOD2" && int(binary.LittleEndian.Uint32(raw[4:])) == n, "invalid modal strike %s", name)
		return kit.NewObject("mod2", base64.StdEncoding.EncodeToString(raw))
	}
	entry := bank.List(strconv.Itoa(key))
	i := slices.Index(kit.Numbers(entry[1]), float64(velocity))
	kit.Assert(i >= 0, "missing velocity %d", velocity)
	var poles [][]float64
	for _, item := range entry[0].([]any) {
		m := item.(*kit.Object)
		poles = append(poles, []float64{m.Float("Hz"), m.Float("Rate"), m.Floats("X")[i], m.Floats("Y")[i]})
	}
	row := kit.NewObject("poles", poles)
	if p.sound == "cp80" {
		row.Set("attack", pcm(kit.ReadF32(p.path("cpattack/" + name + "144"))[:6144]))
	}
	return row
}
func feedback(r object, n int) object {
	kit.Assert(r.Int("samples") == n, "unexpected DWG sample count")
	values := kit.Float32s(kit.Must(hex.DecodeString(r.Text("coeff"))))
	kit.Assert(len(values)%4 == 0, "invalid DWG coefficients")
	var poles [][]float64
	for part := range slices.Chunk(values, 4) {
		poles = append(poles, part)
	}
	return kit.NewObject("delay", r.Get("D"), "count", r.Get("count"), "poles", poles)
}
func (p packer) wave(bank object, name string, n int) object {
	if p.harp {
		pair := bank.Object("rows").Object(name)
		strike := kit.ReadF32(p.path("research/harp26/treble/selected/" + name))
		row := feedback(pair.Object("strike"), n)
		row.Set("attack", pcm(strike[:6144]))
		if pair.Get("sustain") != nil {
			sustain := feedback(pair.Object("sustain"), n)
			row.Set("sustain", sustain.With("scale", sustainScale(strike[:9600]), "start", bank.Get("start"), "fade", bank.Get("fade")))
		}
		return row
	}
	r := bank.Object(name)
	kit.Assert(r.Int("samples") == n, "unexpected DWG sample count")
	level := r.Floats("quarter_db")
	attack := kit.ReadF32(p.path("dwg/" + name + ".play"))[:6144]
	// The worker reapplies this level correction after the transient.
	if len(level) > 0 {
		for i := range attack {
			j := min(i/4800, len(level)-1)
			v := level[j]
			if j+1 < len(level) {
				v += (level[j+1] - v) * float64(i%4800) / 4800
			}
			attack[i] /= math.Pow(10, v/80)
		}
	}
	return kit.NewObject("loop", r.Get("loop"), "level", r.Get("quarter_db"), "attack", pcm(attack))
}
func (p packer) banks(compactOnly, combinedOnly bool, emit func(object)) {
	var input object
	if !compactOnly || !p.harp {
		input = p.inputs("144")
	}
	if !combinedOnly && p.sound != "wurlitzer" {
		source := input
		if p.harp {
			source = p.inputs("compact")
		}
		data := kit.Must(os.ReadFile(p.path(p.compact())))
		emit(kit.NewObject("model", "compact", "sound", p.sound, "rows", []any{}, "actions", source.Get("actions"), "compact", base64.StdEncoding.EncodeToString(data)))
	}
	if compactOnly {
		return
	}
	for _, model := range []string{"modal", "dwg"} {
		var bank object
		switch {
		case model == "modal" && (combinedOnly || p.sound == "wurlitzer"):
			continue
		case model == "modal" && !p.harp:
			bank = kit.ReadObject(p.path("banks/" + p.sound + ".modal.json.gz"))
		case model == "dwg" && p.harp:
			bank = kit.ReadObject(p.path("research/harp26/decay26/" + p.sound + ".json.gz"))
		case model == "dwg":
			bank = kit.ReadObject(p.path("dwg/" + p.sound + ".dwg.json.gz"))
		}
		var rows []any
		for _, item := range input.List("roots") {
			fields := item.([]any)
			key, v, file := int(kit.Number(fields[0])), int(kit.Number(fields[1])), kit.Text(fields[2])
			n := int(kit.Must(os.Stat(p.path(file))).Size() / 4)
			name := filepath.Base(file)
			row := kit.NewObject("key", key, "velocity", v, "n", n)
			if model == "modal" {
				row.Update(p.modal(bank, name, key, v, n))
			} else {
				row.Update(p.wave(bank, name, n))
			}
			rows = append(rows, row)
		}
		emit(kit.NewObject("model", model, "sound", p.sound, "rows", rows, "actions", input.Get("actions")))
	}
}

var sounds = strings.Fields("cp80 pianet wurlitzer harpsi-french harpsi-english-normal harpsi-english-lute harpsi-italian-stop1 harpsi-unk")

func pack(args []string) {
	fs := flag.NewFlagSet("pack", flag.ContinueOnError)
	compact := fs.Bool("compact-only", false, "only Compact banks")
	combined := fs.Bool("combined-only", false, "only combined harpsichords")
	kit.Check(fs.Parse(args))
	kit.Args(fs.Args(), 0, 0, "keyboard pack [--compact-only | --combined-only]")
	root := studyRoot()
	out := os.Getenv("KEYS_BANK_OUTPUT")
	if out == "" {
		out = "keyboard-web/banks"
	}
	if !filepath.IsAbs(out) {
		out = filepath.Join(root, out)
	}
	kit.MakeDir(out)
	for _, s := range sounds {
		p := packer{root, s, strings.HasPrefix(s, "harpsi-")}
		if *combined && !p.harp {
			continue
		}
		p.banks(*compact, *combined, func(bank object) {
			name := bank.Text("model") + "-" + p.sound + ".bank"
			var buf bytes.Buffer
			z := kit.Must(gzip.NewWriterLevel(&buf, 2))
			kit.Must(z.Write(kit.Encode(bank, true)))
			kit.Check(z.Close())
			f := kit.Must(os.CreateTemp(out, "*.tmp"))
			defer os.Remove(f.Name())
			kit.Must(f.Write(buf.Bytes()))
			kit.Check(f.Close())
			kit.Check(os.Rename(f.Name(), filepath.Join(out, name)))
			fmt.Println(name, len(bank.List("rows")), buf.Len())
		})
	}
}

// Match the private fitter's pairwise reduction for the 200 ms sustain gain.
func sustainScale(x []float64) float64 {
	var energy func([]float64) float64
	energy = func(x []float64) float64 {
		if len(x) > 128 {
			mid := len(x) / 16 * 8
			return energy(x[:mid]) + energy(x[mid:])
		}
		var a [8]float64
		for i, v := range x[:len(x)/8*8] {
			a[i%8] += v * v
		}
		return ((a[0] + a[1]) + (a[2] + a[3])) + ((a[4] + a[5]) + (a[6] + a[7])) + kit.Energy(x[len(x)/8*8:])
	}
	return math.Sqrt(energy(x)/float64(len(x))) + 1e-12
}
