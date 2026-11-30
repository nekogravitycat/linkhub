package links

import "testing"

func TestPointsToRedirectDomain(t *testing.T) {
	tests := []struct {
		target, domain string
		want           bool
	}{
		// Domain without a port: the hostname on any port is the shortener.
		{"https://example.com", "example.com", true},
		{"http://example.com/abc?x=1", "example.com", true},
		{"https://EXAMPLE.com", "example.com", true},
		{"https://example.com.", "example.com", true},
		{"https://example.com:8443/x", "example.com", true},
		{"https://user:pw@example.com/", "example.com", true},
		{"https://example.com", "Example.COM", true},

		// Other hosts, including subdomains and look-alikes, are fine.
		{"https://blog.example.com", "example.com", false},
		{"https://api.example.com/links", "example.com", false},
		{"https://notexample.com", "example.com", false},
		{"https://example.com.evil.net", "example.com", false},
		{"https://other.net/?next=https://example.com", "example.com", false},
		{"https://other.net/example.com", "example.com", false},

		// Domain with a port: only that host:port.
		{"http://localhost:8002/abc", "localhost:8002", true},
		{"http://LOCALHOST:8002", "localhost:8002", true},
		{"http://localhost:8001/links", "localhost:8002", false},
		{"http://localhost/abc", "localhost:8002", false},
		{"https://example.com/x", "example.com:443", true},
		{"http://example.com/x", "example.com:80", true},
		{"http://example.com/x", "example.com:443", false},

		// IPv6.
		{"http://[::1]:8002/", "[::1]:8002", true},
		{"http://[::1]:8001/", "[::1]:8002", false},
		{"http://[::1]/", "::1", true},

		// Degenerate input never matches.
		{"https://example.com", "", false},
		{"not a url", "example.com", false},
		{"http://[::1", "example.com", false},
	}

	for _, tt := range tests {
		if got := pointsToRedirectDomain(tt.target, tt.domain); got != tt.want {
			t.Errorf("pointsToRedirectDomain(%q, %q) = %v, want %v", tt.target, tt.domain, got, tt.want)
		}
	}
}
