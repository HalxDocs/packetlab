package api

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func newTestServer(t *testing.T) *Server {
	t.Helper()
	return New(Options{Version: "test"})
}

func bytesNewReader(b []byte) *bytes.Reader {
	return bytes.NewReader(b)
}

func stringsContains(s, sub string) bool {
	return strings.Contains(s, sub)
}

func mustReadScenario(t *testing.T) []byte {
	t.Helper()
	data, err := os.ReadFile("../../scenarios/two-hosts-one-router.json")
	if err != nil {
		t.Fatalf("read scenario: %v", err)
	}
	return data
}

func postScenario(t *testing.T, s *Server, body []byte) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/simulate", bytesNewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, req)
	return w
}

func TestHealth(t *testing.T) {
	s := newTestServer(t)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	s.Handler().ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
	}
	if !stringsContains(w.Body.String(), `"status":"ok"`) {
		t.Fatalf("body = %s", w.Body.String())
	}
	if !stringsContains(w.Body.String(), `"version":"test"`) {
		t.Fatalf("body = %s", w.Body.String())
	}
}

func TestAPINotFound(t *testing.T) {
	s := newTestServer(t)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/nope", nil)
	s.Handler().ServeHTTP(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d", w.Code)
	}
	if !stringsContains(w.Body.String(), "unknown API endpoint") {
		t.Fatalf("body = %s", w.Body.String())
	}
}
