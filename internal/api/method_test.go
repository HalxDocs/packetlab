package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRequireMethodOK(t *testing.T) {
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	if !requireMethod(w, r, http.MethodGet) {
		t.Fatal("expected method allowed")
	}
}

func TestRequireMethodRejects(t *testing.T) {
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/", nil)
	if requireMethod(w, r, http.MethodGet) {
		t.Fatal("expected method rejected")
	}
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d", w.Code)
	}
	if w.Header().Get("Allow") != http.MethodGet {
		t.Fatalf("Allow = %s", w.Header().Get("Allow"))
	}
}
