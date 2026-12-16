package dataset

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/cwbudde/algo-piano/internal/fitcommon"
)

func TestCatalog(t *testing.T) {
	var sums map[string]string
	if err := json.Unmarshal(hashes, &sums); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := Run([]string{"list"}, &out); err != nil {
		t.Fatal(err)
	}
	for _, name := range names {
		if !bytes.Contains(out.Bytes(), []byte(name)) {
			t.Fatalf("missing %s", name)
		}
		p, base, err := load(name)
		if err != nil || base == "" {
			t.Fatalf("%s: %v", name, err)
		}
		for _, row := range p.Files {
			for _, file := range row {
				if len(sums[file]) != 64 {
					t.Errorf("%s missing checksum", file)
				}
			}
		}
	}
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	if _, err := Prepare("rhodes"); err == nil {
		t.Fatal("prepared missing files")
	}
}

func TestLocalPrepare(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", dir)
	manifest := filepath.Join(dir, "study.json")
	raw := []byte(`{"name":"Two strikes","notes":[60],"velocities":[40,80],"files":[["a.wav","b.wav"]]}`)
	if err := os.WriteFile(manifest, raw, 0600); err != nil {
		t.Fatal(err)
	}
	write := func(name string, v float32) {
		x := make([]float32, rate/2)
		x[80], x[81] = v, -.25
		if err := fitcommon.WriteMonoWAV(filepath.Join(dir, name), x, rate); err != nil {
			t.Fatal(err)
		}
	}
	write("a.wav", .5)
	write("b.wav", .75)
	p, err := Prepare(manifest)
	if err != nil {
		t.Fatal(err)
	}
	path := p.Files[0][0]
	samples, err := Recording(path, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(samples) != rate/2-32 || samples[48] != 32000.0/32768 {
		t.Fatalf("bad prepared strike: %d samples, peak %f", len(samples), samples[48])
	}
	stamp := time.Unix(10000000, 0)
	if err := os.Chtimes(path, stamp, stamp); err != nil {
		t.Fatal(err)
	}
	write("b.wav", .25)
	q, err := Prepare(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if q.Files[0][0] != path || q.Files[0][1] == p.Files[0][1] {
		t.Fatal("unexpected cache keys")
	}
	if info, err := os.Stat(path); err != nil || !info.ModTime().Equal(stamp) {
		t.Fatal("rewrote cached file")
	}
	var out bytes.Buffer
	if err := Run([]string{"prepare", manifest}, &out); err != nil {
		t.Fatal(err)
	}
	var got Prepared
	if err := json.Unmarshal(out.Bytes(), &got); err != nil || !slices.Equal(got.Files[0], q.Files[0]) {
		t.Fatal("wrong output paths")
	}
}

func TestInvalidManifest(t *testing.T) {
	path := filepath.Join(t.TempDir(), "inputs.json")
	for _, s := range []string{
		`{"name":"missing"}`,
		`{"name":"missing layer","notes":[60],"velocities":[1,2],"files":[["a"]]}`,
		`{"name":"out of order","notes":[60,59],"velocities":[1],"files":[["a"],["b"]]}`,
		`{"name":"duplicate","notes":[60],"velocities":[1,1],"files":[["a","b"]]}`,
		`{"name":"typo","notes":[60],"velocities":[1],"files":[["a"]],"relese":2}`,
	} {
		if err := os.WriteFile(path, []byte(s), 0600); err != nil {
			t.Fatal(err)
		}
		if _, _, err := load(path); err == nil {
			t.Errorf("accepted %s", s)
		}
	}
}
