package healthcheck

import "time"

type CheckState struct {
	Name                 string    `json:"name"`
	Required             bool      `json:"required"`
	Healthy              bool      `json:"healthy"`
	Reason               string    `json:"reason"`
	ConsecutiveSuccesses int       `json:"consecutiveSuccesses"`
	ConsecutiveFailures  int       `json:"consecutiveFailures"`
	Method               string    `json:"method,omitempty"`
	URL                  string    `json:"url,omitempty"`
	StatusCode           int       `json:"statusCode,omitempty"`
	LatencyMs            int64     `json:"latencyMs"`
	LastCheckedAt        time.Time `json:"lastCheckedAt"`
}
