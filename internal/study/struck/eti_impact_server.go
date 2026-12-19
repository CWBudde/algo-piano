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

//go:embed eti_impact.html
var impactPage []byte

// Only expose the nine listening examples and bounded model edits.
func etiImpactListen(args []string) {
	kit.Args(args, 2, 2, "eti-impact-listen IMPACT NOVEL")
	models := map[int]impactPatch{}
	positions := map[int]map[int]impactLaw{}
	for _, k := range etiDiagnosisKeys {
		var m impactPatch
		name := fmt.Sprintf("%d.json", k)
		kit.Check(json.Unmarshal(kit.Must(os.ReadFile(filepath.Join(args[0], name))), &m))
		models[k] = m
		positions[k] = map[int]impactLaw{}
		for _, rank := range etiCapacityRanks {
			positions[k][rank] = m.law(rank, "velocity")
		}
	}
	page := bytes.ReplaceAll(impactPage, []byte("IMPACT_FIELDS"), kit.Must(json.Marshal(positions)))
	const addr = "127.0.0.1:8141"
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
		var stats impactStats
		switch r.URL.Path {
		case "/reference":
			code := "0"
			data, err := os.ReadFile(filepath.Join(args[1], "listening", fmt.Sprintf("%d-%d-%s.wav", key, rank, code)))
			if err != nil {
				http.NotFound(w, r)
				return
			}
			x = etiAdaptiveAudio(data)
		case "/original", "/stiffness", "/compression", "/area", "/both", "/velocity":
			x, stats = m.render(rank, m.law(rank, r.URL.Path[1:]), 6*sr)
		case "/tone":
			var e impactLaw
			for _, p := range []struct {
				name   string
				dst    *float64
				lo, hi float64
			}{
				{"Stiffness", &e.Stiffness, .25, 16}, {"Exponent", &e.Exponent, 1, 1.9}, {"Width", &e.Width, 0, .18},
			} {
				v, err := strconv.ParseFloat(q.Get(p.name), 64)
				if err != nil || math.IsNaN(v) || v < p.lo || v > p.hi {
					http.Error(w, "invalid edit", 400)
					return
				}
				*p.dst = v
			}
			x, stats = m.render(rank, e, 6*sr)
		default:
			http.NotFound(w, r)
			return
		}
		if !kit.Finite(x) || kit.RMS(x[:opening]) == 0 {
			http.Error(w, "invalid output", 500)
			return
		}
		if stats.DurationMS > 0 {
			w.Header().Set("X-Contact", fmt.Sprintf("Contact %.2f ms  /  peak compression %.3fx reference  /  peak half-width %.2f%%", stats.DurationMS, stats.Compression/impactReference, 100*stats.HalfWidth))
		}
		w.Header().Set("Content-Type", "audio/wav")
		w.Write(etiFloatWAV(x, min(.92/kit.Peak(x), .16/kit.RMS(x[:opening]))))
	})
	server := http.Server{Addr: addr, Handler: handler, ReadHeaderTimeout: 5 * time.Second}
	fmt.Println("Listening at http://" + addr)
	kit.Check(server.ListenAndServe())
}
