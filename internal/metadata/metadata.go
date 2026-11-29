// Package metadata retrieves and caches derived video information. Metadata
// is never the source of truth: a failure only degrades the display of a
// collection entry, it never removes the entry.
package metadata

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/cretingame/mytubes/internal/collection"
)

const (
	maxTitleLength   = 300
	maxChannelLength = 200
)

// Result is the provider-independent subset of metadata that can be fetched
// for a video. Empty fields mean "not supplied by this provider".
type Result struct {
	Title           string `json:"title,omitempty"`
	Channel         string `json:"channel,omitempty"`
	ThumbnailURL    string `json:"thumbnailUrl,omitempty"`
	DurationSeconds int    `json:"durationSeconds,omitempty"`
	Embeddable      bool   `json:"embeddable"`
}

// Provider retrieves metadata for one normalized video ID. Implementations
// must respect ctx and must never assume the video still exists.
type Provider interface {
	Name() string
	Fetch(ctx context.Context, id string) (Result, error)
}

// Metadata is the snapshot representation of derived video information.
type Metadata struct {
	Available       bool                 `json:"available"`
	Title           string               `json:"title"`
	Channel         string               `json:"channel"`
	ThumbnailURL    string               `json:"thumbnailUrl"`
	DurationSeconds int                  `json:"durationSeconds"`
	DurationLabel   string               `json:"durationLabel"`
	Type            collection.VideoType `json:"type"`
	WatchURL        string               `json:"watchUrl"`
	EmbedURL        string               `json:"embedUrl"`
	Embeddable      bool                 `json:"embeddable"`
}

// Unavailable builds the fallback view used when no metadata could be fetched.
// The video remains visible with its ID and a link to YouTube.
func Unavailable(id string, videoType collection.VideoType) Metadata {
	return Metadata{
		Available:  false,
		Type:       videoType,
		WatchURL:   WatchURL(id),
		EmbedURL:   EmbedURL(id),
		Embeddable: true,
	}
}

// Build converts a provider result into the snapshot representation. External
// data is normalized and bounded before it is exposed to the frontend.
func Build(id string, videoType collection.VideoType, result Result, available bool) Metadata {
	metadata := Unavailable(id, videoType)
	metadata.Available = available
	metadata.Title = cleanText(result.Title, maxTitleLength)
	metadata.Channel = cleanText(result.Channel, maxChannelLength)
	metadata.ThumbnailURL = safeThumbnailURL(result.ThumbnailURL)
	metadata.DurationSeconds = result.DurationSeconds
	if result.DurationSeconds > 0 {
		metadata.DurationLabel = FormatDuration(result.DurationSeconds)
	}
	metadata.Embeddable = result.Embeddable
	return metadata
}

// WatchURL builds a validated watch URL from a normalized video ID.
func WatchURL(id string) string {
	return "https://www.youtube.com/watch?v=" + url.QueryEscape(id)
}

// EmbedURL builds the supported privacy-enhanced embed URL.
func EmbedURL(id string) string {
	return "https://www.youtube-nocookie.com/embed/" + id
}

// FormatDuration renders seconds as H:MM:SS or M:SS.
func FormatDuration(seconds int) string {
	if seconds <= 0 {
		return ""
	}
	hours := seconds / 3600
	minutes := (seconds % 3600) / 60
	secs := seconds % 60
	if hours > 0 {
		return fmt.Sprintf("%d:%02d:%02d", hours, minutes, secs)
	}
	return fmt.Sprintf("%d:%02d", minutes, secs)
}

func cleanText(value string, limit int) string {
	value = strings.TrimSpace(value)
	// Control characters have no place in titles or channel names and can be
	// used to obscure text in the UI.
	value = strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return -1
		}
		return r
	}, value)
	if len(value) > limit {
		value = value[:limit]
	}
	return value
}

func safeThumbnailURL(raw string) string {
	if raw == "" {
		return ""
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme != "https" || parsed.Host == "" {
		return ""
	}
	return parsed.String()
}
