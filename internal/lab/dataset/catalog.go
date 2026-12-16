// Package dataset describes matched strike layers and prepares them for PianoLab.
package dataset

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Prepared describes a rectangular strike matrix. Files[i][j] maps Notes[i]
// to Velocities[j]. Inputs use manifest-relative paths, outputs absolute paths.
type Prepared struct {
	Name       string     `json:"name"`
	Credit     string     `json:"credit"`
	Bark       float64    `json:"bark"`
	Release    float64    `json:"release"`
	MinHz      float64    `json:"min_hz"`
	Notes      []int      `json:"notes"`
	Velocities []float64  `json:"velocities"`
	Files      [][]string `json:"files"`
}

const (
	vcsl         = "https://raw.githubusercontent.com/sgossner/VCSL/c1ea7bcc3c7309650ab0da9d15c9cd1fbc4a4c7e/Idiophones/Struck Idiophones/"
	vcslCredit   = "Versilian Community Sample Library (CC0) https://github.com/sgossner/VCSL/tree/c1ea7bcc3c7309650ab0da9d15c9cd1fbc4a4c7e"
	rhodes       = "https://raw.githubusercontent.com/sfzinstruments/jlearman.jRhodes3d/master/"
	rhodesCredit = "Adapted from Jeff Learman’s jRhodes3d https://github.com/sfzinstruments/jlearman.jRhodes3d CC BY 4.0 https://creativecommons.org/licenses/by/4.0/"
)

//go:embed checksums.json
var hashes []byte

// The two Rhodes selections retain the layer choices of the isolated study
// and the Prelude respectively. Higher recorded roots have fewer dynamics.
func bundled(id string) (*Prepared, string) {
	p := &Prepared{Release: .4, Credit: vcslCredit}
	switch id {
	case "rhodes", "rhodes-prelude":
		p.Name, p.Credit, p.Bark = "Rhodes Mark I", rhodesCredit, 1
		p.Notes = []int{45, 55, 65}
		p.Velocities = []float64{24, 60, 84, 103.5, 119.5}
		if id == "rhodes-prelude" {
			p.Notes = []int{29, 35, 40, 45, 50, 55, 59, 62, 65, 71, 76, 81}
			p.Velocities = []float64{24, 84, 119.5}
			p.MinHz = 30
		}
		for _, n := range p.Notes {
			suffix := []int{5, 4, 3, 2, 1}
			if id == "rhodes-prelude" {
				suffix = []int{5, 3, 1}
				if n >= 71 {
					suffix[1] = 4
				}
				if n == 81 {
					suffix[2] = 2
				}
			}
			var row []string
			for _, s := range suffix {
				row = append(row, fmt.Sprintf("jRhodes3d-mono/A_%03d__%c%d_%d.flac", n, "C D EF G A B"[n%12], n/12-1, s))
			}
			p.Files = append(p.Files, row)
		}
		return p, rhodes
	case "glockenspiel":
		p.Name = "Glockenspiel"
		p.Notes = []int{79, 91, 96}
		p.Velocities = []float64{32, 80, 127}
		for _, label := range []string{"G4", "G5", "C6"} {
			var row []string
			for _, v := range []string{"soft", "medium", "loud"} {
				row = append(row, fmt.Sprintf("Glockenspiel/glock_%s_%s_01.wav", v, label))
			}
			p.Files = append(p.Files, row)
		}
	case "vibraphone-hard", "vibraphone-soft":
		label, word, first := "hard", "Hard", 2
		if id == "vibraphone-soft" {
			label, word, first = "soft", "Soft", 1
		}
		p.Name = "Vibraphone, " + label + " mallets"
		p.Notes = []int{57, 67, 81}
		p.Velocities = []float64{32, 96}
		for _, note := range []string{"A2", "G3", "A4"} {
			path := func(v int) string {
				return fmt.Sprintf("Vibraphone/%s Mallets/Vibes_%s_%s_v%d_rr1_Main.wav", word, label, note, v)
			}
			p.Files = append(p.Files, []string{path(first), path(first + 1)})
		}
	case "tubular-bells":
		p.Name = "Tubular Bells 2"
		p.Notes = []int{60, 67, 72}
		p.Velocities = []float64{32, 96}
		for _, note := range []string{"C4", "G4", "C5"} {
			path := "Tubular Bells 2/TB_hit_" + note
			p.Files = append(p.Files, []string{path + "_v2_1.wav", path + "_v4_1.wav"})
		}
	default:
		return nil, ""
	}
	return p, vcsl
}

var names = []string{"rhodes", "rhodes-prelude", "glockenspiel", "vibraphone-hard", "vibraphone-soft", "tubular-bells"}

func load(name string) (*Prepared, string, error) {
	p, base := bundled(name)
	if p == nil {
		raw, err := os.ReadFile(name)
		if err != nil {
			return nil, "", fmt.Errorf("dataset name or manifest %q: %w", name, err)
		}
		p = &Prepared{Release: .4}
		decoder := json.NewDecoder(bytes.NewReader(raw))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(p); err != nil {
			return nil, "", err
		}
		if !json.Valid(raw) {
			return nil, "", fmt.Errorf("invalid manifest JSON")
		}
		for _, row := range p.Files {
			for j, path := range row {
				if !filepath.IsAbs(path) && path != "" {
					row[j] = filepath.Join(filepath.Dir(name), path)
				}
			}
		}
	}
	if p.Name == "" || p.Bark < 0 || p.Bark > 1 || p.Release < 1./rate || p.Release > 40 || p.MinHz < 0 || p.MinHz >= 15000 || len(p.Notes) == 0 || len(p.Velocities) == 0 || len(p.Files) != len(p.Notes) {
		return nil, "", fmt.Errorf("invalid dataset settings or missing rows in %q", name)
	}
	for j, v := range p.Velocities {
		if v < 1 || v > 127 || j > 0 && v <= p.Velocities[j-1] {
			return nil, "", fmt.Errorf("velocities must increase within 1–127")
		}
	}
	for i, n := range p.Notes {
		if n < 21 || n > 108 || i > 0 && n <= p.Notes[i-1] {
			return nil, "", fmt.Errorf("notes must increase within MIDI 21–108")
		}
		if len(p.Files[i]) != len(p.Velocities) {
			return nil, "", fmt.Errorf("MIDI %d needs %d files", n, len(p.Velocities))
		}
		for _, file := range p.Files[i] {
			if file == "" {
				return nil, "", fmt.Errorf("missing file at MIDI %d", n)
			}
		}
	}
	return p, base, nil
}
