package struck

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// The private panel is deliberately exposed only by an opt-in test
// binary. No decoded recordings or generated tracks are served as files.
func TestLowRelaxListen(t *testing.T) {
	parent := os.Getenv("LOW_ROOT")
	if parent == "" || os.Getenv("RELAX_LISTEN") != "1" {
		t.Skip()
	}
	const addr = "127.0.0.1:8150"
	x := relaxBest(parent)
	panel, p, mass := contactPanel(parent)
	serveContactPanel(t, addr, panel, false, func(s lowStrike) []byte {
		return lossPacket(relaxTracks(x, p, mass, s))
	})
}

func relaxTracks(x relaxTrial, p tunedParams, mass float64, s lowStrike) [][]float64 {
	rec := kit.ReadF32(s.path())
	tracks := [][]float64{rec}
	for _, name := range []string{"physical", "elastic", "relax"} {
		b := relaxPrepare(name, x, p, mass)(s)
		u := b.Voice
		y, _ := u.v.renderLoss(u.m, s.Rank, len(rec), u.q, nil, &b.Loss)
		tracks = append(tracks, y)
	}
	return tracks
}

func serveContactPanel(t *testing.T, addr string, panel []lowStrike, harp bool, render func(lowStrike) []byte) {
	t.Helper()
	strikes := map[[2]int]lowStrike{}
	var keys, ranks, reversed []int
	for _, s := range panel {
		if s.Rank == panel[0].Rank {
			keys = append(keys, s.Key)
			if harp && s.Voice.m.Tine.Base.Orbit.Fields["both"].reversed {
				reversed = append(reversed, s.Key)
			}
		}
		if s.Key == panel[0].Key {
			ranks = append(ranks, s.Rank)
		}
		strikes[[2]int{s.Key, s.Rank}] = s
	}
	config := kit.Must(json.Marshal(map[string]any{"contact": true, "harp": harp, "phase": harp, "keys": keys, "ranks": ranks, "reversed": reversed}))
	page := bytes.Replace(lossPage, []byte("const panel=null"), append([]byte("const panel="), config...), 1)
	handler := listeningHandler(addr, page, func(k, r int) []byte {
		s, ok := strikes[[2]int{k, r}]
		if !ok {
			return nil
		}
		return render(s)
	})
	server := http.Server{Addr: addr, Handler: handler, ReadHeaderTimeout: 5 * time.Second}
	t.Fatal(server.ListenAndServe())
}
