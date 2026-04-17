package config

import (
	"os"
	"testing"
	"time"
)

func TestDefaultConfig_HarmoniaDefaults(t *testing.T) {
	cfg := DefaultConfig()

	if cfg.Harmonia.Enabled {
		t.Error("expected Harmonia disabled by default")
	}
	if cfg.Harmonia.BaseURL != "" {
		t.Error("expected empty BaseURL by default")
	}
	if cfg.Harmonia.IntegrationToken != "" {
		t.Error("expected empty IntegrationToken by default")
	}
	if cfg.Harmonia.PollInterval != 30*time.Second {
		t.Errorf("expected PollInterval=30s, got %v", cfg.Harmonia.PollInterval)
	}
	if cfg.Harmonia.HTTPTimeout != 30*time.Second {
		t.Errorf("expected HTTPTimeout=30s, got %v", cfg.Harmonia.HTTPTimeout)
	}
	if cfg.Harmonia.ConnectTimeout != 5*time.Second {
		t.Errorf("expected ConnectTimeout=5s, got %v", cfg.Harmonia.ConnectTimeout)
	}
	if cfg.Harmonia.RetryCount != 3 {
		t.Errorf("expected RetryCount=3, got %d", cfg.Harmonia.RetryCount)
	}
	if cfg.Harmonia.HealthCheckInterval != 60*time.Second {
		t.Errorf("expected HealthCheckInterval=60s, got %v", cfg.Harmonia.HealthCheckInterval)
	}
}

func TestHarmoniaConfig_IsConfigured(t *testing.T) {
	tests := []struct {
		name     string
		cfg      HarmoniaConfig
		expected bool
	}{
		{
			name:     "empty config",
			cfg:      HarmoniaConfig{},
			expected: false,
		},
		{
			name: "only base URL",
			cfg: HarmoniaConfig{
				BaseURL: "http://localhost:9090",
			},
			expected: false,
		},
		{
			name: "only token",
			cfg: HarmoniaConfig{
				IntegrationToken: "secret-token",
			},
			expected: false,
		},
		{
			name: "both set",
			cfg: HarmoniaConfig{
				BaseURL:          "http://localhost:9090",
				IntegrationToken: "secret-token",
			},
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.cfg.IsConfigured(); got != tt.expected {
				t.Errorf("IsConfigured() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestApplyEnvVars_Harmonia(t *testing.T) {
	tests := []struct {
		name    string
		envVars map[string]string
		check   func(t *testing.T, cfg *Config)
	}{
		{
			name: "enabled flag",
			envVars: map[string]string{
				"HARMONIA_ENABLED": "true",
			},
			check: func(t *testing.T, cfg *Config) {
				if !cfg.Harmonia.Enabled {
					t.Error("expected Harmonia enabled")
				}
			},
		},
		{
			name: "enabled flag with 1",
			envVars: map[string]string{
				"HARMONIA_ENABLED": "1",
			},
			check: func(t *testing.T, cfg *Config) {
				if !cfg.Harmonia.Enabled {
					t.Error("expected Harmonia enabled")
				}
			},
		},
		{
			name: "base URL and token",
			envVars: map[string]string{
				"HARMONIA_BASE_URL":          "http://harmonia:9090",
				"HARMONIA_INTEGRATION_TOKEN": "my-secret-token",
			},
			check: func(t *testing.T, cfg *Config) {
				if cfg.Harmonia.BaseURL != "http://harmonia:9090" {
					t.Errorf("expected BaseURL=http://harmonia:9090, got %s", cfg.Harmonia.BaseURL)
				}
				if cfg.Harmonia.IntegrationToken != "my-secret-token" {
					t.Errorf("expected IntegrationToken=my-secret-token, got %s", cfg.Harmonia.IntegrationToken)
				}
			},
		},
		{
			name: "durations",
			envVars: map[string]string{
				"HARMONIA_POLL_INTERVAL":         "45s",
				"HARMONIA_HTTP_TIMEOUT":          "60s",
				"HARMONIA_CONNECT_TIMEOUT":       "10s",
				"HARMONIA_HEALTH_CHECK_INTERVAL": "120s",
			},
			check: func(t *testing.T, cfg *Config) {
				if cfg.Harmonia.PollInterval != 45*time.Second {
					t.Errorf("expected PollInterval=45s, got %v", cfg.Harmonia.PollInterval)
				}
				if cfg.Harmonia.HTTPTimeout != 60*time.Second {
					t.Errorf("expected HTTPTimeout=60s, got %v", cfg.Harmonia.HTTPTimeout)
				}
				if cfg.Harmonia.ConnectTimeout != 10*time.Second {
					t.Errorf("expected ConnectTimeout=10s, got %v", cfg.Harmonia.ConnectTimeout)
				}
				if cfg.Harmonia.HealthCheckInterval != 120*time.Second {
					t.Errorf("expected HealthCheckInterval=120s, got %v", cfg.Harmonia.HealthCheckInterval)
				}
			},
		},
		{
			name: "retry count",
			envVars: map[string]string{
				"HARMONIA_RETRY_COUNT": "5",
			},
			check: func(t *testing.T, cfg *Config) {
				if cfg.Harmonia.RetryCount != 5 {
					t.Errorf("expected RetryCount=5, got %d", cfg.Harmonia.RetryCount)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for k, v := range tt.envVars {
				os.Setenv(k, v)
			}
			defer func() {
				for k := range tt.envVars {
					os.Unsetenv(k)
				}
			}()

			cfg := DefaultConfig()
			applyEnvVars(cfg)
			tt.check(t, cfg)
		})
	}
}

func TestLoad_HarmoniaConfig(t *testing.T) {
	os.Setenv("HARMONIA_ENABLED", "true")
	os.Setenv("HARMONIA_BASE_URL", "http://localhost:9090")
	os.Setenv("HARMONIA_INTEGRATION_TOKEN", "test-token")
	defer func() {
		os.Unsetenv("HARMONIA_ENABLED")
		os.Unsetenv("HARMONIA_BASE_URL")
		os.Unsetenv("HARMONIA_INTEGRATION_TOKEN")
	}()

	cfg, err := Load("")
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	if !cfg.Harmonia.Enabled {
		t.Error("expected Harmonia enabled")
	}
	if cfg.Harmonia.BaseURL != "http://localhost:9090" {
		t.Errorf("expected BaseURL=http://localhost:9090, got %s", cfg.Harmonia.BaseURL)
	}
	if !cfg.Harmonia.IsConfigured() {
		t.Error("expected Harmonia to be configured")
	}
}
