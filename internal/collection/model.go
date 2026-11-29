// Package collection defines the YAML-backed collection model and its
// validation. The generated page is built from a validated, immutable copy.
package collection

import "sort"

// VideoType is a display classification. It is never a manually maintained
// YAML field: the only reliable local signal is a /shorts/ URL supplied as the
// entry id, otherwise the type stays unknown.
type VideoType string

const (
	TypeVideo   VideoType = "video"
	TypeShort   VideoType = "short"
	TypeUnknown VideoType = "unknown"
)

// Entry is one validated collection entry.
type Entry struct {
	// ID is always the normalized 11-character YouTube video ID.
	ID string `json:"id"`
	// Favorite is the user's manually maintained favourite flag.
	Favorite bool `json:"favorite"`
	// Tags are user-maintained tags. Always non-nil after validation.
	Tags []string `json:"tags"`
	// Type is derived from the optional URL form of the id field.
	Type VideoType `json:"-"`
}

// Collection is the complete validated collection.
type Collection struct {
	Videos []Entry `json:"videos"`
}

// ByID returns an entry and whether it exists.
func (c *Collection) ByID(id string) (Entry, bool) {
	if c == nil {
		return Entry{}, false
	}
	for _, video := range c.Videos {
		if video.ID == id {
			return video, true
		}
	}
	return Entry{}, false
}

// Tags returns a sorted list of unique tags across the collection.
func (c *Collection) Tags() []string {
	if c == nil {
		return []string{}
	}
	seen := make(map[string]struct{})
	for _, video := range c.Videos {
		for _, tag := range video.Tags {
			seen[tag] = struct{}{}
		}
	}
	tags := make([]string, 0, len(seen))
	for tag := range seen {
		tags = append(tags, tag)
	}
	sort.Strings(tags)
	return tags
}
