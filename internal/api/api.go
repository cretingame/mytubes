// Package api exposes the read-only HTTP API and serves the built frontend.
package api

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/cretingame/mytubes/internal/collection"
	"github.com/cretingame/mytubes/internal/metadata"
)

// VideoView is the API representation of one collection entry.
type VideoView struct {
	ID       string            `json:"id"`
	Favorite bool              `json:"favorite"`
	Tags     []string          `json:"tags"`
	Metadata metadata.Metadata `json:"metadata"`
}

type errorPayload struct {
	Error apiError `json:"error"`
}

type apiError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// VideoList is the response body of GET /api/videos.
type VideoList struct {
	Videos []VideoView `json:"videos"`
	Count  int         `json:"count"`
}

// TagList is the response body of GET /api/tags.
type TagList struct {
	Tags []string `json:"tags"`
}

type healthResponse struct {
	Status           string `json:"status"`
	Videos           int    `json:"videos"`
	LastReload       string `json:"lastReload"`
	MetadataProvider string `json:"metadataProvider"`
}

// Handler is the read-only HTTP handler for MyTube.
type Handler struct {
	store        *collection.Store
	metadata     *metadata.Service
	staticDir    string
	providerName string
	timeout      time.Duration
	logf         func(format string, args ...any)
}

// New builds the HTTP handler.
func New(store *collection.Store, service *metadata.Service, staticDir, providerName string, timeout time.Duration) http.Handler {
	if timeout <= 0 {
		timeout = 15 * time.Second
	}
	handler := &Handler{
		store:        store,
		metadata:     service,
		staticDir:    staticDir,
		providerName: providerName,
		timeout:      timeout,
		logf:         log.Printf,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", handler.health)
	mux.HandleFunc("GET /api/videos", handler.listVideos)
	mux.HandleFunc("GET /api/videos/{id}", handler.getVideo)
	mux.HandleFunc("GET /api/tags", handler.listTags)
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "not_found", "unknown API endpoint")
	})
	mux.Handle("/", staticHandler(staticDir))

	return handler.wrap(mux)
}

func (h *Handler) wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), h.timeout)
		defer cancel()
		defer func() {
			if recovered := recover(); recovered != nil {
				h.logf("http: recovered from panic: %v", recovered)
				writeError(w, http.StatusInternalServerError, "internal_error", "internal server error")
			}
		}()
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (h *Handler) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, healthResponse{
		Status:           "ok",
		Videos:           len(h.store.Current().Videos),
		LastReload:       h.store.LastLoaded().UTC().Format(time.RFC3339),
		MetadataProvider: h.providerName,
	})
}

type filters struct {
	query     string
	favorite  *bool
	videoType collection.VideoType
	tag       string
	sort      string
}

func parseFilters(values map[string][]string) (filters, error) {
	first := func(name string) string {
		if items := values[name]; len(items) > 0 {
			return strings.TrimSpace(items[0])
		}
		return ""
	}

	result := filters{
		query:     strings.ToLower(first("q")),
		videoType: collection.VideoType(first("type")),
		tag:       strings.ToLower(first("tag")),
		sort:      first("sort"),
	}
	if result.sort == "" {
		result.sort = "recent"
	}
	if result.sort != "recent" && result.sort != "order" && result.sort != "title" {
		return filters{}, fmt.Errorf("sort must be recent, order or title")
	}
	if result.sort == "order" {
		result.sort = "recent"
	}
	if result.videoType != "" && result.videoType != collection.TypeVideo &&
		result.videoType != collection.TypeShort && result.videoType != collection.TypeUnknown {
		return filters{}, fmt.Errorf("type must be video, short or unknown")
	}
	if raw := first("favorite"); raw != "" {
		value, err := strconv.ParseBool(raw)
		if err != nil {
			return filters{}, fmt.Errorf("favorite must be true or false")
		}
		result.favorite = &value
	}
	return result, nil
}

