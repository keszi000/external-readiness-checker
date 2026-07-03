package middleware

import (
	"context"
	"net/http"

	"github.com/keszi000/external-readiness-checker/internal/config"
)

type HTTPCheckResult struct {
	TargetName string
	Method     string
	URL        string
	StatusCode int
	Headers    http.Header
	Body       []byte
	LatencyMs  int64
}

type Middleware interface {
	Name() string
	Check(ctx context.Context, target config.TargetConfig, result *HTTPCheckResult) error
}

type Factory func(cfg config.MiddlewareConfig) (Middleware, error)
