package crawler

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"github.com/devsolux/go-clone/internal/module/parser"
)

// file extension map for directing files to their proper directory in O(1) time
var (
	extensionDir = map[string]string{
		".css":  "css",
		".js":   "js",
		".jpg":  "imgs",
		".jpeg": "imgs",
		".gif":  "imgs",
		".png":  "imgs",
		".svg":  "imgs",
	}
)

// Extractor visits a link determines if its a page or sublink
// downloads the contents to a correct directory in project folder
func Extractor(link string, projectPath string) {
	fmt.Println("Extracting --> ", link)

	// get the html body
	resp, err := http.Get(link)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	// Optional but helpful: make sure the response is successful
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		panic(fmt.Errorf("unexpected status %d for %s", resp.StatusCode, link))
	}

	// file base
	base := parser.URLFilename(link)
	// store the old ext, in special cases the ext is weird ".css?a134fv"
	oldExt := filepath.Ext(base)
	// new file extension
	ext := parser.URLExtension(link)

	// checks if there was a valid extension
	if ext != "" {
		// checks if that extension has a directory path name associated with it
		// from the extensionDir map
		if dirPath := extensionDir[ext]; dirPath != "" {
			// If extension and path are valid pass to writeFileToPath
			writeFileToPath(projectPath, base, oldExt, ext, dirPath, resp)
		}
	}
}

func writeFileToPath(projectPath, base, oldFileExt, newFileExt, fileDir string, resp *http.Response) {
	name := base[0 : len(base)-len(oldFileExt)]
	document := name + newFileExt

	// Ensure the destination directory exists
	dir := filepath.Join(projectPath, fileDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		panic(err)
	}

	// Create/truncate the file and write the response body to it
	dstPath := filepath.Join(dir, document)
	f, err := os.OpenFile(dstPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		panic(err)
	}
	defer f.Close()

	if _, err := io.Copy(f, resp.Body); err != nil {
		panic(err)
	}
}