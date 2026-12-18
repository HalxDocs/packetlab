package api

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/HalxDocs/packetlab/internal/trace"
)

func TestSimulateCanonical(t *testing.T) {
	s := newTestServer(t)
	w := postScenario(t, s, mustReadScenario(t))
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
	}
	var bundle trace.Bundle
	if err := json.Unmarshal(w.Body.Bytes(), &bundle); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if len(bundle.Records) != 25 {
		t.Fatalf("records = %d, want 25", len(bundle.Records))
	}
	if bundle.Result.Delivered != 2 {
		t.Fatalf("delivered = %d, want 2", bundle.Result.Delivered)
	}
}

func TestSimulateInvalid(t *testing.T) {
	s := newTestServer(t)
	w := postScenario(t, s, []byte(`{"id":"x"}`))
	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d", w.Code)
	}
}
