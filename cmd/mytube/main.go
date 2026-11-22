// Command mytube serves the read-only MyTube collection API and frontend.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/cretingame/mytubes/internal/api"
	"github.com/cretingame/mytubes/internal/collection"
	"github.com/cretingame/mytubes/internal/config"
	"github.com/cretingame/mytubes/internal/metadata"
)

const warmupTimeout = 30 * time.Second

func main() {
	log.SetFlags(log.LstdFlags | log.LUTC)

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("configuration error: %v", err)
	}
	if err := os.MkdirAll(cfg.CacheDir, 0o755); err != nil {
		log.Fatalf("create cache directory: %v", err)
	}

	store, err := collection.NewStore(cfg.CollectionPath, cfg.ReloadInterval, cfg.ReloadDebounce, log.Printf)
	if err != nil {
		log.Fatalf("collection error: %v", err)
	}

	httpClient := &http.Client{
		Timeout: cfg.MetadataTimeout + time.Second,
		Transport: &http.Transport{
			MaxIdleConns:          16,
			MaxIdleConnsPerHost:   4,
			IdleConnTimeout:       60 * time.Second,
			TLSHandshakeTimeout:   5 * time.Second,
			ResponseHeaderTimeout: cfg.MetadataTimeout,
		},
	}
	oembed := metadata.NewOEmbed(httpClient)
	providers := []metadata.Provider{oembed}
	if cfg.YouTubeAPIKey != "" {
		// The Data API adds duration and embeddability; oEmbed remains as a
		// fallback for quota errors or missing API results.
		providers = []metadata.Provider{
			&metadata.YouTubeAPI{Key: cfg.YouTubeAPIKey, Client: httpClient},
			oembed,
		}
	}
	cache := &metadata.Cache{
		Dir:      cfg.CacheDir,
		TTL:      cfg.CacheTTL,
		ErrorTTL: cfg.ErrorCacheTTL,
		Logf:     log.Printf,
	}
	service := metadata.NewService(providers, cache, cfg.MetadataTimeout, log.Printf)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go store.Run(ctx)
	go func() {
		warmup(ctx, store, service)
		for {
			select {
			case <-ctx.Done():
				return
			case <-store.Changes():
				warmup(ctx, store, service)
			}
		}
	}()

	handler := api.New(store, service, cfg.StaticDir, cfg.ProviderName(), cfg.RequestTimeout)
	server := &http.Server{
		Addr:              cfg.ListenAddress(),
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      cfg.RequestTimeout + 5*time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serverErrors := make(chan error, 1)
	go func() {
		log.Printf("MyTube listening on %s (collection: %s, metadata: %s)", server.Addr, cfg.CollectionPath, cfg.ProviderName())
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErrors <- err
		}
	}()

	select {
	case <-ctx.Done():
	case err := <-serverErrors:
		log.Printf("HTTP server failed: %v", err)
		stop()
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("graceful shutdown failed: %v", err)
		if closeErr := server.Close(); closeErr != nil {
			log.Printf("forced shutdown failed: %v", closeErr)
		}
	}
	log.Print("MyTube stopped")
}

func warmup(parent context.Context, store *collection.Store, service *metadata.Service) {
	entries := append([]collection.Entry(nil), store.Current().Videos...)
	go func() {
		ctx, cancel := context.WithTimeout(parent, warmupTimeout)
		defer cancel()
		service.Warm(ctx, entries)
	}()
}
