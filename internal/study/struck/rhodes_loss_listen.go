package struck

import (
	"archive/zip"
	"bytes"
	_ "embed"
	"encoding/binary"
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

//go:embed rhodes_loss.html
var lossPage []byte

const lossAddr = "127.0.0.1:8147"
const lossCols, lossRows = 960, 192

// Match openings once, then use a single safety gain for the whole
// comparison, including the three literal differences.
func lossAudio(ch [][]float64) [][]float64 {
	out := make([][]float64, 2*len(ch)-1)
	peak := 0.
	for j, x := range ch {
		kit.Assert(len(x) == len(ch[0]) && len(x) >= opening && kit.Finite(x), "invalid audio")
		rms := kit.RMS(x[:opening])
		kit.Assert(rms > 0, "silent opening")
		out[j] = kit.Scaled(x, 1/rms)
		peak = max(peak, kit.Peak(out[j]))
		if j > 0 {
			d := make([]float64, len(x))
			for i, v := range out[j] {
				d[i] = out[0][i] - v
			}
			out[j+len(ch)-1] = d
			peak = max(peak, kit.Peak(d))
		}
	}
	scale := min(.14, .9/peak)
	for _, x := range out {
		for i := range x {
			x[i] *= scale
		}
	}
	return out
}

// Log-frequency display. Longer windows resolve bass notes, shorter
// windows preserve attack timing. All seven maps share the same scale.
func lossSpectrum(x []float64) []byte {
	img := make([]byte, lossCols*lossRows)
	for _, n := range []int{8192, 2048} {
		fft := etiPowerWindow(n, n)
		padded := make([]float64, len(x)+n)
		copy(padded[n/2:], x)
		var lo, hi [lossRows]int
		for j := range lossRows {
			f := 30 * math.Pow(400, float64(j)/lossRows)
			if (f < 600) != (n == 8192) {
				continue
			}
			lo[j] = int(math.Round(f * float64(n) / sr))
			hi[j] = max(lo[j]+1, int(math.Round(f*math.Pow(400, 1./lossRows)*float64(n)/sr)))
		}
		for i := range lossCols {
			p := fft(padded[i*len(x)/lossCols:])
			for j := range lossRows {
				if hi[j] == 0 {
					continue
				}
				db := 10 * math.Log10(max(1e-12, kit.Peak(p[lo[j]:hi[j]])))
				img[(lossRows-1-j)*lossCols+i] = byte(min(255., max(0., (db+90)*255/90)))
			}
		}
	}
	return img
}

// Little-endian header, N mono float channels and 2N-1 byte images.
// The browser subtracts the delivered channels for residual playback.
func lossPacket(ch [][]float64) []byte {
	return listeningPacket(lossAudio(ch), len(ch))
}

func listeningPacket(x [][]float64, channels int) []byte {
	images := make([][]byte, len(x))
	kit.Parallel(len(x), 4, func(i int) { images[i] = lossSpectrum(x[i]) })
	var b bytes.Buffer
	kit.Check(binary.Write(&b, binary.LittleEndian, [4]uint32{sr, uint32(len(x[0])), lossCols, lossRows}))
	samples := make([]float32, len(x[0]))
	for _, v := range x[:channels] {
		for i, q := range v {
			samples[i] = float32(q)
		}
		kit.Check(binary.Write(&b, binary.LittleEndian, samples))
	}
	for _, img := range images {
		b.Write(img)
	}
	return b.Bytes()
}

func lossHandler(render func(int, int) []byte) http.Handler {
	return listeningHandler(lossAddr, lossPage, render)
}

func listeningHandler(addr string, page []byte, render func(int, int) []byte) http.Handler {
	slots := make(chan struct{}, 2)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Cache-Control", "no-store")
		if r.Method != "GET" || r.Host != addr {
			http.NotFound(w, r)
			return
		}
		if r.URL.Path == "/" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(page)
			return
		}
		k, _ := strconv.Atoi(r.URL.Query().Get("key"))
		rank, _ := strconv.Atoi(r.URL.Query().Get("rank"))
		if r.URL.Path != "/strike" || k < 28 || k > 100 || rank < 1 || rank > 42 {
			http.NotFound(w, r)
			return
		}
		select {
		case slots <- struct{}{}:
			defer func() { <-slots }()
		case <-r.Context().Done():
			return
		}
		var data []byte
		if err := kit.Run(func() { data = render(k, rank) }); err != nil {
			fmt.Println(err)
			http.Error(w, "Strike unavailable", 500)
			return
		}
		if data == nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Write(data)
	})
}

