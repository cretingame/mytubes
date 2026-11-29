package metadata

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"time"
)

const cacheSchema = 1

var safeProviderName = regexp.MustCompile(`[^A-Za-z0-9_.+-]`)

// cacheEntry is the on-disk representation of a derived metadata lookup.
type cacheEntry struct {
	Schema    int       `json:"schema"`
	Provider  string    `json:"provider"`
	FetchedAt time.Time `json:"fetchedAt"`
	Result    Result    `json:"result"`
	Error     string    `json:"error,omitempty"`
}

// Cache stores derived metadata under the configured cache directory. Cache
// files are disposable: corruption is ignored and never prevents generation.
type Cache struct {
	Dir      string
	TTL      time.Duration
	ErrorTTL time.Duration
	Logf     func(format string, args ...any)
}

// Load returns a still-fresh cache entry, including cached failures. A missing,
// expired or corrupt entry returns false.
func (c *Cache) Load(id, provider string) (cacheEntry, bool) {
	if c == nil || c.Dir == "" {
		return cacheEntry{}, false
	}
	data, err := os.ReadFile(c.cachePath(id, provider))
	if err != nil {
		return cacheEntry{}, false
	}
	var entry cacheEntry
	if err := json.Unmarshal(data, &entry); err != nil {
		c.logf("metadata cache: ignoring corrupt entry for %s: %v", id, err)
		return cacheEntry{}, false
	}
	if entry.Schema != cacheSchema {
		return cacheEntry{}, false
	}
	ttl := c.TTL
	if ttl <= 0 {
		ttl = 24 * time.Hour
	}
	if entry.Error != "" {
		ttl = c.ErrorTTL
		if ttl <= 0 {
			ttl = time.Hour
		}
	}
	if time.Since(entry.FetchedAt) > ttl {
		return cacheEntry{}, false
	}
	return entry, true
}

// Save writes a successful metadata result atomically.
func (c *Cache) Save(id, provider string, result Result) {
	c.write(id, provider, cacheEntry{
		Schema:    cacheSchema,
		Provider:  provider,
		FetchedAt: time.Now(),
		Result:    result,
	})
}

// SaveFailure caches a failed lookup for a short period so unavailable videos
// do not trigger repeated external requests on every generation.
func (c *Cache) SaveFailure(id, provider string, err error) {
	message := "unavailable"
	if err != nil {
		message = err.Error()
	}
	if len(message) > 200 {
		message = message[:200]
	}
	c.write(id, provider, cacheEntry{
		Schema:    cacheSchema,
		Provider:  provider,
		FetchedAt: time.Now(),
		Error:     message,
	})
}

func (c *Cache) write(id, provider string, entry cacheEntry) {
	if c == nil || c.Dir == "" {
		return
	}
	data, err := json.Marshal(entry)
	if err != nil {
		c.logf("metadata cache: encode entry for %s: %v", id, err)
		return
	}
	path := c.cachePath(id, provider)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		c.logf("metadata cache: create directory: %v", err)
		return
	}
	temporary, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		c.logf("metadata cache: create temporary file: %v", err)
		return
	}
	temporaryName := temporary.Name()
	defer os.Remove(temporaryName)
	if _, err := temporary.Write(data); err != nil {
		temporary.Close()
		c.logf("metadata cache: write entry for %s: %v", id, err)
		return
	}
	if err := temporary.Chmod(0o644); err != nil {
		temporary.Close()
		c.logf("metadata cache: chmod entry for %s: %v", id, err)
		return
	}
	if err := temporary.Close(); err != nil {
		c.logf("metadata cache: close entry for %s: %v", id, err)
		return
	}
	if err := os.Rename(temporaryName, path); err != nil {
		c.logf("metadata cache: replace entry for %s: %v", id, err)
	}
}

func (c *Cache) cachePath(id, provider string) string {
	provider = safeProviderName.ReplaceAllString(provider, "_")
	if provider == "" {
		provider = "unknown"
	}
	return filepath.Join(c.Dir, "metadata", fmt.Sprintf("v%d", cacheSchema), provider, id+".json")
}

func (c *Cache) logf(format string, args ...any) {
	if c != nil && c.Logf != nil {
		c.Logf(format, args...)
	}
}
