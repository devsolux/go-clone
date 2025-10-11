package html

import (
	"os"
	"strings"
)

// Format parses the input HTML string, formats it and returns the result.
func Format(s string) string {
	return parse(strings.NewReader(s)).html()
}

// FormatFile formats the HTML file at filePath in place.
// It preserves the file's existing permission bits.
func FormatFile(filePath string) error {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}

	formatted := Format(string(data))

	// If unchanged, avoid write to preserve mtime
	if formatted == string(data) {
		return nil
	}

	mode := os.FileMode(0644)
	if fi, err := os.Stat(filePath); err == nil {
		mode = fi.Mode().Perm()
	}

	return os.WriteFile(filePath, []byte(formatted), mode)
}

// FormatHTML formats the HTML file at the given path in place.
// Deprecated: use FormatFile. This function panics on error to match
// the original behavior.
func FormatHTML(filePath string) {
	if err := FormatFile(filePath); err != nil {
		panic(err)
	}
}