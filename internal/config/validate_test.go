package config

import "testing"

func TestValidateAppliesValidConfig(t *testing.T) {
	cfg := validConfig()
	cfg.ApplyDefaults()

	if err := Validate(&cfg); err != nil {
		t.Fatalf("Validate returned error: %v", err)
	}
	if cfg.Targets[0].IntervalDuration == 0 {
		t.Fatal("expected interval duration to be parsed")
	}
}

func TestValidateRejectsDuplicateTargetNames(t *testing.T) {
	cfg := validConfig()
	cfg.Targets = append(cfg.Targets, cfg.Targets[0])
	cfg.ApplyDefaults()

	if err := Validate(&cfg); err == nil {
		t.Fatal("expected duplicate target validation error")
	}
}

func TestValidateRejectsInvalidTargetURL(t *testing.T) {
	cfg := validConfig()
	cfg.Targets[0].URL = "ftp://example.com/health"
	cfg.ApplyDefaults()

	if err := Validate(&cfg); err == nil {
		t.Fatal("expected invalid URL validation error")
	}
}

func TestLoadExampleConfig(t *testing.T) {
	t.Setenv("GOOGLE_API_KEY", "secret")

	cfg, err := Load("../../examples/config.yaml")
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if len(cfg.Targets) != 2 {
		t.Fatalf("expected two example targets, got %d", len(cfg.Targets))
	}
	if cfg.Targets[0].URL == "" || cfg.Targets[0].IntervalDuration == 0 {
		t.Fatalf("expected expanded and validated target, got: %+v", cfg.Targets[0])
	}
}

func validConfig() Config {
	return Config{
		Server: ServerConfig{Listen: ":9090", Mode: "test"},
		Logging: LoggingConfig{
			Format: "json",
			Level:  "info",
		},
		Targets: []TargetConfig{
			{
				Name:           "example",
				Type:           "http",
				URL:            "https://example.com/health",
				ExpectedStatus: []int{200},
				Middleware: []MiddlewareConfig{
					{Name: "status-code"},
				},
			},
		},
	}
}
