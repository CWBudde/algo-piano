// Package keyboard packs and serves the private keyboard study.
package keyboard

import (
	"encoding/binary"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const address = "127.0.0.1:42787"

var Steps = map[string]func([]string){"serve": serve, "pack": pack}

func studyRoot() string {
	if dir := os.Getenv("KEYS_STUDY"); dir != "" {
		return kit.Must(filepath.Abs(dir))
	}
	return filepath.Join(kit.Must(os.UserHomeDir()), ".cache", "keys-study")
}
func serve(args []string) {
	kit.Args(args, 0, 0, "keyboard serve")
	root := studyRoot()
	private := filepath.Join(root, "keyboard-web")
	kit.Assert(kit.Exists(filepath.Join(private, "piano.wasm")) && len(kit.Must(filepath.Glob(filepath.Join(private, "banks", "*.bank")))) == 22, "build private WASM and pack the study banks first")
	server := http.Server{Addr: address, Handler: handler(kit.Root("web"), root), ReadHeaderTimeout: 10 * time.Second}
	fmt.Printf("http://%s/\n", address)
	kit.Check(server.ListenAndServe())
}
func handler(web, root string) http.Handler {
	private := filepath.Join(root, "keyboard-web")
	wasm := filepath.Join(private, "piano.wasm")
	files := map[string]string{"/": filepath.Join(web, "index.html"), "/dist/piano.wasm": wasm}
	for _, pattern := range strings.Fields("*.html *.js *.css *.png *.mid *.wasm *.webmanifest dist/banks/*.bank dist/assets/ir/*.wav") {
		for _, p := range kit.Must(filepath.Glob(filepath.Join(web, pattern))) {
			files["/"+filepath.ToSlash(kit.Must(filepath.Rel(web, p)))] = p
		}
	}
	for _, p := range kit.Must(filepath.Glob(filepath.Join(private, "banks", "*.bank"))) {
		files["/study/"+filepath.Base(p)] = p
	}
	sounds := []string{"steinway", "meta-upright"}
	sustain := map[string]string{}
	strike := map[string]string{}
	for _, s := range sounds {
		dir := filepath.Join(root, "research", s)
		strike[s] = filepath.Join(dir, "hybrid.gz")
		files["/dist/banks/dwg-hybrid-"+s+".bank"] = strike[s]
		sustain[strike[s]] = filepath.Join(dir, "experiments/longfit/refit.gz")
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := files[r.URL.Path]
		if r.Host != address || path == "" || !slices.Contains([]string{"GET", "HEAD"}, r.Method) {
			http.NotFound(w, r)
			return
		}
		file, err := os.Open(path)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer file.Close()
		info, err := file.Stat()
		if err != nil || !info.Mode().IsRegular() {
			http.NotFound(w, r)
			return
		}
		size := info.Size()
		var header []byte
		var tail *os.File
		if p := sustain[path]; p != "" {
			if f, e := os.Open(p); e == nil {
				defer f.Close()
				if st, e := f.Stat(); e == nil && st.Mode().IsRegular() {
					tail = f
					header = binary.LittleEndian.AppendUint32([]byte("HYB1"), uint32(size))
					size += int64(len(header)) + st.Size()
				}
			}
		}
		h := w.Header()
		if path == wasm {
			var available []string
			for _, s := range sounds {
				if kit.Exists(strike[s]) {
					available = append(available, s)
				}
			}
			h.Set("X-Piano-Hybrids", strings.Join(available, ","))
			if slices.Contains(available, "steinway") && kit.Exists(sustain[strike["steinway"]]) {
				h.Set("X-Piano-Default-Model", "dwg-hybrid")
			}
		}
		h.Set("Cross-Origin-Resource-Policy", "same-origin")
		h.Set("Cache-Control", "no-store")
		typ := mime.TypeByExtension(filepath.Ext(path))
		if typ == "" || filepath.Ext(path) == ".gz" {
			typ = "application/octet-stream"
		}
		h.Set("Content-Type", typ)
		h.Set("Content-Length", strconv.FormatInt(size, 10))
		if r.Method == "HEAD" {
			return
		}
		if len(header) > 0 {
			if _, err := w.Write(header); err != nil {
				return
			}
		}
		if _, err := io.Copy(w, file); err == nil && tail != nil {
			_, _ = io.Copy(w, tail)
		}
	})
}
