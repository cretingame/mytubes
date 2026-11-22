package collection

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

var bareVideoID = regexp.MustCompile(`^[A-Za-z0-9_-]{11}$`)

// NormalizeID accepts either a bare 11-character YouTube video ID or a
// YouTube URL and returns the normalized ID plus a derived type hint.
//
// Only a /shorts/ URL is treated as a reliable Shorts signal. A bare ID or a
// /watch/ URL is classified as unknown because YouTube also serves Shorts from
// watch URLs and the ID itself carries no type information.
func NormalizeID(raw string) (string, VideoType, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return "", TypeUnknown, fmt.Errorf("must not be empty")
	}
	if bareVideoID.MatchString(value) {
		return value, TypeUnknown, nil
	}

	parsed, err := url.Parse(value)
	if err != nil || parsed.Scheme == "" || parsed.Hostname() == "" {
		return "", TypeUnknown, fmt.Errorf("invalid YouTube video ID or URL %q", value)
	}
	if parsed.Scheme != "https" && parsed.Scheme != "http" {
		return "", TypeUnknown, fmt.Errorf("URL scheme must be http or https")
	}

	host := strings.ToLower(parsed.Hostname())
	var candidate string
	videoType := TypeUnknown

	switch host {
	case "youtu.be", "www.youtu.be":
		candidate = strings.Trim(parsed.Path, "/")
	case "youtube.com", "www.youtube.com", "m.youtube.com", "music.youtube.com",
		"youtube-nocookie.com", "www.youtube-nocookie.com":
		path := strings.Trim(parsed.Path, "/")
		switch {
		case strings.HasPrefix(path, "shorts/"):
			candidate = strings.TrimPrefix(path, "shorts/")
			videoType = TypeShort
		case path == "watch":
			candidate = parsed.Query().Get("v")
		case strings.HasPrefix(path, "embed/"), strings.HasPrefix(path, "v/"),
			strings.HasPrefix(path, "live/"):
			candidate = strings.SplitN(path, "/", 2)[1]
		default:
			return "", TypeUnknown, fmt.Errorf("unsupported YouTube URL path in %q", value)
		}
	default:
		return "", TypeUnknown, fmt.Errorf("host %q is not a YouTube host", host)
	}

	candidate = strings.Trim(candidate, "/")
	if !bareVideoID.MatchString(candidate) {
		return "", TypeUnknown, fmt.Errorf("invalid YouTube video ID in %q", value)
	}
	return candidate, videoType, nil
}
