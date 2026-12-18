package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestValidateOK(t *testing.T) {
	s := newTestServer(t)
	req := httptest.NewRequest(http.MethodPost, "/api/validate", bytesNewReader(mustReadScenario(t)))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
	}
	if !stringsContains(w.Body.String(), `"ok":true`) {
		t.Fatalf("body = %s", w.Body.String())
	}
	if !stringsContains(w.Body.String(), `"nodes":3`) {
		t.Fatalf("body = %s", w.Body.String())
	}
}

func TestValidateInvalid(t *testing.T) {
	s := newTestServer(t)
	req := httptest.NewRequest(http.MethodPost, "/api/validate", bytesNewReader([]byte(`{"id":"x"}`)))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, req)
	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
	}
	if !stringsContains(w.Body.String(), "scenario validation failed") {
		t.Fatalf("body = %s", w.Body.String())
	}
}
