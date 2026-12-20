package calreport

import (
	"bytes"
	"crypto/sha256"
	"encoding/csv"
	"encoding/xml"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func parse(s string) float64 { return kit.Must(strconv.ParseFloat(s, 64)) }

func sensors(dir string, run int) (key, hammer samples, hits []int) {
	f := kit.Must(os.Open(filepath.Join(dir, "keystrokes_run"+str(run)+".csv")))
	defer f.Close()
	r := csv.NewReader(f)
	r.ReuseRecord = true
	header := kit.Must(r.Read())
	kit.Assert(len(header) > 5 &&
		strings.HasPrefix(header[2], "Key Y") &&
		strings.HasPrefix(header[5], "Hammer Y"), "unexpected sensor channels")
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		kit.Check(err)
		key = append(key, parse(rec[2]))
		hammer = append(hammer, parse(rec[5]))
	}
	for i, a := range hammer {
		if a < 150 {
			continue
		}
		j := len(hits) - 1
		if j < 0 || i-hits[j] > 10000 {
			hits = append(hits, i)
		} else if a > hammer[hits[j]] {
			hits[j] = i
		}
	}
	kit.Assert(len(hits) == 20-flag(run == 1), "unexpected contact count")
	return
}

func stroke(key, hammer samples, i int, threshold float64, window int, correct bool) samples {
	end := i - 100
	for ; end <= i; end++ {
		if hammer[end-2:end+3].sum()/5 > threshold {
			break
		}
	}
	kit.Assert(end <= i && end >= window+1500, "incomplete stroke")
	start := end - window
	velocity := func(axis samples) samples {
		baseline := 0.
		if correct {
			baseline = axis[start-1500 : start].mean()
		}
		v := make(samples, window+1)
		for j, x := range axis[start:end] {
			v[j+1] = v[j] + (baseline-x)/20000
		}
		return v
	}
	h, k := velocity(hammer), velocity(key)
	peak := slices.Index(h, h.max())
	return samples{h[peak], h[window], k[peak], h[peak] / k[peak], float64(window-peak) / 20, h[peak] - h[window], h[:window].sum() / 20}
}

func medians(events []samples, n int) string {
	var out []string
	for i := range events[0] {
		var v samples
		for _, r := range events {
			v = append(v, r[i])
		}
		out = append(out, str(round(v.median(), n)))
	}
	return strings.Join(out, " ")
}

func launchAction(dir string, run int) {
	key, hammer, hits := sensors(dir, run)
	if run == 1 {
		fmt.Println("15.4–15.9 s max hammer Y", hammer[308000:318000].max())
	}
	for _, a := range []struct {
		name      string
		threshold float64
		window    int
		correct   bool
	}{{"()", 50, 6500, true}, {"(30,)", 30, 6500, true}, {"(100,)", 100, 6500, true}, {"(50, 5500)", 50, 5500, true}, {"(50, 7600)", 50, 7600, true}, {"(50, 6500, False)", 50, 6500, false}} {
		var events []samples
		var contacts samples
		for _, i := range hits {
			e := stroke(key, hammer, i, a.threshold, a.window, a.correct)
			events = append(events, e)
			contacts = append(contacts, e[1])
		}
		fmt.Println("run, n, variation", run, len(events), a.name, "median peak, contact, key, leverage, ms, speed loss, mm", medians(events, 5), "minimum contact", contacts.min())
	}
}

type marker struct {
	k, midi int
	peak    float64
}

func regression(x, y samples) (float64, float64) {
	a, b := x.mean(), y.mean()
	var num, den samples
	for i, v := range x {
		num = append(num, (v-a)*(y[i]-b))
		den = append(den, square(v-a))
	}
	slope := num.sum() / den.sum()
	return slope, b - slope*a
}

