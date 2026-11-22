package metadata

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

// DefaultOEmbedEndpoint is YouTube's public oEmbed endpoint.
const DefaultOEmbedEndpoint = "https://www.youtube.com/oembed"

// HTTPClient is the subset of http.Client used by providers, so tests can
// inject a deterministic transport.
type HTTPClient interface {
	Do(*http.Request) (*http.Response, error)
}

// OEmbed provides title, author and thumbnail using YouTube's oEmbed endpoint.
// It does not supply duration or a reliable Shorts classification.
type OEmbed struct {
	Client   HTTPClient
	Endpoint string
}

// NewOEmbed creates an oEmbed provider using the supplied HTTP client.
func NewOEmbed(client HTTPClient) *OEmbed {
	return &OEmbed{Client: client, Endpoint: DefaultOEmbedEndpoint}
}

// Name implements Provider.
func (p *OEmbed) Name() string { return "oembed" }

// Fetch implements Provider.
func (p *OEmbed) Fetch(ctx context.Context, id string) (Result, error) {
	endpoint := p.Endpoint
	if endpoint == "" {
		endpoint = DefaultOEmbedEndpoint
	}
	target := endpoint + "?format=json&url=" + url.QueryEscape(WatchURL(id))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return Result{}, fmt.Errorf("%w: build oEmbed request: %v", ErrUnavailable, err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", userAgent)

	response, err := p.Client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return Result{}, fmt.Errorf("%w: oEmbed request cancelled: %v", ErrTransient, ctx.Err())
		}
		return Result{}, fmt.Errorf("%w: oEmbed request: %v", ErrTransient, err)
	}
	defer response.Body.Close()

	switch {
	case response.StatusCode == http.StatusOK:
	case response.StatusCode == http.StatusBadRequest ||
		response.StatusCode == http.StatusNotFound ||
		response.StatusCode == http.StatusGone:
		return Result{}, fmt.Errorf("%w: oEmbed returned HTTP %d", ErrUnavailable, response.StatusCode)
	default:
		return Result{}, fmt.Errorf("%w: oEmbed returned HTTP %d", ErrTransient, response.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return Result{}, fmt.Errorf("%w: read oEmbed response: %v", ErrTransient, err)
	}
	var payload struct {
		Title        string `json:"title"`
		AuthorName   string `json:"author_name"`
		ThumbnailURL string `json:"thumbnail_url"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return Result{}, fmt.Errorf("%w: malformed oEmbed response: %v", ErrTransient, err)
	}
	if payload.Title == "" {
		return Result{}, fmt.Errorf("%w: oEmbed response has no title", ErrTransient)
	}
	return Result{
		Title:        payload.Title,
		Channel:      payload.AuthorName,
		ThumbnailURL: payload.ThumbnailURL,
		// oEmbed cannot tell us whether embedding is allowed.
		Embeddable: true,
	}, nil
}

const userAgent = "MyTube/1.0 (self-hosted read-only library)"
