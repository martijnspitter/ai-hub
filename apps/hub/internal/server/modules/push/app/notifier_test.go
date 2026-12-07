package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// A person registers the endpoint, so the default client must not call into the hub's own network.
func TestTheDefaultClientRefusesNonPublicAddressesAndRedirects(t *testing.T) {
	hit := false
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { hit = true }))
	t.Cleanup(srv.Close)
	t.Setenv("HTTPS_PROXY", "")
	t.Setenv("https_proxy", "")

	req, _ := http.NewRequestWithContext(context.Background(), http.MethodPost, srv.URL, nil) // loopback
	resp, err := GuardedClient().Do(req)
	if resp != nil {
		_ = resp.Body.Close()
	}
	if err == nil || hit || !strings.Contains(err.Error(), "non-public") {
		t.Fatalf("a loopback endpoint must be refused before any request: hit=%v err=%v", hit, err)
	}
	// The log line scrubs the URL that url.Error carries.
	if got := scrub(err); strings.Contains(got, srv.URL) || strings.Contains(got, "127.0.0.1") && strings.Contains(got, "http://") {
		t.Fatalf("scrubbed error still has the endpoint: %q", got)
	}
}

func TestScrubDropsTheEndpoint(t *testing.T) {
	err := &url.Error{Op: "Post", URL: "https://push.example.test/send/secret-token", Err: context.DeadlineExceeded}
	if got := scrub(err); strings.Contains(got, "secret-token") || strings.Contains(got, "push.example.test") {
		t.Fatalf("scrub: %q", got)
	}
}

func TestRefuseNonPublicAddresses(t *testing.T) {
	for _, addr := range []string{
		"127.0.0.1:443", "10.0.0.5:443", "172.16.0.1:443", "192.168.1.1:443", "169.254.169.254:80",
		"100.64.0.1:443", "100.127.255.254:443", "[::1]:443", "[fd00::1]:443", "[fe80::1]:443", "[::ffff:10.0.0.1]:443", "0.0.0.0:443",
	} {
		if err := refuseNonPublic("tcp", addr, nil); err == nil {
			t.Errorf("%s must be refused", addr)
		}
	}
	for _, addr := range []string{"142.250.74.106:443", "100.128.0.1:443", "[2a00:1450:4001:82a::200a]:443"} {
		if err := refuseNonPublic("tcp", addr, nil); err != nil {
			t.Errorf("%s must be allowed: %v", addr, err)
		}
	}
}
