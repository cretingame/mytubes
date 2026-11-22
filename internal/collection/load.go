package collection

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	maxTagsPerEntry = 64
	maxTagLength    = 64
)

type rawCollection struct {
	Videos *[]rawEntry `yaml:"videos"`
}

type rawEntry struct {
	ID       string   `yaml:"id"`
	Favorite bool     `yaml:"favorite"`
	Tags     []string `yaml:"tags"`
}

// Parse parses and validates a complete YAML collection.
//
// Unknown fields, malformed entries and duplicate video IDs are hard errors so
// that a mistyped collection can never be silently ignored.
func Parse(data []byte) (*Collection, error) {
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)

	var raw rawCollection
	if err := decoder.Decode(&raw); err != nil {
		return nil, fmt.Errorf("invalid YAML: %w", err)
	}
	// Reject multiple YAML documents: only one collection is meaningful.
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		if err == nil {
			return nil, fmt.Errorf("invalid YAML: expected a single document")
		}
		return nil, fmt.Errorf("invalid YAML: %w", err)
	}
	if raw.Videos == nil {
		return nil, fmt.Errorf("videos: required field is missing or null")
	}

	result := &Collection{Videos: make([]Entry, 0, len(*raw.Videos))}
	byID := make(map[string]int, len(*raw.Videos))
	for index, item := range *raw.Videos {
		id, videoType, err := NormalizeID(item.ID)
		if err != nil {
			return nil, fmt.Errorf("videos[%d].id: %w", index, err)
		}
		if previous, exists := byID[id]; exists {
			return nil, fmt.Errorf("videos[%d].id: duplicate video ID %q (first seen at videos[%d])", index, id, previous)
		}
		byID[id] = index

		tags, err := normalizeTags(item.Tags)
		if err != nil {
			return nil, fmt.Errorf("videos[%d].tags: %w", index, err)
		}
		result.Videos = append(result.Videos, Entry{
			ID:       id,
			Favorite: item.Favorite,
			Tags:     tags,
			Type:     videoType,
		})
	}
	return result, nil
}

// Validate checks that an already parsed collection is structurally sound.
// It is used after in-memory construction (for example in tests) and by Parse.
func Validate(collection *Collection) error {
	if collection == nil {
		return fmt.Errorf("collection is nil")
	}
	seen := make(map[string]int, len(collection.Videos))
	for index, video := range collection.Videos {
		id, _, err := NormalizeID(video.ID)
		if err != nil {
			return fmt.Errorf("videos[%d].id: %w", index, err)
		}
		if video.ID != id {
			return fmt.Errorf("videos[%d].id: must be a normalized YouTube video ID %q", index, id)
		}
		if previous, exists := seen[id]; exists {
			return fmt.Errorf("videos[%d].id: duplicate video ID %q (first seen at videos[%d])", index, id, previous)
		}
		seen[id] = index
		if video.Tags == nil {
			return fmt.Errorf("videos[%d].tags: must not be nil", index)
		}
		if _, err := normalizeTags(video.Tags); err != nil {
			return fmt.Errorf("videos[%d].tags: %w", index, err)
		}
	}
	return nil
}

func normalizeTags(tags []string) ([]string, error) {
	if len(tags) > maxTagsPerEntry {
		return nil, fmt.Errorf("too many tags (maximum %d)", maxTagsPerEntry)
	}
	result := make([]string, 0, len(tags))
	seen := make(map[string]struct{}, len(tags))
	for _, tag := range tags {
		tag = strings.TrimSpace(tag)
		if tag == "" {
			return nil, fmt.Errorf("tags must not be empty or whitespace only")
		}
		if len(tag) > maxTagLength {
			return nil, fmt.Errorf("tag %q is too long (maximum %d characters)", tag, maxTagLength)
		}
		if _, exists := seen[tag]; exists {
			return nil, fmt.Errorf("duplicate tag %q", tag)
		}
		seen[tag] = struct{}{}
		result = append(result, tag)
	}
	return result, nil
}
