package parser

import (
	"fmt"
	"net/netip"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"golang.org/x/net/idna"
)

var hostnamePattern = regexp.MustCompile(`(?i)^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?(?:\.[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?)*$`)

// ParseSite accepts an HTTP(S) URL or a hostname with optional port and path.
func ParseSite(input string) (*url.URL, error) {
	input = strings.TrimSpace(input)
	if !strings.Contains(input, "://") {
		if ip, err := netip.ParseAddr(input); err == nil && ip.Is6() {
			input = "[" + input + "]"
		}
		input = "https://" + input
	}
	u, err := url.Parse(input)
	if err != nil {
		return nil, err
	}
	host := u.Hostname()
	if (u.Scheme != "http" && u.Scheme != "https") || host == "" {
		return nil, fmt.Errorf("expected an HTTP(S) URL with a hostname")
	}
	port := u.Port()
	if port != "" {
		if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 {
			return nil, fmt.Errorf("invalid port %q", port)
		}
	}
	if _, err := netip.ParseAddr(host); err != nil {
		ascii, err := idna.Lookup.ToASCII(host)
		name := strings.TrimSuffix(ascii, ".")
		if err != nil || len(name) > 253 || !hostnamePattern.MatchString(name) || strings.HasPrefix(u.Host, "[") {
			return nil, fmt.Errorf("invalid hostname %q", host)
		}
		u.Host = strings.ToLower(ascii)
		if port != "" {
			u.Host += ":" + port
		}
	}
	return u, nil
}
