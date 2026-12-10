package crawler

import (
	"context"
	"io"
	"log"
	"net/url"
	"os"
	"slices"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/devsolux/go-clone/internal/module/file"
)

func savePage(ctx context.Context, project *os.Root, site *url.URL, fetch fetchURL) error {
	resp, err := fetch(site)
	if err != nil {
		return err
	}
	doc, err := readPage(resp)
	if err != nil {
		return err
	}
	pageURL := resp.Request.URL
	base := pageURL
	if href, ok := doc.Find("base[href]").First().Attr("href"); ok {
		if resolved := resolveHTTP(pageURL, href); resolved != nil {
			base = resolved
		}
		doc.Find("base[href]").RemoveAttr("href")
	}

	assets := assetStore{project: project, fetch: fetch, visited: make(map[assetKey]string), filenames: make(map[string]bool)}
	for _, element := range doc.Find("[href], [src], [action], [poster]").EachIter() {
		if err := ctx.Err(); err != nil {
			return err
		}
		for _, attr := range []string{"href", "src", "action", "poster"} {
			value, ok := element.Attr(attr)
			if !ok || strings.TrimSpace(value) == "" {
				continue
			}
			target := resolveHTTP(base, value)
			if target == nil {
				continue
			}
			// Credentials used by the HTTP client do not belong in the saved document.
			remote := *target
			remote.User = nil
			replacement := remote.String()
			if dir := assetDirectory(element, attr); dir != "" {
				if local := assets.save(dir, target); local != "" {
					replacement = local
				}
			} else if attr == "href" && strings.HasPrefix(strings.TrimSpace(value), "#") && base.String() == pageURL.String() {
				continue
			}
			element.SetAttr(attr, replacement)
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	// The HTML parser renders UTF-8, regardless of the source's encoding.
	doc.Find("meta[charset]").Remove()
	doc.Find("meta[http-equiv]").FilterFunction(func(_ int, element *goquery.Selection) bool {
		return strings.EqualFold(element.AttrOr("http-equiv", ""), "content-type")
	}).Remove()
	doc.Find("head").PrependHtml(`<meta charset="utf-8">`)
	return file.Write(project, "index.html", func(w io.Writer) error {
		return goquery.Render(w, doc.Selection)
	})
}

func resolveHTTP(base *url.URL, value string) *url.URL {
	resolved, err := base.Parse(strings.TrimSpace(value))
	if err != nil || resolved.Hostname() == "" || (resolved.Scheme != "http" && resolved.Scheme != "https") {
		return nil
	}
	return resolved
}

func assetDirectory(element *goquery.Selection, attr string) string {
	switch goquery.NodeName(element) {
	case "link":
		if attr == "href" && slices.Contains(strings.Fields(strings.ToLower(element.AttrOr("rel", ""))), "stylesheet") {
			return "css"
		}
	case "script":
		if attr == "src" {
			return "js"
		}
	case "img":
		if attr == "src" {
			return "imgs"
		}
	}
	return ""
}

type assetKey struct {
	dir string
	url string
}

type assetStore struct {
	project   *os.Root
	fetch     fetchURL
	visited   map[assetKey]string
	filenames map[string]bool
}

func (s assetStore) save(dir string, target *url.URL) string {
	address := *target
	address.Fragment, address.RawFragment = "", ""
	key := assetKey{dir: dir, url: address.String()}
	name, seen := s.visited[key]
	if !seen {
		var err error
		name, err = s.download(dir, &address)
		if err != nil {
			log.Printf("asset %s: %v", address.Redacted(), err)
		}
		s.visited[key] = name
	}
	if name != "" && target.Fragment != "" {
		name += "#" + target.EscapedFragment()
	}
	return name
}
