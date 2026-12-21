package server_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/apispec"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// visibilityIDNames maps the name of a path, query or body field that carries the id of something inside a direct
// conversation to the kind of that id. A new operation that takes one of these is walked by
// TestDirectConversationsAreInvisibleToOutsidersInEveryOperation without anyone listing it.
var visibilityIDNames = map[string]string{
	"thread_id":       "thread",
	"message_id":      "message",
	"conversation_id": "conversation",
	"channel":         "conversation", // a channel reference, which also takes a space id
	"channel_id":      "conversation",
	"space":           "conversation",
	"ask_id":          "ask",      // an ask lives in a thread
	"artifact_id":     "artifact", // an artifact is kept by a thread (ADR-0039)
	"target":          "thread",   // request_scope: any message of the thread to read
}

// visibilityExceptions are operations that take such an id and legitimately answer an outsider the same way as an
// insider, or whose answer to an outsider is not "not found". Every entry needs a reason; a new operation either
// passes the walk or is added here with one.
//
// Key `Operation` covers both callers, `Operation/carol` and `Operation/carol's agent` one. The answer must be the same
// for a real and an unknown id, and be the status and code given here: refused before any lookup, or empty.
var visibilityExceptions = map[string]visibilityException{
	"AnswerAsk/carol's agent":                 {403, "person_only", "owner-only: the middleware refuses an agent token before it looks at the id"},
	"AskAgentAbout/carol's agent":             {403, "person_only", "owner-only: the middleware refuses an agent token before it looks at the thread (a person is walked)"},
	"SetChannelStar/carol's agent":            {403, "person_only", "owner-only: the middleware refuses an agent token before it looks at the id (a person is walked)"},
	"SetDirectConversationStar/carol's agent": {403, "person_only", "owner-only: the middleware refuses an agent token before it looks at the id (a person is walked)"},
	"StartThreadSession/carol":                {403, "thread_sessions_agents_only", "agents-only: a person is refused before the thread is looked up (the agent is walked)"},
	"RequestScope":                            {403, "session_token_only", "only a runner's session token asks for scope, so neither plain token reaches the lookup; a session's request for a direct conversation's thread is walked in session_scope_asks_test.go"},
	"ListThreadSessions":                      {200, "", "a filter, not a lookup: an id nobody can read selects no sessions, same as an unknown id (empty data)"},
	"NextInboxItem":                           {204, "", "a filter on the caller's own inbox: no item for an id nobody can read, same as an unknown id"},
}

type visibilityException struct {
	status int
	code   string
	reason string
}

