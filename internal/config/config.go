package config

import (
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

const (
	DefaultListen           = ":9090"
	DefaultGinMode          = "release"
	DefaultLogFormat        = "json"
	DefaultLogLevel         = "info"
	DefaultHTTPMethod       = "GET"
	DefaultTargetInterval   = "30s"
	DefaultTargetTimeout    = "3s"
	DefaultFailureThreshold = 1
	DefaultSuccessThreshold = 1
)

type Config struct {
	Server  ServerConfig   `yaml:"server"`
	Logging LoggingConfig  `yaml:"logging"`
	Targets []TargetConfig `yaml:"targets"`
}

type ServerConfig struct {
	Listen string `yaml:"listen"`
	Mode   string `yaml:"mode"`
}

type LoggingConfig struct {
	Format                string `yaml:"format"`
	Level                 string `yaml:"level"`
	LogTargetSuccess      bool   `yaml:"logTargetSuccess"`
	LogTargetFailure      bool   `yaml:"logTargetFailure"`
	LogTargetStateChanges bool   `yaml:"logTargetStateChanges"`
	LogReadinessRequests  bool   `yaml:"logReadinessRequests"`
}

type TargetConfig struct {
	Name             string             `yaml:"name"`
	Type             string             `yaml:"type"`
	URL              string             `yaml:"url"`
	Method           string             `yaml:"method"`
	Interval         string             `yaml:"interval"`
	Timeout          string             `yaml:"timeout"`
	Required         *bool              `yaml:"required"`
	FailureThreshold int                `yaml:"failureThreshold"`
	SuccessThreshold int                `yaml:"successThreshold"`
	InitialHealthy   bool               `yaml:"initialHealthy"`
	ExpectedStatus   []int              `yaml:"expectedStatus"`
	Headers          map[string]string  `yaml:"headers"`
	Middleware       []MiddlewareConfig `yaml:"middleware"`
	IntervalDuration time.Duration      `yaml:"-"`
	TimeoutDuration  time.Duration      `yaml:"-"`
}

type MiddlewareConfig struct {
	Name   string         `yaml:"name"`
	Config map[string]any `yaml:"config"`
}

func Load(path string) (*Config, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	expanded, err := ExpandEnv(string(raw))
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := yaml.Unmarshal([]byte(expanded), &cfg); err != nil {
		return nil, err
	}

	cfg.ApplyDefaults()
	if err := Validate(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

func (c *Config) ApplyDefaults() {
	if c.Server.Listen == "" {
		c.Server.Listen = DefaultListen
	}
	if c.Server.Mode == "" {
		c.Server.Mode = DefaultGinMode
	}
	if c.Logging.Format == "" {
		c.Logging.Format = DefaultLogFormat
	}
	if c.Logging.Level == "" {
		c.Logging.Level = DefaultLogLevel
	}

	for i := range c.Targets {
		target := &c.Targets[i]
		if target.Method == "" {
			target.Method = DefaultHTTPMethod
		}
		if target.Interval == "" {
			target.Interval = DefaultTargetInterval
		}
		if target.Timeout == "" {
			target.Timeout = DefaultTargetTimeout
		}
		if target.Required == nil {
			required := true
			target.Required = &required
		}
		if target.FailureThreshold == 0 {
			target.FailureThreshold = DefaultFailureThreshold
		}
		if target.SuccessThreshold == 0 {
			target.SuccessThreshold = DefaultSuccessThreshold
		}
		if target.Headers == nil {
			target.Headers = map[string]string{}
		}
	}
}

func (t TargetConfig) IsRequired() bool {
	return t.Required == nil || *t.Required
}