func (h *Handler) listVideos(w http.ResponseWriter, r *http.Request) {
	criteria, err := parseFilters(r.URL.Query())
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_query", err.Error())
		return
	}

	current := h.store.Current()
	candidates := make([]collection.Entry, 0, len(current.Videos))
	for _, entry := range current.Videos {
		if !matchesFacets(entry, criteria) {
			continue
		}
		candidates = append(candidates, entry)
	}
	metadatas := h.metadata.GetMany(r.Context(), candidates)
	views := make([]VideoView, 0, len(candidates))
	for index, entry := range candidates {
		view := newView(entry, metadatas[index])
		if criteria.query != "" && !matchesQuery(view, criteria.query) {
			continue
		}
		views = append(views, view)
	}
	if criteria.sort == "title" {
		sort.SliceStable(views, func(i, j int) bool {
			return titleKey(views[i]) < titleKey(views[j])
		})
	}
	writeJSON(w, http.StatusOK, VideoList{Videos: views, Count: len(views)})
}

func titleKey(view VideoView) string {
	title := strings.ToLower(strings.TrimSpace(view.Metadata.Title))
	if title == "" {
		title = strings.ToLower(view.ID)
	}
	return title
}

func matchesFacets(entry collection.Entry, criteria filters) bool {
	if criteria.favorite != nil && entry.Favorite != *criteria.favorite {
		return false
	}
	if criteria.videoType != "" && entry.Type != criteria.videoType {
		return false
	}
	if criteria.tag != "" && !containsTag(entry.Tags, criteria.tag) {
		return false
	}
	return true
}

func matchesQuery(view VideoView, query string) bool {
	if strings.Contains(strings.ToLower(view.ID), query) {
		return true
	}
	if strings.Contains(strings.ToLower(view.Metadata.Title), query) {
		return true
	}
	if strings.Contains(strings.ToLower(view.Metadata.Channel), query) {
		return true
	}
	for _, tag := range view.Tags {
		if strings.Contains(strings.ToLower(tag), query) {
			return true
		}
	}
	return false
}

func containsTag(tags []string, wanted string) bool {
	for _, tag := range tags {
		if strings.ToLower(tag) == wanted {
			return true
		}
	}
	return false
}

func (h *Handler) getVideo(w http.ResponseWriter, r *http.Request) {
	id, _, err := collection.NormalizeID(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_id", "invalid YouTube video ID")
		return
	}
	entry, ok := h.store.Current().ByID(id)
	if !ok {
		writeError(w, http.StatusNotFound, "not_found", "video is not in the collection")
		return
	}
	view := newView(entry, h.metadata.Get(r.Context(), entry))
	writeJSON(w, http.StatusOK, view)
}

func (h *Handler) listTags(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, TagList{Tags: h.store.Current().Tags()})
}

func newView(entry collection.Entry, view metadata.Metadata) VideoView {
	tags := entry.Tags
	if tags == nil {
		tags = []string{}
	}
	return VideoView{ID: entry.ID, Favorite: entry.Favorite, Tags: tags, Metadata: view}
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		log.Printf("http: write JSON response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, errorPayload{Error: apiError{Code: code, Message: message}})
}

// staticHandler serves the built frontend and falls back to index.html for
// client-side routes. When the frontend has not been built it returns a helpful
// plain-text page instead of an opaque 404.
func staticHandler(dir string) http.Handler {
	fileServer := http.FileServer(http.Dir(dir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		clean := path.Clean("/" + r.URL.Path)
		candidate := filepath.Join(dir, filepath.FromSlash(strings.TrimPrefix(clean, "/")))
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			fileServer.ServeHTTP(w, r)
			return
		}
		indexPath := filepath.Join(dir, "index.html")
		if _, err := os.Stat(indexPath); err != nil {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.WriteHeader(http.StatusOK)
			fmt.Fprintln(w, "MyTube frontend is not built yet. Run 'npm run build' in web/, or set MYTUBE_STATIC_DIR.")
			return
		}
		// ServeFile avoids FileServer's /index.html -> ./ redirect, which would
		// break client-side routes.
		http.ServeFile(w, r, indexPath)
	})
}
