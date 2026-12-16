// Package report creates portable, level-matched listening comparisons.
package report

import (
	"encoding/csv"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	stats "github.com/cwbudde/algo-dsp/stats/time"
	"github.com/cwbudde/algo-piano/internal/fitcommon"
	"github.com/cwbudde/algo-piano/internal/lab/dataset"
	"github.com/cwbudde/algo-piano/internal/lab/evaluate"
)

const rate = 48000

// Candidate renders the indicated strike without effects or release.
type Candidate struct {
	Label, Credit string
	Render        func(key int, velocity float64, frames int) ([]float64, error)
}

type row struct {
	Note     string
	Velocity float64
	Clips    []string
	Scores   []evaluate.Errors
}
type page struct {
	Name, Credit, Protocol string
	Candidates             []Candidate
	Rows                   []row
	Summary                string
}
type average struct {
	n, tails, late                       int
	spectrum, attack, tail, decay, upper float64
}

func (a *average) add(m evaluate.Errors) {
	a.n++
	a.spectrum += m.Spectral
	a.attack += m.Attack
	a.upper += m.Upper
	if m.Tail != nil {
		a.tails++
		a.tail += *m.Tail
	}
	if m.Late != nil {
		a.late++
		a.decay += *m.Late
	}
}

func mean(sum float64, n int) string {
	if n == 0 {
		return "—"
	}
	return fmt.Sprintf("%.2f", sum/float64(n))
}

func number(n float64) string { return strconv.FormatFloat(n, 'f', -1, 64) }
func optional(n *float64) string {
	if n == nil {
		return ""
	}
	return number(*n)
}

// Build writes the results into a new study directory with no external assets.
func Build(dir string, d *dataset.Prepared, protocol string, candidates []Candidate, out io.Writer) error {
	if err := os.MkdirAll(filepath.Dir(dir), 0755); err != nil {
		return err
	}
	if err := os.Mkdir(dir, 0755); err != nil {
		return err
	}
	p := page{Name: d.Name, Credit: d.Credit, Protocol: protocol, Candidates: candidates}
	means := make([]average, len(candidates))
	records := [][]string{{"candidate", "midi", "velocity", "spectral_pct", "attack_db", "tail_db", "late_db", "upper_db"}}
	for i, key := range d.Notes {
		for j, vel := range d.Velocities {
			ref, err := dataset.Recording(d.Files[i][j], true)
			if err != nil {
				return err
			}
			ref = ref[:min(len(ref), 10*rate)]
			if len(ref) < rate/5 {
				return fmt.Errorf("MIDI %d velocity %g is shorter than 200 ms", key, vel)
			}
			clips := [][]float64{ref}
			r := row{Note: fmt.Sprintf("%s%d", strings.Fields("C C♯ D D♯ E F F♯ G G♯ A A♯ B")[key%12], key/12-1), Velocity: vel}
			for k, c := range candidates {
				x, err := c.Render(key, vel, len(ref))
				if err != nil {
					return fmt.Errorf("%s, MIDI %d: %w", c.Label, key, err)
				}
				m, err := evaluate.Compare(ref, x)
				if err != nil {
					return fmt.Errorf("%s, MIDI %d velocity %g: %w", c.Label, key, vel, err)
				}
				means[k].add(m)
				records = append(records, []string{c.Label, strconv.Itoa(key), number(vel), number(m.Spectral), number(m.Attack), optional(m.Tail), optional(m.Late), number(m.Upper)})
				clips = append(clips, x)
				r.Scores = append(r.Scores, m)
			}
			if err := match(clips); err != nil {
				return err
			}
			for k, x := range clips {
				name := fmt.Sprintf("strike-%03d-%02d.wav", len(p.Rows), k)
				mono := make([]float32, len(x))
				for n, v := range x {
					mono[n] = float32(v)
				}
				if err := fitcommon.WriteMonoWAV(filepath.Join(dir, name), mono, rate); err != nil {
					return err
				}
				r.Clips = append(r.Clips, name)
			}
			p.Rows = append(p.Rows, r)
		}
	}
	var summary strings.Builder
	unit := "strikes"
	if len(p.Rows) == 1 {
		unit = "strike"
	}
	fmt.Fprintf(&summary, "%s · %s · %d %s\n", p.Name, protocol, len(p.Rows), unit)
	for i, a := range means {
		fmt.Fprintf(&summary, "%s   spectrum %s%%   attack %s dB   tail %s dB (%d)   late %s dB (%d)   upper %s dB\n", candidates[i].Label, mean(a.spectrum, a.n), mean(a.attack, a.n), mean(a.tail, a.tails), a.tails, mean(a.decay, a.late), a.late, mean(a.upper, a.n))
	}
	p.Summary = summary.String()
	var table strings.Builder
	if err := csv.NewWriter(&table).WriteAll(records); err != nil {
		return err
	}
	var html strings.Builder
	if err := index.Execute(&html, p); err != nil {
		return err
	}
	for name, content := range map[string]string{"measurements.csv": table.String(), "summary.txt": p.Summary, "index.html": html.String()} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0644); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintf(out, "%s%s\n", p.Summary, filepath.Join(dir, "index.html"))
	return err
}

// Use one common headroom adjustment per row. The end fade is listening-only.
func match(clips [][]float64) error {
	gain := .12
	for _, x := range clips {
		rms := stats.RMS(x[:rate/5])
		if !(rms > 0) {
			return fmt.Errorf("silent attack")
		}
		for i := range x {
			x[i] /= rms
			gain = min(gain, .95/math.Abs(x[i]))
		}
	}
	for _, x := range clips {
		for i := range x {
			x[i] *= gain * min(1, float64(len(x)-1-i)/(rate/20-1))
		}
	}
	return nil
}
