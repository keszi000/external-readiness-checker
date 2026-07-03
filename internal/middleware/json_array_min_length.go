package middleware

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/keszi000/external-readiness-checker/internal/config"
)

type jsonArrayMinLength struct {
	path string
	min  int
}

func NewJSONArrayMinLength(cfg config.MiddlewareConfig) (Middleware, error) {
	path, err := stringConfig(cfg.Config, "path")
	if err != nil {
		return nil, err
	}
	minLength, err := intConfig(cfg.Config, "min")
	if err != nil {
		return nil, err
	}
	if minLength < 0 {
		return nil, fmt.Errorf("config.min must be greater than or equal to 0")
	}
	return jsonArrayMinLength{path: path, min: minLength}, nil
}

func (m jsonArrayMinLength) Name() string {
	return "json-array-min-length"
}

func (m jsonArrayMinLength) Check(_ context.Context, _ config.TargetConfig, result *HTTPCheckResult) error {
	var body any
	if err := json.Unmarshal(result.Body, &body); err != nil {
		return fmt.Errorf("response body is not valid JSON")
	}

	value, ok := valueAtPath(body, m.path)
	if !ok {
		return fmt.Errorf("json field %s not found", m.path)
	}

	array, ok := value.([]any)
	if !ok {
		return fmt.Errorf("json field %s is not an array", m.path)
	}
	if len(array) < m.min {
		return fmt.Errorf("json array %s expected minimum length %d, got %d", m.path, m.min, len(array))
	}
	return nil
}

func intConfig(values map[string]any, key string) (int, error) {
	value, ok := values[key]
	if !ok {
		return 0, fmt.Errorf("config.%s is required", key)
	}
	switch typed := value.(type) {
	case int:
		return typed, nil
	case int64:
		return int(typed), nil
	case float64:
		if typed != float64(int(typed)) {
			return 0, fmt.Errorf("config.%s must be an integer", key)
		}
		return int(typed), nil
	default:
		return 0, fmt.Errorf("config.%s must be an integer", key)
	}
}
