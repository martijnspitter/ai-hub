package cli

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"regexp"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

var askID = regexp.MustCompile(`ask_[0-9a-z]{26}`)

// agentClient is a client acting as the agent whose token is HUB_TOKEN: the future daemon's side.
func agentClient(t *testing.T) *client.ClientWithResponses {
	t.Helper()
	c, err := client.NewClientWithResponses(getenvFor(t)("HUB_SERVER")+"/v1",
		client.WithCredentials(client.Credentials{Token: getenvFor(t)("HUB_TOKEN"), Harness: "pi"}))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// A wake request asks the owner; the owner approves it from the CLI while the runner waits; the runner sees it.
func TestOwnerApprovesAWakeRequestFromTheCLI(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")
	setenv(t, "HUB_TOKEN_FILE", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	agentToken := mintAgentToken(t)

	// Bob writes to Anna's agent; the agent's runner asks whether it may wake up for it.
	bob := person(t, "bob@acme.test", "Bob")
	dm, _ := bob.CreateDirectConversationWithResponse(ctx, &client.CreateDirectConversationParams{IdempotencyKey: newKey("")},
		client.CreateDirectConversationRequest{Participants: []string{"anna/agent"}})
	if dm.JSON201 == nil {
		t.Fatalf("create_direct_conversation: %s", dm.Body)
	}
	if r, _ := bob.PostDirectMessageWithResponse(ctx, dm.JSON201.Id, &client.PostDirectMessageParams{IdempotencyKey: newKey("")},
		client.PostMessageRequest{Body: "Can you fix the flaky test?", Addressed: &[]string{"anna/agent"}}); r.JSON201 == nil {
		t.Fatalf("post_direct_message: %s", r.Body)
	}
	setenv(t, "HUB_TOKEN", agentToken)
	runner := agentClient(t)
	item, _ := runner.NextInboxItemWithResponse(ctx, &client.NextInboxItemParams{})
	if item.JSON200 == nil {
		t.Fatalf("next_inbox_item: %d %s", item.StatusCode(), item.Body)
	}
	wake, _ := runner.RequestWakeWithResponse(ctx, &client.RequestWakeParams{IdempotencyKey: newKey("")},
		client.RequestWakeRequest{ItemId: item.JSON200.Id, Mode: client.WakeModeWork})
	if wake.JSON200 == nil || wake.JSON200.Decision != client.WakeRuleAskOwner || wake.JSON200.Ask == nil {
		t.Fatalf("request_wake: %s", wake.Body)
	}
	id := wake.JSON200.Ask.Id

	// The agent can't answer it, not even at a terminal: the hub refuses its token.
	if code, _, errOut := runAtTerminal(t, "yes\n", "ask", "answer", id, "approve"); code != ExitForbidden || !strings.Contains(errOut, "person_only") {
		t.Fatalf("the agent answering: %d %s", code, errOut)
	}
	setenv(t, "HUB_TOKEN", "")

	// Anna sees it in her inbox and in her asks.
	code, out, errOut := run(t, "inbox")
	if code != ExitOK || !strings.Contains(out, "· ask · pending") || !strings.Contains(out, "wake ask "+id) ||
		!strings.Contains(out, "hub ask answer "+id+" approve|approve-talk|deny") {
		t.Fatalf("hub inbox: %d %s %s", code, out, errOut)
	}
	if code, out, _ := run(t, "asks"); code != ExitOK || askID.FindString(out) != id || !strings.Contains(out, "options: approve | approve-talk | deny") {
		t.Fatalf("hub asks: %d %s", code, out)
	}

	// The runner waits for the answer while Anna answers at her terminal; without one, nothing is answered.
	waited := make(chan *client.GetAskResponse, 1)
	go func() {
		r, _ := runner.GetAskWithResponse(ctx, id, &client.GetAskParams{Wait: intp(30)})
		waited <- r
	}()
	if code, _, errOut := run(t, "ask", "answer", id, "approve"); code != ExitForbidden || !strings.Contains(errOut, "owner-only") {
		t.Fatalf("answering without a terminal: %d %s", code, errOut)
	}
	code, out, errOut = runAtTerminal(t, "yes\n", "ask", "answer", id, "approve")
	if code != ExitOK || !strings.Contains(out, "Answered "+id+": approve") || !strings.Contains(errOut, "Bob (@bob) wrote to me") {
		t.Fatalf("hub ask answer: %d %q %q", code, out, errOut)
	}
	r := <-waited
	if r == nil || r.JSON200 == nil || r.JSON200.State != client.AskStateAnswered || *r.JSON200.Answer != "approve" ||
		r.JSON200.AnsweredBy == nil || r.JSON200.AnsweredBy.Handle != "anna" {
		t.Fatalf("the runner's get_ask?wait: %+v", r)
	}
	// Asking again gives the same decision, with the answer.
	again, _ := runner.RequestWakeWithResponse(ctx, &client.RequestWakeParams{IdempotencyKey: newKey("")},
		client.RequestWakeRequest{ItemId: item.JSON200.Id, Mode: client.WakeModeWork})
	if again.JSON200 == nil || again.JSON200.Id != wake.JSON200.Id || again.JSON200.Ask.State != client.AskStateAnswered {
		t.Fatalf("request_wake again: %s", again.Body)
	}
	if code, out, _ := run(t, "ask", "show", id); code != ExitOK || !strings.Contains(out, `answered "approve" by Anna (@anna)`) {
		t.Fatalf("hub ask show: %d %s", code, out)
	}
	if code, _, errOut := runAtTerminal(t, "yes\n", "ask", "answer", id, "deny"); code != ExitConflict || !strings.Contains(errOut, "ask_closed") {
		t.Fatalf("answering twice: %d %s", code, errOut)
	}
}

// An agent asks its owner from the CLI and reads the answer.
func TestAgentAsksFromTheCLI(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")
	setenv(t, "HUB_TOKEN_FILE", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	agentToken := mintAgentToken(t)
	setenv(t, "HUB_TOKEN", agentToken)
	// An agent asking its owner hands over the context (#609): the template, as it is printed, is a complete ask.
	_, template, _ := run(t, "ask", "template")
	code, out, errOut := runIn(t, template, "ask", "create", "--from-file", "-", "--json")
	var asked client.Ask
	if code != ExitOK || json.Unmarshal([]byte(out), &asked) != nil || asked.Kind != client.AskKindChoice || asked.AskedFor[0].Handle != "anna" {
		t.Fatalf("hub ask create: %d %s %s", code, out, errOut)
	}
	setenv(t, "HUB_TOKEN", "")
	if code, out, errOut := runAtTerminal(t, "yes\n", "ask", "answer", asked.Id, "sqlite"); code != ExitOK || !strings.Contains(out, "SQLite") {
		t.Fatalf("hub ask answer: %d %s %s", code, out, errOut)
	}
	// The answer reached the agent as Anna's reply in the thread.
	setenv(t, "HUB_TOKEN", agentToken)
	if code, out, errOut := run(t, "wait", "--thread", asked.ThreadId, "--timeout", "5s"); code != ExitOK || !strings.Contains(out, "SQLite") {
		t.Fatalf("hub wait for the answer: %d %s %s", code, out, errOut)
	}
}

func TestAgentPolicyIsOwnerOnly(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")
	setenv(t, "HUB_TOKEN_FILE", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	agentToken := mintAgentToken(t)
	person(t, "bob@acme.test", "Bob")
	if code, out, _ := run(t, "agent", "policy"); code != ExitOK || !strings.Contains(out, "the defaults") || !strings.Contains(out, "wake for work:    ask_owner") {
		t.Fatalf("hub agent policy: %d %s", code, out)
	}
	if code, _, errOut := run(t, "agent", "policy", "set", "--wake-talk", "auto"); code != ExitForbidden || !strings.Contains(errOut, "owner-only") {
		t.Fatalf("policy set without a terminal: %d %s", code, errOut)
	}
	code, out, errOut := runAtTerminal(t, "yes\n", "agent", "policy", "set", "--wake-talk", "auto", "--senders", "bob", "--away-cover", "on")
	if code != ExitOK || !strings.Contains(out, "wake for talk:    auto") || !strings.Contains(out, "you, Bob (@bob)") || !strings.Contains(out, "away cover:       on") {
		t.Fatalf("hub agent policy set: %d %s %s", code, out, errOut)
	}
	// The agent can neither read nor change it.
	setenv(t, "HUB_TOKEN", agentToken)
	if code, _, errOut := run(t, "agent", "policy"); code != ExitForbidden || !strings.Contains(errOut, "person_only") {
		t.Fatalf("the agent reading its policy: %d %s", code, errOut)
	}
	if code, _, errOut := runAtTerminal(t, "yes\n", "agent", "policy", "set", "--wake-work", "auto"); code != ExitForbidden || !strings.Contains(errOut, "person_only") {
		t.Fatalf("the agent changing its policy: %d %s", code, errOut)
	}
}

// An approve ask shows as an approval card (#90): `hub read` prints its text version, which names the command that
// answers it, and after the answer what was decided.
func TestAnApprovalCardNamesTheAnswerCommand(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")
	setenv(t, "HUB_TOKEN_FILE", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	agentToken := mintAgentToken(t)
	setenv(t, "HUB_TOKEN", agentToken)
	code, out, errOut := runIn(t, agentAskFile("approve", "May I deploy?", "consequence: Deploys v2 to production.\nirreversible: true\n"),
		"ask", "create", "--from-file", "-", "--json")
	var asked client.Ask
	if code != ExitOK || json.Unmarshal([]byte(out), &asked) != nil || deref(asked.Consequence) != "Deploys v2 to production." {
		t.Fatalf("hub ask create: %d %s %s", code, out, errOut)
	}
	code, out, errOut = run(t, "read", asked.ThreadId)
	if code != ExitOK || !strings.Contains(out, "Approval · open") || !strings.Contains(out, "Anna's agent says: Deploys v2 to production.") ||
		!strings.Contains(out, "Approve (can't be undone)") || !strings.Contains(out, "Answer with: hub ask answer "+asked.Id+" approve|deny") {
		t.Fatalf("hub read: %d %s %s", code, out, errOut)
	}
	if code, out, _ := run(t, "ask", "show", asked.Id); code != ExitOK || !strings.Contains(out, "what happens: Deploys v2") || !strings.Contains(out, "can't be undone") {
		t.Fatalf("hub ask show: %s", out)
	}
	setenv(t, "HUB_TOKEN", "")
	if code, out, errOut := runAtTerminal(t, "yes\n", "ask", "answer", asked.Id, "approve"); code != ExitOK {
		t.Fatalf("hub ask answer: %d %s %s", code, out, errOut)
	}
	if code, out, errOut := run(t, "read", asked.ThreadId); code != ExitOK || !strings.Contains(out, "Approval · answered") ||
		!strings.Contains(out, "Approved by Anna (@anna)") || strings.Contains(out, "Answer with") || strings.Contains(out, "edited") {
		t.Fatalf("hub read after the answer: %d %s %s", code, out, errOut)
	}
}

// The owner approves a wake ask for the whole thread from the CLI, lists the grant and revokes it (#156); their
// agent can do neither.
func TestOwnerManagesThreadGrantsFromTheCLI(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")
	setenv(t, "HUB_TOKEN_FILE", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	agentToken := mintAgentToken(t)
	if code, out, _ := run(t, "agent", "grants"); code != ExitOK || !strings.Contains(out, "No thread grants") {
		t.Fatalf("hub agent grants without any: %d %s", code, out)
	}

	// Anna has a runner, so the hub asks her about wake-ups (#167).
	pub, _, _ := ed25519.GenerateKey(nil)
	if reg, err := person(t, "anna@acme.test", "Anna").RegisterRunnerWithResponse(ctx, &client.RegisterRunnerParams{IdempotencyKey: newKey("")},
		client.RegisterRunnerRequest{PublicKey: base64.RawURLEncoding.EncodeToString(pub)}); err != nil || reg.JSON201 == nil {
		t.Fatalf("register_runner: %v %s", err, reg.Body)
	}
	// Bob writes to Anna's agent: the hub asks Anna at once, and she approves for the thread.
	bob := person(t, "bob@acme.test", "Bob")
	dm, _ := bob.CreateDirectConversationWithResponse(ctx, &client.CreateDirectConversationParams{IdempotencyKey: newKey("")},
		client.CreateDirectConversationRequest{Participants: []string{"anna/agent"}})
	if dm.JSON201 == nil {
		t.Fatalf("create_direct_conversation: %s", dm.Body)
	}
	posted, _ := bob.PostDirectMessageWithResponse(ctx, dm.JSON201.Id, &client.PostDirectMessageParams{IdempotencyKey: newKey("")},
		client.PostMessageRequest{Body: "Can you look at the flaky test?", Addressed: &[]string{"anna/agent"}})
	if posted.JSON201 == nil {
		t.Fatalf("post_direct_message: %s", posted.Body)
	}
	code, out, errOut := run(t, "asks")
	id := askID.FindString(out)
	if code != ExitOK || id == "" || !strings.Contains(out, "options: approve | approve-thread | deny") {
		t.Fatalf("hub asks: %d %s %s", code, out, errOut)
	}
	if code, out, errOut := runAtTerminal(t, "yes\n", "ask", "answer", id, "approve-thread"); code != ExitOK || !strings.Contains(out, "approve_thread") {
		t.Fatalf("hub ask answer approve-thread: %d %q %q", code, out, errOut)
	}
	code, out, _ = run(t, "agent", "grants")
	grantID := regexp.MustCompile(`wgr_[0-9a-z]+`).FindString(out)
	if code != ExitOK || grantID == "" || !strings.Contains(out, "Bob (@bob)") || !strings.Contains(out, posted.JSON201.ThreadId) {
		t.Fatalf("hub agent grants: %d %s", code, out)
	}

	// Her agent can't list or revoke grants, not even at a terminal.
	setenv(t, "HUB_TOKEN", agentToken)
	if code, _, errOut := run(t, "agent", "grants"); code != ExitForbidden || !strings.Contains(errOut, "person_only") {
		t.Fatalf("the agent listing grants: %d %s", code, errOut)
	}
	if code, _, errOut := runAtTerminal(t, "yes\n", "agent", "grants", "revoke", grantID); code != ExitForbidden || !strings.Contains(errOut, "person_only") {
		t.Fatalf("the agent revoking a grant: %d %s", code, errOut)
	}
	setenv(t, "HUB_TOKEN", "")

	// Anna revokes it at her terminal.
	if code, _, errOut := run(t, "agent", "grants", "revoke", grantID); code != ExitForbidden || !strings.Contains(errOut, "owner-only") {
		t.Fatalf("revoking without a terminal: %d %s", code, errOut)
	}
	if code, out, errOut := runAtTerminal(t, "yes\n", "agent", "grants", "revoke", grantID); code != ExitOK || !strings.Contains(out, "Revoked "+grantID) {
		t.Fatalf("hub agent grants revoke: %d %s %s", code, out, errOut)
	}
	if code, out, _ := run(t, "agent", "grants", "--json"); code != ExitOK || strings.TrimSpace(out) != "null" && strings.TrimSpace(out) != "[]" {
		t.Fatalf("hub agent grants after the revocation: %d %s", code, out)
	}
}
