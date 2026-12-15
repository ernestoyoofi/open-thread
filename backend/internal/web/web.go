// Package web serves the static frontend that is embedded in the server binary.
package web

import (
	"bytes"
	"embed"
	"io"
	"io/fs"
	"net/http"
	"path"
	"strings"
	"time"
)

//go:embed all:dist
var build embed.FS

const (
	distRoot  = "dist"
	indexFile = "index.html"
)

// NewHandler serves the frontend copied into internal/web/dist before the build.
func NewHandler() http.Handler {
	root, err := fs.Sub(build, distRoot)
	if err != nil {
		return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, "frontend bundle is unavailable", http.StatusInternalServerError)
		})
	}
	return Handler(root)
}

// Handler serves files from root and falls back to index.html for client routes.
func Handler(root fs.FS) http.Handler {
	return &server{root: root}
}

type server struct {
	root fs.FS
}

func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
	if name == "" {
		name = indexFile
	}

	if file, ok := s.open(name); ok {
		s.write(w, r, name, file)
		return
	}

	if path.Ext(name) != "" && name != indexFile {
		http.NotFound(w, r)
		return
	}

	index, ok := s.open(indexFile)
	if !ok {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = io.WriteString(w, "Frontend bundle not found. Run make build to embed it, then restart the server.\n")
		return
	}
	s.write(w, r, indexFile, index)
}

func (s *server) open(name string) (fs.File, bool) {
	file, err := s.root.Open(name)
	if err != nil {
		return nil, false
	}
	info, err := file.Stat()
	if err != nil || info.IsDir() {
		_ = file.Close()
		return nil, false
	}
	return file, true
}

func (s *server) write(w http.ResponseWriter, r *http.Request, name string, file fs.File) {
	defer func() { _ = file.Close() }()
	data, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "could not read the frontend bundle", http.StatusInternalServerError)
		return
	}

	switch {
	case name == indexFile:
		w.Header().Set("Cache-Control", "no-cache")
	case strings.HasPrefix(name, "assets/"):
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	default:
		w.Header().Set("Cache-Control", "public, max-age=3600")
	}
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(data))
}
