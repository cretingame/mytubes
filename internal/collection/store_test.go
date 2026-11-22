package collection

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestStoreReloadSwapsOnlyValidCollections(t *testing.T) {
	path := filepath.Join(t.TempDir(), "videos.yaml")
	writeFile(t, path, "videos:\n  - id: aaaaaaaaaaa\n")

	store, err := NewStore(path, 5*time.Millisecond, 10*time.Millisecond, func(string, ...any) {})
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	if got := store.Current().Videos[0].ID; got != "aaaaaaaaaaa" {
		t.Fatalf("initial ID = %q", got)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go store.Run(ctx)

	// A valid replacement is picked up without a restart.
	writeFile(t, path, "videos:\n  - id: bbbbbbbbbbb\n")
	waitForID(t, store, "bbbbbbbbbbb")
	select {
	case <-store.Changes():
	case <-time.After(time.Second):
		t.Fatal("expected a change notification")
	}

	// An invalid replacement is rejected; the last valid collection survives.
	writeFile(t, path, "videos:\n  - id: not-valid\n")
	time.Sleep(80 * time.Millisecond)
	if got := store.Current().Videos[0].ID; got != "bbbbbbbbbbb" {
		t.Errorf("invalid reload replaced the collection: %q", got)
	}

	// Once corrected, the new collection is loaded.
	writeFile(t, path, "videos:\n  - id: ccccccccccc\n")
	waitForID(t, store, "ccccccccccc")
}

func TestStoreReloadFromTemporaryOutage(t *testing.T) {
	path := filepath.Join(t.TempDir(), "videos.yaml")
	writeFile(t, path, "videos:\n  - id: aaaaaaaaaaa\n")
	store, err := NewStore(path, 5*time.Millisecond, 10*time.Millisecond, func(string, ...any) {})
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go store.Run(ctx)

	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	time.Sleep(50 * time.Millisecond)
	if got := store.Current().Videos[0].ID; got != "aaaaaaaaaaa" {
		t.Errorf("missing file replaced the collection: %q", got)
	}
	writeFile(t, path, "videos:\n  - id: ddddddddddd\n")
	waitForID(t, store, "ddddddddddd")
}

func TestNewStoreRejectsInvalidInitialFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "videos.yaml")
	writeFile(t, path, "videos:\n  - id: nope\n")
	if _, err := NewStore(path, time.Second, time.Second, nil); err == nil {
		t.Fatal("NewStore accepted an invalid collection")
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func waitForID(t *testing.T, store *Store, want string) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if videos := store.Current().Videos; len(videos) == 1 && videos[0].ID == want {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for ID %q, current = %+v", want, store.Current().Videos)
}
