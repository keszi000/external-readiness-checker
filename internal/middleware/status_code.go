package middleware

import (
	"context"
	"fmt"

	"github.com/keszi000/external-readiness-checker/internal/config"
)

type statusCode struct{}

func NewStatusCode(_ config.MiddlewareConfig) (Middleware, error) {
	return statusCode{}, nil
}

func (statusCode) Name() string {
	return "status-code"
}

func (statusCode) Check(_ context.Context, target config.TargetConfig, result *HTTPCheckResult) error {
	for _, expected := range target.ExpectedStatus {
		if result.StatusCode == expected {
			return nil
		}
	}
	return fmt.Errorf("http status code %d is not in expected statuses %v", result.StatusCode, target.ExpectedStatus)
}
