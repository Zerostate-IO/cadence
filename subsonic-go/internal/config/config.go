// Package config provides typed configuration for all Subsonic Go services.
//
// Configuration is loaded from environment variables and optional YAML files.
// All services share common configuration (database, logging) while each
// service has its own section for service-specific settings.
//
// Configuration structure:
//
//	database:
//	  host: localhost
//	  port: 5432
//	  name: subsonic
//	  user: subsonic
//	  password: ${DB_PASSWORD}
//
//	storage:
//	  provider: local  # local, nas, or s3
//	  media_paths:
//	    - /music
//	    - /videos
//	  cache_path: /var/cache/subsonic
//	  # For S3-compatible storage:
//	  # s3:
//	  #   endpoint: https://s3.amazonaws.com
//	  #   bucket: my-media-bucket
//	  #   region: us-east-1
//	  #   access_key_id: ${AWS_ACCESS_KEY_ID}
//	  #   secret_access_key: ${AWS_SECRET_ACCESS_KEY}
//
//	core_app:
//	  listen_addr: :8080
//	  media_service_url: http://media-service:8081
//
//	media_service:
//	  listen_addr: :8081
//	  transcode_dir: /var/cache/subsonic/transcode
//
//	worker:
//	  listen_addr: :8082  # Internal health endpoint only
//	  scan_interval: 5m
//	  concurrent_scans: 2
package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// StorageProviderType defines the type of storage backend.
type StorageProviderType string

const (
	StorageProviderLocal StorageProviderType = "local"
	StorageProviderNAS   StorageProviderType = "nas"
	StorageProviderS3    StorageProviderType = "s3"
)

// Config is the root configuration structure shared by all services.
type Config struct {
	Database     DatabaseConfig     `yaml:"database"`
	Storage      StorageConfig      `yaml:"storage"`
	CoreApp      CoreAppConfig      `yaml:"core_app"`
	MediaService MediaServiceConfig `yaml:"media_service"`
	Worker       WorkerConfig       `yaml:"worker"`
	Harmonia     HarmoniaConfig     `yaml:"harmonia"`
}

// DatabaseConfig holds PostgreSQL connection settings.
type DatabaseConfig struct {
	Host     string `yaml:"host" env:"DB_HOST"`
	Port     int    `yaml:"port" env:"DB_PORT"`
	Name     string `yaml:"name" env:"DB_NAME"`
	User     string `yaml:"user" env:"DB_USER"`
	Password string `yaml:"password" env:"DB_PASSWORD"`
}

// StorageConfig holds media storage configuration.
type StorageConfig struct {
	Provider   StorageProviderType `yaml:"provider"`
	MediaPaths []string            `yaml:"media_paths"`
	CachePath  string              `yaml:"cache_path"`
	S3         *S3Config           `yaml:"s3,omitempty"`
}

// S3Config holds S3-compatible object storage configuration.
type S3Config struct {
	Endpoint        string `yaml:"endpoint"`
	Bucket          string `yaml:"bucket"`
	Region          string `yaml:"region"`
	AccessKeyID     string `yaml:"access_key_id" env:"AWS_ACCESS_KEY_ID"`
	SecretAccessKey string `yaml:"secret_access_key" env:"AWS_SECRET_ACCESS_KEY"`
	UsePathStyle    bool   `yaml:"use_path_style"`
}

// CoreAppConfig holds core-app specific configuration.
type CoreAppConfig struct {
	ListenAddr       string `yaml:"listen_addr" env:"CORE_APP_LISTEN_ADDR"`
	MediaServiceURL  string `yaml:"media_service_url" env:"MEDIA_SERVICE_URL"`
	SessionSecret    string `yaml:"session_secret" env:"SESSION_SECRET"`
	FrontendDistPath string `yaml:"frontend_dist_path" env:"FRONTEND_DIST_PATH"`
}

// MediaServiceConfig holds media-service specific configuration.
type MediaServiceConfig struct {
	ListenAddr   string `yaml:"listen_addr" env:"MEDIA_SERVICE_LISTEN_ADDR"`
	TranscodeDir string `yaml:"transcode_dir"`
}

// WorkerConfig holds worker specific configuration.
type WorkerConfig struct {
	ListenAddr      string        `yaml:"listen_addr" env:"WORKER_LISTEN_ADDR"`
	ScanInterval    time.Duration `yaml:"scan_interval"`
	ConcurrentScans int           `yaml:"concurrent_scans"`
	FullScanOnStart bool          `yaml:"full_scan_on_start"`
}

