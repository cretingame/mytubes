// Package config loads build-time configuration from the environment.
//
// Configuration never writes to the collection file or to Git; it only
// describes where the collection is read from and where derived cache data is
// stored while generating the static page.
package config

import (
	"fmt"
	"os"
	"strings"
	"time"
)

// Config is the validated configuration for the static page generator.
type Config struct {
	// CollectionPath is the path to the Git-managed YAML collection file.
	CollectionPath string
	// CacheDir is the directory used for derived metadata cache files.
	CacheDir string
	// MetadataTimeout bounds one metadata-provider HTTP request.
	MetadataTimeout time.Duration
	// CacheTTL is how long a successful metadata cache entry is considered fresh.
	CacheTTL time.Duration
	// ErrorCacheTTL is how long a failed metadata lookup is cached.
	ErrorCacheTTL time.Duration
	// YouTubeAPIKey is optional. It is used only during generation and is
	// never written to the generated page.
	YouTubeAPIKey string
}

// Load reads configuration from environment variables and validates it.
func Load() (Config, error) {
	cfg := Config{
		CollectionPath:  envOr("MYTUBE_CONFIG", "./data/videos.yaml"),
		CacheDir:        envOr("MYTUBE_CACHE", "./cache"),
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
	// Reject whitespace so a misconfigured path cannot be split into arguments.
	if strings.ContainsAny(cfg.CollectionPath+cfg.CacheDir, "\n\r") {
		return Config{}, fmt.Errorf("configured paths must not contain newlines")
	}
	return cfg, nil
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
