package crawler

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/PuerkitoBio/goquery"
)

func TestCrawlUsesOneClientAndPreservesMarkup(t *testing.T) {
	var pages, scripts atomic.Int32
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Host != "mirror.test" || r.UserAgent() != "test-clone" {
			t.Errorf("unexpected request host or user agent: %s %q", r.URL, r.UserAgent())
		}
		if cookie, err := r.Cookie("session"); err != nil || cookie.Value != "test" {
			t.Errorf("session cookie missing from %s", r.URL)
		}
		switch r.URL.Path {
		case "/start":
			http.Redirect(w, r, "/pages/landing", http.StatusFound)
		case "/pages/landing":
			pages.Add(1)
			w.Header().Set("Content-Type", "text/html; charset=windows-1252")
			_, _ = fmt.Fprint(w, "<!doctype html><base href='../assets/'><link rel='alternate stylesheet' href='style?id=1'><main data-id='keep'>caf\xe9<script defer src='app.js?v=1'></script><script async src='app.js?v=2'></script><script src='app.js?v=1'></script><img src='missing.png'><img src='data:image/png;base64,abc'><a href='../next'>Next</a></main>")
		case "/assets/style":
			_, _ = fmt.Fprint(w, "body { color: red }")
		case "/assets/app.js":
			scripts.Add(1)
			_, _ = fmt.Fprint(w, r.URL.Query().Get("v"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer proxy.Close()

	site, err := url.Parse("http://user:secret@mirror.test/start")
	if err != nil {
		t.Fatal(err)
	}
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	jar.SetCookies(site, []*http.Cookie{{Name: "session", Value: "test", Path: "/"}})
	root := testRoot(t)
	if err := Crawl(t.Context(), site, root, jar, proxy.URL, "test-clone"); err != nil {
		t.Fatal(err)
	}
	if pages.Load() != 1 || scripts.Load() != 2 {
		t.Fatalf("got %d page fetches and %d script fetches", pages.Load(), scripts.Load())
	}
	page, err := root.ReadFile("index.html")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(page), "<!DOCTYPE html>") || strings.Contains(string(page), "secret") {
		t.Fatalf("unexpected rendered HTML: %s", page)
	}
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(string(page)))
	if err != nil {
		t.Fatal(err)
	}
	for selector, want := range map[string]string{
		"main[data-id=keep]": "caféNext",
		"link":               "css/style.css",
		"img[src*=missing]":  "http://mirror.test/assets/missing.png",
		"img[src^=data]":     "data:image/png;base64,abc",
		"a":                  "http://mirror.test/next",
	} {
		element := doc.Find(selector)
		got := element.AttrOr("href", element.AttrOr("src", element.Text()))
		if got != want {
			t.Errorf("%s: got %q, want %q", selector, got, want)
		}
	}
	first := doc.Find("script[defer]").AttrOr("src", "")
	second := doc.Find("script[async]").AttrOr("src", "")
	if first == second || doc.Find("script").Last().AttrOr("src", "") != first {
		t.Fatalf("unexpected script links %q and %q", first, second)
	}
	for name, want := range map[string]string{first: "1", second: "2", "css/style.css": "body { color: red }"} {
		value, err := root.ReadFile(name)
		if err != nil || string(value) != want {
			t.Errorf("read %q: got %q, %v; want %q", name, value, err, want)
		}
	}
}

func TestCrawlPreservesExistingIndexOnFailure(t *testing.T) {
	origin := httptest.NewServer(http.NotFoundHandler())
	defer origin.Close()
	site, err := url.Parse(origin.URL)
	if err != nil {
		t.Fatal(err)
	}
	root := testRoot(t)
	if err := root.WriteFile("index.html", []byte("previous"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Crawl(t.Context(), site, root, nil, "", ""); err == nil || !strings.Contains(err.Error(), "404") {
		t.Fatalf("expected a 404 error, got %v", err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := Crawl(ctx, site, root, nil, "", ""); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected a canceled request, got %v", err)
	}
	page, err := root.ReadFile("index.html")
	if err != nil || string(page) != "previous" {
		t.Fatalf("existing index changed: %q, %v", page, err)
	}
}

func testRoot(t *testing.T) *os.Root {
	t.Helper()
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = root.Close() })
	return root
}
