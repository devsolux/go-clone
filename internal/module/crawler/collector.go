package crawler

import (
	"context"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	neturl "net/url"
	"strings"

	"github.com/gocolly/colly/v2"
)

// Collector searches for css, js, and images within a given link
func Collector(ctx context.Context, urlStr string, projectPath string, cookieJar *cookiejar.Jar, proxyString string, userAgent string) error {
	// create a new collector
	c := colly.NewCollector(colly.Async(true))

	if err := setUpCollector(c, ctx, cookieJar, proxyString, userAgent); err != nil {
		return err
	}

	// search for all link tags that have a rel attribute that is equal to stylesheet - CSS
	c.OnHTML("link[rel='stylesheet']", func(e *colly.HTMLElement) {
		link := e.Attr("href")
		fmt.Println("Css found -->", link)
		Extractor(e.Request.AbsoluteURL(link), projectPath)
	})

	// search for all script tags with src attribute -- JS
	c.OnHTML("script[src]", func(e *colly.HTMLElement) {
		link := e.Attr("src")
		fmt.Println("Js found -->", link)
		Extractor(e.Request.AbsoluteURL(link), projectPath)
	})

	// search for all img tags with src attribute -- Images
	c.OnHTML("img[src]", func(e *colly.HTMLElement) {
		link := e.Attr("src")
		if strings.HasPrefix(link, "data:") || strings.HasPrefix(link, "blob:") {
			return
		}
		fmt.Println("Img found -->", link)
		Extractor(e.Request.AbsoluteURL(link), projectPath)
	})

	// Before making a request
	c.OnRequest(func(r *colly.Request) {
		link := r.URL.String()
		if urlStr == link {
			HTMLExtractor(link, projectPath)
		}
	})

	// Optional: observe request errors
	c.OnError(func(r *colly.Response, err error) {
		fmt.Println("Request error:", r.Request.URL, "->", err)
	})

	// Visit each url and wait for stuff to load :)
	if err := c.Visit(urlStr); err != nil {
		return err
	}
	c.Wait()
	return nil
}

type cancelableTransport struct {
	ctx       context.Context
	transport http.RoundTripper
}

func (t cancelableTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if err := t.ctx.Err(); err != nil {
		return nil, err
	}
	// Force all requests to be cancelable by the provided context.
	return t.transport.RoundTrip(req.WithContext(t.ctx))
}

func setUpCollector(c *colly.Collector, ctx context.Context, cookieJar *cookiejar.Jar, proxyString, userAgent string) error {
	if cookieJar != nil {
		c.SetCookieJar(cookieJar)
	}

	// Always use a transport we control so context cancellation works with or without proxy.
	base := http.DefaultTransport.(*http.Transport).Clone()
	if proxyString != "" {
		u, err := neturl.Parse(proxyString)
		if err != nil {
			return fmt.Errorf("invalid proxy URL: %w", err)
		}
		base.Proxy = http.ProxyURL(u)
	}

	c.WithTransport(cancelableTransport{ctx: ctx, transport: base})

	if userAgent != "" {
		c.UserAgent = userAgent
	}
	return nil
}