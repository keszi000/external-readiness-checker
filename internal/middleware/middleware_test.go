package middleware

import (
	"context"
	"strings"
	"testing"

	"github.com/keszi000/external-readiness-checker/internal/config"
)

func TestStatusCodeMiddleware(t *testing.T) {
	mw, err := NewStatusCode(config.MiddlewareConfig{Name: "status-code"})
	if err != nil {
		t.Fatalf("NewStatusCode returned error: %v", err)
	}

	target := config.TargetConfig{Name: "example", ExpectedStatus: []int{200}}
	if err := mw.Check(context.Background(), target, &HTTPCheckResult{StatusCode: 200}); err != nil {
		t.Fatalf("expected status code to pass: %v", err)
	}
	if err := mw.Check(context.Background(), target, &HTTPCheckResult{StatusCode: 503}); err == nil {
		t.Fatal("expected status code to fail")
	}
}

func TestJSONFieldMiddleware(t *testing.T) {
	mw, err := NewJSONField(config.MiddlewareConfig{
		Name: "json-field",
		Config: map[string]any{
			"path":   "status",
			"equals": "OK",
		},
	})
	if err != nil {
		t.Fatalf("NewJSONField returned error: %v", err)
	}

	err = mw.Check(context.Background(), config.TargetConfig{}, &HTTPCheckResult{Body: []byte(`{"status":"REQUEST_DENIED"}`)})
	if err == nil || !strings.Contains(err.Error(), "REQUEST_DENIED") {
		t.Fatalf("expected visible status failure, got: %v", err)
	}
}

func TestJSONArrayMinLengthMiddleware(t *testing.T) {
	mw, err := NewJSONArrayMinLength(config.MiddlewareConfig{
		Name: "json-array-min-length",
		Config: map[string]any{
			"path": "results",
			"min":  1,
		},
	})
	if err != nil {
		t.Fatalf("NewJSONArrayMinLength returned error: %v", err)
	}

	if err := mw.Check(context.Background(), config.TargetConfig{}, &HTTPCheckResult{Body: []byte(`{"results":[{"id":1}]}`)}); err != nil {
		t.Fatalf("expected array check to pass: %v", err)
	}
	if err := mw.Check(context.Background(), config.TargetConfig{}, &HTTPCheckResult{Body: []byte(`{"results":[]}`)}); err == nil {
		t.Fatal("expected array check to fail")
	}
}

func TestBodyContainsMiddleware(t *testing.T) {
	mw, err := NewBodyContains(config.MiddlewareConfig{
		Name: "body-contains",
		Config: map[string]any{
			"value": "GeoServer",
		},
	})
	if err != nil {
		t.Fatalf("NewBodyContains returned error: %v", err)
	}

	if err := mw.Check(context.Background(), config.TargetConfig{}, &HTTPCheckResult{Body: []byte("GeoServer 2.25")}); err != nil {
		t.Fatalf("expected body check to pass: %v", err)
	}
	if err := mw.Check(context.Background(), config.TargetConfig{}, &HTTPCheckResult{Body: []byte("other")}); err == nil {
		t.Fatal("expected body check to fail")
	}
}
