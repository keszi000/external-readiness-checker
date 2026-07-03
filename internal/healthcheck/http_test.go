package healthcheck

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/keszi000/external-readiness-checker/internal/config"
	"github.com/keszi000/external-readiness-checker/internal/logging"
	"github.com/keszi000/external-readiness-checker/internal/middleware"
)

func TestHTTPHealthCheckSuccess(t *testing.T) {
	targetServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"OK","results":[{"id":1}]}`))
	}))
	defer targetServer.Close()

	check := newTestCheck(t, targetServer.URL, 1, 1, false, []config.MiddlewareConfig{
		{Name: "status-code"},
		{Name: "json-field", Config: map[string]any{"path": "status", "equals": "OK"}},
		{Name: "json-array-min-length", Config: map[string]any{"path": "results", "min": 1}},
	})

	state := check.RunOnce(context.Background())
	if !state.Healthy {
		t.Fatalf("expected healthy state, got: %+v", state)
	}
	if state.ConsecutiveSuccesses != 1 || state.ConsecutiveFailures != 0 {
		t.Fatalf("unexpected counters: %+v", state)
	}
}

func TestHTTPHealthCheckFailure(t *testing.T) {
	targetServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte(`unavailable`))
	}))
	defer targetServer.Close()

	check := newTestCheck(t, targetServer.URL, 1, 1, true, []config.MiddlewareConfig{{Name: "status-code"}})

	state := check.RunOnce(context.Background())
	if state.Healthy {
		t.Fatalf("expected unhealthy state, got: %+v", state)
	}
	if state.ConsecutiveFailures != 1 || state.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("unexpected failure state: %+v", state)
	}
}

func TestHTTPHealthCheckFailureThreshold(t *testing.T) {
	targetServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer targetServer.Close()

	check := newTestCheck(t, targetServer.URL, 2, 1, true, []config.MiddlewareConfig{{Name: "status-code"}})

	first := check.RunOnce(context.Background())
	if !first.Healthy {
		t.Fatalf("expected first failure to stay healthy before threshold, got: %+v", first)
	}

	second := check.RunOnce(context.Background())
	if second.Healthy {
		t.Fatalf("expected second failure to become unhealthy, got: %+v", second)
	}
}

func TestHTTPHealthCheckSuccessThreshold(t *testing.T) {
	targetServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer targetServer.Close()

	check := newTestCheck(t, targetServer.URL, 1, 2, false, []config.MiddlewareConfig{{Name: "status-code"}})

	first := check.RunOnce(context.Background())
	if first.Healthy {
		t.Fatalf("expected first success to stay unhealthy before threshold, got: %+v", first)
	}

	second := check.RunOnce(context.Background())
	if !second.Healthy {
		t.Fatalf("expected second success to become healthy, got: %+v", second)
	}
}

func newTestCheck(t *testing.T, url string, failureThreshold int, successThreshold int, initialHealthy bool, middlewareCfg []config.MiddlewareConfig) *HTTPHealthCheck {
	t.Helper()

	required := true
	cfg := config.TargetConfig{
		Name:             "example",
		Type:             "http",
		URL:              url,
		Method:           "GET",
		Interval:         "1m",
		Timeout:          "1s",
		Required:         &required,
		FailureThreshold: failureThreshold,
		SuccessThreshold: successThreshold,
		InitialHealthy:   initialHealthy,
		ExpectedStatus:   []int{200},
		Headers:          map[string]string{"User-Agent": "external-readiness-checker"},
		Middleware:       middlewareCfg,
	}

	wrapper := config.Config{
		Server:  config.ServerConfig{Listen: ":9090", Mode: "test"},
		Logging: config.LoggingConfig{Format: "json", Level: "info"},
		Targets: []config.TargetConfig{cfg},
	}
	wrapper.ApplyDefaults()
	if err := config.Validate(&wrapper); err != nil {
		t.Fatalf("config validation failed: %v", err)
	}
	cfg = wrapper.Targets[0]

	registry := middleware.NewRegistry()
	chain, err := registry.BuildChain(middlewareCfg)
	if err != nil {
		t.Fatalf("BuildChain returned error: %v", err)
	}

	return NewHTTPHealthCheck(cfg, chain, logging.NewWithWriter(config.LoggingConfig{Level: "info"}, io.Discard), config.LoggingConfig{})
}
