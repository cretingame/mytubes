package api_test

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

	"github.com/cretingame/mytubes/internal/api"
	"github.com/cretingame/mytubes/internal/collection"
	"github.com/cretingame/mytubes/internal/metadata"
)

const fixture = `
videos:
  - id: aaaaaaaaaaa
    favorite: true
    tags: [music, "folk"]
  - id: https://www.youtube.com/shorts/bbbbbbbbbbb
    tags: [shorts]
  - id: ccccccccccc
    tags: [music, tutorial]
`

type stubProvider struct{}

func (stubProvider) Name() string { return "stub" }

func (stubProvider) Fetch(_ context.Context, id string) (metadata.Result, error) {
	return metadata.Result{Title: "Title " + id, Channel: "Channel", ThumbnailURL: "https://i.ytimg.com/vi/" + id + "/hqdefault.jpg", Embeddable: true}, nil
}

func newTestHandler(t *testing.T, staticDir string) http.Handler {
	return newTestHandlerWithProviders(t, staticDir, []metadata.Provider{stubProvider{}})
}

func newTestHandlerWithProviders(t *testing.T, staticDir string, providers []metadata.Provider) http.Handler {
	t.Helper()
	path := filepath.Join(t.TempDir(), "videos.yaml")
	if err := os.WriteFile(path, []byte(fixture), 0o644); err != nil {
		t.Fatal(err)
	}
	store, err := collection.NewStore(path, time.Hour, time.Hour, nil)
	if err != nil {
		t.Fatal(err)
	}
	service := metadata.NewService(
		providers,
		&metadata.Cache{Dir: t.TempDir(), TTL: time.Hour, ErrorTTL: time.Minute},
		time.Second,
		nil,
	)
	providerName := "stub"
	if len(providers) == 0 {
		providerName = "none"
	}
	return api.New(store, service, staticDir, providerName, time.Second)
}

func request(t *testing.T, handler http.Handler, target string) *httptest.ResponseRecorder {
	t.Helper()
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, target, nil))
	return recorder
}

func decode[T any](t *testing.T, recorder *httptest.ResponseRecorder) T {
	t.Helper()
	var result T
	if err := json.NewDecoder(recorder.Body).Decode(&result); err != nil {
		t.Fatalf("decode response %q: %v", recorder.Body.String(), err)
	}
	return result
}

func TestHealth(t *testing.T) {
	recorder := request(t, newTestHandler(t, ""), "/api/health")
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d", recorder.Code)
	}
	body := decode[struct {
		Status           string `json:"status"`
		Videos           int    `json:"videos"`
		MetadataProvider string `json:"metadataProvider"`
	}](t, recorder)
	if body.Status != "ok" || body.Videos != 3 || body.MetadataProvider != "stub" {
		t.Errorf("health = %+v", body)
	}
}

func TestListVideosFiltersAndSort(t *testing.T) {
	handler := newTestHandler(t, "")
	tests := []struct {
		name   string
		query  string
		wantID []string
	}{
		{"all", "/api/videos", []string{"aaaaaaaaaaa", "bbbbbbbbbbb", "ccccccccccc"}},
		{"favourites", "/api/videos?favorite=true", []string{"aaaaaaaaaaa"}},
		{"not favourites", "/api/videos?favorite=false", []string{"bbbbbbbbbbb", "ccccccccccc"}},
		{"shorts", "/api/videos?type=short", []string{"bbbbbbbbbbb"}},
		{"unknown videos", "/api/videos?type=unknown", []string{"aaaaaaaaaaa", "ccccccccccc"}},
		{"tag", "/api/videos?tag=music", []string{"aaaaaaaaaaa", "ccccccccccc"}},
		{"search title", "/api/videos?q=title%20ccccccccccc", []string{"ccccccccccc"}},
		{"search tag", "/api/videos?q=folk", []string{"aaaaaaaaaaa"}},
		{"title sort", "/api/videos?sort=title", []string{"aaaaaaaaaaa", "bbbbbbbbbbb", "ccccccccccc"}},
		{"combined", "/api/videos?tag=music&favorite=true", []string{"aaaaaaaaaaa"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			recorder := request(t, handler, test.query)
			if recorder.Code != http.StatusOK {
				t.Fatalf("status = %d, body = %s", recorder.Code, recorder.Body)
			}
			body := decode[api.VideoList](t, recorder)
			if body.Count != len(test.wantID) || len(body.Videos) != len(test.wantID) {
				t.Fatalf("count = %d, videos = %d, want %d", body.Count, len(body.Videos), len(test.wantID))
			}
			for i, want := range test.wantID {
				if body.Videos[i].ID != want {
					t.Errorf("video[%d] = %q, want %q", i, body.Videos[i].ID, want)
				}
			}
			for _, video := range body.Videos {
				if !video.Metadata.Available || video.Metadata.Title == "" || video.Metadata.EmbedURL == "" {
					t.Errorf("incomplete metadata: %+v", video.Metadata)
				}
			}
		})
	}
}

