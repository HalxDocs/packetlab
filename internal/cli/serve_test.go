package cli

import (
	"bytes"
	"testing"
)

func TestParseServeFlagsDefaults(t *testing.T) {
	var stderr bytes.Buffer
	cfg, err := parseServeFlags(nil, &stderr)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if cfg.Addr != "127.0.0.1:8080" {
		t.Fatalf("Addr = %q", cfg.Addr)
	}
	if cfg.WebDir != "web/dist" {
		t.Fatalf("WebDir = %q", cfg.WebDir)
	}
}

func TestParseServeFlagsCustom(t *testing.T) {
	var stderr bytes.Buffer
	cfg, err := parseServeFlags([]string{"--addr", ":9090", "--web", ""}, &stderr)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if cfg.Addr != ":9090" {
		t.Fatalf("Addr = %q", cfg.Addr)
	}
	if cfg.WebDir != "" {
		t.Fatalf("WebDir = %q", cfg.WebDir)
	}
}

func TestParseServeFlagsUnexpected(t *testing.T) {
	var stderr bytes.Buffer
	_, err := parseServeFlags([]string{"extra"}, &stderr)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestParseServeFlagsUnknown(t *testing.T) {
	var stderr bytes.Buffer
	_, err := parseServeFlags([]string{"--nope"}, &stderr)
	if err == nil {
		t.Fatal("expected error")
	}
}
