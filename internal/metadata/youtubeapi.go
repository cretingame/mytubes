package metadata

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
)

// DefaultYouTubeAPIEndpoint is the YouTube Data API v3 videos.list endpoint.
const DefaultYouTubeAPIEndpoint = "https://www.googleapis.com/youtube/v3/videos"

var isoDuration = regexp.MustCompile(`^P(?:(\d+)D)?(?:T(?:(\d+)H)?(?:(\d+)M)?(?:(\d+)S)?)?$`)

// YouTubeAPI supplies title, channel, thumbnail, duration and embedding
// permission when the user configures an API key. It is optional: MyTube works
// with oEmbed alone, with less complete metadata.
type YouTubeAPI struct {
	Key      string
	Client   HTTPClient
	Endpoint string
}

// Name implements Provider. It never includes the API key.
func (p *YouTubeAPI) Name() string { return "youtube-data-api" }

// Fetch implements Provider.
func (p *YouTubeAPI) Fetch(ctx context.Context, id string) (Result, error) {
	if p.Key == "" {
		return Result{}, fmt.Errorf("%w: no YouTube API key configured", ErrUnavailable)
	}
	endpoint := p.Endpoint
	if endpoint == "" {
		endpoint = DefaultYouTubeAPIEndpoint
	}
	query := url.Values{}
	query.Set("part", "snippet,contentDetails,status")
	query.Set("id", id)
	query.Set("key", p.Key)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+"?"+query.Encode(), nil)
	if err != nil {
		return Result{}, fmt.Errorf("%w: build YouTube API request: %v", ErrUnavailable, err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", userAgent)

	response, err := p.Client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return Result{}, fmt.Errorf("%w: YouTube API request cancelled: %v", ErrTransient, ctx.Err())
		}
		return Result{}, fmt.Errorf("%w: YouTube API request: %v", ErrTransient, err)
	}
	defer response.Body.Close()

	body, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return Result{}, fmt.Errorf("%w: read YouTube API response: %v", ErrTransient, err)
	}
	if response.StatusCode != http.StatusOK {
		return Result{}, apiStatusError(response.StatusCode, body)
	}

	var payload struct {
		Items []struct {
			Snippet struct {
				Title        string `json:"title"`
				ChannelTitle string `json:"channelTitle"`
				Thumbnails   struct {
					Medium struct {
						URL string `json:"url"`
					} `json:"medium"`
					High struct {
						URL string `json:"url"`
					} `json:"high"`
				} `json:"thumbnails"`
			} `json:"snippet"`
			ContentDetails struct {
				Duration string `json:"duration"`
			} `json:"contentDetails"`
			Status struct {
				Embeddable bool `json:"embeddable"`
			} `json:"status"`
		} `json:"items"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return Result{}, fmt.Errorf("%w: malformed YouTube API response: %v", ErrTransient, err)
	}
	if len(payload.Items) == 0 {
		return Result{}, fmt.Errorf("%w: YouTube API has no entry for this video", ErrUnavailable)
	}
	item := payload.Items[0]
	thumbnail := item.Snippet.Thumbnails.High.URL
	if thumbnail == "" {
		thumbnail = item.Snippet.Thumbnails.Medium.URL
	}
	seconds, err := ParseISODuration(item.ContentDetails.Duration)
	if err != nil {
		seconds = 0 // Missing duration must not discard otherwise useful metadata.
	}
	if item.Snippet.Title == "" {
		return Result{}, fmt.Errorf("%w: YouTube API response has no title", ErrTransient)
	}
	return Result{
		Title:           item.Snippet.Title,
		Channel:         item.Snippet.ChannelTitle,
		ThumbnailURL:    thumbnail,
		DurationSeconds: seconds,
		Embeddable:      item.Status.Embeddable,
	}, nil
}

// ParseISODuration converts an ISO 8601 duration such as PT3M32S to seconds.
func ParseISODuration(value string) (int, error) {
	parts := isoDuration.FindStringSubmatch(value)
	if parts == nil {
		return 0, fmt.Errorf("invalid ISO 8601 duration %q", value)
	}
	total := 0
	factors := []int{86400, 3600, 60, 1}
	for index, factor := range factors {
		if parts[index+1] == "" {
			continue
		}
		number, err := strconv.Atoi(parts[index+1])
		if err != nil {
			return 0, fmt.Errorf("invalid ISO 8601 duration %q", value)
		}
		total += number * factor
	}
	return total, nil
}

func apiStatusError(status int, body []byte) error {
	// Never include the response body: it can echo the API key.
	var payload struct {
		Error struct {
			Errors []struct {
				Reason string `json:"reason"`
			} `json:"errors"`
		} `json:"error"`
	}
	reason := ""
	if json.Unmarshal(body, &payload) == nil && len(payload.Error.Errors) > 0 {
		reason = payload.Error.Errors[0].Reason
	}
	switch status {
	case http.StatusBadRequest, http.StatusNotFound, http.StatusForbidden:
		if reason == "quotaExceeded" || reason == "rateLimitExceeded" || reason == "userRateLimitExceeded" {
			return fmt.Errorf("%w: YouTube API %s", ErrTransient, reason)
		}
		return fmt.Errorf("%w: YouTube API returned HTTP %d (%s)", ErrUnavailable, status, reason)
	default:
		return fmt.Errorf("%w: YouTube API returned HTTP %d (%s)", ErrTransient, status, reason)
	}
}
