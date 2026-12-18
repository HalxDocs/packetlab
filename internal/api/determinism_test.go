package api

import (
	"bytes"
	"testing"
)

func TestSimulateDeterministic(t *testing.T) {
	s := newTestServer(t)
	first := postScenario(t, s, mustReadScenario(t))
	second := postScenario(t, s, mustReadScenario(t))
	if !bytes.Equal(first.Body.Bytes(), second.Body.Bytes()) {
		t.Fatal("simulate responses differ")
	}
}
