package handler

import "testing"

func TestLoopbackOriginsMatch(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		configured string
		requested  string
		want       bool
	}{
		{name: "exact localhost", configured: "http://localhost:3000", requested: "http://localhost:3000", want: true},
		{name: "IPv4 alias", configured: "http://localhost:3000", requested: "http://127.0.0.1:3000", want: true},
		{name: "IPv6 alias", configured: "http://localhost:3000", requested: "http://[::1]:3000", want: true},
		{name: "different port", configured: "http://localhost:3000", requested: "http://localhost:8080", want: false},
		{name: "different scheme", configured: "http://localhost:3000", requested: "https://localhost:3000", want: false},
		{name: "non-loopback configured", configured: "https://app.example.com", requested: "https://localhost", want: false},
		{
			name: "non-loopback requested", configured: "http://localhost:3000",
			requested: "http://example.com:3000", want: false,
		},
		{name: "path rejected", configured: "http://localhost:3000", requested: "http://localhost:3000/path", want: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			if got := loopbackOriginsMatch(test.configured, test.requested); got != test.want {
				t.Fatalf("loopbackOriginsMatch(%q, %q) = %v, want %v", test.configured, test.requested, got, test.want)
			}
		})
	}
}

func TestFetchSiteAllowed(t *testing.T) {
	t.Parallel()

	h := &AuthHandler{origin: "http://localhost:3000"}
	if !h.fetchSiteAllowed("same-site", "http://127.0.0.1:3000") {
		t.Fatal("same-site loopback alias should be allowed")
	}
	if h.fetchSiteAllowed("same-site", "http://localhost:8080") {
		t.Fatal("same-site origin on a different port should be rejected")
	}
	if h.fetchSiteAllowed("cross-site", "http://localhost:3000") {
		t.Fatal("cross-site request should be rejected")
	}
}
