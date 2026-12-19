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

//go:embed eti_fork.html
var forkPage []byte

// Only expose the nine listening examples and bounded model edits.
func etiForkListen(args []string) {
	kit.Args(args, 3, 3, "eti-fork-listen FORK RESPONSE NOVEL")
	models := map[int]forkPatch{}
	previous := map[int]responseKey{}
	positions := map[int]float64{}
	for _, k := range etiDiagnosisKeys {
		var m forkPatch
		var p responseKey
		name := fmt.Sprintf("%d.json", k)
		kit.Check(json.Unmarshal(kit.Must(os.ReadFile(filepath.Join(args[0], name))), &m))
		kit.Check(json.Unmarshal(kit.Must(os.ReadFile(filepath.Join(args[1], name))), &p))
		models[k], previous[k], positions[k] = m, p, m.Position
	}
	page := bytes.ReplaceAll(forkPage, []byte("FITTED_POSITIONS"), kit.Must(json.Marshal(positions)))
	const addr = "127.0.0.1:8137"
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
		case "/reference", "/h":
			code := "0"
			if r.URL.Path == "/h" {
				code = "H"
			}
			data, err := os.ReadFile(filepath.Join(args[2], "listening", fmt.Sprintf("%d-%d-%s.wav", key, rank, code)))
			if err != nil {
				http.NotFound(w, r)
				return
			}
			x = etiAdaptiveAudio(data)
		case "/previous":
			x = previous[key].render(neutralResponse(rank))
		case "/tone":
			var e forkEdit
			for _, p := range []struct {
				name   string
				dst    *float64
				lo, hi float64
			}{
				{"speed", &e.Speed, .3, 1.5}, {"hardness", &e.Hardness, .5, 2}, {"position", &e.Position, .08, .45}, {"damping", &e.Damping, .5, 2}, {"gap", &e.Gap, .6, 2}, {"offset", &e.Offset, -1, 1}, {"linear", &e.Linear, 0, 1},
			} {
				v, err := strconv.ParseFloat(q.Get(p.name), 64)
				if err != nil || math.IsNaN(v) || v < p.lo || v > p.hi {
					http.Error(w, "invalid edit", 400)
					return
				}
				*p.dst = v
			}
			x = m.render(rank, e)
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
