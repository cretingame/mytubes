package metadata

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/cretingame/mytubes/internal/collection"
)

const testID = "dQw4w9WgXcQ"

type stubClient struct {
	response func(*http.Request) (*http.Response, error)
}

func (c stubClient) Do(request *http.Request) (*http.Response, error) {
	return c.response(request)
}

func response(status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Body:       io.NopCloser(strings.NewReader(body)),
		Header:     make(http.Header),
	}
}

func TestOEmbedFetch(t *testing.T) {
	provider := &OEmbed{
		Endpoint: "https://example.test/oembed",
		Client: stubClient{response: func(request *http.Request) (*http.Response, error) {
			if got := request.URL.Query().Get("url"); got != WatchURL(testID) {
				t.Errorf("oEmbed url param = %q", got)
			}
			return response(http.StatusOK, `{"title":"Example Video","author_name":"Example Channel","thumbnail_url":"https://i.ytimg.com/vi/x/hqdefault.jpg"}`), nil
		}},
	}
	result, err := provider.Fetch(context.Background(), testID)
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if result.Title != "Example Video" || result.Channel != "Example Channel" || result.ThumbnailURL == "" {
		t.Errorf("result = %+v", result)
	}
	if result.DurationSeconds != 0 || !result.Embeddable {
		t.Errorf("oEmbed must not invent duration/embeddability: %+v", result)
	}
}

func TestOEmbedErrorClassification(t *testing.T) {
	for _, test := range []struct {
		name string
		code int
		body string
		want error
	}{
		{"not found", http.StatusNotFound, "", ErrUnavailable},
		{"server error", http.StatusInternalServerError, "", ErrTransient},
		{"rate limited", http.StatusTooManyRequests, "", ErrTransient},
		{"bad json", http.StatusOK, "{", ErrTransient},
		{"empty title", http.StatusOK, `{}`, ErrTransient},
	} {
		t.Run(test.name, func(t *testing.T) {
			provider := &OEmbed{Client: stubClient{response: func(*http.Request) (*http.Response, error) {
				return response(test.code, test.body), nil
			}}}
			_, err := provider.Fetch(context.Background(), testID)
			if !errors.Is(err, test.want) {
				t.Errorf("error = %v, want %v", err, test.want)
			}
		})
	}
}

func TestYouTubeAPIFetchAndErrors(t *testing.T) {
	client := stubClient{response: func(request *http.Request) (*http.Response, error) {
		if request.URL.Query().Get("key") != "secret-key" {
			t.Error("missing API key query parameter")
		}
		return response(http.StatusOK, `{"items":[{"snippet":{"title":"API Title","channelTitle":"API Channel","thumbnails":{"high":{"url":"https://i.ytimg.com/vi/x/hq720.jpg"}}},"contentDetails":{"duration":"PT1H2M3S"},"status":{"embeddable":false}}]}`), nil
	}}
	provider := &YouTubeAPI{Key: "secret-key", Client: client}
	result, err := provider.Fetch(context.Background(), testID)
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if result.Title != "API Title" || result.DurationSeconds != 3723 || result.Embeddable {
		t.Errorf("result = %+v", result)
	}
	if seconds, err := ParseISODuration("PT3M32S"); err != nil || seconds != 212 {
		t.Errorf("ParseISODuration = %d, %v", seconds, err)
	}

	provider.Client = stubClient{response: func(*http.Request) (*http.Response, error) {
		return response(http.StatusBadRequest, `{"error":{"errors":[{"reason":"quotaExceeded"}],"message":"secret-key leaked here"}}`), nil
	}}
	_, err = provider.Fetch(context.Background(), testID)
	if !errors.Is(err, ErrTransient) {
		t.Errorf("quota error = %v, want transient", err)
	}
	if strings.Contains(err.Error(), "secret-key") {
		t.Errorf("API error leaked the key: %v", err)
	}
}