// HarmoniaConfig holds configuration for the Harmonia integration client.
// When Enabled is false, all Harmonia-dependent features degrade gracefully
// without affecting normal library browse/playback flows.
type HarmoniaConfig struct {
	// Enabled controls whether Harmonia integration is active.
	// When false, request-related features return degraded errors
	// but normal Subsonic API paths work normally.
	Enabled bool `yaml:"enabled" env:"HARMONIA_ENABLED"`

	// BaseURL is the Harmonia service root URL (e.g., http://localhost:9090).
	BaseURL string `yaml:"base_url" env:"HARMONIA_BASE_URL"`

	// IntegrationToken is the pre-shared bearer token for /integration/v1/* endpoints.
	IntegrationToken string `yaml:"integration_token" env:"HARMONIA_INTEGRATION_TOKEN"`

	// PollInterval controls how frequently subsonic-go polls Harmonia for
	// request status updates. Must be >= 30s per contract.
	PollInterval time.Duration `yaml:"poll_interval" env:"HARMONIA_POLL_INTERVAL"`

	// HTTPTimeout is the per-request HTTP client timeout. Contract recommends 30s.
	HTTPTimeout time.Duration `yaml:"http_timeout" env:"HARMONIA_HTTP_TIMEOUT"`

	// ConnectTimeout is the TCP connection timeout. Contract recommends 5s.
	ConnectTimeout time.Duration `yaml:"connect_timeout" env:"HARMONIA_CONNECT_TIMEOUT"`

	// RetryCount is the number of retries for transient failures (5xx, network errors).
	RetryCount int `yaml:"retry_count" env:"HARMONIA_RETRY_COUNT"`

	// HealthCheckInterval controls how often the background health probe runs.
	// Contract recommends 60s.
	HealthCheckInterval time.Duration `yaml:"health_check_interval" env:"HARMONIA_HEALTH_CHECK_INTERVAL"`
}

// IsConfigured returns true if Harmonia has enough configuration to attempt connections.
func (h *HarmoniaConfig) IsConfigured() bool {
	return h.BaseURL != "" && h.IntegrationToken != ""
}

// Load loads configuration from the specified YAML file path and overlays
// environment variables on top. If no path is provided, only environment
// variables are used.
func Load(path string) (*Config, error) {
	cfg := DefaultConfig()

	// Load from YAML file if provided
	if path != "" {
		if _, err := os.Stat(path); err == nil {
			// For now, we use environment-only configuration
			// YAML loading can be added later with a library like gopkg.in/yaml.v3
		}
	}

	// Overlay environment variables
	applyEnvVars(cfg)

	return cfg, nil
}

// DefaultConfig returns a configuration with sensible defaults.
func DefaultConfig() *Config {
	return &Config{
		Database: DatabaseConfig{
			Host: "localhost",
			Port: 5432,
			Name: "subsonic",
			User: "subsonic",
		},
		Storage: StorageConfig{
			Provider:   StorageProviderLocal,
			MediaPaths: []string{"/music"},
			CachePath:  "/var/cache/subsonic",
		},
		CoreApp: CoreAppConfig{
			ListenAddr:      ":8080",
			MediaServiceURL: "http://localhost:8081",
		},
		MediaService: MediaServiceConfig{
			ListenAddr:   ":8081",
			TranscodeDir: "/var/cache/subsonic/transcode",
		},
		Worker: WorkerConfig{
			ListenAddr:      ":8082",
			ScanInterval:    5 * time.Minute,
			ConcurrentScans: 2,
			FullScanOnStart: true,
		},
		Harmonia: HarmoniaConfig{
			PollInterval:        30 * time.Second,
			HTTPTimeout:         30 * time.Second,
			ConnectTimeout:      5 * time.Second,
			RetryCount:          3,
			HealthCheckInterval: 60 * time.Second,
		},
	}
}

