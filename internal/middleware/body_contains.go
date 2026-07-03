package middleware

import (
	"bytes"
	"context"
	"fmt"

	"github.com/keszi000/external-readiness-checker/internal/config"
)

type bodyContains struct {
	value string
}

func NewBodyContains(cfg config.MiddlewareConfig) (Middleware, error) {
	value, err := stringConfig(cfg.Config, "value")
	if err != nil {
		return nil, err
	}
	return bodyContains{value: value}, nil
}

func (m bodyContains) Name() string {
	return "body-contains"
}

func (m bodyContains) Check(_ context.Context, _ config.TargetConfig, result *HTTPCheckResult) error {
	if !bytes.Contains(result.Body, []byte(m.value)) {
		return fmt.Errorf("response body does not contain required value %q", m.value)
	}
	return nil
}
