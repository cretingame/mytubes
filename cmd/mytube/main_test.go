package main

import (
	"context"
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

func TestWarmupCompletesMetadataRequests(t *testing.T) {
	const id = "dQw4w9WgXcQ"
	called := make(chan struct{}, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got, want := r.URL.Query().Get("url"), "https://www.youtube.com/watch?v="+id; got != want {
			t.Errorf("oEmbed url query = %q, want %q", got, want)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"title":"Example video","author_name":"Example channel","thumbnail_url":"https://i.ytimg.com/vi/dQw4w9WgXcQ/hqdefault.jpg"}`))
		select {
		case called <- struct{}{}:
		default:
		}
	}))
	defer server.Close()

	dir := t.TempDir()
	collectionPath := filepath.Join(dir, "videos.yaml")
	if err := os.WriteFile(collectionPath, []byte("videos:\n  - id: \""+id+"\"\n"), 0o600); err != nil {
		t.Fatalf("write collection: %v", err)
	}
	store, err := collection.NewStore(collectionPath, time.Second, time.Millisecond, nil)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}

	oembed := metadata.NewOEmbed(server.Client())
	oembed.Endpoint = server.URL
	cacheDir := filepath.Join(dir, "cache")
	service := metadata.NewService(
		[]metadata.Provider{oembed},
		&metadata.Cache{Dir: cacheDir},
		time.Second,
		nil,
	)

	warmup(context.Background(), store, service)

	select {
	case <-called:
	case <-time.After(2 * time.Second):
		t.Fatal("warmup did not issue a metadata request")
	}

	cacheFile := filepath.Join(cacheDir, "metadata", "v1", "oembed", id+".json")
	deadline := time.Now().Add(2 * time.Second)
	for {
		data, err := os.ReadFile(cacheFile)
		if err == nil {
			if !strings.Contains(string(data), "Example video") {
				t.Fatalf("cached metadata = %s, want the fetched title", data)
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("warmup did not cache metadata: %v", err)
		}
		time.Sleep(10 * time.Millisecond)
	}
}