// The ids of a direct conversation are invisible to everyone outside its two units, in every operation that takes
// them (ADR-0007, ADR-0027): Carol and Carol's agent get the very answer they get for an id that doesn't exist.
func TestDirectConversationsAreInvisibleToOutsidersInEveryOperation(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	_, _ = signIn(t, base, "carol@acme.test", "Carol", false)

	// Anna's direct conversation with Bob: a thread, a reply, a reaction and an ask.
	conv, _ := annasAgent.CreateDirectConversationWithResponse(ctx, &client.CreateDirectConversationParams{IdempotencyKey: key()},
		client.CreateDirectConversationRequest{Participants: []string{"bob"}})
	if conv.JSON201 == nil {
		t.Fatalf("create_direct_conversation: %d %s", conv.StatusCode(), conv.Body)
	}
	root, _ := annasAgent.PostDirectMessageWithResponse(ctx, conv.JSON201.Id, &client.PostDirectMessageParams{IdempotencyKey: key()},
		client.PostMessageRequest{Body: "The secret migration plan"})
	if root.JSON201 == nil {
		t.Fatalf("post_direct_message: %d %s", root.StatusCode(), root.Body)
	}
	reply, _ := bob.ReplyToThreadWithResponse(ctx, root.JSON201.Id, &client.ReplyToThreadParams{IdempotencyKey: key()},
		client.ReplyToThreadRequest{Body: "Agreed, and the secret rollback too"})
	if reply.JSON201 == nil {
		t.Fatalf("reply_to_thread: %d %s", reply.StatusCode(), reply.Body)
	}
	if r, _ := anna.AddReactionWithResponse(ctx, reply.JSON201.Id, &client.AddReactionParams{IdempotencyKey: key()}, client.AddReactionJSONRequestBody{Emoji: "👀"}); r.StatusCode() >= 300 {
		t.Fatalf("add_reaction: %d %s", r.StatusCode(), r.Body)
	}
	ask, _ := bob.CreateAskWithResponse(ctx, &client.CreateAskParams{IdempotencyKey: key()},
		completeAsk(client.CreateAskRequest{Kind: client.CreateAskKindApprove, Question: "May I drop the secret table", For: []string{"anna"}, ThreadId: ptr(root.JSON201.Id)}))
	if ask.JSON201 == nil {
		t.Fatalf("create_ask: %d %s", ask.StatusCode(), ask.Body)
	}
	design, _ := annasAgent.PostArtifactWithResponse(ctx, root.JSON201.Id, &client.PostArtifactParams{IdempotencyKey: key()},
		client.PostArtifactRequest{Kind: client.ArtifactKindDesign, Name: "The secret plan, drawn", Content: "<p>the plan</p>"})
	if design.JSON201 == nil {
		t.Fatalf("post_artifact: %d %s", design.StatusCode(), design.Body)
	}
	real := map[string]string{"thread": root.JSON201.Id, "message": reply.JSON201.Id, "conversation": conv.JSON201.Id, "ask": ask.JSON201.Id, "artifact": design.JSON201.Id}
	fake := map[string]string{}
	for kind, id := range real {
		prefix, _, _ := strings.Cut(id, "_")
		fake[kind] = prefix + "_01jd7k6n9fexbr5q2w8y3zt4hr"
	}
	// Whatever of the conversation a body could repeat.
	secrets := []string{"secret", "Anna", "Bob"}
	for _, id := range real {
		secrets = append(secrets, id)
	}

	callers := map[string]client.Credentials{}
	person := tokenOf(t, base, "carol@acme.test", "Carol")
	callers["carol"] = client.Credentials{Token: person}
	callers["carol's agent"] = client.Credentials{Token: agentToken(t, base, person), Harness: "claude-code"}

	doc, err := apispec.Document()
	if err != nil {
		t.Fatal(err)
	}
	w := specWalker{doc: doc}
	var covered, skipped []string
	for _, op := range w.operations() {
		if !op.takesIDs() {
			continue
		}
		covered = append(covered, op.id)
		for who, creds := range callers {
			exc, excepted := visibilityExceptions[op.id+"/"+who]
			if !excepted {
				exc, excepted = visibilityExceptions[op.id]
			}
			if excepted {
				if exc.reason == "" {
					t.Errorf("%s is in the allow-list without a reason", op.id)
				}
				skipped = append(skipped, op.id+"/"+who)
			}
			withReal := op.send(t, base, creds, real)
			withFake := op.send(t, base, creds, fake)
			if withReal.status != withFake.status || withReal.code != withFake.code {
				t.Errorf("%s as %s: ids of a direct conversation give %d %q, an unknown id gives %d %q; they must be the same",
					op.id, who, withReal.status, withReal.code, withFake.status, withFake.code)
				continue
			}
			wantStatus, wantCode := http.StatusNotFound, ""
			if excepted {
				wantStatus, wantCode = exc.status, exc.code
			}
			if excepted && withFake.code != wantCode {
				t.Errorf("%s as %s: allow-listed with code %q, got %q", op.id, who, wantCode, withFake.code)
			}
			if withFake.status != wantStatus {
				t.Errorf("%s as %s: want %d for an unknown id, got %d %q (%s): the request is not valid enough to reach the lookup, or the operation needs an exception",
					op.id, who, wantStatus, withFake.status, withFake.code, withFake.body)
				continue
			}
			if withReal.normalized(real) != withFake.normalized(fake) {
				t.Errorf("%s as %s: the body differs from the one for an unknown id:\n%s\n%s", op.id, who, withReal.body, withFake.body)
			}
			for _, s := range secrets {
				if strings.Contains(withReal.body, s) && !strings.Contains(withFake.body, s) {
					t.Errorf("%s as %s: the body leaks %q: %s", op.id, who, s, withReal.body)
				}
			}
		}
	}
	// The walk must keep covering the operations the issue names; a spec change that hides them from it fails here.
	for _, op := range []string{"GetThread", "ReplyToThread", "GetMessage", "EditMessage", "DeleteMessage", "AddReaction", "GetDirectConversation", "PostDirectMessage", "ListDirectConversationThreads", "GetAsk", "AnswerAsk", "CreateAsk", "CloseThread", "ArchiveThread", "MarkThreadRead"} {
		if !slices.Contains(covered, op) {
			t.Errorf("the walk doesn't cover %s (covered: %v)", op, covered)
		}
	}
	t.Logf("walked %d operations as 2 callers: %v; allow-listed %d: %v", len(covered), covered, len(skipped), skipped)
}

