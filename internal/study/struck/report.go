package struck

import (
	"encoding/csv"
	"fmt"
	"maps"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const pageHead = `<!doctype html><meta charset="utf-8"><title>Measured Modal listening study</title>
<style>body{background:#121c24;color:#edf4ee;max-width:980px;margin:4em auto;font:16px system-ui}
button{color:inherit;background:#283a45;padding:8px 12px;border:0;border-radius:4px;cursor:pointer}
button:hover,button.active{background:#abecce;color:#122320}td{padding:3px}td:first-child{width:125px}
a,h2{color:#abecce}footer{position:sticky;bottom:0;background:#121c24;padding:1em 0}
audio{vertical-align:middle;width:54%}</style>
<h1>Measured Modal listening study</h1>
<p>Choose a strike to play from the beginning. Levels match over the first 200 ms.
Layers run from soft to loud. Pitch names follow the source files.</p>
<p>Rhodes recordings adapted from Jeff Learman’s <a href="https://github.com/sfzinstruments/jlearman.jRhodes3d">jRhodes3d</a>
(<a href="https://creativecommons.org/licenses/by/4.0/">CC BY 4.0</a>).
Metals from <a href="https://github.com/sgossner/VCSL">VCSL</a> (CC0).
Trimmed, mono, resampled, level matched and faded.</p>`

const pageFoot = `<footer><audio controls></audio> <span>Choose a recording</span></footer>
<script>
const player=document.querySelector('audio')
document.querySelectorAll('button').forEach(b=>b.onclick=()=>{
 document.querySelector('.active')?.classList.remove('active')
 b.classList.add('active')
 player.src=b.dataset.file
 document.querySelector('span').textContent=b.dataset.file
 player.play()
})
</script>`

var titles = [][2]string{{"train", "Rhodes · held out"}, {"rhodes", "Rhodes · fitted"}, {"hard", "Vibraphone · hard"},
	{"soft", "Vibraphone · soft"}, {"bells", "Tubular bells"}, {"glock", "Glockenspiel"}}

// report creates the level-matched listening index and combined measurements.
func report(args []string) {
	kit.Args(args, 1, 1, "struck report DIR")
	root := args[0]
	html := []string{pageHead}
	type group struct{ name, count string }
	var order []group
	stats := map[group][][]string{}
	var header []string
	var table [][]any
	for _, t := range titles {
		name, title := t[0], t[1]
		html = append(html, "<h2>"+title+"</h2><table>")
		f := kit.Must(os.Open(filepath.Join(root, name+".csv")))
		rows := kit.Must(csv.NewReader(f).ReadAll())
		kit.Check(f.Close())
		header = rows[0]
		type take struct{ key, layer string }
		var takes []take
		clips := map[take][][2]string{}
		for _, r := range rows[1:] {
			g, at := group{r[0], r[3]}, take{r[1], r[2]}
			if stats[g] == nil {
				order = append(order, g)
			}
			stats[g] = append(stats[g], r[4:])
			cells := []any{r[0], r[1], r[2], r[3]}
			for _, v := range r[4:] {
				if v == "" {
					cells = append(cells, "")
				} else {
					cells = append(cells, kit.Decimals(kit.Number(v), 5))
				}
			}
			table = append(table, cells)
			if clips[at] == nil {
				takes = append(takes, at)
			}
			label := r[3]
			if name == "train" {
				label = r[0] + " " + label
			}
			clips[at] = append(clips[at], [2]string{r[0] + r[3], label})
		}
		for _, at := range takes {
			n := kit.Must(strconv.Atoi(at.key))
			note := strings.Fields("C C# D D# E F F# G G# A A# B")[n%12] + strconv.Itoa(n/12-1)
			html = append(html, fmt.Sprintf("<tr><td>%s · layer %s</td>", note, at.layer))
			for _, c := range slices.Concat([][2]string{{"ref", "Original"}}, clips[at]) {
				path := fmt.Sprintf("%s-%s-%s-%s.wav", name, at.key, at.layer, c[0])
				kit.Assert(kit.Exists(filepath.Join(root, "listen", path)), "missing %s", path)
				html = append(html, fmt.Sprintf(`<td><button data-file="%s">%s</button></td>`, path, c[1]))
			}
			html = append(html, "</tr>")
		}
		html = append(html, "</table>")
	}
	html = append(html, pageFoot)
	kit.WriteTable(filepath.Join(root, "measurements.csv"), header, table)
	kit.WriteFile(filepath.Join(root, "listen/index.html"), []byte(strings.Join(html, "\n")))
	for _, g := range order {
		line := []any{g.name, g.count}
		for i := range stats[g][0] {
			var x []float64
			for _, r := range stats[g] {
				if r[i] != "" {
					x = append(x, kit.Number(r[i]))
				}
			}
			line = append(line, kit.Decimals(kit.Mean(x), 2))
		}
		fmt.Println(line...)
	}
}

var clipLink = regexp.MustCompile(`data-file="([^"]+)"`)

// verify checks the study outputs, the interpolation anchors and the bypass.
func verify(args []string) {
	kit.Args(args, 1, 1, "struck verify DIR")
	root := args[0]
	for _, n := range []int{45, 55, 65} {
		for _, c := range counts {
			poles := readPoles(root, "train", n, c)
			kit.Assert(len(poles) == c, "expected %d modes", c)
			same := func(velocity, bark, boost float64) bool {
				return slices.Equal(strikeAt(poles, velocity, 0, 0), strikeAt(poles, velocity, bark, boost))
			}
			for i, v := range []float64{velocities[0], velocities[2], velocities[4]} {
				for k, z := range strikeAt(poles, v, 1, 0) {
					kit.Assert(math.Hypot(real(z)-poles[k].X[i], imag(z)-poles[k].Y[i]) <= 1e-12+1e-7*math.Hypot(poles[k].X[i], poles[k].Y[i]),
						"layer %d is not preserved", i)
				}
			}
			kit.Assert(!same(103.5, 1, 0) && !same(120, 0, 3) && same(60, 0, 3), "unexpected bark response of key %d", n)
		}
	}

	folder := filepath.Join(root, "listen")
	links := clipLink.FindAllStringSubmatch(string(kit.Must(os.ReadFile(filepath.Join(folder, "index.html")))), -1)
	seen := map[string]bool{}
	levels := map[string][]float64{}
	for _, l := range links {
		seen[l[1]] = true
		x := kit.ReadPCM(filepath.Join(folder, l[1]))
		kit.Assert(len(x) >= 4*sr && len(x) <= 10*sr && kit.Peak(x) > 0 && kit.Peak(x) < 32767, "invalid clip %s", l[1])
		comparison := l[1][:strings.LastIndex(l[1], "-")]
		levels[comparison] = append(levels[comparison], kit.Power(x[:opening]))
	}
	kit.Assert(len(links) == 264 && len(seen) == 264 && len(levels) == 48, "unexpected number of clips")
	for _, name := range slices.Sorted(maps.Keys(levels)) {
		kit.Assert(kit.DB10(slices.Max(levels[name])/slices.Min(levels[name])) < .01, "%s: unequal levels", name)
	}
	rows := kit.ReadCSV(filepath.Join(root, "measurements.csv"))
	kit.Assert(len(rows) == 216, "unexpected number of measurements")
	for _, r := range rows {
		for _, k := range r.Keys()[1:] {
			kit.Assert(r.Text(k) == "" || kit.Finite([]float64{r.Float(k)}), "non-finite %s", k)
		}
	}
	fmt.Println("Verified 264 WAVs, 48 comparison groups, 216 measurements and Rhodes controls.")
}
