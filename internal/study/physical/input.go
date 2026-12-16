package physical

import (
	"bytes"
	"crypto/sha1"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const salamander = "3382bf9496bba2486f5ab0de55a264d1dfc38404"

// outer keys lie outside the range of the first study, C3 to B5.
var outer = append(kit.Range(21, 48), kit.Range(84, 109)...)

// take is a recording of one key and velocity layer.
type take struct {
	bank        string
	anchor      int // recorded key
	layer       int
	url, sha    string
	downloading bool
}

type strike struct{ key, layer int }

var (
	iowaLink       = regexp.MustCompile(`href="(sound files/[^"]+Piano\.(pp|mf|ff)\.([A-G]b?)([0-8])\.aiff)"`)
	salamanderFile = regexp.MustCompile(`^Samples/(C|D#|F#|A)([0-8])v(4|10|15)\.flac$`)
)

func quote(path string) string {
	return strings.Join(kit.Map(strings.Split(path, "/"), url.PathEscape), "/")
}

// sources lists the recordings named by the manifests "index" (Iowa) or
// "tree" (Salamander) in the working directory.
func sources(bank string) map[strike]take {
	found := map[strike]take{}
	if bank == "I" {
		names := strings.Fields("C Db D Eb E F Gb G Ab A Bb B")
		for _, m := range iowaLink.FindAllStringSubmatch(read("index"), -1) {
			s := strike{12*(kit.Must(strconv.Atoi(m[4]))+1) + slices.Index(names, m[3]), slices.Index([]string{"pp", "mf", "ff"}, m[2])}
			// Measured mf G7 through C8 are one key below their labels.
			if s.layer == 1 && s.key >= 103 && s.key <= 108 {
				s.key--
			}
			found[s] = take{bank, s.key, s.layer, "https://theremin.music.uiowa.edu/" + quote(m[1]), "", true}
		}
		return found
	}
	tree := kit.ReadObject("tree")
	kit.Assert(tree.Text("sha") == salamander, "unexpected Salamander revision")
	for _, v := range tree.List("tree") {
		item := v.(*kit.Object)
		m := salamanderFile.FindStringSubmatch(item.Text("path"))
		if m == nil {
			continue
		}
		s := strike{12*(kit.Must(strconv.Atoi(m[2]))+1) + 3*slices.Index([]string{"C", "D#", "F#", "A"}, m[1]), slices.Index([]string{"4", "10", "15"}, m[3])}
		found[s] = take{bank, s.key, s.layer, "https://raw.githubusercontent.com/sfzinstruments/SalamanderGrandPiano/" +
			salamander + "/" + quote(item.Text("path")), item.Text("sha"), true}
	}
	return found
}

// targets assigns the nearest recording of the same dynamic to each outer key.
func targets(bank string) (order []take, keys map[take][]int) {
	files := sources(bank)
	keys = map[take][]int{}
	reach := 1
	if bank == "I" {
		reach = 2
	}
	distance := func(a, b int) int { return max(a-b, b-a) }
	for _, key := range outer {
		for layer := range 3 {
			// Iowa lacks pp A0 and mf A0, Bb0 and C8 after remapping.
			anchor := -1000
			for s := range files {
				if d, best := distance(s.key, key), distance(anchor, key); s.layer == layer && (d < best || d == best && s.key < anchor) {
					anchor = s.key
				}
			}
			kit.Assert(distance(anchor, key) <= reach, "no recording for %s key %d layer %d", bank, key, layer)
			t := files[strike{anchor, layer}]
			if len(keys[t]) == 0 {
				order = append(order, t)
			}
			keys[t] = append(keys[t], key)
		}
	}
	return order, keys
}

// fetch downloads a recording unless it exists. It checks the Git blob hash of
// Salamander files and takes only the opening of Iowa files.
func (t take) fetch(path string) {
	// The lowest three Iowa ff takes have four seconds of leading silence.
	limit := 1058506
	if name := filepath.Base(path); strings.HasSuffix(name, "0.aiff") && strings.Contains(name, ".ff.") {
		limit = 1768106
	}
	source, part := path, strings.TrimSuffix(path, filepath.Ext(path))+".part"
	if !kit.Exists(path) {
		source = part
		args := []string{"-fsSL", "--retry", "3", "--max-time", "480"}
		if t.sha == "" {
			args = append(args, "--range", fmt.Sprintf("0-%d", limit-1))
		}
		kit.Output(nil, "curl", append(args, t.url, "-o", part)...)
	}
	data := kit.Must(os.ReadFile(source))
	if t.sha != "" {
		sum := sha1.Sum(append(fmt.Appendf(nil, "blob %d\x00", len(data)), data...))
		kit.Assert(hex.EncodeToString(sum[:]) == t.sha, "bad blob hash for %s", path)
	} else if closed := closeAIFF(data, limit); len(closed) != len(data) {
		kit.WriteFile(part, closed)
		source = part
	}
	if source == part {
		kit.Check(os.Rename(part, path))
	}
}

// closeAIFF ends a partial AIFF at a complete stereo frame. It updates the
// FORM, COMM and SSND sizes so that decoders do not see a truncated PCM packet.
func closeAIFF(data []byte, limit int) []byte {
	kit.Assert(len(data) >= 8 && string(data[:4]) == "FORM", "expected AIFF")
	size := 8 + int(binary.BigEndian.Uint32(data[4:]))
	kit.Assert(len(data) >= min(limit-2, size), "AIFF of %d bytes is too short", len(data))
	if len(data) >= size {
		return data
	}
	kit.Assert(len(data) > 106 && string(data[90:94]) == "SSND" && bytes.Equal(data[20:22], []byte{0, 2}) && bytes.Equal(data[26:28], []byte{0, 16}),
		"unexpected AIFF layout")
	frames := (len(data) - 106) / 4
	data = slices.Clone(data[:106+4*frames])
	binary.BigEndian.PutUint32(data[4:], uint32(len(data)-8))
	binary.BigEndian.PutUint32(data[22:], uint32(frames))
	binary.BigEndian.PutUint32(data[94:], uint32(len(data)-98))
	return data
}

// prepare trims a recording to its attack and writes it for the given keys,
// transposed where the key differs from the recorded one. It returns a log.
func (t take) prepare(keys []int) string {
	path := filepath.Join(t.bank, "raw", t.url[strings.LastIndex(t.url, "/")+1:])
	late := t.bank == "I" && t.anchor < 24 && t.layer == 2
	if late {
		path = filepath.Join(filepath.Dir(path), "long-"+filepath.Base(path))
	}
	if t.downloading {
		t.fetch(path)
	}
	filter, seconds, search := "anull", "8", 96000
	if t.bank != "S" {
		// Keep the rumble cutoff below the lowest pitch of each bass octave.
		cutoff := kit.Repr(min(155, 155*kit.Exp2(float64(t.anchor/12-5))))
		filter = fmt.Sprintf("highpass=f=%s,highpass=f=%[1]s", cutoff)
	}
	if late {
		seconds, search = "9.9", 288000
	} else if t.bank == "I" {
		seconds = "5.9"
	}
	single := []string{"-threads", "1", "-filter_threads", "1"}
	rate := strconv.Itoa(kit.SampleRate)
	samples := kit.Float32s(kit.FFmpeg(nil, append(single, "-t", seconds, "-i", path, "-af", filter, "-ar", rate, "-ac", "1", "-f", "f32le", "-")...))
	// Three consecutive 2 ms frames above 23% of the maximum frame RMS.
	var power []float64
	for i := 0; i+96 <= min(len(samples), search); i += 96 {
		power = append(power, kit.Energy(samples[i:i+96]))
	}
	threshold := slices.Max(power) * .23 * .23
	onset := 0
	for onset+2 < len(power) && min(power[onset], power[onset+1], power[onset+2]) < threshold {
		onset++
	}
	kit.Assert(onset+2 < len(power), "no onset in %s", path)
	start := max(0, onset-4) * 96
	trimmed := samples[start:min(len(samples), start+6*kit.SampleRate)]
	kit.Assert(len(trimmed) >= 9600 && kit.Peak(trimmed[:9600]) >= .4*kit.Peak(trimmed), "missing attack in %s", path)
	original := kit.PCM16(kit.Scaled(trimmed, 30000/kit.Peak(trimmed)))
	log := ""
	for _, key := range keys {
		pcm := original
		if key != t.anchor {
			shifted := strconv.Itoa(kit.Round(kit.SampleRate * kit.Exp2(float64(key-t.anchor)/12)))
			pcm = pcm16(kit.FFmpeg(raw16(original), append(single, "-f", "s16le", "-ar", shifted, "-ac", "1", "-i", "-", "-ar", rate, "-f", "s16le", "-")...))
		}
		kit.Assert(len(pcm) >= kit.SampleRate/5, "missing attack in %s", path)
		frames := len(pcm)
		// Some treble takes finish before the 3.5 s Modal analysis window.
		if n := kit.SampleRate * 7 / 2; frames < n {
			pcm = append(slices.Clone(pcm), make([]int16, n-frames)...)
		}
		kit.WriteFile(filepath.Join(t.bank, "src", fmt.Sprintf("I%d-%d.wav", key, t.layer)), kit.EncodeWAV(pcm, kit.SampleRate, 1))
		log += fmt.Sprintln(t.bank, key, t.layer, t.anchor, start, frames, t.url)
	}
	return log
}

func raw16(pcm []int16) []byte {
	var b []byte
	for _, v := range pcm {
		b = binary.LittleEndian.AppendUint16(b, uint16(v))
	}
	return b
}

func pcm16(raw []byte) []int16 {
	x := make([]int16, len(raw)/2)
	for i := range x {
		x[i] = int16(binary.LittleEndian.Uint16(raw[2*i:]))
	}
	return x
}

// prepareInput stages the outer 52 keys of the study banks in the working
// directory, which holds the Iowa page as "index" or the recursive Git tree of
// Salamander as "tree". Cached downloads are used again.
func prepareInput(args []string) {
	kit.Args(args, 1, 2, "physical input I|S|IS [WORKERS]")
	workers := 6
	if len(args) == 2 {
		workers = kit.Must(strconv.Atoi(args[1]))
	}
	var jobs []take
	keys := map[take][]int{}
	for _, bank := range strings.Split(args[0], "") {
		kit.Assert(bank == "I" || bank == "S", "unknown bank %q", bank)
		kit.MakeDir(bank, "raw")
		kit.MakeDir(bank, "src")
		order, notes := targets(bank)
		jobs = append(jobs, order...)
		for t, n := range notes {
			keys[t] = n
		}
	}
	// Go on after a failure, so that a rerun needs only the missing files.
	var lock sync.Mutex
	failed := 0
	kit.Parallel(len(jobs), workers, func(i int) {
		log := ""
		err := kit.Run(func() { log = jobs[i].prepare(keys[jobs[i]]) })
		lock.Lock()
		defer lock.Unlock()
		if err != nil {
			failed++
			fmt.Fprintln(os.Stderr, "failed", jobs[i].bank, jobs[i].anchor, jobs[i].layer, err)
			return
		}
		fmt.Print(log)
	})
	kit.Assert(failed == 0, "%d failed sources. Rerun to retry.", failed)
}

// capacityInput reads the local Meta Upright v1.0.0 files for the keys in
// NOTES. Layer two is withheld below C7.
func capacityInput(args []string) {
	kit.Args(args, 1, 1, "physical capacity-input META_DIR")
	raw := kit.Must(filepath.EvalSymlinks(kit.Must(filepath.Abs(args[0]))))
	kit.MakeDir("meta", "src")
	if link := filepath.Join("meta", "raw"); !kit.Exists(link) {
		kit.Check(os.Symlink(raw, link))
	} else {
		kit.Assert(kit.Must(filepath.EvalSymlinks(link)) == raw, "Meta input directory changed")
	}
	names := strings.Fields("C Cs D Ds E F Fs G Gs A As B")
	for _, n := range capacityKeys() {
		layers := []int{1, 3, 4, 2}
		if n >= 96 {
			layers = []int{2, 3, 4}
		}
		for i, v := range layers {
			name := fmt.Sprintf("INSPiano_Vel%02d_%s%d_01.wav", v, names[n%12], n/12-1)
			fmt.Print(take{bank: "meta", anchor: n, layer: i, url: "raw/" + name}.prepare([]int{n}))
		}
	}
}

func capacityKeys() []int {
	keys := kit.Map(strings.Fields(os.Getenv("NOTES")), func(s string) int { return kit.Must(strconv.Atoi(s)) })
	kit.Assert(len(keys) > 0, "NOTES names no keys")
	return keys
}

func cachedSource() string {
	return filepath.Join(kit.Must(os.UserHomeDir()), ".cache/pianojudge")
}

// voice reads the twelve measured partials of a recording, retuned by a ratio.
func voice(path string, ratio float64) *kit.Object {
	list := kit.ReadObject(path).List("Modes")
	kit.Assert(len(list) == 12, "%s requires 12 modes", path)
	return kit.NewObject("Modes", kit.Map(list, func(m any) *kit.Object {
		return kit.NewObject("Hz", m.(*kit.Object).Float("Hz")*ratio)
	}))
}

// steinwayInput stages trimmed Steinway B recordings and measured partials.
func steinwayInput(args []string) {
	kit.Args(args, 1, 1, "physical steinway-input DIR")
	source := cachedSource()
	for key := 48; key < 84; key++ {
		for layer := range 3 {
			name := fmt.Sprintf("I%d-%d", key, layer)
			path := filepath.Join(source, name+".wav")
			if key < 60 {
				path = filepath.Join(source, "octave", name+".wav")
			}
			kit.Assert(len(kit.ReadPCM(path)) >= 240000, "%s requires five seconds", path)
			data := kit.Must(os.ReadFile(path))
			kit.Assert(string(data[36:40]) == "data", "%s requires a 44-byte WAV header", path)
			modes := voice(filepath.Join(source, "refine/polish", name+".voice.json"), 1)
			kit.WriteFile(filepath.Join(args[0], "src", name+".wav"), data)
			kit.WriteFile(filepath.Join(args[0], "src", name+".voice.json"), kit.Encode(modes, false))
		}
	}
}

// yamahaInput stages Salamander recordings under the fixed names that the
// Steinway fitters expect.
func yamahaInput(args []string) {
	kit.Args(args, 1, 1, "physical yamaha-input DIR")
	source := cachedSource()
	for key := 48; key < 84; key++ {
		anchor := 3 * ((key + 1) / 3)
		rate := kit.Round(kit.SampleRate * kit.Exp2(float64(key-anchor)/12))
		for layer := range 3 {
			name, target := fmt.Sprintf("S%d-%d", anchor, layer), fmt.Sprintf("I%d-%d", key, layer)
			path := filepath.Join(source, name+".wav")
			kit.ReadPCM(path) // checks the format
			pcm := kit.FFmpeg(nil, "-i", path, "-af", fmt.Sprintf("asetrate=%d,aresample=48000", rate), "-f", "s16le", "-")
			kit.Assert(len(pcm) >= 7*kit.SampleRate, "%s is too short", path)
			kit.WriteFile(filepath.Join(args[0], "src", target+".wav"), kit.EncodeWAV(pcm16(pcm), kit.SampleRate, 1))
			modes := voice(filepath.Join(source, "refine/polish", name+".voice.json"), float64(rate)/kit.SampleRate)
			kit.WriteFile(filepath.Join(args[0], "src", target+".voice.json"), kit.Encode(modes, false))
		}
	}
}
