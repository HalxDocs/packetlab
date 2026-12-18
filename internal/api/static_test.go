package api

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func newTestServerWithWeb(t *testing.T) (*Server, func()) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("<html>index</html>"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := New(Options{WebDir: dir, Version: "test"})
	return s, func() {}
}

func TestStaticIndex(t *testing.T) {
	s, _ := newTestServerWithWeb(t)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	s.Handler().ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d", w.Code)
	}
	if !stringsContains(w.Body.String(), "<html>index</html>") {
		t.Fatalf("body = %s", w.Body.String())
	}
}

func TestStaticFallback(t *testing.T) {
	s, _ := newTestServerWithWeb(t)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/lab", nil)
	s.Handler().ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d", w.Code)
	}
	if !stringsContains(w.Body.String(), "<html>index</html>") {
		t.Fatalf("body = %s", w.Body.String())
	}
}

func TestStaticMethodNotAllowed(t *testing.T) {
	s, _ := newTestServerWithWeb(t)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/", nil)
	s.Handler().ServeHTTP(w, req)
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d", w.Code)
	}
}

func TestStaticDisabled(t *testing.T) {
	s := newTestServer(t)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	s.Handler().ServeHTTP(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d", w.Code)
	}
}
