package cmd

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/devsolux/go-clone/internal/module/crawler"
	"github.com/devsolux/go-clone/internal/module/file"
	"github.com/devsolux/go-clone/internal/module/parser"
	"github.com/devsolux/go-clone/internal/module/server"
	"golang.org/x/net/publicsuffix"
)

func cloneSite(ctx context.Context, args []string) error {
	if Serve && (ServePort < 0 || ServePort > 65535) {
		return fmt.Errorf("invalid preview port %d", ServePort)
	}
	cookies, err := parseCookies(Cookies)
	if err != nil {
		return err
	}
	sites := make([]*url.URL, 0, len(args))
	for _, arg := range args {
		site, err := parser.ParseSite(arg)
		if err != nil {
			return fmt.Errorf("invalid site URL: %w", err)
		}
		sites = append(sites, site)
	}

	var firstProject string
	usedNames := make(map[string]bool)
	for _, site := range sites {
		host := strings.ReplaceAll(strings.TrimSuffix(site.Hostname(), "."), ":", "_")
		if !filepath.IsLocal(host) {
			host = "_" + host
		}
		name := host
		for i := 2; usedNames[strings.ToLower(name)]; i++ {
			name = fmt.Sprintf("%s-%d", host, i)
		}
		usedNames[strings.ToLower(name)] = true

		project, err := download(ctx, site, name, cookies)
		if err != nil {
			return fmt.Errorf("clone %s: %w", site.Redacted(), err)
		}
		fmt.Println("Saved", filepath.Join(project, "index.html"))
		if firstProject == "" {
			firstProject = project
		}
	}
	if Serve {
		return server.Serve(ctx, firstProject, ServePort, func(address string) {
			fmt.Println("Preview at", address)
			if Open {
				if err := openBrowser(address); err != nil {
					log.Print(err)
				}
			}
		})
	}
	if Open {
		return openBrowser(filepath.Join(firstProject, "index.html"))
	}
	return nil
}

func parseCookies(headers []string) ([]*http.Cookie, error) {
	var cookies []*http.Cookie
	for _, header := range headers {
		header = strings.TrimSuffix(strings.TrimSpace(header), ";")
		// Also accept the space-separated format used by earlier versions.
		if !strings.ContainsAny(header, ";\"") {
			fields := strings.Fields(header)
			for _, field := range fields {
				if !strings.Contains(field, "=") {
					return nil, fmt.Errorf("invalid cookie: expected name=value")
				}
			}
			header = strings.Join(fields, "; ")
		}
		parsed, err := http.ParseCookie(header)
		if err != nil {
			return nil, fmt.Errorf("invalid cookie: %w", err)
		}
		cookies = append(cookies, parsed...)
	}
	return cookies, nil
}

func download(ctx context.Context, site *url.URL, name string, cookies []*http.Cookie) (string, error) {
	project, err := file.CreateProject(name)
	if err != nil {
		return "", err
	}
	defer func() { _ = project.Close() }()
	jar, err := cookiejar.New(&cookiejar.Options{PublicSuffixList: publicsuffix.List})
	if err != nil {
		return "", err
	}
	jar.SetCookies(&url.URL{Scheme: site.Scheme, Host: site.Host, Path: "/"}, cookies)
	if err := crawler.Crawl(ctx, site, project, jar, ProxyString, UserAgent); err != nil {
		return "", err
	}
	return project.Name(), nil
}

func openBrowser(target string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		if filepath.IsAbs(target) {
			target = (&url.URL{Scheme: "file", Path: "/" + filepath.ToSlash(target)}).String()
		}
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", target)
	case "darwin":
		cmd = exec.Command("open", target)
	default:
		cmd = exec.Command("xdg-open", target)
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("open browser: %w", err)
	}
	go func() {
		if err := cmd.Wait(); err != nil {
			log.Printf("open browser: %v", err)
		}
	}()
	return nil
}
