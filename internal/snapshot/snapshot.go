// Package snapshot builds the read-only data embedded in the static MyTube page.
//
// A snapshot is derived data: the Git-managed YAML collection remains the only
// source of truth. Generating a page never writes back to the collection.
package snapshot

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/cretingame/mytubes/internal/collection"
	"github.com/cretingame/mytubes/internal/metadata"
)

// Video is the embedded representation of one collection entry.
type Video struct {
	ID       string            `json:"id"`
	Favorite bool              `json:"favorite"`
	Tags     []string          `json:"tags"`
	Metadata metadata.Metadata `json:"metadata"`
}

// Snapshot is the complete payload embedded in the generated web page.
type Snapshot struct {
	GeneratedAt string   `json:"generatedAt"`
	Provider    string   `json:"provider"`
	Videos      []Video  `json:"videos"`
	Tags        []string `json:"tags"`
}

// Options configures one snapshot generation run.
type Options struct {
	CollectionPath  string
	OutputPath      string
	CacheDir        string
	Providers       []metadata.Provider
	ProviderName    string
	MetadataTimeout time.Duration
	CacheTTL        time.Duration
	ErrorCacheTTL   time.Duration
	Now             func() time.Time
	Logf            func(format string, args ...any)
}

// Generate reads and validates the YAML collection, resolves metadata through
// the configured providers and cache, then atomically writes the snapshot.
func Generate(ctx context.Context, options Options) (Snapshot, error) {
	if options.CollectionPath == "" {
		return Snapshot{}, fmt.Errorf("collection path must not be empty")
	}
	if options.OutputPath == "" {
		return Snapshot{}, fmt.Errorf("output path must not be empty")
	}

	data, err := os.ReadFile(options.CollectionPath)
	if err != nil {
		return Snapshot{}, fmt.Errorf("read collection %q: %w", options.CollectionPath, err)
	}
	parsed, err := collection.Parse(data)
	if err != nil {
		return Snapshot{}, fmt.Errorf("validate collection %q: %w", options.CollectionPath, err)
	}

	cache := &metadata.Cache{
		Dir:      options.CacheDir,
		TTL:      options.CacheTTL,
		ErrorTTL: options.ErrorCacheTTL,
		Logf:     options.Logf,
	}
	service := metadata.NewService(options.Providers, cache, options.MetadataTimeout, options.Logf)
	metadatas := service.GetMany(ctx, parsed.Videos)

	result, err := Build(parsed, metadatas, options.ProviderName, options.Now)
	if err != nil {
		return Snapshot{}, err
	}
	if err := Write(options.OutputPath, result); err != nil {
		return Snapshot{}, err
	}
	return result, nil
}

// Build converts a validated collection and its resolved metadata into a
// deterministic snapshot. The supplied time is used for generatedAt so tests
// can assert on the exact output.
func Build(parsed *collection.Collection, metadatas []metadata.Metadata, provider string, now func() time.Time) (Snapshot, error) {
	if parsed == nil {
		return Snapshot{}, fmt.Errorf("collection is nil")
	}
	if len(metadatas) != len(parsed.Videos) {
		return Snapshot{}, fmt.Errorf("metadata count %d does not match collection count %d", len(metadatas), len(parsed.Videos))
	}
	if now == nil {
		now = time.Now
	}

	videos := make([]Video, 0, len(parsed.Videos))
	for index, entry := range parsed.Videos {
		tags := entry.Tags
		if tags == nil {
			tags = []string{}
		}
		videos = append(videos, Video{
			ID:       entry.ID,
			Favorite: entry.Favorite,
			Tags:     tags,
			Metadata: metadatas[index],
		})
	}
	return Snapshot{
		GeneratedAt: now().UTC().Format(time.RFC3339),
		Provider:    provider,
		Videos:      videos,
		Tags:        parsed.Tags(),
	}, nil
}

// Write replaces the snapshot file atomically, so a failed write cannot leave
// a partially generated payload for the frontend build to consume.
func Write(path string, value Snapshot) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return fmt.Errorf("encode snapshot: %w", err)
	}
	data = append(data, '\n')

	directory := filepath.Dir(path)
	if err := os.MkdirAll(directory, 0o755); err != nil {
		return fmt.Errorf("create snapshot directory %q: %w", directory, err)
	}
	temporary, err := os.CreateTemp(directory, ".collection-*.json")
	if err != nil {
		return fmt.Errorf("create temporary snapshot: %w", err)
	}
	temporaryName := temporary.Name()
	defer os.Remove(temporaryName)

	if _, err := temporary.Write(data); err != nil {
		temporary.Close()
		return fmt.Errorf("write snapshot: %w", err)
	}
	if err := temporary.Chmod(0o644); err != nil {
		temporary.Close()
		return fmt.Errorf("set snapshot permissions: %w", err)
	}
	if err := temporary.Close(); err != nil {
		return fmt.Errorf("close snapshot: %w", err)
	}
	if err := os.Rename(temporaryName, path); err != nil {
		return fmt.Errorf("replace snapshot %q: %w", path, err)
	}
	return nil
}
