package crawler

import (
	"crypto/sha256"
	"fmt"
	"io"
	"mime"
	"net/url"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/devsolux/go-clone/internal/module/file"
)

var invalidFilename = regexp.MustCompile(`[^a-zA-Z0-9._-]+`)

func (s assetStore) download(dir string, target *url.URL) (string, error) {
	resp, err := s.fetch(target)
	if err != nil {
		return "", err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("unexpected HTTP status %s", resp.Status)
	}

	filename := assetFilename(dir, target, resp.Header.Get("Content-Type"))
	name := path.Join(dir, filename)
	if s.filenames[strings.ToLower(name)] {
		ext := path.Ext(filename)
		stem := strings.TrimSuffix(filename, ext)
		digest := sha256.Sum256([]byte(target.String()))
		for suffix := 1; s.filenames[strings.ToLower(name)]; suffix++ {
			name = path.Join(dir, fmt.Sprintf("%s-%x-%d%s", stem, digest[:8], suffix, ext))
		}
	}
	if err := file.Write(s.project, filepath.FromSlash(name), func(w io.Writer) error {
		_, err := io.Copy(w, resp.Body)
		return err
	}); err != nil {
		return "", err
	}
	s.filenames[strings.ToLower(name)] = true
	return name, nil
}

func assetFilename(dir string, target *url.URL, contentType string) string {
	segment, _ := url.PathUnescape(path.Base(target.EscapedPath()))
	filename := strings.Trim(invalidFilename.ReplaceAllString(segment, "_"), ".")
	if filename == "" || segment == "/" {
		filename = "asset"
	}
	ext := path.Ext(filename)
	if ext == "" && dir == "imgs" {
		mediaType, _, _ := mime.ParseMediaType(contentType)
		if strings.HasPrefix(mediaType, "image/") {
			if extensions, _ := mime.ExtensionsByType(mediaType); len(extensions) > 0 {
				filename += extensions[0]
			}
		}
	}
	if dir == "css" && !strings.EqualFold(ext, ".css") {
		filename += ".css"
	}
	if dir == "js" && !strings.EqualFold(ext, ".js") && !strings.EqualFold(ext, ".mjs") {
		filename += ".js"
	}
	ext = path.Ext(filename)
	stem := strings.TrimSuffix(filename, ext)
	filename = stem[:min(len(stem), 100)] + ext[:min(len(ext), 16)]
	if !filepath.IsLocal(filename) {
		filename = "_" + filename
	}
	return filename
}
