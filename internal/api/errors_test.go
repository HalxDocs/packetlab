package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/HalxDocs/packetlab/internal/scenario"
)

func TestWriteErrorValidation(t *testing.T) {
	w := httptest.NewRecorder()
	err := &scenario.ValidationError{Problems: []string{"id is required"}}
	writeError(w, err)
	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d", w.Code)
	}
	if !stringsContains(w.Body.String(), "scenario validation failed") {
		t.Fatalf("body = %s", w.Body.String())
	}
}

func TestWriteErrorHTTP(t *testing.T) {
	w := httptest.NewRecorder()
	err := &httpError{status: http.StatusRequestEntityTooLarge, message: "too large"}
	writeError(w, err)
	if w.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d", w.Code)
	}
	if !stringsContains(w.Body.String(), "too large") {
		t.Fatalf("body = %s", w.Body.String())
	}
}
