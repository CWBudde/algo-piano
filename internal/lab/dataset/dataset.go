package dataset

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/cwbudde/algo-piano/internal/fitcommon"
)

const usage = `pianolab dataset list
pianolab dataset inspect NAME|MANIFEST.json
pianolab dataset fetch NAME
pianolab dataset prepare NAME|MANIFEST.json
`

// Run handles dataset management. Only fetch accesses the network.
func Run(args []string, out io.Writer) error {
	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" || args[0] == "help" {
		_, err := io.WriteString(out, usage)
		return err
	}
	if len(args) == 1 && args[0] == "list" {
		for _, name := range names {
			p, _ := bundled(name)
			if _, err := fmt.Fprintf(out, "%s\t%s\t%d notes × %d layers\n", name, p.Name, len(p.Notes), len(p.Velocities)); err != nil {
				return err
			}
		}
		return nil
	}
	if len(args) != 2 {
		return fmt.Errorf("usage: %s", usage)
	}
	var p *Prepared
	var err error
	switch args[0] {
	case "inspect":
		p, _, err = load(args[1])
	case "fetch":
		p, err = resolve(args[1], true)
	case "prepare":
		p, err = Prepare(args[1])
	default:
		return fmt.Errorf("unknown dataset operation %q", args[0])
	}
	if err != nil {
		return err
	}
	enc := json.NewEncoder(out)
	enc.SetIndent("", "  ")
	return enc.Encode(p)
}

func cacheDir() (string, error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	if strings.HasPrefix(filepath.Clean(dir)+"/", "/mnt/Projekte/") {
		return "", fmt.Errorf("choose a cache outside /mnt/Projekte")
	}
	return filepath.Join(dir, "pianolab"), nil
}

func digest(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()
	info, err := f.Stat()
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("expected recording file %s", path)
	}
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

// Publish only complete recordings. Concurrent workers can prepare identical
// content independently without exposing partially written WAVs to one another.
func store(path string, write func(string) error) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".strike-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(f.Name()) }()
	if err := f.Close(); err != nil {
		return err
	}
	if err := write(f.Name()); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

func fetch(url, path, want string) error {
	return store(path, func(tmp string) error {
		client := http.Client{Timeout: 2 * time.Minute}
		res, err := client.Get(url)
		if err != nil {
			return err
		}
		defer func() { _ = res.Body.Close() }()
		if res.StatusCode != http.StatusOK {
			return fmt.Errorf("fetch %s: %s", url, res.Status)
		}
		f, err := os.OpenFile(tmp, os.O_WRONLY, 0600)
		if err != nil {
			return err
		}
		h := sha256.New()
		_, err = io.Copy(io.MultiWriter(f, h), res.Body)
		closeErr := f.Close()
		if err != nil {
			return err
		}
		if closeErr != nil {
			return closeErr
		}
		if fmt.Sprintf("%x", h.Sum(nil)) != want {
			return fmt.Errorf("SHA-256 mismatch for %s", url)
		}
		return nil
	})
}

func resolve(name string, download bool) (*Prepared, error) {
	p, base, err := load(name)
	if err != nil {
		return nil, err
	}
	if base == "" {
		if download {
			return nil, fmt.Errorf("fetch only supports bundled datasets")
		}
		return p, nil
	}
	dir, err := cacheDir()
	if err != nil {
		return nil, err
	}
	var sums map[string]string
	if err := json.Unmarshal(hashes, &sums); err != nil {
		return nil, err
	}
	for _, row := range p.Files {
		for j, file := range row {
			want := sums[file]
			if want == "" {
				return nil, fmt.Errorf("missing SHA-256 for %s", file)
			}
			path := filepath.Join(dir, "sources", want+filepath.Ext(file))
			got, err := digest(path)
			if err != nil && !os.IsNotExist(err) {
				return nil, err
			}
			if got != want {
				if !download {
					return nil, fmt.Errorf("missing or changed %s; run pianolab dataset fetch %s", file, name)
				}
				if err := fetch(base+file, path, want); err != nil {
					return nil, err
				}
			}
			row[j] = path
		}
	}
	return p, nil
}

// Prepare decodes each distinct source once and returns PCM16 WAV paths.
func Prepare(name string) (*Prepared, error) {
	p, err := resolve(name, false)
	if err != nil {
		return nil, err
	}
	dir, err := cacheDir()
	if err != nil {
		return nil, err
	}
	for _, row := range p.Files {
		for j, file := range row {
			hash, err := digest(file)
			if err != nil {
				return nil, err
			}
			// Bump this namespace whenever trim, resampling or scaling changes.
			codec := "ffmpeg"
			if strings.EqualFold(filepath.Ext(file), ".wav") {
				codec = "wav"
			}
			path := filepath.Join(dir, "prepared-v1", hash+"-"+codec+".wav")
			if info, e := os.Stat(path); e == nil && info.Mode().IsRegular() && info.Size() > 44 {
				row[j] = path
				continue
			}
			samples, err := Recording(file, false)
			if err != nil {
				return nil, err
			}
			pcm := make([]float32, len(samples))
			for k, s := range samples {
				pcm[k] = float32(s / 32768)
			}
			if err := store(path, func(tmp string) error { return fitcommon.WriteMonoWAV(tmp, pcm, rate) }); err != nil {
				return nil, err
			}
			row[j] = path
		}
	}
	return p, nil
}
