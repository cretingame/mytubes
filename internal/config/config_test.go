package config

import (
	"net"
	"strings"
	"testing"
)

func TestLoadDefaults(t *testing.T) {
	for _, name := range []string{
		"MYTUBE_CONFIG", "MYTUBE_CACHE", "MYTUBE_STATIC_DIR", "MYTUBE_ADDR",
		"MYTUBE_PORT", "MYTUBE_YOUTUBE_API_KEY",
	} {
		t.Setenv(name, "")
	}
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.CollectionPath != "./data/videos.yaml" || cfg.CacheDir != "./cache" {
		t.Errorf("paths = %q, %q", cfg.CollectionPath, cfg.CacheDir)
	}
	if cfg.ListenAddress() != net.JoinHostPort("127.0.0.1", "8080") {
		t.Errorf("listen address = %q", cfg.ListenAddress())
	}
	if cfg.ProviderName() != "oembed" {
		t.Errorf("provider = %q", cfg.ProviderName())
	}
}

func TestLoadOverridesAndInvalidValues(t *testing.T) {
	t.Setenv("MYTUBE_CONFIG", "/data/videos.yaml")
	t.Setenv("MYTUBE_CACHE", "/cache")
	t.Setenv("MYTUBE_ADDR", "0.0.0.0")
	t.Setenv("MYTUBE_PORT", "9000")
	t.Setenv("MYTUBE_YOUTUBE_API_KEY", "super-secret")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.ListenAddress() != "0.0.0.0:9000" || cfg.CollectionPath != "/data/videos.yaml" {
		t.Errorf("config = %+v", cfg)
	}
	if cfg.ProviderName() != "youtube-data-api+oembed" {
		t.Errorf("provider = %q", cfg.ProviderName())
	}
	if strings.Contains(cfg.ProviderName(), "secret") {
		t.Error("provider name leaked the API key")
	}

	t.Setenv("MYTUBE_PORT", "not-a-port")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "MYTUBE_PORT") {
		t.Errorf("invalid port error = %v", err)
	}
	t.Setenv("MYTUBE_PORT", "8080")
	t.Setenv("MYTUBE_ADDR", "127.0.0.1:8080")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "MYTUBE_ADDR") {
		t.Errorf("invalid addr error = %v", err)
	}
}
