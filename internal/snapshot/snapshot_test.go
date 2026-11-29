package snapshot

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/cretingame/mytubes/internal/collection"
	"github.com/cretingame/mytubes/internal/metadata"
)

func fixedTime() time.Time {
	return time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
}

func writeCollection(t *testing.T, dir, body string) string {
	t.Helper()
	path := filepath.Join(dir, "videos.yaml")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatalf("write collection: %v", err)
	}
	return path
}

func readSnapshot(t *testing.T, path string) Snapshot {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read snapshot: %v", err)
	}
	var result Snapshot
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("unmarshal snapshot: %v", err)
	}
	return result
}

func TestGenerateWritesResolvedCollection(t *testing.T) {
	const id = "dQw4w9WgXcQ"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got, want := r.URL.Query().Get("url"), "https://www.youtube.com/watch?v="+id; got != want {
			t.Errorf("oEmbed url query = %q, want %q", got, want)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"title":"Example video","author_name":"Example channel","thumbnail_url":"https://i.ytimg.com/vi/dQw4w9WgXcQ/hqdefault.jpg"}`))
	}))
	defer server.Close()

	dir := t.TempDir()
	collectionPath := writeCollection(t, dir,
		"videos:\n  - id: \"https://www.youtube.com/shorts/"+id+"\"\n    favorite: true\n    tags: [music, tutorial]\n")
	output := filepath.Join(dir, "generated", "collection.json")
	cacheDir := filepath.Join(dir, "cache")
	oembed := metadata.NewOEmbed(server.Client())
	oembed.Endpoint = server.URL

	result, err := Generate(context.Background(), Options{
		CollectionPath: collectionPath,
		OutputPath:     output,
		CacheDir:       cacheDir,
		Providers:      []metadata.Provider{oembed},
		ProviderName:   "oembed",
		Now:            fixedTime,
	})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if len(result.Videos) != 1 {
		t.Fatalf("video count = %d, want 1", len(result.Videos))
	}
	video := result.Videos[0]
	if video.ID != id || !video.Favorite || video.Metadata.Type != collection.TypeShort {
		t.Errorf("video = %+v", video)
	}
	if video.Metadata.Title != "Example video" || !video.Metadata.Available {
		t.Errorf("metadata = %+v", video.Metadata)
	}
	if got, want := result.Tags, []string{"music", "tutorial"}; strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("tags = %v, want %v", got, want)
	}
	if result.GeneratedAt != "2026-11-29T12:00:00Z" {
		t.Errorf("generatedAt = %q", result.GeneratedAt)
	}

	onDisk := readSnapshot(t, output)
	if len(onDisk.Videos) != 1 || onDisk.Videos[0].Metadata.Title != "Example video" {
		t.Errorf("on-disk snapshot = %+v", onDisk)
	}
	cacheFile := filepath.Join(cacheDir, "metadata", "v1", "oembed", id+".json")
	if _, err := os.Stat(cacheFile); err != nil {
		t.Errorf("metadata cache file: %v", err)
	}
}

func TestGenerateKeepsUnavailableVideos(t *testing.T) {
	const id = "ccccccccccc"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "gone", http.StatusNotFound)
	}))
	defer server.Close()

	dir := t.TempDir()
	collectionPath := writeCollection(t, dir, "videos:\n  - id: \""+id+"\"\n")
	output := filepath.Join(dir, "collection.json")
	oembed := metadata.NewOEmbed(server.Client())
	oembed.Endpoint = server.URL

	result, err := Generate(context.Background(), Options{
		CollectionPath: collectionPath,
		OutputPath:     output,
		CacheDir:       filepath.Join(dir, "cache"),
		Providers:      []metadata.Provider{oembed},
		ProviderName:   "oembed",
		Now:            fixedTime,
	})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if len(result.Videos) != 1 {
		t.Fatalf("video count = %d, want 1", len(result.Videos))
	}
	video := result.Videos[0]
	if video.Metadata.Available {
		t.Error("metadata unexpectedly available")
	}
	if got, want := video.Metadata.WatchURL, "https://www.youtube.com/watch?v="+id; got != want {
		t.Errorf("watch URL = %q, want %q", got, want)
	}
	if got, want := video.Tags, []string{}; len(got) != 0 || want == nil {
		t.Errorf("tags = %v, want empty list", got)
	}
}

func TestGenerateRejectsInvalidCollection(t *testing.T) {
	dir := t.TempDir()
	collectionPath := writeCollection(t, dir, "videos:\n  - id: \"bad-id\"\n")
	output := filepath.Join(dir, "collection.json")

	if _, err := Generate(context.Background(), Options{
		CollectionPath: collectionPath,
		OutputPath:     output,
		CacheDir:       filepath.Join(dir, "cache"),
		ProviderName:   "oembed",
		Now:            fixedTime,
	}); err == nil || !strings.Contains(err.Error(), "videos[0].id") {
		t.Fatalf("invalid collection error = %v", err)
	}
	if _, err := os.Stat(output); !os.IsNotExist(err) {
		t.Errorf("output written for invalid collection: %v", err)
	}
}

func TestBuildRejectsMetadataCountMismatch(t *testing.T) {
	parsed, err := collection.Parse([]byte("videos:\n  - id: dQw4w9WgXcQ\n"))
	if err != nil {
		t.Fatalf("parse collection: %v", err)
	}
	if _, err := Build(parsed, nil, "oembed", fixedTime); err == nil {
		t.Fatal("Build accepted a metadata count mismatch")
	}
}