// applyEnvVars overlays environment variables onto the configuration.
func applyEnvVars(cfg *Config) {
	// Database
	if v := os.Getenv("DB_HOST"); v != "" {
		cfg.Database.Host = v
	}
	if v := os.Getenv("DB_PORT"); v != "" {
		if port, err := strconv.Atoi(v); err == nil {
			cfg.Database.Port = port
		}
	}
	if v := os.Getenv("DB_NAME"); v != "" {
		cfg.Database.Name = v
	}
	if v := os.Getenv("DB_USER"); v != "" {
		cfg.Database.User = v
	}
	if v := os.Getenv("DB_PASSWORD"); v != "" {
		cfg.Database.Password = v
	}

	// Storage
	if v := os.Getenv("STORAGE_PROVIDER"); v != "" {
		cfg.Storage.Provider = StorageProviderType(v)
	}
	if v := os.Getenv("MEDIA_PATHS"); v != "" {
		cfg.Storage.MediaPaths = strings.Split(v, ",")
	}
	if v := os.Getenv("CACHE_PATH"); v != "" {
		cfg.Storage.CachePath = v
	}

	// S3 configuration
	if cfg.Storage.S3 == nil {
		cfg.Storage.S3 = &S3Config{}
	}
	if v := os.Getenv("S3_ENDPOINT"); v != "" {
		cfg.Storage.S3.Endpoint = v
	}
	if v := os.Getenv("S3_BUCKET"); v != "" {
		cfg.Storage.S3.Bucket = v
	}
	if v := os.Getenv("S3_REGION"); v != "" {
		cfg.Storage.S3.Region = v
	}
	if v := os.Getenv("AWS_ACCESS_KEY_ID"); v != "" {
		cfg.Storage.S3.AccessKeyID = v
	}
	if v := os.Getenv("AWS_SECRET_ACCESS_KEY"); v != "" {
		cfg.Storage.S3.SecretAccessKey = v
	}

	// Core App
	if v := os.Getenv("CORE_APP_LISTEN_ADDR"); v != "" {
		cfg.CoreApp.ListenAddr = v
	}
	if v := os.Getenv("MEDIA_SERVICE_URL"); v != "" {
		cfg.CoreApp.MediaServiceURL = v
	}
	if v := os.Getenv("SESSION_SECRET"); v != "" {
		cfg.CoreApp.SessionSecret = v
	}
	if v := os.Getenv("FRONTEND_DIST_PATH"); v != "" {
		cfg.CoreApp.FrontendDistPath = v
	}

	// Media Service
	if v := os.Getenv("MEDIA_SERVICE_LISTEN_ADDR"); v != "" {
		cfg.MediaService.ListenAddr = v
	}
	if v := os.Getenv("TRANSCODE_DIR"); v != "" {
		cfg.MediaService.TranscodeDir = v
	}

	// Worker
	if v := os.Getenv("WORKER_LISTEN_ADDR"); v != "" {
		cfg.Worker.ListenAddr = v
	}
	if v := os.Getenv("SCAN_INTERVAL"); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			cfg.Worker.ScanInterval = d
		}
	}
	if v := os.Getenv("CONCURRENT_SCANS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			cfg.Worker.ConcurrentScans = n
		}
	}

	// Harmonia
	if v := os.Getenv("HARMONIA_ENABLED"); v != "" {
		cfg.Harmonia.Enabled = v == "true" || v == "1"
	}
	if v := os.Getenv("HARMONIA_BASE_URL"); v != "" {
		cfg.Harmonia.BaseURL = v
	}
	if v := os.Getenv("HARMONIA_INTEGRATION_TOKEN"); v != "" {
		cfg.Harmonia.IntegrationToken = v
	}
	if v := os.Getenv("HARMONIA_POLL_INTERVAL"); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			cfg.Harmonia.PollInterval = d
		}
	}
	if v := os.Getenv("HARMONIA_HTTP_TIMEOUT"); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			cfg.Harmonia.HTTPTimeout = d
		}
	}
	if v := os.Getenv("HARMONIA_CONNECT_TIMEOUT"); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			cfg.Harmonia.ConnectTimeout = d
		}
	}
	if v := os.Getenv("HARMONIA_RETRY_COUNT"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			cfg.Harmonia.RetryCount = n
		}
	}
	if v := os.Getenv("HARMONIA_HEALTH_CHECK_INTERVAL"); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			cfg.Harmonia.HealthCheckInterval = d
		}
	}
}

// Validate validates the configuration and returns an error if any
// required fields are missing or invalid.
func (c *Config) Validate() error {
	var errs []error

	// Database validation
	if c.Database.Host == "" {
		errs = append(errs, errors.New("database host is required"))
	}
	if c.Database.Name == "" {
		errs = append(errs, errors.New("database name is required"))
	}
	if c.Database.User == "" {
		errs = append(errs, errors.New("database user is required"))
	}

	// Storage validation
	if err := c.Storage.Validate(); err != nil {
		errs = append(errs, err)
	}

	if len(errs) > 0 {
		return fmt.Errorf("configuration validation failed: %w", joinErrors(errs))
	}
	return nil
}

