package config

import (
	"strings"
	"testing"
)

func TestExpandEnvReplacesValue(t *testing.T) {
	t.Setenv("API_HOST", "example.com")

	got, err := ExpandEnv("url: https://${API_HOST}/health")
	if err != nil {
		t.Fatalf("ExpandEnv returned error: %v", err)
	}
	if got != "url: https://example.com/health" {
		t.Fatalf("unexpected expansion: %s", got)
	}
}

func TestExpandEnvUsesDefaultForUnsetOrEmpty(t *testing.T) {
	t.Setenv("CHECK_INTERVAL", "")

	got, err := ExpandEnv(`interval: "${CHECK_INTERVAL:-60s}"`)
	if err != nil {
		t.Fatalf("ExpandEnv returned error: %v", err)
	}
	if got != `interval: "60s"` {
		t.Fatalf("unexpected expansion: %s", got)
	}
}

func TestExpandEnvFailsForRequiredValue(t *testing.T) {
	_, err := ExpandEnv(`key: "${GOOGLE_API_KEY:?GOOGLE_API_KEY is required}"`)
	if err == nil {
		t.Fatal("expected required environment variable failure")
	}
	if !strings.Contains(err.Error(), "GOOGLE_API_KEY is required") {
		t.Fatalf("unexpected error: %v", err)
	}
}
