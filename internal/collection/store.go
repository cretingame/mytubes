package collection

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

// Logf is the minimal logging interface used by the store.
type Logf func(format string, args ...any)

// Store holds the last validated collection in memory and reloads it when the
// configured YAML file changes. It never writes to the file.
type Store struct {
	path           string
	interval       time.Duration
	debounce       time.Duration
	current        atomic.Pointer[Collection]
	loadedAt       atomic.Int64
	changes        chan struct{}
	logf           Logf
	mu             sync.Mutex
	currentHash    [sha256.Size]byte
	lastAttempt    [sha256.Size]byte
	hasLastAttempt bool
}

// NewStore reads and validates the collection file, then returns a store that
// serves that collection until Run observes a valid replacement.
func NewStore(path string, interval, debounce time.Duration, logf Logf) (*Store, error) {
	if path == "" {
		return nil, fmt.Errorf("collection path must not be empty")
	}
	if interval <= 0 {
		interval = time.Second
	}
	if debounce <= 0 {
		debounce = 400 * time.Millisecond
	}
	if logf == nil {
		logf = func(string, ...any) {}
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read collection %q: %w", path, err)
	}
	parsed, err := Parse(data)
	if err != nil {
		return nil, fmt.Errorf("validate collection %q: %w", path, err)
	}
	store := &Store{
		path:        path,
		interval:    interval,
		debounce:    debounce,
		changes:     make(chan struct{}, 1),
		logf:        logf,
		currentHash: sha256.Sum256(data),
	}
	store.current.Store(parsed)
	store.loadedAt.Store(time.Now().UnixNano())
	return store, nil
}

// Current returns the active, validated collection. The returned value is
// immutable and safe to read concurrently.
func (s *Store) Current() *Collection {
	return s.current.Load()
}

// LastLoaded returns the time of the last successful load.
func (s *Store) LastLoaded() time.Time {
	return time.Unix(0, s.loadedAt.Load())
}

// Changes is notified (without blocking) after a successful reload. It can be
// used to warm metadata caches for newly added entries.
func (s *Store) Changes() <-chan struct{} {
	return s.changes
}

// Reload performs an immediate, safe reload from disk. On failure the active
// collection is left untouched.
func (s *Store) Reload() error {
	data, err := os.ReadFile(s.path)
	if err != nil {
		return fmt.Errorf("read collection %q: %w", s.path, err)
	}
	parsed, err := Parse(data)
	if err != nil {
		return fmt.Errorf("validate collection %q: %w", s.path, err)
	}
	s.swap(parsed, sha256.Sum256(data))
	return nil
}

// Run watches the configured file until ctx is cancelled. A hash-based poll is
// used instead of filesystem notifications: it works on Docker bind mounts and
// network filesystems, and it naturally handles editors that replace the file
// with a rename. Content is only swapped after parsing and validation succeed.
func (s *Store) Run(ctx context.Context) {
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	var pendingHash [sha256.Size]byte
	var pendingSince time.Time

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			data, hash, err := readAndHash(s.path)
			if err != nil {
				s.logf("collection watch: %v (continuing with last valid collection)", err)
				continue
			}
			if s.isCurrentHash(hash) {
				pendingHash, pendingSince = [sha256.Size]byte{}, time.Time{}
				s.clearAttempt()
				continue
			}
			if s.wasAttempted(hash) {
				continue
			}
			if hash != pendingHash || pendingSince.IsZero() {
				pendingHash, pendingSince = hash, time.Now()
				continue
			}
			if time.Since(pendingSince) < s.debounce {
				continue
			}

			s.markAttempt(hash)
			parsed, err := Parse(data)
			if err != nil {
				s.logf("collection reload rejected: %v (continuing with last valid collection)", err)
				continue
			}
			s.swap(parsed, hash)
			pendingHash, pendingSince = [sha256.Size]byte{}, time.Time{}
		}
	}
}

func (s *Store) swap(parsed *Collection, hash [sha256.Size]byte) {
	s.mu.Lock()
	s.currentHash = hash
	s.mu.Unlock()
	s.current.Store(parsed)
	s.loadedAt.Store(time.Now().UnixNano())
	select {
	case s.changes <- struct{}{}:
	default:
	}
}

func (s *Store) isCurrentHash(hash [sha256.Size]byte) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return hash == s.currentHash
}

func (s *Store) wasAttempted(hash [sha256.Size]byte) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.hasLastAttempt && hash == s.lastAttempt
}

func (s *Store) markAttempt(hash [sha256.Size]byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lastAttempt, s.hasLastAttempt = hash, true
}

func (s *Store) clearAttempt() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.hasLastAttempt = false
}

func readAndHash(path string) ([]byte, [sha256.Size]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, [sha256.Size]byte{}, fmt.Errorf("read collection %q: %w", path, err)
	}
	return data, sha256.Sum256(data), nil
}
