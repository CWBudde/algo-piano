package keyboard

import (
	"github.com/cwbudde/algo-piano/internal/study/kit"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestPrivateServer(t *testing.T) {
	dir := t.TempDir()
	write := func(name, value string) {
		file := filepath.Join(dir, name)
		kit.MakeDir(filepath.Dir(file))
		kit.WriteFile(file, []byte(value))
	}
	write("keyboard-web/piano.wasm", "wasm")
	write("research/steinway/hybrid.gz", "strike")
	h := handler(dir, dir)
	get := func(method, host, path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(method, "http://"+host+path, nil))
		return w
	}
	const bank = "/dist/banks/dwg-hybrid-steinway.bank"
	if get("GET", address, bank).Body.String() != "strike" {
		t.Fatal("unpaired strike")
	}
	write("research/steinway/experiments/longfit/refit.gz", "tail")
	if get("GET", address, bank+"?q=1").Body.String() != "HYB1\x06\x00\x00\x00striketail" {
		t.Fatal("hybrid framing")
	}
	head := get("HEAD", address, bank)
	if head.Header().Get("Content-Length") != "18" || head.Body.Len() != 0 {
		t.Fatal("HEAD")
	}
	if get("GET", address, "/dist/piano.wasm").Header().Get("X-Piano-Default-Model") != "dwg-hybrid" {
		t.Fatal("default model")
	}
	if get("GET", "other", bank).Code != 404 || get("GET", address, "/research/steinway/hybrid.gz").Code != 404 {
		t.Fatal("private path exposure")
	}
}

func TestPrivateHeaders(t *testing.T) {
	if os.Getenv("KEYS_VERIFY_BANKS") == "" {
		t.Skip("requires private keys-study data")
	}
	h := handler(kit.Root("web"), studyRoot())
	for _, path := range []string{"/dist/piano.wasm", "/study/compact-cp80.bank", "/dist/banks/dwg-hybrid-steinway.bank"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("HEAD", "http://"+address+path, nil))
		if w.Code != 200 || w.Body.Len() != 0 {
			t.Errorf("%s returned %d and %d bytes", path, w.Code, w.Body.Len())
		}
		t.Log(path, w.Header())
	}
}
