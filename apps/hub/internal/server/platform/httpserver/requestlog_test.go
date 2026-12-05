package httpserver

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// One structured line per request: operation, actor kind, status, duration, request id. Never a body, a header
// or a query string (#294).
func TestRequestLogLineNamesTheRequestAndNothingSecret(t *testing.T) {
	var logs bytes.Buffer
	s := New(slog.New(slog.NewJSONHandler(&logs, nil)))
	s.Handle("POST /v1/things", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		Annotate(r.Context(), "post_thing", "person")
		w.WriteHeader(http.StatusCreated)
	}))
	var seen []Request
	s.Observe(func(r Request) { seen = append(seen, r) })

	const token, body, secretQuery = "hub_SECRET-TOKEN-VALUE", `{"body":"the launch codes"}`, "api_key=QUERY-SECRET"
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/things?"+secretQuery, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Cookie", "hub_session="+token)
	req.Header.Set(RequestIDHeader, "req-123")
	rr := httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, req)

	line := logs.String()
	for _, secret := range []string{token, "launch codes", "QUERY-SECRET", "Bearer", "Authorization", "Cookie"} {
		if strings.Contains(line, secret) {
			t.Fatalf("the request log contains %q:\n%s", secret, line)
		}
	}
	var rec map[string]any
	if err := json.Unmarshal([]byte(strings.TrimSpace(line)), &rec); err != nil {
		t.Fatalf("one JSON line expected: %v\n%s", err, line)
	}
	if rec["msg"] != "http request" || rec["operation"] != "post_thing" || rec["actor_kind"] != "person" || rec["status"] != float64(201) ||
		rec["request_id"] != "req-123" || rec["method"] != "POST" || rec["duration_ms"] == nil {
		t.Fatalf("request log line: %s", line)
	}
	if len(seen) != 1 || seen[0].Operation != "post_thing" || seen[0].Status != 201 {
		t.Fatalf("observed: %+v", seen)
	}
}
