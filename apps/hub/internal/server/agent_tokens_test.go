package server_test

import (
	"context"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"testing"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/db"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/apispec"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// ADR-0027: an agent acts only as itself, on behalf of its owner, never as its owner.

// ownerOnlyOperations are the operations that must refuse agent tokens. The spec marks them `x-person-only: true`;
// TestEverySpecPersonOnlyOperationRefusesAgentTokens covers whatever the spec marks, this list makes sure none of
// these loses its mark.
var ownerOnlyOperations = []string{
	"create_agent_token", "list_tokens", "revoke_token", "rebuild_projections",
	"deactivate_user", "reactivate_user", "set_user_role", "list_user_tokens", "revoke_user_token", "revoke_user_tokens",
	"answer_ask", "get_agent_policy", "set_agent_policy",
}

func TestOwnerOnlyOperationsRefuseAgentTokens(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	annaToken := devToken(t, base, "anna@acme.test", "Anna")
	anna := api(t, base, client.Credentials{Token: annaToken})
	agent := api(t, base, client.Credentials{Token: agentToken(t, base, annaToken)})
	listed, _ := anna.ListTokensWithResponse(ctx, &client.ListTokensParams{})
	if listed.JSON200 == nil || len(listed.JSON200.Data) != 2 {
		t.Fatalf("list_tokens: %s", listed.Body)
	}
	personTokenID := listed.JSON200.Data[0].Id
	// The agent asks its owner; even so, it can't answer the ask itself.
	asked, _ := agent.CreateAskWithResponse(ctx, &client.CreateAskParams{IdempotencyKey: key()},
		completeAsk(client.CreateAskRequest{Kind: client.CreateAskKindApprove, Question: "May I merge?", For: []string{"anna"}}))
	if asked.JSON201 == nil {
		t.Fatalf("create_ask: %s", asked.Body)
	}

	calls := map[string]func() (int, *client.Problem){
		"create_agent_token": func() (int, *client.Problem) {
			r, _ := agent.CreateAgentTokenWithResponse(ctx, client.CreateAgentTokenRequest{})
			return r.StatusCode(), r.ApplicationproblemJSONDefault
		},
		"list_tokens": func() (int, *client.Problem) {
			r, _ := agent.ListTokensWithResponse(ctx, &client.ListTokensParams{})
			return r.StatusCode(), r.ApplicationproblemJSONDefault
		},
		"revoke_token": func() (int, *client.Problem) {
			// Even its owner's own token: an agent can't sign its owner out.
			r, _ := agent.RevokeTokenWithResponse(ctx, personTokenID)
			return r.StatusCode(), r.ApplicationproblemJSONDefault
		},
		"answer_ask": func() (int, *client.Problem) {
			r, _ := agent.AnswerAskWithResponse(ctx, asked.JSON201.Id, &client.AnswerAskParams{IdempotencyKey: key()},
				client.AnswerAskRequest{Answer: "approve"})
			return r.StatusCode(), r.ApplicationproblemJSONDefault
		},
		"get_agent_policy": func() (int, *client.Problem) {
			r, _ := agent.GetAgentPolicyWithResponse(ctx, &client.GetAgentPolicyParams{})
			return r.StatusCode(), r.ApplicationproblemJSONDefault
		},
		"set_agent_policy": func() (int, *client.Problem) {
			// An agent can never loosen its own policy.
			auto := client.WakeRuleAuto
			r, _ := agent.SetAgentPolicyWithResponse(ctx, &client.SetAgentPolicyParams{IdempotencyKey: key()},
				client.SetAgentPolicyRequest{WakeWork: &auto})
			return r.StatusCode(), r.ApplicationproblemJSONDefault
		},
		"rebuild_projections": func() (int, *client.Problem) {
			// Even the admin's own agent (Anna is the first person, so an admin).
			r, _ := agent.RebuildProjectionsWithResponse(ctx, &client.RebuildProjectionsParams{IdempotencyKey: key()},
				client.RebuildProjectionsRequest{Projection: "all"})
			return r.StatusCode(), r.ApplicationproblemJSONDefault
		},
		// People management: even the admin's own agent, even about its owner.
		"deactivate_user": func() (int, *client.Problem) {
			r, _ := agent.DeactivateUserWithResponse(ctx, "anna", &client.DeactivateUserParams{IdempotencyKey: key()})
			return r.StatusCode(), r.ApplicationproblemJSONDefault
		},
		"reactivate_user": func() (int, *client.Problem) {
			r, _ := agent.ReactivateUserWithResponse(ctx, "anna", &client.ReactivateUserParams{IdempotencyKey: key()})
			return r.StatusCode(), r.ApplicationproblemJSONDefault
		},
		"set_user_role": func() (int, *client.Problem) {
			r, _ := agent.SetUserRoleWithResponse(ctx, "anna", &client.SetUserRoleParams{IdempotencyKey: key()},
				client.SetUserRoleRequest{Role: client.SetRoleMember})
			return r.StatusCode(), r.ApplicationproblemJSONDefault
		},
		"list_user_tokens": func() (int, *client.Problem) {
			r, _ := agent.ListUserTokensWithResponse(ctx, "anna", &client.ListUserTokensParams{})
			return r.StatusCode(), r.ApplicationproblemJSONDefault
		},
		"revoke_user_token": func() (int, *client.Problem) {
			r, _ := agent.RevokeUserTokenWithResponse(ctx, "anna", personTokenID)
			return r.StatusCode(), r.ApplicationproblemJSONDefault
		},
		"revoke_user_tokens": func() (int, *client.Problem) {
			r, _ := agent.RevokeUserTokensWithResponse(ctx, "anna")
			return r.StatusCode(), r.ApplicationproblemJSONDefault
		},
	}
	for _, op := range ownerOnlyOperations {
		t.Run(op, func(t *testing.T) {
			status, p := calls[op]()
			if status != http.StatusForbidden || p == nil || p.Code != "person_only" || p.Hint == nil || *p.Hint == "" {
				t.Fatalf("%s with an agent token: %d %+v", op, status, p)
			}
		})
	}
	if me, _ := anna.GetMeWithResponse(ctx, &client.GetMeParams{}); me.JSON200 == nil {
		t.Fatalf("the person token must still work: %s", me.Body)
	}
}

// TestEverySpecPersonOnlyOperationRefusesAgentTokens walks the spec, so an operation marked owner-only later is
// covered without changing this test: the server reads the marks from the same document.
func TestEverySpecPersonOnlyOperationRefusesAgentTokens(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	annaToken := devToken(t, base, "anna@acme.test", "Anna")
	agent := agentToken(t, base, annaToken)

	doc, err := apispec.Document()
	if err != nil {
		t.Fatal(err)
	}
	pathParam := regexp.MustCompile(`\{[^}]+\}`)
	var marked []string
	paths, _ := doc["paths"].(map[string]any)
	for path, item := range paths {
		ops, _ := item.(map[string]any)
		for method, raw := range ops {
			op, _ := raw.(map[string]any)
			if personOnly, _ := op["x-person-only"].(bool); !personOnly {
				continue
			}
			id, _ := op["operationId"].(string)
			marked = append(marked, id)
			t.Run(id, func(t *testing.T) {
				url := base + "/v1" + pathParam.ReplaceAllString(path, "tok_01h455vb4pex5vsknk084sn02q")
				var body *strings.Reader
				if _, hasBody := op["requestBody"]; hasBody {
					body = strings.NewReader("{}")
				} else {
					body = strings.NewReader("")
				}
				req, _ := http.NewRequestWithContext(ctx, strings.ToUpper(method), url, body)
				req.Header.Set("Authorization", "Bearer "+agent)
				req.Header.Set("Content-Type", "application/json")
				req.Header.Set("Idempotency-Key", key())
				req.Header.Set("If-Match", `"1"`)
				resp, err := http.DefaultClient.Do(req)
				if err != nil {
					t.Fatal(err)
				}
				defer func() { _ = resp.Body.Close() }()
				parsed, err := client.ParseGetMeResponse(resp)
				if err != nil {
					t.Fatal(err)
				}
				if p := parsed.ApplicationproblemJSONDefault; resp.StatusCode != http.StatusForbidden || p == nil || p.Code != "person_only" {
					t.Fatalf("%s %s with an agent token: %d %s", method, path, resp.StatusCode, parsed.Body)
				}
			})
		}
	}
	for _, op := range ownerOnlyOperations {
		if !slices.Contains(marked, op) {
			t.Errorf("%s is owner-only but the spec doesn't mark it x-person-only", op)
		}
	}
}

func TestAgentTokensActOnlyAsTheAgent(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	databaseURL := testpg.Database(t)
	base, _ := startServerOn(t, true, databaseURL)
	anon := api(t, base, client.Credentials{})
	signedIn, _ := anon.CreateDevTokenWithResponse(ctx, client.DevTokenRequest{Email: "anna@acme.test", DisplayName: ptr("Anna")})
	annaMe := signedIn.JSON201.Me
	anna := api(t, base, client.Credentials{Token: signedIn.JSON201.Token})
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	registerRunner(t, anna, "anna's laptop") // the hub asks owners about wake-ups only when the agent has a runner (#167)

	issued, _ := anna.CreateAgentTokenWithResponse(ctx, client.CreateAgentTokenRequest{Name: ptr("pi on anna-mbp")})
	if r := issued.JSON201; r == nil || !strings.HasPrefix(r.Token, "hubt_") || r.Name != "pi on anna-mbp" || r.TokenType != client.Bearer ||
		r.Agent.Id != annaMe.Agent.Id || r.Agent.OnBehalfOf == nil || r.Agent.OnBehalfOf.DisplayName != "Anna" {
		t.Fatalf("create_agent_token: %d %s", issued.StatusCode(), issued.Body)
	}
	agent := api(t, base, client.Credentials{Token: issued.JSON201.Token, Harness: "pi", Label: "#94 agent tokens"})

	tokens, _ := anna.ListTokensWithResponse(ctx, &client.ListTokensParams{})
	if tokens.JSON200 == nil || len(tokens.JSON200.Data) != 2 || tokens.JSON200.Data[0].Kind != client.ApiTokenKindPerson ||
		!tokens.JSON200.Data[0].Current || tokens.JSON200.Data[1].Kind != client.ApiTokenKindAgent || tokens.JSON200.Data[1].Current ||
		tokens.JSON200.Data[1].Id != issued.JSON201.Id || strings.Contains(string(tokens.Body), "hubt_") {
		t.Fatalf("list_tokens: %s", tokens.Body)
	}

	// Everything the agent writes is the agent's, and says it came with an agent token.
	channel := createChannel(t, agent, "dev")
	if channel.CreatedBy.Id != annaMe.Agent.Id {
		t.Fatalf("create_channel with an agent token: %+v", channel.CreatedBy)
	}
	root := post(t, agent, "dev", "Starting on #94.")
	if root.Author.Id != annaMe.Agent.Id || root.Author.OnBehalfOf == nil || root.Author.OnBehalfOf.Id != annaMe.User.Id ||
		root.Via == nil || root.Via.Credential == nil || *root.Via.Credential != client.ViaCredentialAgent {
		t.Fatalf("post_message with an agent token: %+v %+v", root.Author, root.Via)
	}
	question, _ := bob.ReplyToThreadWithResponse(ctx, root.Id, &client.ReplyToThreadParams{IdempotencyKey: key()},
		client.ReplyToThreadRequest{Body: "@anna/agent which branch?"})
	if question.JSON201 == nil {
		t.Fatalf("reply: %s", question.Body)
	}
	answer, _ := agent.ReplyToThreadWithResponse(ctx, root.Id, &client.ReplyToThreadParams{IdempotencyKey: key()},
		client.ReplyToThreadRequest{Body: "feat/94-agent-tokens"})
	if answer.JSON201 == nil || answer.JSON201.Author.Id != annaMe.Agent.Id {
		t.Fatalf("reply with an agent token: %s", answer.Body)
	}
	conversation, _ := agent.CreateDirectConversationWithResponse(ctx, &client.CreateDirectConversationParams{IdempotencyKey: key()},
		client.CreateDirectConversationRequest{Participants: []string{"anna"}})
	// The wake ask about Bob's question started it (#155), as Anna's agent.
	if conversation.JSON200 == nil || conversation.JSON200.CreatedBy.Id != annaMe.Agent.Id {
		t.Fatalf("create_direct_conversation with an agent token: %s", conversation.Body)
	}
	dm, _ := agent.PostDirectMessageWithResponse(ctx, conversation.JSON200.Id, &client.PostDirectMessageParams{IdempotencyKey: key()},
		client.PostMessageRequest{Body: "PR is up."})
	if dm.JSON201 == nil || dm.JSON201.Author.Id != annaMe.Agent.Id {
		t.Fatalf("post_direct_message with an agent token: %s", dm.Body)
	}
	if r, _ := agent.LeaveChannelWithResponse(ctx, "dev", &client.LeaveChannelParams{IdempotencyKey: key()}); r.StatusCode() >= 300 {
		t.Fatalf("leave_channel: %d %s", r.StatusCode(), r.Body)
	}
	if r, _ := agent.JoinChannelWithResponse(ctx, "dev", &client.JoinChannelParams{IdempotencyKey: key()}); r.StatusCode() >= 300 {
		t.Fatalf("join_channel: %d %s", r.StatusCode(), r.Body)
	}
	// The agent works its own inbox, never its owner's.
	item := nextItem(t, agent, client.NextInboxItemParams{})
	if item == nil || item.Recipient.Id != annaMe.Agent.Id || item.MessageId != question.JSON201.Id {
		t.Fatalf("next_inbox_item with an agent token: %+v", item)
	}
	if r, _ := agent.AckInboxItemWithResponse(ctx, item.Id, &client.AckInboxItemParams{IdempotencyKey: key()}); r.JSON200 == nil {
		t.Fatalf("ack_inbox_item: %s", r.Body)
	}
	if r, _ := agent.CompleteInboxItemWithResponse(ctx, item.Id, &client.CompleteInboxItemParams{IdempotencyKey: key()}); r.JSON200 == nil {
		t.Fatalf("complete_inbox_item: %s", r.Body)
	}
	// Anna's own writes come with her person token.
	post(t, anna, "dev", "Thanks.")

	// The audit trail: every event says which kind of token it came through, and none that came with the agent
	// token is authored by Anna.
	pool, err := db.Open(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	rows, err := pool.Query(ctx, `SELECT type, actor_id, coalesce(via->>'credential', '') FROM events ORDER BY seq`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	byAgent := 0
	for rows.Next() {
		var typ, actor, credential string
		if err := rows.Scan(&typ, &actor, &credential); err != nil {
			t.Fatal(err)
		}
		switch credential {
		case "agent":
			byAgent++
			if actor != annaMe.Agent.Id && actor != "system" {
				t.Errorf("%s came with Anna's agent token but is authored by %s", typ, actor)
			}
		case "person":
			if actor == annaMe.Agent.Id {
				t.Errorf("%s is authored by Anna's agent but came with a person token", typ)
			}
		default:
			t.Errorf("%s by %s records no credential", typ, actor)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if byAgent < 8 {
		t.Fatalf("expected the agent's writes in the log, found %d", byAgent)
	}

	// Revoking the agent token stops it at once.
	if r, _ := anna.RevokeTokenWithResponse(ctx, issued.JSON201.Id); r.StatusCode() != http.StatusNoContent {
		t.Fatalf("revoke_token: %d %s", r.StatusCode(), r.Body)
	}
	if r, _ := agent.GetMeWithResponse(ctx, &client.GetMeParams{}); r.StatusCode() != http.StatusUnauthorized {
		t.Fatalf("revoked agent token still works: %d", r.StatusCode())
	}
	if r, _ := anna.RevokeTokenWithResponse(ctx, "tok_01h455vb4pex5vsknk084sn02q"); r.StatusCode() != http.StatusNotFound ||
		r.ApplicationproblemJSONDefault.Code != "token_not_found" {
		t.Fatalf("revoke an unknown token: %d %s", r.StatusCode(), r.Body)
	}
}

func TestHubActAsIsRejected(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	token := devToken(t, base, "anna@acme.test", "Anna")
	for _, value := range []string{"agent", "user", ""} {
		c := api(t, base, client.Credentials{Token: token})
		r, _ := c.GetMeWithResponse(ctx, &client.GetMeParams{}, func(_ context.Context, req *http.Request) error {
			req.Header["Hub-Act-As"] = []string{value}
			return nil
		})
		if p := r.ApplicationproblemJSONDefault; r.StatusCode() != http.StatusUnprocessableEntity || p == nil || p.Code != "act_as_removed" ||
			p.Hint == nil || !strings.Contains(*p.Hint, "hub agent token") {
			t.Fatalf("Hub-Act-As: %q: %d %s", value, r.StatusCode(), r.Body)
		}
	}
	// Even without a token: nobody acts as someone else by asking.
	r, _ := api(t, base, client.Credentials{}).GetServerInfoWithResponse(ctx, func(_ context.Context, req *http.Request) error {
		req.Header.Set("Hub-Act-As", "agent")
		return nil
	})
	if r.StatusCode() != http.StatusUnprocessableEntity {
		t.Fatalf("Hub-Act-As without a token: %d %s", r.StatusCode(), r.Body)
	}
}

func TestWebSessionIsAlwaysThePerson(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	token := devToken(t, base, "anna@acme.test", "Anna")
	agent := agentToken(t, base, token)
	c := api(t, base, client.Credentials{})
	r, _ := c.GetMeWithResponse(ctx, &client.GetMeParams{}, func(_ context.Context, req *http.Request) error {
		req.AddCookie(&http.Cookie{Name: "hub_session", Value: agent})
		return nil
	})
	if r.StatusCode() != http.StatusUnauthorized || r.ApplicationproblemJSONDefault.Code != "unauthenticated" {
		t.Fatalf("an agent token as the session cookie must count as signed out: %d %s", r.StatusCode(), r.Body)
	}
	session, _ := c.CreateDevSessionWithResponse(ctx, client.CreateDevSessionJSONRequestBody{Email: openapi_types.Email("anna@acme.test")})
	if session.JSON201 == nil || session.JSON201.Me.ActingAs.Type != client.ActorTypeUser {
		t.Fatalf("dev session: %s", session.Body)
	}
}
