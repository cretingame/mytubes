// Package config loads runtime configuration from the environment.
//
// Configuration never writes to the collection file or to Git; it only
// describes where the collection is read from and where derived cache data is
// stored.
package config

import (
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config is the validated runtime configuration for MyTube.
type Config struct {
	// CollectionPath is the path to the Git-managed YAML collection file.
	CollectionPath string
	// CacheDir is the directory used for derived metadata cache files.
	CacheDir string
	// StaticDir is the directory containing the built frontend.
	StaticDir string
	// Addr is the interface (or host) the HTTP server binds to.
	Addr string
	// Port is the TCP port the HTTP server listens on.
	Port string
	// RequestTimeout bounds a single API request.
	RequestTimeout time.Duration
	// ShutdownTimeout bounds graceful HTTP shutdown.
	ShutdownTimeout time.Duration
	// ReloadInterval is how often the collection file is checked for changes.
	ReloadInterval time.Duration
	// ReloadDebounce is how long a file signature must stay stable before loading.
	ReloadDebounce time.Duration
	// MetadataTimeout bounds one metadata-provider HTTP request.
	MetadataTimeout time.Duration
	// CacheTTL is how long a successful metadata cache entry is considered fresh.
	CacheTTL time.Duration
	// ErrorCacheTTL is how long a failed metadata lookup is cached.
	ErrorCacheTTL time.Duration
	// YouTubeAPIKey is optional. It is never logged or exposed through the API.
	YouTubeAPIKey string
}

// Load reads configuration from environment variables and validates it.
func Load() (Config, error) {
	cfg := Config{
		CollectionPath:  envOr("MYTUBE_CONFIG", "./data/videos.yaml"),
		CacheDir:        envOr("MYTUBE_CACHE", "./cache"),
		StaticDir:       envOr("MYTUBE_STATIC_DIR", "./web/build"),
		Addr:            envOr("MYTUBE_ADDR", "127.0.0.1"),
		Port:            envOr("MYTUBE_PORT", "8080"),
		RequestTimeout:  15 * time.Second,
		ShutdownTimeout: 10 * time.Second,
		ReloadInterval:  time.Second,
		ReloadDebounce:  400 * time.Millisecond,
		MetadataTimeout: 5 * time.Second,
		CacheTTL:        24 * time.Hour,
		ErrorCacheTTL:   time.Hour,
		YouTubeAPIKey:   strings.TrimSpace(os.Getenv("MYTUBE_YOUTUBE_API_KEY")),
	}

	if cfg.CollectionPath == "" {
		return Config{}, fmt.Errorf("MYTUBE_CONFIG must not be empty")
	}
	if cfg.CacheDir == "" {
		return Config{}, fmt.Errorf("MYTUBE_CACHE must not be empty")
	}
	if strings.ContainsAny(cfg.Addr, ":/") {
		return Config{}, fmt.Errorf("MYTUBE_ADDR must be a host or IP without port, got %q", cfg.Addr)
	}
	port, err := strconv.Atoi(cfg.Port)
	if err != nil || port < 1 || port > 65535 {
		return Config{}, fmt.Errorf("MYTUBE_PORT must be a number between 1 and 65535, got %q", cfg.Port)
	}
	// Reject whitespace so a misconfigured value cannot be split into arguments.
	if strings.ContainsAny(cfg.CollectionPath+cfg.CacheDir+cfg.StaticDir, "\n\r") {
		return Config{}, fmt.Errorf("configured paths must not contain newlines")
	}
	return cfg, nil
}

// ListenAddress returns the address passed to http.Server.
func (c Config) ListenAddress() string {
	return net.JoinHostPort(c.Addr, c.Port)
}

// ProviderName returns a non-secret label for the configured metadata provider.
func (c Config) ProviderName() string {
	if c.YouTubeAPIKey != "" {
		return "youtube-data-api+oembed"
	}
	return "oembed"
}

func envOr(name, fallback string) string {
	value, ok := os.LookupEnv(name)
	if !ok || strings.TrimSpace(value) == "" {
		return fallback
	}
	return strings.TrimSpace(value)
}