func diskMarkers(path string) []marker {
	kit.Assert(fmt.Sprintf("%x", sha256.Sum256(kit.Must(os.ReadFile(path)))) == "d13d69737c977cdac64251ca4e952a641cc542d7f9420dacb43a9c74610962e7", "expected OFAI revision dated June 17, 2002")
	svg := kit.Must(exec.Command("pdftocairo", "-f", "4", "-l", "4", "-svg", path, "-").Output())
	d := xml.NewDecoder(bytes.NewReader(svg))
	var paths []string
	for {
		tok, err := d.Token()
		if err == io.EOF {
			break
		}
		kit.Check(err)
		e, ok := tok.(xml.StartElement)
		if !ok || e.Name.Local != "path" {
			continue
		}
		var transform, shape string
		for _, a := range e.Attr {
			switch a.Name.Local {
			case "transform":
				transform = a.Value
			case "d":
				shape = a.Value
			}
		}
		if strings.Contains(transform, "0.9973") {
			paths = append(paths, shape)
		}
	}
	kit.Assert(len(paths) >= 125, "unexpected SVG layout")
	vertices := regexp.MustCompile(`([0-9.]+) ([0-9.]+)`)
	var out []marker
	// Original performances in Fig. 3, in PDF drawing order.
	for _, group := range [][4]int{{91, 33, 38, 146}, {72, 50, 58, 185}, {60, 58, 113, 322}, {43, 113, 120, 159}, {24, 120, 125, 139}} {
		k, start, end, n := group[0], group[1], group[2], group[3]
		var peaks samples
		var midi []int
		for _, p := range paths[start:end] {
			for _, shape := range strings.Split(p, "M")[1:] {
				if !strings.Contains(shape, "L") {
					continue
				}
				var x, y samples
				for _, v := range vertices.FindAllStringSubmatch(shape, -1) {
					x = append(x, parse(v[1]))
					y = append(y, parse(v[2]))
				}
				frac := .5
				if k == 91 {
					frac = 1. / 3
				}
				cx, cy := (x.min()+x.max())/2, y.min()+(y.max()-y.min())*frac
				peak := (cx - 343.768017) * 7 / (float64(526.550593) - 343.768017)
				m := (cy - 195.717656) * 100 / (float64(361.371952) - 195.717656)
				kit.Assert(abs(m-math.Round(m)) <= .04 && peak > 0 && peak < 7, "unexpected marker or axes")
				out = append(out, marker{k, int(math.Round(m)), peak})
				peaks = append(peaks, peak)
				midi = append(midi, int(math.Round(m)))
			}
		}
		kit.Assert(len(peaks) == n, "unexpected SVG layout")
		fmt.Println("key, count, min peak, MIDI range", k, n, peaks.min(), slices.Min(midi), slices.Max(midi))
	}
	return out
}

func disklavier(path string) {
	points := diskMarkers(path)
	var x, y samples
	for _, p := range points {
		x = append(x, math.Log10(p.peak))
		y = append(y, float64(p.midi))
	}
	a, b := regression(x, y)
	fmt.Printf("published direction LinearRegression(slope=%g, intercept=%g)\n", a, b)
	for _, name := range fields("exponential power") {
		transform := func(m int) float64 {
			if name == "power" {
				return math.Log10(float64(m))
			}
			return float64(m)
		}
		type result struct {
			m     int
			error float64
		}
		var errors []result
		for _, held := range []int{24, 43, 60, 72, 91} {
			var x, y, mae samples
			for _, p := range points {
				if p.k != held {
					x = append(x, transform(p.midi))
					y = append(y, math.Log10(p.peak))
				}
			}
			a, b := regression(x, y)
			for _, p := range points {
				if p.k == held {
					e := 20 * (a*transform(p.midi) + b - math.Log10(p.peak))
					mae = append(mae, abs(e))
					errors = append(errors, result{p.midi, e})
				}
			}
			fmt.Println(name, "omitted key", held, "MAE in dB", mae.mean())
		}
		for _, r := range [][2]int{{1, 127}, {16, 31}, {32, 79}, {80, 127}} {
			var mag, bias samples
			for _, e := range errors {
				if e.m >= r[0] && e.m <= r[1] {
					mag = append(mag, abs(e.error))
					bias = append(bias, e.error)
				}
			}
			fmt.Println(name, r[0], r[1], len(mag), "MAE and bias in dB", mag.mean(), bias.mean())
		}
	}
}

func launchEvidence(args []string) {
	kit.Assert(len(args) == 1, "expected evidence folder")
	disklavier(filepath.Join(args[0], "disk2.pdf"))
	for run := 1; run <= 4; run++ {
		launchAction(args[0], run)
	}
}
