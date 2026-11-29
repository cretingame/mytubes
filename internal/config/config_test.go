package config

import (
	"strings"
	"testing"
)

func TestLoadDefaults(t *testing.T) {
	for _, name := range []string{"MYTUBE_CONFIG", "MYTUBE_CACHE", "MYTUBE_YOUTUBE_API_KEY"} {
		t.Setenv(name, "")
	}
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.CollectionPath != "./data/videos.yaml" || cfg.CacheDir != "./cache" {
		t.Errorf("paths = %q, %q", cfg.CollectionPath, cfg.CacheDir)
	}
	if cfg.ProviderName() != "oembed" {
		t.Errorf("provider = %q", cfg.ProviderName())
	}
}

func TestLoadOverrides(t *testing.T) {
	t.Setenv("MYTUBE_CONFIG", "/data/videos.yaml")
	t.Setenv("MYTUBE_CACHE", "/cache")
	t.Setenv("MYTUBE_YOUTUBE_API_KEY", "super-secret")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.CollectionPath != "/data/videos.yaml" || cfg.CacheDir != "/cache" {
		t.Errorf("config = %+v", cfg)
	}
	if cfg.ProviderName() != "youtube-data-api+oembed" {
		t.Errorf("provider = %q", cfg.ProviderName())
	}
	if strings.Contains(cfg.ProviderName(), "secret") {
		t.Error("provider name leaked the API key")
	}
}

func TestLoadRejectsInvalidPaths(t *testing.T) {
	t.Setenv("MYTUBE_CONFIG", "")
	t.Setenv("MYTUBE_CACHE", "/cache\n/tmp")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "newlines") {
		t.Errorf("invalid cache path error = %v", err)
	}
}
