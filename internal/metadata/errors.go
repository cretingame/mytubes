package metadata

import "errors"

var (
	// ErrUnavailable means the video has no retrievable metadata (private,
	// deleted, region-restricted, etc.). Retrying quickly is not useful.
	ErrUnavailable = errors.New("metadata unavailable")
	// ErrTransient means the failure may succeed later (network error, timeout,
	// rate limit, server error).
	ErrTransient = errors.New("temporary metadata failure")
)
