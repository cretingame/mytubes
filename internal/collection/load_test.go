package collection

import (
	"strings"
	"testing"
)

func TestParseValidCollectionAndDefaults(t *testing.T) {
	input := []byte(`
videos:
  - id: dQw4w9WgXcQ
  - id: https://www.youtube.com/watch?v=abcdefghijk
    favorite: true
    tags:
      - music
      - "  e-learning  "
`)
	got, err := Parse(input)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(got.Videos) != 2 {
		t.Fatalf("got %d videos, want 2", len(got.Videos))
	}
	first := got.Videos[0]
	if first.Favorite || first.Tags == nil || len(first.Tags) != 0 {
		t.Errorf("defaults not applied: %+v", first)
	}
	if first.ID != "dQw4w9WgXcQ" || first.Type != TypeUnknown {
		t.Errorf("first entry = %+v", first)
	}
	second := got.Videos[1]
	if second.ID != "abcdefghijk" || !second.Favorite || second.Type != TypeUnknown {
		t.Errorf("second entry = %+v", second)
	}
	if len(second.Tags) != 2 || second.Tags[1] != "e-learning" {
		t.Errorf("tags = %q, want trimmed values", second.Tags)
	}
	if err := Validate(got); err != nil {
		t.Errorf("Validate: %v", err)
	}
}

func TestParseShortsURLHint(t *testing.T) {
	for _, input := range []string{
		"videos:\n  - id: https://www.youtube.com/shorts/abcdefghijk\n",
		"videos:\n  - id: https://youtube.com/shorts/abcdefghijk?feature=share\n",
	} {
		got, err := Parse([]byte(input))
		if err != nil {
			t.Fatalf("Parse(%q): %v", input, err)
		}
		if got.Videos[0].ID != "abcdefghijk" || got.Videos[0].Type != TypeShort {
			t.Errorf("got %+v, want normalized short", got.Videos[0])
		}
	}
}

func TestParseRejectsInvalidCollections(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"missing videos", `{}`, "videos"},
		{"null videos", `videos: null`, "videos"},
		{"unknown field", "videos:\n  - id: dQw4w9WgXcQ\n    title: nope\n", "title"},
		{"duplicate id", "videos:\n  - id: dQw4w9WgXcQ\n  - id: dQw4w9WgXcQ\n", "duplicate"},
		{"normalized duplicate", "videos:\n  - id: dQw4w9WgXcQ\n  - id: https://youtu.be/dQw4w9WgXcQ\n", "duplicate"},
		{"invalid id", "videos:\n  - id: too-short\n", "invalid"},
		{"empty id", "videos:\n  - id: \"\"\n", "empty"},
		{"empty tag", "videos:\n  - id: dQw4w9WgXcQ\n    tags: [\"  \"]\n", "empty"},
		{"duplicate tag", "videos:\n  - id: dQw4w9WgXcQ\n    tags: [music, music]\n", "duplicate tag"},
		{"bad favorite", "videos:\n  - id: dQw4w9WgXcQ\n    favorite: \"definitely\"\n", "cannot unmarshal"},
		{"multiple documents", "videos: []\n---\nvideos: []\n", "single document"},
		{"malformed yaml", "videos: [\n", "invalid YAML"},
		{"duplicate yaml key", "videos: []\nvideos: []\n", "already defined"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := Parse([]byte(test.input))
			if err == nil {
				t.Fatalf("Parse succeeded, want error containing %q", test.want)
			}
			if !strings.Contains(strings.ToLower(err.Error()), strings.ToLower(test.want)) {
				t.Errorf("error = %q, want substring %q", err, test.want)
			}
		})
	}
}

func TestNormalizeID(t *testing.T) {
	tests := []struct {
		input string
		id    string
		kind  VideoType
		ok    bool
	}{
		{"dQw4w9WgXcQ", "dQw4w9WgXcQ", TypeUnknown, true},
		{" https://youtu.be/dQw4w9WgXcQ ", "dQw4w9WgXcQ", TypeUnknown, true},
		{"http://www.youtube.com/watch?v=dQw4w9WgXcQ&t=10", "dQw4w9WgXcQ", TypeUnknown, true},
		{"https://www.youtube.com/embed/dQw4w9WgXcQ", "dQw4w9WgXcQ", TypeUnknown, true},
		{"https://www.youtube.com/live/dQw4w9WgXcQ?si=abc123", "dQw4w9WgXcQ", TypeUnknown, true},
		{"https://m.youtube.com/shorts/dQw4w9WgXcQ", "dQw4w9WgXcQ", TypeShort, true},
		{"https://example.com/watch?v=dQw4w9WgXcQ", "", TypeUnknown, false},
		{"ftp://youtube.com/watch?v=dQw4w9WgXcQ", "", TypeUnknown, false},
		{"https://youtube.com/playlist?list=abc", "", TypeUnknown, false},
		{"../dQw4w9Wg", "", TypeUnknown, false},
	}
	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			id, kind, err := NormalizeID(test.input)
			if (err == nil) != test.ok {
				t.Fatalf("NormalizeID(%q) error = %v, want ok=%t", test.input, err, test.ok)
			}
			if id != test.id || kind != test.kind {
				t.Errorf("got (%q, %q), want (%q, %q)", id, kind, test.id, test.kind)
			}
		})
	}
}

func TestCollectionTagsSortedAndUnique(t *testing.T) {
	collection := &Collection{Videos: []Entry{
		{ID: "aaaaaaaaaaa", Tags: []string{"zebra", "music"}},
		{ID: "bbbbbbbbbbb", Tags: []string{"music", "alpha"}},
	}}
	got := collection.Tags()
	want := []string{"alpha", "music", "zebra"}
	if len(got) != len(want) {
		t.Fatalf("got %q, want %q", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %q, want %q", got, want)
		}
	}
}
