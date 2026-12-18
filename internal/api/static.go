package api

import (
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// handleStatic serves files from the configured web directory. Unknown paths
// fall back to index.html for the single-page app, while /api/ is handled earlier
// and never reaches this method.
func (s *Server) handleStatic(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		writeJSON(w, http.StatusMethodNotAllowed, errorResponse{Error: "method not allowed; use GET"})
		return
	}

	if s.opts.WebDir == "" {
		writeJSON(w, http.StatusNotFound, errorResponse{Error: "static assets are not configured"})
		return
	}

	cleaned := path.Clean("/" + r.URL.Path)
	rel := strings.TrimPrefix(cleaned, "/")
	if rel == "" {
		rel = "index.html"
	}

	root, err := filepath.Abs(s.opts.WebDir)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "invalid static root"})
		return
	}

	abs := filepath.Join(root, filepath.FromSlash(rel))
	if !strings.HasPrefix(abs, root+string(os.PathSeparator)) {
		writeJSON(w, http.StatusForbidden, errorResponse{Error: "forbidden path"})
		return
	}

	info, err := os.Stat(abs)
	if err != nil || info.IsDir() {
		// SPA fallback: let client-side routes load index.html.
		index := filepath.Join(root, "index.html")
		if _, err := os.Stat(index); err != nil {
			writeJSON(w, http.StatusNotFound, errorResponse{Error: "web assets are not configured"})
			return
		}
		http.ServeFile(w, r, index)
		return
	}

	http.ServeFile(w, r, abs)
}