func rhodesLossListen(args []string) {
	kit.Args(args, 3, 3, "rhodes-loss-listen ZIP REGISTER.json LOSS_DIR")
	z := kit.Must(zip.OpenReader(args[0]))
	defer z.Close()
	ix := etiCatalog(&z.Reader)
	var base registerParams
	var linear, energy modeLoss
	read := func(path string, dst any) { kit.Check(json.Unmarshal(kit.Must(os.ReadFile(path)), dst)) }
	read(args[1], &base)
	read(filepath.Join(args[2], "linear.json"), &linear)
	read(filepath.Join(args[2], "selected.json"), &energy)
	kit.Assert(base.Mount > 0 && linear.Tine110 > 0 && energy.Energy > 0, "expected register, linear and energy fits")
	p := tunedDecode(base, make([]float64, tunedDim))
	handler := lossHandler(func(k, rank int) []byte {
		ref := ix[k][rank-1].decode(os.TempDir(), sr)
		n := min(len(ref), 6*sr)
		v, m, q, _ := p.voice(k, 48)
		var ch [4][]float64
		ch[0] = ref[:n]
		for j, law := range []*modeLoss{nil, &linear, &energy} {
			ch[j+1], _ = v.renderLoss(m, rank, n, q, nil, law)
		}
		return lossPacket(ch[:])
	})
	server := http.Server{Addr: lossAddr, Handler: handler, ReadHeaderTimeout: 5 * time.Second}
	fmt.Println("Listening at http://" + lossAddr)
	kit.Check(server.ListenAndServe())
}

func rhodesSubListen(args []string) {
	subPlayer(args, "127.0.0.1:8148", false)
}

func rhodesPhaseListen(args []string) {
	subPlayer(args, "127.0.0.1:8149", true)
}

func subPlayer(args []string, addr string, phase bool) {
	kit.Args(args, 2, 2, "rhodes-sub-listen SUBSTITUTIONS CAPACITY_LISTENING")

	keys := subKeys()
	config := kit.Must(json.Marshal(map[string]any{"phase": phase, "keys": keys, "dense": etiDiagnosisKeys, "ranks": etiCapacityRanks}))
	page := bytes.Replace(lossPage, []byte("const panel=null"), append([]byte("const panel="), config...), 1)
	handler := listeningHandler(addr, page, func(k, rank int) []byte {
		if !slices.Contains(keys, k) || !slices.Contains(etiCapacityRanks, rank) {
			return nil
		}
		tracks := phaseChannels(args[0], args[1], k, rank)
		if phase {
			return phasePacket(tracks, k)
		}
		return lossPacket(tracks)
	})
	server := http.Server{Addr: addr, Handler: handler, ReadHeaderTimeout: 5 * time.Second}
	fmt.Println("Listening at http://" + addr)
	kit.Check(server.ListenAndServe())
}

// Deliver residuals directly so all three listening modes and images
// share one peak ceiling. The pitch overlay uses the recording only.
func phasePacket(tracks [][]float64, k int) []byte {
	x := lossAudio(tracks)
	ref := phaseAnalyze(x[0], k)
	corrected := make([][]float64, len(tracks)-1)
	kit.Parallel(len(corrected), 3, func(i int) {
		y := x[i+1]
		aligned, _ := phaseAlign(y, ref, phaseAnalyze(y, k))
		corrected[i] = kit.Sub(x[0], aligned)
	})
	x = append(x, corrected...)
	return pitchPacket(x, k, ref.hzAt)
}

func pitchPacket(x [][]float64, k int, hzAt func(int) float64) []byte {
	protectComparison(x)
	packet := listeningPacket(x, len(x))
	for i := range 1 + (len(x[0])-2*phaseHalf)/phaseHop {
		cents := 1200 * math.Log2(hzAt(i)/kit.PitchHz(k))
		packet = binary.LittleEndian.AppendUint32(packet, math.Float32bits(float32(cents)))
	}
	return packet
}

func protectComparison(x [][]float64) {
	peak := .9
	for _, a := range x {
		peak = max(peak, kit.Peak(a))
	}
	if peak > .9 {
		for _, a := range x {
			for i := range a {
				a[i] *= .9 / peak
			}
		}
	}
}
