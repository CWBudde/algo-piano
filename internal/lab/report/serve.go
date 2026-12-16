package report

import (
	_ "embed"
	"fmt"
	"html/template"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
)

//go:embed index.html
var layout string
var index = template.Must(template.New("study").Funcs(template.FuncMap{"prev": func(i int) int { return i - 1 }}).Parse(layout))
var allowed = regexp.MustCompile(`^(index\.html|summary\.txt|measurements\.csv|strike-[0-9]+-[0-9]+\.wav)$`)

func handler(root *os.Root) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/")
		if name == "" {
			name = "index.html"
		}
		if !allowed.MatchString(name) || r.Method != "GET" && r.Method != "HEAD" {
			http.NotFound(w, r)
			return
		}
		file, err := root.Open(name)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer func() { _ = file.Close() }()
		info, err := file.Stat()
		if err != nil || !info.Mode().IsRegular() {
			http.NotFound(w, r)
			return
		}
		http.ServeContent(w, r, name, info.ModTime(), file)
	})
}

// Serve shares only the listening page and clips on the loopback interface.
func Serve(dir string, port int, open bool, out io.Writer) error {
	if _, err := os.Stat(filepath.Join(dir, "index.html")); err != nil {
		return err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	ln, err := net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return err
	}
	url := "http://" + ln.Addr().String() + "/"
	if _, err = fmt.Fprintln(out, url); err != nil {
		_ = ln.Close()
		return err
	}
	if open {
		cmd := exec.Command("xdg-open", url)
		switch runtime.GOOS {
		case "darwin":
			cmd = exec.Command("open", url)
		case "windows":
			cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
		}
		go func() {
			if err := cmd.Run(); err != nil {
				fmt.Fprintln(os.Stderr, "Open", url, "in your browser")
			}
		}()
	}
	server := http.Server{Handler: handler(root), ReadHeaderTimeout: 5 * time.Second}
	return server.Serve(ln)
}