// Validate validates the storage configuration.
func (s *StorageConfig) Validate() error {
	var errs []error

	// Validate provider type
	switch s.Provider {
	case StorageProviderLocal, StorageProviderNAS, StorageProviderS3:
		// Valid
	default:
		errs = append(errs, fmt.Errorf("invalid storage provider: %s (must be local, nas, or s3)", s.Provider))
	}

	// Local/NAS require at least one media path
	if s.Provider == StorageProviderLocal || s.Provider == StorageProviderNAS {
		if len(s.MediaPaths) == 0 {
			errs = append(errs, errors.New("at least one media path is required for local/nas storage"))
		}

		// Validate each media path exists and is accessible
		for _, path := range s.MediaPaths {
			if path == "" {
				errs = append(errs, errors.New("media path cannot be empty"))
				continue
			}
			// Check if path exists
			info, err := os.Stat(path)
			if err != nil {
				if os.IsNotExist(err) {
					errs = append(errs, fmt.Errorf("media path does not exist: %s", path))
				} else if os.IsPermission(err) {
					errs = append(errs, fmt.Errorf("media path is not accessible (permission denied): %s", path))
				} else {
					errs = append(errs, fmt.Errorf("cannot access media path %s: %w", path, err))
				}
				continue
			}
			if !info.IsDir() {
				errs = append(errs, fmt.Errorf("media path is not a directory: %s", path))
			}
		}
	}

	// S3 requires additional configuration
	if s.Provider == StorageProviderS3 {
		if s.S3 == nil {
			errs = append(errs, errors.New("S3 configuration is required when provider is s3"))
		} else {
			if s.S3.Bucket == "" {
				errs = append(errs, errors.New("S3 bucket is required"))
			}
			if s.S3.AccessKeyID == "" {
				errs = append(errs, errors.New("S3 access key ID is required"))
			}
			if s.S3.SecretAccessKey == "" {
				errs = append(errs, errors.New("S3 secret access key is required"))
			}
		}
	}

	// Cache path validation (optional but recommended)
	if s.CachePath != "" {
		if err := os.MkdirAll(s.CachePath, 0755); err != nil {
			errs = append(errs, fmt.Errorf("cannot create cache directory %s: %w", s.CachePath, err))
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("storage configuration error: %w", joinErrors(errs))
	}
	return nil
}

// ValidateMediaPaths validates media paths and returns a clear error if
// misconfigured. This is called during worker startup to fail fast.
func (s *StorageConfig) ValidateMediaPaths() error {
	if s.Provider == StorageProviderS3 {
		// S3 doesn't use local paths
		return nil
	}

	if len(s.MediaPaths) == 0 {
		return fmt.Errorf("no media paths configured - set MEDIA_PATHS environment variable or storage.media_paths in config")
	}

	for _, path := range s.MediaPaths {
		info, err := os.Stat(path)
		if err != nil {
			if os.IsNotExist(err) {
				return fmt.Errorf("media path does not exist: %s - ensure the volume is mounted correctly", path)
			}
			if os.IsPermission(err) {
				return fmt.Errorf("media path is not readable (permission denied): %s - check file permissions", path)
			}
			return fmt.Errorf("cannot access media path %s: %w", path, err)
		}
		if !info.IsDir() {
			return fmt.Errorf("media path is not a directory: %s", path)
		}
	}

	return nil
}

// Validate validates the database configuration.
func (d *DatabaseConfig) Validate() error {
	var errs []error

	if d.Host == "" {
		errs = append(errs, errors.New("database host is required"))
	}
	if d.Name == "" {
		errs = append(errs, errors.New("database name is required"))
	}
	if d.User == "" {
		errs = append(errs, errors.New("database user is required"))
	}
	if d.Port <= 0 || d.Port > 65535 {
		errs = append(errs, errors.New("database port must be between 1 and 65535"))
	}

	if len(errs) > 0 {
		return fmt.Errorf("database configuration error: %w", joinErrors(errs))
	}
	return nil
}

// DSN returns the PostgreSQL connection string.
func (d *DatabaseConfig) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		d.Host, d.Port, d.User, d.Password, d.Name,
	)
}

// joinErrors joins multiple errors into a single error.
func joinErrors(errs []error) error {
	var msgs []string
	for _, err := range errs {
		msgs = append(msgs, err.Error())
	}
	return errors.New(strings.Join(msgs, "; "))
}
