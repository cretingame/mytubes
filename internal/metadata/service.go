package metadata

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/cretingame/mytubes/internal/collection"
)

const (
	maxConcurrentFetches = 4
	maxConcurrentWorkers = 8
	retryDelay           = 150 * time.Millisecond
)

type pendingCall struct {
	done      chan struct{}
	result    Result
	available bool
}

// Service coordinates providers and the cache. It deduplicates concurrent
// lookups for the same video and bounds the number of parallel HTTP requests.
type Service struct {
	providers []Provider
	cache     *Cache
	timeout   time.Duration
	logf      func(format string, args ...any)

	mu       sync.Mutex
	inflight map[string]*pendingCall
	sem      chan struct{}
}

// NewService builds a metadata service. Providers are tried in order until one
// succeeds; an empty provider list yields unavailable metadata for every video.
func NewService(providers []Provider, cache *Cache, timeout time.Duration, logf func(format string, args ...any)) *Service {
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	if logf == nil {
		logf = func(string, ...any) {}
	}
	return &Service{
		providers: providers,
		cache:     cache,
		timeout:   timeout,
		logf:      logf,
		inflight:  make(map[string]*pendingCall),
		sem:       make(chan struct{}, maxConcurrentFetches),
	}
}

// Get returns metadata for one collection entry. It never returns an error:
// failures are represented by Metadata.Available == false.
func (s *Service) Get(ctx context.Context, entry collection.Entry) Metadata {
	if entry.ID == "" {
		return Unavailable("unknown", entry.Type)
	}
	names := s.providerNames()
	freshFailures := 0
	for _, provider := range names {
		cached, ok := s.cache.Load(entry.ID, provider)
		if !ok {
			continue
		}
		if cached.Error == "" {
			return Build(entry.ID, entry.Type, cached.Result, true)
		}
		freshFailures++
	}
	if len(names) > 0 && freshFailures == len(names) {
		return Unavailable(entry.ID, entry.Type)
	}

	call, owner := s.begin(entry.ID)
	if !owner {
		select {
		case <-call.done:
			return Build(entry.ID, entry.Type, call.result, call.available)
		case <-ctx.Done():
			return Unavailable(entry.ID, entry.Type)
		}
	}

	result, available := s.fetch(ctx, entry.ID)
	call.result, call.available = result, available
	// Record the outcome under every provider key so a stale failure from one
	// provider cannot shadow a success from a fallback provider on the next read.
	for _, name := range s.providerNames() {
		if available {
			s.cache.Save(entry.ID, name, result)
		} else {
			s.cache.SaveFailure(entry.ID, name, fmt.Errorf("all metadata providers failed"))
		}
	}
	close(call.done)

	s.mu.Lock()
	delete(s.inflight, entry.ID)
	s.mu.Unlock()

	return Build(entry.ID, entry.Type, result, available)
}

// GetMany preserves input order while resolving entries concurrently.
func (s *Service) GetMany(ctx context.Context, entries []collection.Entry) []Metadata {
	results := make([]Metadata, len(entries))
	var wait sync.WaitGroup
	workers := make(chan struct{}, maxConcurrentWorkers)
	for index, entry := range entries {
		wait.Add(1)
		workers <- struct{}{}
		go func(index int, entry collection.Entry) {
			defer wait.Done()
			defer func() { <-workers }()
			results[index] = s.Get(ctx, entry)
		}(index, entry)
	}
	wait.Wait()
	return results
}

// Warm resolves metadata without using the results, typically after startup or
// a collection reload. Failures are cached so this does not affect page loads.
func (s *Service) Warm(ctx context.Context, entries []collection.Entry) {
	s.GetMany(ctx, entries)
}

func (s *Service) begin(id string) (*pendingCall, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if call, exists := s.inflight[id]; exists {
		return call, false
	}
	call := &pendingCall{done: make(chan struct{})}
	s.inflight[id] = call
	return call, true
}

func (s *Service) fetch(ctx context.Context, id string) (Result, bool) {
	var lastError error
	for _, provider := range s.providers {
		for attempt := 1; attempt <= 2; attempt++ {
			result, err := s.fetchOnce(ctx, provider, id)
			if err == nil {
				return result, true
			}
			lastError = err
			if ctx.Err() != nil || !errors.Is(err, ErrTransient) || attempt == 2 {
				break
			}
			if !sleepContext(ctx, time.Duration(attempt)*retryDelay) {
				break
			}
		}
	}
	if lastError != nil {
		s.logf("metadata: no provider succeeded for %s: %v", id, lastError)
	}
	return Result{}, false
}

func (s *Service) fetchOnce(ctx context.Context, provider Provider, id string) (Result, error) {
	select {
	case s.sem <- struct{}{}:
	case <-ctx.Done():
		return Result{}, fmt.Errorf("%w: cancelled: %v", ErrTransient, ctx.Err())
	}
	defer func() { <-s.sem }()

	attemptCtx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()
	return provider.Fetch(attemptCtx, id)
}

func (s *Service) cacheProvider() string {
	if len(s.providers) == 0 {
		return "none"
	}
	return s.providers[0].Name()
}

func (s *Service) providerNames() []string {
	names := make([]string, 0, len(s.providers)+1)
	seen := make(map[string]struct{}, len(s.providers)+1)
	add := func(name string) {
		if _, exists := seen[name]; exists {
			return
		}
		seen[name] = struct{}{}
		names = append(names, name)
	}
	for _, provider := range s.providers {
		add(provider.Name())
	}
	add(s.cacheProvider())
	return names
}

func sleepContext(ctx context.Context, delay time.Duration) bool {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-timer.C:
		return true
	case <-ctx.Done():
		return false
	}
}
