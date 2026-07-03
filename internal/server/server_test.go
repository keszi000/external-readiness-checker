package server

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/keszi000/external-readiness-checker/internal/config"
	"github.com/keszi000/external-readiness-checker/internal/healthcheck"
	"github.com/keszi000/external-readiness-checker/internal/logging"
)

func TestReadyzReturns200WhenAllRequiredTargetsAreHealthy(t *testing.T) {
	router := testRouter([]healthcheck.HealthCheck{
		fakeCheck{state: healthcheck.CheckState{Name: "required", Required: true, Healthy: true, Reason: "all checks passed"}},
	})

	response := performReadyRequest(router)
	if response.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", response.Code, response.Body.String())
	}
	assertReady(t, response.Body.Bytes(), true)
}

func TestReadyzReturns503WhenRequiredTargetIsUnhealthy(t *testing.T) {
	router := testRouter([]healthcheck.HealthCheck{
		fakeCheck{state: healthcheck.CheckState{Name: "required", Required: true, Healthy: false, Reason: "failed"}},
	})

	response := performReadyRequest(router)
	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503, got %d: %s", response.Code, response.Body.String())
	}
	assertReady(t, response.Body.Bytes(), false)
}

func TestReadyzIgnoresOptionalTargetFailure(t *testing.T) {
	router := testRouter([]healthcheck.HealthCheck{
		fakeCheck{state: healthcheck.CheckState{Name: "optional", Required: false, Healthy: false, Reason: "failed"}},
	})

	response := performReadyRequest(router)
	if response.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", response.Code, response.Body.String())
	}
	assertReady(t, response.Body.Bytes(), true)
}

func TestLivezReturnsJSON(t *testing.T) {
	router := testRouter(nil)

	request := httptest.NewRequest(http.MethodGet, "/livez", nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", response.Code)
	}
	var body map[string]bool
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("response is not JSON: %v", err)
	}
	if !body["alive"] {
		t.Fatalf("expected alive true, got: %v", body)
	}
}

type fakeCheck struct {
	state healthcheck.CheckState
}

func (f fakeCheck) Name() string {
	return f.state.Name
}

func (f fakeCheck) Start(context.Context) {}

func (f fakeCheck) State() healthcheck.CheckState {
	return f.state
}

func testRouter(checks []healthcheck.HealthCheck) *gin.Engine {
	cfg := config.ServerConfig{Listen: ":9090", Mode: gin.TestMode}
	logger := logging.NewWithWriter(config.LoggingConfig{Level: "info"}, io.Discard)
	return New(cfg, config.LoggingConfig{}, checks, logger).Router()
}

func performReadyRequest(router *gin.Engine) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	return response
}

func assertReady(t *testing.T, body []byte, expected bool) {
	t.Helper()

	var response ReadinessResponse
	if err := json.Unmarshal(body, &response); err != nil {
		t.Fatalf("response is not JSON: %v", err)
	}
	if response.Ready != expected {
		t.Fatalf("expected ready=%v, got %+v", expected, response)
	}
	if response.Reason == "" {
		t.Fatal("expected explicit reason")
	}
}
