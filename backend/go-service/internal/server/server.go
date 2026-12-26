// Package server holds Laminar's HTTP routes.
package server

import (
	"encoding/json"
	"net/http"
	"os"
	"path"
	"strings"
)

// New returns the handler for the whole application. frontendDir is the
// folder that contains pages/, css/, js/ and assets/.
func New(frontendDir string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", health)
	mux.HandleFunc("GET /{$}", redirectToWelcome)
	mux.Handle("GET /", http.FileServer(safeFS{http.Dir(frontendDir)}))
	return mux
}

func health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func redirectToWelcome(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/pages/welcome.html", http.StatusFound)
}

// writeJSON sends v as JSON. The status line is already sent when encoding
// starts, so an encoding error cannot change the response and is ignored.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// safeFS wraps a file system so that the file server never lists a folder
// and never serves hidden files such as .git or .env.
type safeFS struct{ fs http.FileSystem }

func (s safeFS) Open(name string) (http.File, error) {
	for _, part := range strings.Split(name, "/") {
		if strings.HasPrefix(part, ".") && part != "" {
			return nil, os.ErrNotExist
		}
	}
	f, err := s.fs.Open(name)
	if err != nil {
		return nil, err
	}
	info, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, err
	}
	if info.IsDir() {
		index, err := s.fs.Open(path.Join(name, "index.html"))
		if err != nil {
			f.Close()
			return nil, os.ErrNotExist
		}
		index.Close()
	}
	return f, nil
}