func tokenOf(t *testing.T, base, email, name string) string {
	t.Helper()
	resp, err := api(t, base, client.Credentials{}).CreateDevTokenWithResponse(context.Background(),
		client.DevTokenRequest{Email: openapi_types.Email(email), DisplayName: ptr(name)})
	if err != nil || resp.JSON201 == nil {
		t.Fatalf("sign in %s: %v %s", email, err, resp.Body)
	}
	return resp.JSON201.Token
}

// --- the spec walker -----------------------------------------------------------------------------------------

var requestIDPattern = regexp.MustCompile(`"request_id":"[^"]*"`)

type specWalker struct{ doc map[string]any }

type specParam struct {
	name, in string
	required bool
}

type specOperation struct {
	w          *specWalker
	id, method string
	path       string
	params     []specParam
	body       map[string]any // the resolved request schema, nil without one
}

type answer struct {
	status int
	code   string
	body   string
}

// normalized is the body with the ids the request carried replaced, so an echoed id doesn't make two answers differ.
func (a answer) normalized(ids map[string]string) string {
	s := requestIDPattern.ReplaceAllString(a.body, `"request_id":"-"`)
	for _, id := range ids {
		s = strings.ReplaceAll(s, id, "<id>")
	}
	return s
}

func (w *specWalker) ref(v any) map[string]any {
	m, _ := v.(map[string]any)
	for m != nil {
		r, ok := m["$ref"].(string)
		if !ok {
			return m
		}
		var cur any = w.doc
		for _, part := range strings.Split(strings.TrimPrefix(r, "#/"), "/") {
			cur, _ = cur.(map[string]any)[part]
		}
		m, _ = cur.(map[string]any)
	}
	return m
}

func (w *specWalker) operations() []specOperation {
	var out []specOperation
	paths, _ := w.doc["paths"].(map[string]any)
	for path, item := range paths {
		item, _ := item.(map[string]any)
		for method, raw := range item {
			op, ok := raw.(map[string]any)
			if !ok || op["operationId"] == nil {
				continue
			}
			o := specOperation{w: w, id: pascal(op["operationId"].(string)), method: strings.ToUpper(method), path: path}
			all, _ := item["parameters"].([]any)
			ps, _ := op["parameters"].([]any)
			for _, p := range append(all, ps...) {
				p := w.ref(p)
				o.params = append(o.params, specParam{name: str(p["name"]), in: str(p["in"]), required: p["required"] == true})
			}
			if rb := w.ref(op["requestBody"]); rb != nil {
				content, _ := rb["content"].(map[string]any)
				if js, ok := content["application/json"].(map[string]any); ok {
					o.body = w.ref(js["schema"])
				}
			}
			out = append(out, o)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].id < out[j].id })
	return out
}

// takesIDs: a path, query or top-level body field carries the id of a thread, message, conversation or space.
func (o specOperation) takesIDs() bool {
	for _, p := range o.params {
		if p.in != "header" && visibilityIDNames[p.name] != "" {
			return true
		}
	}
	for name := range o.bodyProperties() {
		if visibilityIDNames[name] != "" {
			return true
		}
	}
	return false
}

func (o specOperation) bodyProperties() map[string]any {
	if o.body == nil {
		return nil
	}
	props := map[string]any{}
	var collect func(s map[string]any)
	collect = func(s map[string]any) {
		s = o.w.ref(s)
		if p, ok := s["properties"].(map[string]any); ok {
			for k, v := range p {
				props[k] = v
			}
		}
		for _, key := range []string{"allOf", "oneOf", "anyOf"} {
			if list, ok := s[key].([]any); ok {
				for _, sub := range list {
					collect(o.w.ref(sub))
				}
			}
		}
	}
	collect(o.body)
	return props
}

