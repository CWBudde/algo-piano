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

//go:embed eti_tine.html
var tinePage []byte

// Only expose the nine listening examples and bounded model edits.
func etiTineListen(args []string) {
	kit.Args(args, 2, 2, "eti-tine-listen TINE NOVEL")
	models := map[int]tinePatch{}
	type controls struct {
		Modes   []float64
		Profile []tineMode
	}
	positions := map[int]controls{}
	for _, k := range etiDiagnosisKeys {
		var m tinePatch
		name := fmt.Sprintf("%d.json", k)
		kit.Check(json.Unmarshal(kit.Must(os.ReadFile(filepath.Join(args[0], name))), &m))
		models[k] = m
		positions[k] = controls{m.Base.Orbit.Fork.Modes, m.Profiles["both"]}
	}
	page := bytes.ReplaceAll(tinePage, []byte("TINE_FIELDS"), kit.Must(json.Marshal(positions)))
	const addr = "127.0.0.1:8140"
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
		case "/original", "/beam", "/mass", "/decay", "/both":
			x = m.Base.renderTine(rank, m.Base.Models["both"], nil, m.Profiles[r.URL.Path[1:]], 6*sr)
		case "/tone":
			profile := slices.Clone(m.Profiles["both"])
			for i := range profile {
				mass, err := strconv.ParseFloat(q.Get("Mass"+strconv.Itoa(i)), 64)
				decay, err2 := strconv.ParseFloat(q.Get("Decay"+strconv.Itoa(i)), 64)
				if err != nil || err2 != nil || math.IsNaN(mass) || math.IsNaN(decay) || mass < .15 || mass > 8 || decay < .5 || decay > 80 {
					http.Error(w, "invalid edit", 400)
					return
				}
				profile[i].Mass = mass
				profile[i].Decay = decay
			}
			x = m.Base.renderTine(rank, m.Base.Models["both"], nil, profile, 6*sr)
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