func TestListVideosInvalidQuery(t *testing.T) {
	handler := newTestHandler(t, "")
	for _, query := range []string{
		"/api/videos?favorite=maybe",
		"/api/videos?type=live",
		"/api/videos?sort=newest",
	} {
		recorder := request(t, handler, query)
		if recorder.Code != http.StatusBadRequest {
			t.Errorf("%s: status = %d, want 400", query, recorder.Code)
		}
		body := decode[struct {
			Error struct {
				Code    string `json:"code"`
				Message string `json:"message"`
			} `json:"error"`
		}](t, recorder)
		if body.Error.Code != "invalid_query" || body.Error.Message == "" {
			t.Errorf("%s: error = %+v", query, body.Error)
		}
	}
}

func TestGetVideo(t *testing.T) {
	handler := newTestHandler(t, "")
	recorder := request(t, handler, "/api/videos/aaaaaaaaaaa")
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d", recorder.Code)
	}
	video := decode[api.VideoView](t, recorder)
	if video.ID != "aaaaaaaaaaa" || !video.Favorite || len(video.Tags) != 2 {
		t.Errorf("video = %+v", video)
	}

	for _, test := range []struct {
		target string
		status int
	}{
		{"/api/videos/zzzzzzzzzzz", http.StatusNotFound},
		{"/api/videos/not-an-id", http.StatusBadRequest},
	} {
		recorder := request(t, handler, test.target)
		if recorder.Code != test.status {
			t.Errorf("%s: status = %d, want %d", test.target, recorder.Code, test.status)
		}
	}
}

func TestMetadataUnavailableStillListsVideo(t *testing.T) {
	handler := newTestHandlerWithProviders(t, "", nil)
	recorder := request(t, handler, "/api/videos")
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d", recorder.Code)
	}
	body := decode[api.VideoList](t, recorder)
	if body.Count != 3 {
		t.Fatalf("metadata failures removed entries: count = %d", body.Count)
	}
	for _, video := range body.Videos {
		if video.Metadata.Available || video.Metadata.Title != "" {
			t.Errorf("expected unavailable metadata: %+v", video.Metadata)
		}
		if video.Metadata.WatchURL != "https://www.youtube.com/watch?v="+video.ID {
			t.Errorf("missing YouTube fallback link: %+v", video.Metadata)
		}
		if video.Metadata.EmbedURL == "" {
			t.Errorf("missing embed URL: %+v", video.Metadata)
		}
	}
}

func TestTags(t *testing.T) {
	recorder := request(t, newTestHandler(t, ""), "/api/tags")
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d", recorder.Code)
	}
	body := decode[api.TagList](t, recorder)
	want := []string{"folk", "music", "shorts", "tutorial"}
	if len(body.Tags) != len(want) {
		t.Fatalf("tags = %q, want %q", body.Tags, want)
	}
	for i := range want {
		if body.Tags[i] != want[i] {
			t.Fatalf("tags = %q, want %q", body.Tags, want)
		}
	}
}

func TestUnknownAPIRouteReturnsJSON404(t *testing.T) {
	recorder := request(t, newTestHandler(t, ""), "/api/unknown")
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("status = %d", recorder.Code)
	}
	if !strings.Contains(recorder.Body.String(), "not_found") {
		t.Errorf("body = %s", recorder.Body)
	}
}

func TestStaticServingAndFallback(t *testing.T) {
	recorder := request(t, newTestHandler(t, ""), "/")
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), "frontend is not built") {
		t.Errorf("missing frontend response = %d %s", recorder.Code, recorder.Body)
	}

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("<html>MyTube</html>"), 0o644); err != nil {
		t.Fatal(err)
	}
	handler := newTestHandler(t, dir)
	for _, target := range []string{"/", "/some/client/route"} {
		recorder := request(t, handler, target)
		if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), "MyTube</html>") {
			t.Errorf("%s: status = %d, body = %s", target, recorder.Code, recorder.Body)
		}
	}
}
