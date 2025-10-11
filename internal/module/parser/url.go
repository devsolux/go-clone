package parser

import (
	"net"
	"net/url"
	"regexp"
	"strings"
)

var domainRE = regexp.MustCompile(`^(?i)[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?(?:\.[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?)+$`)

// ValidateURL checks for a valid absolute HTTP(S) URL.
func ValidateURL(s string) bool {
	s = strings.TrimSpace(s)
	if s == "" {
		return false
	}

	u, err := url.Parse(s)
	if err != nil {
		return false
	}
	if !u.IsAbs() {
		return false
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return false
	}

	host := u.Hostname()
	if host == "" {
		return false
	}

	// Allow IP addresses as hosts.
	if net.ParseIP(host) != nil {
		return true
	}

	return ValidateDomain(host)
}

// ValidateDomain checks for a valid ASCII domain.
func ValidateDomain(domain string) bool {
	domain = strings.TrimSpace(domain)
	if domain == "" {
		return false
	}

	// Allow trailing dot (FQDN) by trimming it before validation.
	domain = strings.TrimSuffix(domain, ".")

	if len(domain) == 0 || len(domain) > 253 {
		return false
	}

	return domainRE.MatchString(domain)
}

// CreateURL takes a domain or URL and returns a valid HTTPS URL if possible.
// - If input is already a valid URL, it is returned unchanged.
// - If input is a valid domain (or IP), it is prefixed with https://
// - Otherwise, returns an empty string.
func CreateURL(input string) string {
	input = strings.TrimSpace(input)
	if input == "" {
		return ""
	}

	// Already a valid URL?
	if ValidateURL(input) {
		return input
	}

	// If it contains a scheme but is not valid, don't try to fix it.
	if strings.Contains(input, "://") {
		return ""
	}

	// Remove any trailing slash commonly included with domains.
	input = strings.TrimSuffix(input, "/")

	// Domain or IP?
	if ValidateDomain(input) || net.ParseIP(input) != nil {
		return "https://" + input
	}

	return ""
}

// GetDomain takes a URL and returns its hostname, or empty string on error.
func GetDomain(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}

	u, err := url.Parse(s)
	if err != nil {
		return ""
	}

	return u.Hostname()
}