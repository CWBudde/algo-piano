package struck

import (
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

//go:embed eti_response.html
var responsePage []byte

// The listening tool accepts only bounded edits and the nine reference
// recordings. No model or archive directory is exposed over HTTP.
func etiResponseListen(args []string) {
	kit.Args(args, 2, 2, "eti-response-listen RESPONSE VOICE")
	models := map[int]responseKey{}
	for _, k := range etiDiagnosisKeys {
		var m responseKey
		kit.Check(json.Unmarshal(kit.Must(os.ReadFile(filepath.Join(args[0], fmt.Sprintf("%d.json", k)))), &m))
		models[k] = m
	}
	const addr = "127.0.0.1:8136"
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
			w.Write(responsePage)
			return
		}
		q := r.URL.Query()
		key, _ := strconv.Atoi(q.Get("key"))
		m, ok := models[key]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "audio/wav")
		switch r.URL.Path {
		case "/reference":
			rank, _ := strconv.Atoi(q.Get("rank"))
			if !slices.Contains(etiCapacityRanks, rank) {
				http.NotFound(w, r)
				return
			}
			data, err := os.ReadFile(filepath.Join(args[1], "listening", fmt.Sprintf("%d-%d-0.wav", key, rank)))
			if err != nil {
				http.NotFound(w, r)
				return
			}
			x := etiAdaptiveAudio(data)
			w.Write(etiFloatWAV(x, min(.92/kit.Peak(x), .16/kit.RMS(x[:opening]))))
		case "/tone":
			var e responseEdit
			for _, p := range []struct {
				name   string
				dst    *float64
				lo, hi float64
			}{
				{"strike", &e.Strike, 0, 1}, {"rank", &e.Rank, 1, 42}, {"drive", &e.Drive, -20, 20}, {"rise", &e.Rise, .3, 60}, {"decay", &e.Decay, .3, 2}, {"depth", &e.Depth, 0, 2}, {"rate", &e.Rate, .25, 5}, {"glide", &e.Glide, 0, 2},
			} {
				v, err := strconv.ParseFloat(q.Get(p.name), 64)
				if err != nil || math.IsNaN(v) || v < p.lo || v > p.hi {
					http.Error(w, "invalid edit", 400)
					return
				}
				*p.dst = v
			}
			select {
			case slots <- struct{}{}:
				defer func() { <-slots }()
			case <-r.Context().Done():
				return
			}
			y := m.render(e)
			// Use a fixed per-key/rank scale across edits, with peak protection.
			ref := m.render(neutralResponse(int(math.Round(e.Rank))))
			gain := min(.92/kit.Peak(y), .16/kit.RMS(ref[:opening]))
			w.Write(etiFloatWAV(y, gain))
		default:
			http.NotFound(w, r)
		}
	})
	server := http.Server{Addr: addr, Handler: handler, ReadHeaderTimeout: 5 * time.Second}
	fmt.Println("Listening at http://" + addr)
	kit.Check(server.ListenAndServe())
}
