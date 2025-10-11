package crawler

import (
	"crypto/tls"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

// HTMLExtractor ...
func HTMLExtractor(link string, projectPath string) {
	fmt.Println("Extracting -->", link)

	// Use a dedicated HTTP client instead of mutating http.DefaultTransport
	client := &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, // NOTE: insecure; for testing only
		},
	}

	resp, err := client.Get(link)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		panic(fmt.Errorf("unexpected HTTP status: %s", resp.Status))
	}

	// Ensure the output directory exists
	if err := os.MkdirAll(projectPath, 0o755); err != nil {
		panic(err)
	}

	// Create/truncate the output file
	outPath := filepath.Join(projectPath, "index.html")
	f, err := os.Create(outPath) // O_WRONLY|O_CREATE|O_TRUNC with 0666 before umask
	if err != nil {
		panic(err)
	}
	defer f.Close()

	// Stream the response body directly to the file (no ioutil.ReadAll)
	if _, err := io.Copy(f, resp.Body); err != nil {
		panic(err)
	}
}