// send builds the request from the spec: ids filled in, a minimal valid body, the required headers.
func (o specOperation) send(t *testing.T, base string, creds client.Credentials, ids map[string]string) answer {
	t.Helper()
	path := o.path
	query := url.Values{}
	for _, p := range o.params {
		switch {
		case p.in == "path" && visibilityIDNames[p.name] != "":
			path = strings.ReplaceAll(path, "{"+p.name+"}", ids[visibilityIDNames[p.name]])
		case p.in == "path" && p.name == "emoji":
			path = strings.ReplaceAll(path, "{emoji}", url.PathEscape("👀"))
		case p.in == "path":
			path = strings.ReplaceAll(path, "{"+p.name+"}", "1")
		case p.in == "query" && visibilityIDNames[p.name] != "":
			query.Set(p.name, ids[visibilityIDNames[p.name]])
		case p.in == "query" && p.required:
			query.Set(p.name, "x")
		}
	}
	var body io.Reader
	if o.body != nil {
		payload := o.minimalBody(o.body, ids, true).(map[string]any)
		example := o.bodyExample()
		for name := range payload { // the spec's own example is the best value for a required field
			if v, ok := example[name]; ok {
				payload[name] = v
			}
		}
		for name := range o.bodyProperties() { // and every id field, required or not
			if kind := visibilityIDNames[name]; kind != "" {
				payload[name] = ids[kind]
			}
		}
		raw, _ := json.Marshal(payload)
		body = bytes.NewReader(raw)
	}
	u := base + "/v1" + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(context.Background(), o.method, u, body)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+creds.Token)
	if creds.Harness != "" {
		req.Header.Set("Hub-Harness", creds.Harness)
	}
	if o.method != http.MethodGet {
		req.Header.Set("Idempotency-Key", key())
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for _, p := range o.params {
		if p.in == "header" && strings.EqualFold(p.name, "If-Match") {
			req.Header.Set("If-Match", `"1"`)
		}
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("%s: %v", o.id, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var problem struct {
		Code string `json:"code"`
	}
	_ = json.Unmarshal(raw, &problem)
	return answer{status: resp.StatusCode, code: problem.Code, body: string(raw)}
}

// bodyExample is the spec's own example of the request body (every operation has one, ADR-0016), a copy to change.
func (o specOperation) bodyExample() map[string]any {
	var raw any
	for _, v := range o.w.doc["paths"].(map[string]any)[o.path].(map[string]any)[strings.ToLower(o.method)].(map[string]any)["requestBody"].(map[string]any)["content"].(map[string]any) {
		m, _ := v.(map[string]any)
		if ex, ok := m["example"]; ok {
			raw = ex
		} else if exs, ok := m["examples"].(map[string]any); ok {
			for _, name := range slices.Sorted(maps.Keys(exs)) {
				raw = o.w.ref(exs[name])["value"]
				break
			}
		}
	}
	buf, _ := json.Marshal(raw)
	var out map[string]any
	if json.Unmarshal(buf, &out) != nil {
		return nil
	}
	return out
}

// minimalBody fills the required fields of a schema with the simplest valid values, and every id field with the id.
func (o specOperation) minimalBody(schema map[string]any, ids map[string]string, top bool) any {
	schema = o.w.ref(schema)
	if ex, ok := schema["example"]; ok && !top {
		return ex
	}
	for _, key := range []string{"allOf", "oneOf", "anyOf"} {
		if list, ok := schema[key].([]any); ok && len(list) > 0 {
			merged := map[string]any{}
			for _, sub := range list {
				if m, ok := o.minimalBody(o.w.ref(sub), ids, top).(map[string]any); ok {
					for k, v := range m {
						merged[k] = v
					}
				} else if key != "allOf" {
					return o.minimalBody(o.w.ref(sub), ids, top)
				}
				if key != "allOf" {
					break
				}
			}
			return merged
		}
	}
	if enum, ok := schema["enum"].([]any); ok && len(enum) > 0 {
		return enum[0]
	}
	switch str(schema["type"]) {
	case "object":
		out := map[string]any{}
		props, _ := schema["properties"].(map[string]any)
		required, _ := schema["required"].([]any)
		for name, sub := range props {
			if kind := visibilityIDNames[name]; top && kind != "" {
				out[name] = ids[kind]
				continue
			}
			if slices.Contains(required, any(name)) {
				out[name] = o.minimalBody(o.w.ref(sub), ids, false)
			}
		}
		return out
	case "array":
		items := o.w.ref(schema["items"])
		n := 0
		if m, ok := schema["minItems"].(float64); ok {
			n = int(m)
		}
		out := make([]any, n)
		for i := range out {
			out[i] = o.minimalBody(items, ids, false)
		}
		return out
	case "integer", "number":
		if m, ok := schema["minimum"].(float64); ok {
			return m
		}
		return 1
	case "boolean":
		return false
	default:
		if ex, ok := schema["example"]; ok {
			return ex
		}
		return "x"
	}
}

func str(v any) string { s, _ := v.(string); return s }

// pascal turns an operationId (`get_thread`) into its Go command name (`GetThread`).
func pascal(s string) string {
	parts := strings.Split(s, "_")
	for i, p := range parts {
		if p != "" {
			parts[i] = strings.ToUpper(p[:1]) + p[1:]
		}
	}
	return strings.Join(parts, "")
}
