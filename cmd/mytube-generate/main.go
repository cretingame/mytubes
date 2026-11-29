// Command mytube-generate writes the static collection snapshot consumed by the
// single-file frontend build. It is a build tool, not a runtime web server.
package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"time"

	"github.com/cretingame/mytubes/internal/config"
	"github.com/cretingame/mytubes/internal/metadata"
	"github.com/cretingame/mytubes/internal/snapshot"
)

const defaultTimeout = 2 * time.Minute

func main() {
	log.SetFlags(log.LstdFlags | log.LUTC)

	output := flag.String("out", "web/src/lib/generated/collection.json", "path to the generated snapshot JSON")
	timeout := flag.Duration("timeout", defaultTimeout, "overall timeout for metadata retrieval")
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("configuration error: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()

	result, err := snapshot.Generate(ctx, snapshot.Options{
		CollectionPath:  cfg.CollectionPath,
		OutputPath:      *output,
		CacheDir:        cfg.CacheDir,
		Providers:       newProviders(cfg),
		ProviderName:    cfg.ProviderName(),
		MetadataTimeout: cfg.MetadataTimeout,
		CacheTTL:        cfg.CacheTTL,
		ErrorCacheTTL:   cfg.ErrorCacheTTL,
		Logf:            log.Printf,
	})
	if err != nil {
		log.Fatalf("generate snapshot: %v", err)
	}
	log.Printf("wrote %s (%d videos, provider %s)", *output, len(result.Videos), result.Provider)
}

func newProviders(cfg config.Config) []metadata.Provider {
	client := &http.Client{
		Timeout: cfg.MetadataTimeout + time.Second,
		Transport: &http.Transport{
			MaxIdleConns:          16,
			MaxIdleConnsPerHost:   4,
			IdleConnTimeout:       60 * time.Second,
			TLSHandshakeTimeout:   5 * time.Second,
			ResponseHeaderTimeout: cfg.MetadataTimeout,
		},
	}
	oembed := metadata.NewOEmbed(client)
	if cfg.YouTubeAPIKey == "" {
		return []metadata.Provider{oembed}
	}
	// The Data API adds duration and embeddability. oEmbed remains the fallback
	// when quota or rate limits prevent a Data API lookup.
	return []metadata.Provider{
		&metadata.YouTubeAPI{Key: cfg.YouTubeAPIKey, Client: client},
		oembed,
	}
}
