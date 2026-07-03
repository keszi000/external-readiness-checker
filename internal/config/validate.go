package config

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

func Validate(c *Config) error {
	if strings.TrimSpace(c.Server.Listen) == "" {
		return fmt.Errorf("server.listen is required")
	}
	if c.Server.Mode != "debug" && c.Server.Mode != "release" && c.Server.Mode != "test" {
		return fmt.Errorf("server.mode must be debug, release, or test")
	}
	if c.Logging.Format != "" && c.Logging.Format != "json" {
		return fmt.Errorf("logging.format must be json")
	}
	if c.Logging.Level != "" && !validLogLevel(c.Logging.Level) {
		return fmt.Errorf("logging.level must be debug, info, warn, or error")
	}
	if len(c.Targets) == 0 {
		return fmt.Errorf("at least one target is required")
	}

	names := map[string]struct{}{}
	for i := range c.Targets {
		target := &c.Targets[i]
		if strings.TrimSpace(target.Name) == "" {
			return fmt.Errorf("targets[%d].name is required", i)
		}
		if _, exists := names[target.Name]; exists {
			return fmt.Errorf("duplicate target name %q", target.Name)
		}
		names[target.Name] = struct{}{}

		if target.Type != "http" {
			return fmt.Errorf("target %q type must be http", target.Name)
		}
		if err := validateHTTPURL(target.URL); err != nil {
			return fmt.Errorf("target %q url is invalid: %w", target.Name, err)
		}
		target.Method = strings.ToUpper(target.Method)
		if !validHTTPMethod(target.Method) {
			return fmt.Errorf("target %q method is invalid", target.Name)
		}

		interval, err := time.ParseDuration(target.Interval)
		if err != nil || interval <= 0 {
			return fmt.Errorf("target %q interval must be a positive duration", target.Name)
		}
		target.IntervalDuration = interval

		timeout, err := time.ParseDuration(target.Timeout)
		if err != nil || timeout <= 0 {
			return fmt.Errorf("target %q timeout must be a positive duration", target.Name)
		}
		target.TimeoutDuration = timeout

		if target.FailureThreshold <= 0 {
			return fmt.Errorf("target %q failureThreshold must be greater than 0", target.Name)
		}
		if target.SuccessThreshold <= 0 {
			return fmt.Errorf("target %q successThreshold must be greater than 0", target.Name)
		}
		for _, status := range target.ExpectedStatus {
			if status < 100 || status > 599 {
				return fmt.Errorf("target %q expectedStatus contains invalid status %d", target.Name, status)
			}
		}
		for _, mw := range target.Middleware {
			if strings.TrimSpace(mw.Name) == "" {
				return fmt.Errorf("target %q middleware name is required", target.Name)
			}
			if mw.Name == "status-code" && len(target.ExpectedStatus) == 0 {
				return fmt.Errorf("target %q expectedStatus is required when status-code middleware is used", target.Name)
			}
		}
	}

	return nil
}

func validLogLevel(level string) bool {
	switch level {
	case "debug", "info", "warn", "error":
		return true
	default:
		return false
	}
}

func validateHTTPURL(value string) error {
	parsed, err := url.Parse(value)
	if err != nil {
		return err
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return fmt.Errorf("scheme must be http or https")
	}
	if parsed.Host == "" {
		return fmt.Errorf("host is required")
	}
	return nil
}

func validHTTPMethod(method string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodOptions:
		return true
	default:
		return false
	}
}
