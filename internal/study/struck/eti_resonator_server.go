package struck

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"time"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

//go:embed eti_resonator.html
var resonatorPage []byte

// Only expose the nine listening examples and bounded model edits.
func etiResonatorListen(args []string) {
	kit.Args(args, 2, 2, "eti-resonator-listen RESONATOR NOVEL")
	models := map[int]resonatorPatch{}
	positions := map[int]resonatorParams{}
	for _, k := range etiDiagnosisKeys {
		var m resonatorPatch
		name := fmt.Sprintf("%d.json", k)
		kit.Check(json.Unmarshal(kit.Must(os.ReadFile(filepath.Join(args[0], name))), &m))
		models[k] = m
		defaults := m.Models["both"]
		if defaults.BarHz == 0 {
			defaults.BarHz = m.LowHz
			defaults.BarLoss = 5
		}
		positions[k] = defaults
	}
	page := bytes.ReplaceAll(resonatorPage, []byte("RESONATOR_FIELDS"), kit.Must(json.Marshal(positions)))
	const addr = "127.0.0.1:8139"
	slots := make(chan struct{}, 2)
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.Host != addr {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
		w.Header().Set("X-Frame-Options", "DENY")
		if r.URL.Path == "/" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(page)
			return
		}
		q := r.URL.Query()
		key, _ := strconv.Atoi(q.Get("key"))
		rank, _ := strconv.Atoi(q.Get("rank"))
		m, ok := models[key]
		if !ok || !slices.Contains(etiCapacityRanks, rank) {
			http.NotFound(w, r)
			return
		}
		select {
		case slots <- struct{}{}:
			defer func() { <-slots }()
		case <-r.Context().Done():
			return
		}
		var x []float64
		switch r.URL.Path {
		case "/reference":
			code := "0"
			data, err := os.ReadFile(filepath.Join(args[1], "listening", fmt.Sprintf("%d-%d-%s.wav", key, rank, code)))
			if err != nil {
				http.NotFound(w, r)
				return
			}
			x = etiAdaptiveAudio(data)
		case "/original", "/bar", "/dynamic", "/tip", "/both":
			x = m.render(rank, m.Models[r.URL.Path[1:]], nil)
		case "/tone":
			var e resonatorParams
			for _, p := range []struct {
				name   string
				dst    *float64
				lo, hi float64
			}{
				{"Coupling", &e.Coupling, 0, 25}, {"BarHz", &e.BarHz, 15, 105}, {"BarLoss", &e.BarLoss, .5, 30}, {"ExtraLoss", &e.ExtraLoss, -.1, .5}, {"Glide", &e.Glide, 0, 2}, {"TipLoss", &e.TipLoss, 0, 2.4},
			} {
				v, err := strconv.ParseFloat(q.Get(p.name), 64)
				if err != nil || math.IsNaN(v) || v < p.lo || v > p.hi {
					http.Error(w, "invalid edit", 400)
					return
				}
				*p.dst = v
			}
			e.Recontact = e.TipLoss > 0
			x = m.render(rank, e, nil)
		default:
			http.NotFound(w, r)
			return
		}
		if !kit.Finite(x) || kit.RMS(x[:opening]) == 0 {
			http.Error(w, "invalid output", 500)
			return
		}
		w.Header().Set("Content-Type", "audio/wav")
		w.Write(etiFloatWAV(x, min(.92/kit.Peak(x), .16/kit.RMS(x[:opening]))))
	})
	server := http.Server{Addr: addr, Handler: handler, ReadHeaderTimeout: 5 * time.Second}
	fmt.Println("Listening at http://" + addr)
	kit.Check(server.ListenAndServe())
}
