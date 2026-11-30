package links

import (
	"net"
	neturl "net/url"
	"strings"
)

// pointsToRedirectDomain reports whether target's host is the short-link
// domain itself, which would make the link redirect to the shortener.
//
// It compares hosts, not substrings, so other subdomains (blog.example.com
// when redirectDomain is example.com) and URLs merely mentioning the domain
// in a path or query are allowed. A redirectDomain with a port
// (localhost:8002) matches only that host:port; without a port it matches the
// hostname on any port. Comparison is case-insensitive and ignores a trailing
// dot (example.com. == example.com).
func pointsToRedirectDomain(target, redirectDomain string) bool {
	u, err := neturl.Parse(target)
	if err != nil || redirectDomain == "" {
		return false // malformed targets are rejected by request validation
	}

	wantHost, wantPort, hasPort := splitHostPort(redirectDomain)
	gotHost := normalizeHost(u.Hostname())
	if gotHost == "" || gotHost != wantHost {
		return false
	}
	if !hasPort {
		return true
	}

	gotPort := u.Port()
	if gotPort == "" {
		switch strings.ToLower(u.Scheme) {
		case "http":
			gotPort = "80"
		case "https":
			gotPort = "443"
		}
	}
	return gotPort == wantPort
}

func splitHostPort(hostport string) (host, port string, hasPort bool) {
	if h, p, err := net.SplitHostPort(hostport); err == nil {
		return normalizeHost(h), p, true
	}
	return normalizeHost(strings.Trim(hostport, "[]")), "", false
}

func normalizeHost(h string) string {
	return strings.TrimSuffix(strings.ToLower(h), ".")
}
