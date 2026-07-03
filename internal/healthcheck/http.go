package healthcheck

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/keszi000/external-readiness-checker/internal/config"
	"github.com/keszi000/external-readiness-checker/internal/logging"
	"github.com/keszi000/external-readiness-checker/internal/middleware"
	"github.com/keszi000/external-readiness-checker/internal/sanitize"
)

const maxResponseBodyBytes = 4 * 1024 * 1024

type HTTPHealthCheck struct {
	cfg        config.TargetConfig
	middleware []middleware.Middleware
	client     *http.Client
	logger     *logging.Logger
	logging    config.LoggingConfig

	mu    sync.RWMutex
	state CheckState
}

func NewHTTPHealthCheck(cfg config.TargetConfig, chain []middleware.Middleware, logger *logging.Logger, loggingCfg config.LoggingConfig) *HTTPHealthCheck {
	if cfg.TimeoutDuration <= 0 {
		cfg.TimeoutDuration = 3 * time.Second
	}
	if cfg.IntervalDuration <= 0 {
		cfg.IntervalDuration = 30 * time.Second
	}
	if cfg.FailureThreshold <= 0 {
		cfg.FailureThreshold = 1
	}
	if cfg.SuccessThreshold <= 0 {
		cfg.SuccessThreshold = 1
	}

	return &HTTPHealthCheck{
		cfg:        cfg,
		middleware: chain,
		client:     &http.Client{Timeout: cfg.TimeoutDuration},
		logger:     logger,
		logging:    loggingCfg,
		state: CheckState{
			Name:          cfg.Name,
			Required:      cfg.IsRequired(),
			Healthy:       cfg.InitialHealthy,
			Reason:        "initial state",
			Method:        cfg.Method,
			URL:           sanitize.URL(cfg.URL),
			LastCheckedAt: time.Time{},
		},
	}
}

func (h *HTTPHealthCheck) Name() string {
	return h.cfg.Name
}

func (h *HTTPHealthCheck) Start(ctx context.Context) {
	h.RunOnce(ctx)

	ticker := time.NewTicker(h.cfg.IntervalDuration)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			h.RunOnce(ctx)
		}
	}
}

func (h *HTTPHealthCheck) RunOnce(ctx context.Context) CheckState {
	result, reason, ok := h.execute(ctx)
	return h.updateState(ok, reason, result)
}

func (h *HTTPHealthCheck) State() CheckState {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.state
}

func (h *HTTPHealthCheck) execute(ctx context.Context) (*middleware.HTTPCheckResult, string, bool) {
	started := time.Now()
	checkCtx, cancel := context.WithTimeout(ctx, h.cfg.TimeoutDuration)
	defer cancel()

	result := &middleware.HTTPCheckResult{
		TargetName: h.cfg.Name,
		Method:     h.cfg.Method,
		URL:        h.cfg.URL,
		Headers:    http.Header{},
	}

	req, err := http.NewRequestWithContext(checkCtx, h.cfg.Method, h.cfg.URL, nil)
	if err != nil {
		result.LatencyMs = latencyMs(started)
		return result, err.Error(), false
	}
	for key, value := range h.cfg.Headers {
		req.Header.Set(key, value)
	}

	resp, err := h.client.Do(req)
	result.LatencyMs = latencyMs(started)
	if err != nil {
		return result, err.Error(), false
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	result.StatusCode = resp.StatusCode
	result.Headers = resp.Header.Clone()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBodyBytes+1))
	if err != nil {
		return result, err.Error(), false
	}
	if len(body) > maxResponseBodyBytes {
		return result, fmt.Sprintf("response body exceeds %d bytes", maxResponseBodyBytes), false
	}
	result.Body = body

	for _, mw := range h.middleware {
		if err := mw.Check(checkCtx, h.cfg, result); err != nil {
			return result, err.Error(), false
		}
	}

	return result, "all checks passed", true
}

func (h *HTTPHealthCheck) updateState(success bool, reason string, result *middleware.HTTPCheckResult) CheckState {
	h.mu.Lock()

	previousHealthy := h.state.Healthy
	if success {
		h.state.ConsecutiveSuccesses++
		h.state.ConsecutiveFailures = 0
		if h.state.Healthy || h.state.ConsecutiveSuccesses >= h.cfg.SuccessThreshold {
			h.state.Healthy = true
			h.state.Reason = "all checks passed"
		} else {
			h.state.Reason = fmt.Sprintf("success threshold not reached: %d/%d successful checks", h.state.ConsecutiveSuccesses, h.cfg.SuccessThreshold)
		}
	} else {
		h.state.ConsecutiveFailures++
		h.state.ConsecutiveSuccesses = 0
		if !h.state.Healthy || h.state.ConsecutiveFailures >= h.cfg.FailureThreshold {
			h.state.Healthy = false
			h.state.Reason = reason
		} else {
			h.state.Reason = fmt.Sprintf("failure threshold not reached: %s", reason)
		}
	}

	h.state.Method = result.Method
	h.state.URL = sanitize.URL(result.URL)
	h.state.StatusCode = result.StatusCode
	h.state.LatencyMs = result.LatencyMs
	h.state.LastCheckedAt = time.Now().UTC()

	state := h.state
	changed := previousHealthy != state.Healthy
	h.mu.Unlock()

	h.logResult(success, changed, previousHealthy, state, result, reason)
	return state
}

func (h *HTTPHealthCheck) logResult(success bool, changed bool, previousHealthy bool, state CheckState, result *middleware.HTTPCheckResult, reason string) {
	if success && h.logging.LogTargetSuccess {
		h.logger.Info("target_check_succeeded", logging.Fields{
			"target":               state.Name,
			"healthy":              state.Healthy,
			"reason":               state.Reason,
			"method":               state.Method,
			"url":                  state.URL,
			"statusCode":           state.StatusCode,
			"latencyMs":            state.LatencyMs,
			"consecutiveSuccesses": state.ConsecutiveSuccesses,
			"consecutiveFailures":  state.ConsecutiveFailures,
		})
	}
	if !success && h.logging.LogTargetFailure {
		fields := logging.Fields{
			"target":               state.Name,
			"healthy":              state.Healthy,
			"reason":               reason,
			"method":               state.Method,
			"url":                  state.URL,
			"statusCode":           state.StatusCode,
			"latencyMs":            state.LatencyMs,
			"consecutiveFailures":  state.ConsecutiveFailures,
			"consecutiveSuccesses": state.ConsecutiveSuccesses,
		}
		if message := errorMessage(result.Body); message != "" {
			fields["errorMessage"] = message
		}
		h.logger.Warn("target_check_failed", fields)
	}
	if changed && h.logging.LogTargetStateChanges {
		fields := logging.Fields{
			"target":          state.Name,
			"previousHealthy": previousHealthy,
			"healthy":         state.Healthy,
			"reason":          state.Reason,
		}
		if state.Healthy {
			fields["consecutiveSuccesses"] = state.ConsecutiveSuccesses
			h.logger.Info("target_state_changed", fields)
		} else {
			fields["consecutiveFailures"] = state.ConsecutiveFailures
			h.logger.Warn("target_state_changed", fields)
		}
	}
}

func latencyMs(started time.Time) int64 {
	return time.Since(started).Milliseconds()
}

func errorMessage(body []byte) string {
	if len(bytes.TrimSpace(body)) == 0 {
		return ""
	}
	var decoded map[string]any
	if err := json.Unmarshal(body, &decoded); err != nil {
		return ""
	}
	value, ok := decoded["error_message"].(string)
	if !ok {
		return ""
	}
	return value
}
