package parser

import (
	"net/url"
	"path"
	"strings"
)

// URLExtension returns the file extension (including the leading dot) from the URL's path.
// It ignores query strings and fragments. Returns an empty string if none.
func URLExtension(rawURL string) string {
	if u, err := url.Parse(rawURL); err == nil && u != nil {
		ext := path.Ext(u.Path)
		if ext == "." {
			return ""
		}
		return ext
	}

	// Fallback for non-URL strings: strip query/fragment and compute ext
	trimmed := rawURL
	if i := strings.IndexAny(trimmed, "?#"); i != -1 {
		trimmed = trimmed[:i]
	}
	ext := path.Ext(trimmed)
	if ext == "." {
		return ""
	}
	return ext
}