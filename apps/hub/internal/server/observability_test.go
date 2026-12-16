package server_test

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/config"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// syncBuffer is a log sink the server writes to from many goroutines.
type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

// startObservedServer runs a hub with its JSON log in logs and, when withMetrics, the internal metrics listener.
func startObservedServer(t *testing.T, withMetrics bool) (base, metricsBase string, logs *syncBuffer) {
	t.Helper()
	cfg := config.Defaults()
	cfg.Dev = true
	cfg.Database.URL = testpg.Database(t)
	cfg.DataDir = t.TempDir()
	logs = &syncBuffer{}
	ctx, cancel := context.WithCancel(context.Background())
	s, err := server.New(ctx, cfg, slog.New(slog.NewJSONHandler(logs, nil)))
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	var lc net.ListenConfig
	ln, err := lc.Listen(ctx, "tcp", "127.0.0.1:0")
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	wg.Add(1)
	go func() { defer wg.Done(); _ = s.Serve(ctx, ln) }()
	if withMetrics {
		mln, err := lc.Listen(ctx, "tcp", "127.0.0.1:0")
		if err != nil {
			cancel()
			t.Fatal(err)
		}
		metricsBase = "http://" + mln.Addr().String()
		wg.Add(1)
		go func() { defer wg.Done(); _ = s.ServeMetrics(ctx, mln) }()
	}
	t.Cleanup(func() { cancel(); wg.Wait(); s.Close() })
	return "http://" + ln.Addr().String(), metricsBase, logs
}

func get(t *testing.T, url string) (int, string) {
	t.Helper()
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, url, http.NoBody)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(body)
}

// #294: metrics are served on the internal listener only, in Prometheus text, with the series an operator needs.
func TestMetricsOnTheInternalListener(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base, metricsBase, _ := startObservedServer(t, true)

	signedIn, err := api(t, base, client.Credentials{}).CreateDevTokenWithResponse(ctx,
		client.DevTokenRequest{Email: openapi_types.Email("anna@acme.test"), DisplayName: ptr("Anna")})
	if err != nil || signedIn.JSON201 == nil {
		t.Fatalf("sign in: %v", err)
	}
	anna := api(t, base, client.Credentials{Token: signedIn.JSON201.Token})
	createChannel(t, anna, "dev")
	post(t, anna, "dev", "hello")
	if r, _ := anna.GetThreadWithResponse(ctx, "msg_nope", &client.GetThreadParams{}); r.StatusCode() != http.StatusNotFound {
		t.Fatalf("get_thread of nothing: %d", r.StatusCode())
	}
	// An open event stream counts.
	streamCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	stream, _ := openStream(t, streamCtx, base, signedIn.JSON201.Token, "", "")
	defer func() { _ = stream.Body.Close() }()

	status, out := get(t, metricsBase+"/metrics")
	if status != http.StatusOK {
		t.Fatalf("GET /metrics: %d", status)
	}
	for _, want := range []string{
		`hub_http_requests_total{operation="post_message",status="201"} 1`,
		`hub_http_requests_total{operation="create_channel",status="201"} 1`,
		`hub_http_requests_total{operation="get_thread",status="404"} 1`,
		`hub_http_request_duration_seconds_bucket{operation="post_message",le="+Inf"} 1`,
		`hub_http_request_duration_seconds_count{operation="post_message"} 1`,
		"hub_sse_connections 1\n",
		"hub_inbox_long_poll_waiters 0\n",
		"hub_runners_online 0\n",
		"# TYPE hub_reactor_lag_events gauge\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	if !strings.Contains(out, "hub_events_appended_total ") || strings.Contains(out, "hub_events_appended_total 0\n") {
		t.Errorf("events appended not counted:\n%s", out)
	}

	// Nothing on the public port.
	if _, body := get(t, base+"/metrics"); strings.Contains(body, "hub_http_requests_total") {
		t.Fatalf("the public port serves metrics:\n%s", body)
	}
	if status, _ := get(t, metricsBase+"/v1/me"); status != http.StatusNotFound {
		t.Fatalf("the metrics listener serves the API: %d", status)
	}
}

// #294: one structured line per request, naming the operation and the kind of caller, and never a body or a token.
func TestRequestLogNamesTheOperationAndNeverLogsBodiesOrTokens(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base, _, logs := startObservedServer(t, false)

	signedIn, _ := api(t, base, client.Credentials{}).CreateDevTokenWithResponse(ctx,
		client.DevTokenRequest{Email: openapi_types.Email("anna@acme.test"), DisplayName: ptr("Anna")})
	token := signedIn.JSON201.Token
	anna := api(t, base, client.Credentials{Token: token})
	agent := api(t, base, client.Credentials{Token: agentToken(t, base, token)})
	createChannel(t, anna, "dev")
	const secretBody = "the vault code is 0451-ELEPHANT"
	post(t, anna, "dev", secretBody)
	if r, _ := agent.GetMeWithResponse(ctx, &client.GetMeParams{}); r.StatusCode() != http.StatusOK {
		t.Fatalf("agent get_me: %d", r.StatusCode())
	}
	// A request with a token in the query string and a bad bearer token.
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, base+"/v1/me?access_token=QUERYSECRET123", http.NoBody)
	req.Header.Set("Authorization", "Bearer hub_BADTOKENVALUE")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	time.Sleep(50 * time.Millisecond)

	out := logs.String()
	for _, secret := range []string{token, "0451-ELEPHANT", "QUERYSECRET123", "BADTOKENVALUE", "Authorization", "Bearer"} {
		if strings.Contains(out, secret) {
			t.Fatalf("the log contains %q:\n%s", secret, out)
		}
	}
	for _, want := range []string{
		`"msg":"http request"`, `"operation":"post_message"`, `"actor_kind":"person"`, `"actor_kind":"agent"`,
		`"operation":"get_me"`, `"status":201`, `"request_id":"`, `"duration_ms":`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %s in the log:\n%s", want, out)
		}
	}
}
