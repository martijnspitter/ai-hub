package server

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/api"
)

// A pretend breaking change in API 0.2.0: post_message's `body` was called `text` in 0.1.x. The hub's handlers only
// know `body`; the adapter translates for clients that send Hub-Client-Version 0.1.x, in both directions.
func fakeRenameAdapter() previousVersion {
	rename := func(body []byte, from, to string) []byte {
		var m map[string]any
		if json.Unmarshal(body, &m) != nil {
			return body
		}
		if v, ok := m[from]; ok {
			m[to] = v
			delete(m, from)
		}
		out, _ := json.Marshal(m)
		return out
	}
	return previousVersion{
		Matches: func(method, path string) bool {
			return method == http.MethodPost && strings.HasSuffix(path, "/messages")
		},
		Request:  func(body []byte) ([]byte, error) { return rename(body, "text", "body"), nil },
		Response: func(_ int, body []byte) []byte { return rename(body, "body", "text") },
	}
}

func TestPreviousVersionClientsAreAdaptedAtTheEdge(t *testing.T) {
	t.Parallel()
	// The "handler" only speaks the current shape.
	var got string
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		got = string(b)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"body":"hello"}`))
	})
	h := adaptPreviousVersion(api.ServerInfo{ApiVersion: "0.2.0"}, []previousVersion{fakeRenameAdapter()})(handler)

	call := func(clientVersion, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/channels/dev/messages", strings.NewReader(body))
		if clientVersion != "" {
			r.Header.Set(clientVersionHeader, clientVersion)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}

	old := call("0.1.0", `{"text":"hello"}`)
	if got != `{"body":"hello"}` || old.Code != http.StatusCreated || old.Body.String() != `{"text":"hello"}` {
		t.Fatalf("previous version: handler saw %q, client got %d %s", got, old.Code, old.Body)
	}
	for _, v := range []string{"0.2.0", "0.2.7", ""} { // the current version and no header pass through
		cur := call(v, `{"body":"hello"}`)
		if got != `{"body":"hello"}` || cur.Body.String() != `{"body":"hello"}` {
			t.Fatalf("client %q: handler saw %q, client got %s", v, got, cur.Body)
		}
	}
	// Other requests of the old client are untouched.
	r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/bootstrap", nil)
	r.Header.Set(clientVersionHeader, "0.1.0")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Body.String() != `{"body":"hello"}` {
		t.Fatalf("unmatched request was reshaped: %s", w.Body)
	}
}