func TestCacheRoundTripCorruptionAndExpiry(t *testing.T) {
	dir := t.TempDir()
	cache := &Cache{Dir: dir, TTL: time.Hour, ErrorTTL: time.Minute, Logf: func(string, ...any) {}}
	if _, ok := cache.Load(testID, "oembed"); ok {
		t.Fatal("empty cache returned an entry")
	}

	cache.Save(testID, "oembed", Result{Title: "Cached", Embeddable: true})
	entry, ok := cache.Load(testID, "oembed")
	if !ok || entry.Result.Title != "Cached" {
		t.Fatalf("cache round trip failed: %+v, %t", entry, ok)
	}

	path := cache.cachePath(testID, "oembed")
	if err := os.WriteFile(path, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, ok := cache.Load(testID, "oembed"); ok {
		t.Fatal("corrupt cache entry was accepted")
	}

	oldPath := cache.cachePath(testID, "oembed")
	// Directly write an expired entry so the test does not depend on a sleep.
	expired := fmt.Sprintf(`{"schema":1,"provider":"oembed","fetchedAt":%q,"result":{"title":"Old"}}`, time.Now().Add(-2*time.Hour).Format(time.RFC3339Nano))
	if err := os.WriteFile(oldPath, []byte(expired), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, ok := cache.Load(testID, "oembed"); ok {
		t.Fatal("expired cache entry was accepted")
	}

	cache.SaveFailure(testID, "oembed", errors.New("nope"))
	if cached, ok := cache.Load(testID, "oembed"); !ok || cached.Error == "" {
		t.Fatalf("failure was not cached: %+v, %t", cached, ok)
	}
}

func TestServiceUsesProviderFallbackAndDedupes(t *testing.T) {
	primary := &countingProvider{name: "primary", err: fmt.Errorf("%w: down", ErrUnavailable)}
	fallback := &countingProvider{name: "fallback", result: Result{Title: "Fallback", Embeddable: true}}
	cache := &Cache{Dir: t.TempDir(), TTL: time.Hour, ErrorTTL: time.Minute}
	// A previously cached primary failure must not shadow a fallback success.
	cache.SaveFailure(testID, "primary", errors.New("old failure"))
	service := NewService([]Provider{primary, fallback}, cache, time.Second, func(string, ...any) {})

	entry := collection.Entry{ID: testID, Type: collection.TypeUnknown}
	var wait sync.WaitGroup
	for i := 0; i < 10; i++ {
		wait.Add(1)
		go func() {
			defer wait.Done()
			got := service.Get(context.Background(), entry)
			if !got.Available || got.Title != "Fallback" {
				t.Errorf("metadata = %+v", got)
			}
		}()
	}
	wait.Wait()
	if primary.calls.Load() != 1 || fallback.calls.Load() != 1 {
		t.Errorf("provider calls: primary=%d fallback=%d, want 1 each", primary.calls.Load(), fallback.calls.Load())
	}

	// A second call is served from the cache.
	service.Get(context.Background(), entry)
	if primary.calls.Load() != 1 || fallback.calls.Load() != 1 {
		t.Errorf("cache miss after successful fetch: primary=%d fallback=%d", primary.calls.Load(), fallback.calls.Load())
	}
	cached, ok := cache.Load(testID, "primary")
	if !ok || cached.Error != "" || cached.Result.Title != "Fallback" {
		t.Errorf("stale primary failure shadowed fallback success: %+v, %t", cached, ok)
	}
}

func TestServiceReturnsUnavailableWhenAllProvidersFail(t *testing.T) {
	provider := &countingProvider{name: "only", err: fmt.Errorf("%w: gone", ErrUnavailable)}
	service := NewService([]Provider{provider}, &Cache{Dir: t.TempDir(), TTL: time.Hour, ErrorTTL: time.Minute}, time.Second, func(string, ...any) {})
	got := service.Get(context.Background(), collection.Entry{ID: testID, Type: collection.TypeShort})
	if got.Available || got.Type != collection.TypeShort || got.WatchURL != WatchURL(testID) {
		t.Errorf("fallback metadata = %+v", got)
	}
	service.Get(context.Background(), collection.Entry{ID: testID})
	if provider.calls.Load() != 1 {
		t.Errorf("provider called %d times, want 1 (failure should be cached)", provider.calls.Load())
	}
}

func TestFormatDuration(t *testing.T) {
	for input, want := range map[int]string{0: "", 5: "0:05", 212: "3:32", 3723: "1:02:03"} {
		if got := FormatDuration(input); got != want {
			t.Errorf("FormatDuration(%d) = %q, want %q", input, got, want)
		}
	}
}

func TestOEmbedWithLiveTestServer(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("format") != "json" {
			t.Errorf("unexpected query: %s", r.URL.RawQuery)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"title":"Local","author_name":"Local Channel","thumbnail_url":"https://i.ytimg.com/vi/x/mqdefault.jpg"}`)
	}))
	defer server.Close()
	provider := NewOEmbed(server.Client())
	provider.Endpoint = server.URL
	result, err := provider.Fetch(context.Background(), testID)
	if err != nil || result.Title != "Local" {
		t.Fatalf("Fetch = %+v, %v", result, err)
	}
}

type countingProvider struct {
	name   string
	result Result
	err    error
	calls  atomic.Int64
}

func (p *countingProvider) Name() string { return p.name }

func (p *countingProvider) Fetch(context.Context, string) (Result, error) {
	p.calls.Add(1)
	return p.result, p.err
}
