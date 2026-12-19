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

//go:embed eti_orbit.html
var orbitPage []byte

// Only expose the nine listening examples and bounded model edits.
func etiOrbitListen(args []string) {
	kit.Args(args, 2, 2, "eti-orbit-listen ORBIT NOVEL")
	models := map[int]orbitPatch{}
	positions := map[int]orbitField{}
	for _, k := range etiDiagnosisKeys {
		var m orbitPatch
		name := fmt.Sprintf("%d.json", k)
		kit.Check(json.Unmarshal(kit.Must(os.ReadFile(filepath.Join(args[0], name))), &m))
		models[k], positions[k] = m, m.Fields["both"]
	}
	page := bytes.ReplaceAll(orbitPage, []byte("ORBIT_FIELDS"), kit.Must(json.Marshal(positions)))
	const addr = "127.0.0.1:8138"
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
		case "/original", "/refit", "/geometry", "/motion", "/both":
			e := forkNeutral()
			e.Position = m.Fork.Position
			x = m.render(rank, m.Fields[r.URL.Path[1:]], e)
		case "/tone":
			var e orbitField
			for _, p := range []struct {
				name   string
				dst    *float64
				lo, hi float64
			}{
				{"Gap", &e.Gap, .3, 3}, {"Offset", &e.Offset, -2, 2}, {"Width", &e.Width, 0, 1.5}, {"Focus", &e.Focus, -1, 1}, {"Angle", &e.Angle, 0, 45}, {"Split", &e.Split, -3, 3}, {"Side", &e.Side, -.8, .8},
			} {
				v, err := strconv.ParseFloat(q.Get(p.name), 64)
				if err != nil || math.IsNaN(v) || v < p.lo || v > p.hi {
					http.Error(w, "invalid edit", 400)
					return
				}
				*p.dst = v
			}
			control := forkNeutral()
			control.Position = m.Fork.Position
			x = m.render(rank, e, control)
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
