package middleware

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/keszi000/external-readiness-checker/internal/config"
)

type jsonField struct {
	path   string
	equals any
}

func NewJSONField(cfg config.MiddlewareConfig) (Middleware, error) {
	path, err := stringConfig(cfg.Config, "path")
	if err != nil {
		return nil, err
	}
	equals, ok := cfg.Config["equals"]
	if !ok {
		return nil, fmt.Errorf("json-field config.equals is required")
	}
	return jsonField{path: path, equals: equals}, nil
}

func (m jsonField) Name() string {
	return "json-field"
}

func (m jsonField) Check(_ context.Context, _ config.TargetConfig, result *HTTPCheckResult) error {
	var body any
	if err := json.Unmarshal(result.Body, &body); err != nil {
		return fmt.Errorf("response body is not valid JSON")
	}

	actual, ok := valueAtPath(body, m.path)
	if !ok {
		return fmt.Errorf("json field %s not found", m.path)
	}

	expectedText := scalarText(m.equals)
	actualText := scalarText(actual)
	if actualText != expectedText {
		return fmt.Errorf("json field %s expected %s, got %s", m.path, expectedText, actualText)
	}
	return nil
}

func valueAtPath(value any, path string) (any, bool) {
	current := value
	for _, part := range strings.Split(path, ".") {
		switch typed := current.(type) {
		case map[string]any:
			next, ok := typed[part]
			if !ok {
				return nil, false
			}
			current = next
		case []any:
			index, err := strconv.Atoi(part)
			if err != nil || index < 0 || index >= len(typed) {
				return nil, false
			}
			current = typed[index]
		default:
			return nil, false
		}
	}
	return current, true
}

func scalarText(value any) string {
	switch typed := value.(type) {
	case string:
		return typed
	case float64:
		if typed == float64(int64(typed)) {
			return strconv.FormatInt(int64(typed), 10)
		}
		return strconv.FormatFloat(typed, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(typed)
	default:
		return fmt.Sprint(typed)
	}
}

func stringConfig(values map[string]any, key string) (string, error) {
	value, ok := values[key]
	if !ok {
		return "", fmt.Errorf("config.%s is required", key)
	}
	text, ok := value.(string)
	if !ok || text == "" {
		return "", fmt.Errorf("config.%s must be a non-empty string", key)
	}
	return text, nil
}
