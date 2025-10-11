package parser

import (
	"net/url"
	"path"
	"path/filepath"
	"strings"
)

// URLFilename returns the last path segment (file name) from a URL string.
// It ignores query parameters and fragments.
// If the URL has no path segment, it returns an empty string.
func URLFilename(rawURL string) string {
	if u, err := url.Parse(rawURL); err == nil {
		base := path.Base(u.Path)
		if base == "." || base == "/" {
			return ""
		}
		return base
	}

	// Fallback: best effort if it's not a valid URL
	base := path.Base(rawURL)
	if i := strings.IndexAny(base, "?#"); i >= 0 {
		base = base[:i]
	}
	if base == "." || base == "/" {
		return ""
	}
	return base
}

// PathFilename returns the file name from a filesystem path
// using the correct path separator for the current OS.
func PathFilename(givenPath string) string {
	return filepath.Base(givenPath)
}