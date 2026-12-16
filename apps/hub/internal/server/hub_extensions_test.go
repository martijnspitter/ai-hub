package server_test

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// The hub's extensions (ADR-0038 amendment 1, point 3; #738): an admin offers a prompt extension to everyone, withdraws it, and
// turns any of the hub's commands off and on again, the default set's included. Anna is the first person: an admin.

func oncallOffer(version string) client.OfferExtensionRequest {
	args := []client.CommandArg{{Id: "since", Title: "Since", Type: client.CommandArgTypeString, Required: false}}
	return client.OfferExtensionRequest{Id: "acme-oncall", Name: "On-call", Version: version, Commands: []client.OfferedCommand{{
		Id: "handover", Kind: client.OfferedCommandKindPrompt, Title: "Write the on-call handover", Description: "What happened, what is open.",
		Effects: client.OfferedCommandEffectsRead, Args: &args, Prompt: "Write the handover of " + version + " since {{arg.since}} in {{thread}}.",
	}}}
}

func offerExt(t *testing.T, c *client.ClientWithResponses, req client.OfferExtensionRequest) *client.OfferExtensionResponse {
	t.Helper()
	r, err := c.OfferExtensionWithResponse(context.Background(), &client.OfferExtensionParams{IdempotencyKey: key()}, req)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func setEnabled(t *testing.T, c *client.ClientWithResponses, ext, cmd string, enabled bool) *client.SetCommandEnabledResponse {
	t.Helper()
	r, err := c.SetCommandEnabledWithResponse(context.Background(), ext, cmd, &client.SetCommandEnabledParams{IdempotencyKey: key()},
		client.SetCommandEnabledRequest{Enabled: enabled})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func withdrawExt(t *testing.T, c *client.ClientWithResponses, ext string) *client.WithdrawExtensionResponse {
	t.Helper()
	r, err := c.WithdrawExtensionWithResponse(context.Background(), ext, &client.WithdrawExtensionParams{IdempotencyKey: key()})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// listed is the commands c can run, as "<extension>/<id>".
func listed(t *testing.T, c *client.ClientWithResponses) []string {
	t.Helper()
	r, _ := c.ListCommandsWithResponse(context.Background())
	if r.JSON200 == nil {
		t.Fatalf("list_commands: %d %s", r.StatusCode(), r.Body)
	}
	var out []string
	for _, cmd := range r.JSON200.Data {
		out = append(out, cmd.ExtensionId+"/"+cmd.Id)
	}
	return out
}

func TestAnAdminOffersAPromptExtensionAndATeammateRunsIt(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newScopeWorld(t)

	r := offerExt(t, w.anna, oncallOffer("1.2.0"))
	if r.JSON201 == nil || r.JSON201.Default || r.JSON201.OfferedBy == nil || *r.JSON201.OfferedBy != w.annaMe.User.Id ||
		len(r.JSON201.Commands) != 1 || !r.JSON201.Commands[0].Enabled || !strings.Contains(r.JSON201.Commands[0].Prompt, "handover of 1.2.0") {
		t.Fatalf("offer_extension: %d %s", r.StatusCode(), r.Body)
	}

	// Bob, who linked nothing, has it next to the default set, with its prompt, as one of the hub's.
	bobs, _ := w.bob.ListCommandsWithResponse(ctx)
	i := slices.IndexFunc(bobs.JSON200.Data, func(c client.Command) bool { return c.ExtensionId == "acme-oncall" })
	if i != 11 || bobs.JSON200.Data[i].Source != client.CommandSourceHub || bobs.JSON200.Data[i].Prompt == nil ||
		!strings.Contains(*bobs.JSON200.Data[i].Prompt, "handover of 1.2.0") || bobs.JSON200.Data[i].ExtensionName != "On-call" {
		t.Fatalf("Bob's commands: %s", bobs.Body)
	}

	// Anna runs it like the hub's: recorded against 1.2.0, and her agent's daemon gets the prompt of that version.
	inv := runCommand(t, w.anna, "acme-oncall", "handover", w.woke.Id, map[string]string{"since": "monday"})
	if inv.JSON201 == nil || inv.JSON201.Source != client.CommandSourceHub || inv.JSON201.Prompt != nil {
		t.Fatalf("run_command: %d %s", inv.StatusCode(), inv.Body)
	}
	s := startInvocation(w.annasAgent, inv.JSON201.Id)
	if s.JSON200 == nil || s.JSON200.State != client.CommandInvocationStateRunning || s.JSON200.Prompt == nil ||
		!strings.Contains(*s.JSON200.Prompt, "handover of 1.2.0") {
		t.Fatalf("start_command_invocation: %d %s", s.StatusCode(), s.Body)
	}

	// The admin's list holds the default set first, then the offer.
	hub, _ := w.anna.ListHubExtensionsWithResponse(ctx)
	if hub.JSON200 == nil || len(hub.JSON200.Data) != 2 || hub.JSON200.Data[0].Id != "hub" || !hub.JSON200.Data[0].Default ||
		len(hub.JSON200.Data[0].Commands) != 11 || hub.JSON200.Data[1].Id != "acme-oncall" {
		t.Fatalf("list_hub_extensions: %d %s", hub.StatusCode(), hub.Body)
	}

	// The log says who did what: the offer is in the admin audit log.
	audit, _ := w.anna.ListAuditLogWithResponse(ctx, &client.ListAuditLogParams{Type: ptr("extension.offered")})
	if audit.JSON200 == nil || len(audit.JSON200.Data) != 1 {
		t.Fatalf("the audit log: %d %s", audit.StatusCode(), audit.Body)
	}
}

// Only an admin, as themselves: a member and an agent are refused every change and the list.
func TestOnlyAnAdminChangesTheHubsExtensions(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newScopeWorld(t)
	for name, c := range map[string]struct {
		client *client.ClientWithResponses
		status int
		code   string
	}{
		"Bob":          {w.bob, http.StatusForbidden, "admin_required"},
		"Anna's agent": {w.annasAgent, http.StatusForbidden, "person_only"},
	} {
		o := offerExt(t, c.client, oncallOffer("1.0.0"))
		wantExtProblem(t, name+" offering", c.status, c.code, o.StatusCode(), o.ApplicationproblemJSONDefault)
		s := setEnabled(t, c.client, "hub", "standup", false)
		wantExtProblem(t, name+" turning off", c.status, c.code, s.StatusCode(), s.ApplicationproblemJSONDefault)
		wd := withdrawExt(t, c.client, "acme-oncall")
		wantExtProblem(t, name+" withdrawing", c.status, c.code, wd.StatusCode(), wd.ApplicationproblemJSONDefault)
		l, _ := c.client.ListHubExtensionsWithResponse(ctx)
		wantExtProblem(t, name+" listing", c.status, c.code, l.StatusCode(), l.ApplicationproblemJSONDefault)
	}
}

func TestAnOfferIsCheckedLikeAHubExtension(t *testing.T) {
	t.Parallel()
	w := newScopeWorld(t)
	write := oncallOffer("1.0.0")
	write.Commands[0].Effects = client.OfferedCommandEffectsWrite
	hub := oncallOffer("1.0.0")
	hub.Id = "hub"
	big := oncallOffer("1.0.0")
	big.Commands[0].Prompt = strings.Repeat("a", 64<<10+1)
	// A fake value in the shape of a GitHub token, assembled here so this file holds none.
	secret := oncallOffer("1.0.0")
	secret.Commands[0].Prompt = "Deploy with " + "gh" + "p_" + strings.Repeat("A1b2C3d4E5", 4)[:36] + "."
	for name, c := range map[string]struct {
		req  client.OfferExtensionRequest
		code string
	}{
		"a write command":      {write, "invalid_manifest"},
		"the default set's id": {hub, "invalid_manifest"},
		"a prompt over 64 KiB": {big, "invalid_manifest"},
		"a secret in a prompt": {secret, "secret_detected"},
	} {
		r := offerExt(t, w.anna, c.req)
		wantExtProblem(t, name, http.StatusUnprocessableEntity, c.code, r.StatusCode(), r.ApplicationproblemJSONDefault)
	}
	if got := listed(t, w.bob); len(got) != 11 {
		t.Fatalf("a refused offer reached the list: %v", got)
	}
}

// Offering again replaces, with a newer version only; an invocation recorded against the older one ends when taken.
func TestANewerVersionReplacesAnOffer(t *testing.T) {
	t.Parallel()
	w := newScopeWorld(t)
	if r := offerExt(t, w.anna, oncallOffer("1.2.0")); r.JSON201 == nil {
		t.Fatalf("offer: %s", r.Body)
	}
	queued := runCommand(t, w.anna, "acme-oncall", "handover", w.woke.Id, nil).JSON201
	for _, v := range []string{"1.2.0", "1.1.0"} {
		r := offerExt(t, w.anna, oncallOffer(v))
		wantExtProblem(t, "offering "+v+" after 1.2.0", http.StatusConflict, "extension_version_not_newer", r.StatusCode(), r.ApplicationproblemJSONDefault)
	}
	if r := offerExt(t, w.anna, oncallOffer("1.3.0")); r.JSON201 == nil || r.JSON201.Version != "1.3.0" {
		t.Fatalf("offering 1.3.0: %s", r.Body)
	}
	s := startInvocation(w.annasAgent, queued.Id)
	if s.JSON200 == nil || s.JSON200.State != client.CommandInvocationStateFailed || s.JSON200.Prompt != nil ||
		s.JSON200.Reason == nil || !strings.Contains(*s.JSON200.Reason, "another version") {
		t.Fatalf("start after a newer offer: %d %s", s.StatusCode(), s.Body)
	}
	fresh := runCommand(t, w.anna, "acme-oncall", "handover", w.woke.Id, nil).JSON201
	if s := startInvocation(w.annasAgent, fresh.Id); s.JSON200 == nil || s.JSON200.Prompt == nil || !strings.Contains(*s.JSON200.Prompt, "handover of 1.3.0") {
		t.Fatalf("start of 1.3.0: %d %s", s.StatusCode(), s.Body)
	}
}

// The admin turns /standup off: it's gone for everyone, a run is refused, a queued one ends when taken; on again, it's back.
func TestAnAdminTurnsADefaultCommandOffForEveryone(t *testing.T) {
	t.Parallel()
	w := newScopeWorld(t)
	queued := runCommand(t, w.anna, "hub", "standup", w.woke.Id, nil).JSON201
	if queued == nil {
		t.Fatal("run_command failed")
	}
	r := setEnabled(t, w.anna, "hub", "standup", false)
	if r.JSON200 == nil || !r.JSON200.Default {
		t.Fatalf("set_command_enabled: %d %s", r.StatusCode(), r.Body)
	}
	i := slices.IndexFunc(r.JSON200.Commands, func(c client.HubCommand) bool { return c.Id == "standup" })
	if i < 0 || r.JSON200.Commands[i].Enabled {
		t.Fatalf("standup's switch: %s", r.Body)
	}
	// Turning it off again changes nothing.
	if again := setEnabled(t, w.anna, "hub", "standup", false); again.JSON200 == nil {
		t.Fatalf("again: %s", again.Body)
	}
	for name, c := range map[string]*client.ClientWithResponses{"Anna": w.anna, "Bob": w.bob, "Anna's agent": w.annasAgent} {
		if got := listed(t, c); len(got) != 10 || slices.Contains(got, "hub/standup") {
			t.Fatalf("%s's commands: %v", name, got)
		}
	}
	run := runCommand(t, w.bob, "hub", "standup", w.woke.Id, nil)
	wantExtProblem(t, "running a command turned off", http.StatusConflict, "command_turned_off", run.StatusCode(), run.ApplicationproblemJSONDefault)
	s := startInvocation(w.annasAgent, queued.Id)
	if s.JSON200 == nil || s.JSON200.State != client.CommandInvocationStateFailed || s.JSON200.Prompt != nil ||
		s.JSON200.Reason == nil || !strings.Contains(*s.JSON200.Reason, "turned this command off") {
		t.Fatalf("start of a command turned off: %d %s", s.StatusCode(), s.Body)
	}
	none := setEnabled(t, w.anna, "hub", "nope", false)
	wantExtProblem(t, "an unknown command", http.StatusNotFound, "command_not_found", none.StatusCode(), none.ApplicationproblemJSONDefault)

	if on := setEnabled(t, w.anna, "hub", "standup", true); on.JSON200 == nil {
		t.Fatalf("on: %s", on.Body)
	}
	if got := listed(t, w.bob); !slices.Contains(got, "hub/standup") {
		t.Fatalf("standup is back for Bob: %v", got)
	}
}

func TestAnAdminWithdrawsAnOffer(t *testing.T) {
	t.Parallel()
	w := newScopeWorld(t)
	if r := offerExt(t, w.anna, oncallOffer("1.0.0")); r.JSON201 == nil {
		t.Fatalf("offer: %s", r.Body)
	}
	if r := setEnabled(t, w.anna, "acme-oncall", "handover", false); r.JSON200 == nil {
		t.Fatalf("turn off: %s", r.Body)
	}
	if r := setEnabled(t, w.anna, "acme-oncall", "handover", true); r.JSON200 == nil {
		t.Fatalf("turn on: %s", r.Body)
	}
	queued := runCommand(t, w.anna, "acme-oncall", "handover", w.woke.Id, nil).JSON201
	if r := withdrawExt(t, w.anna, "acme-oncall"); r.StatusCode() != http.StatusNoContent {
		t.Fatalf("withdraw: %d %s", r.StatusCode(), r.Body)
	}
	if got := listed(t, w.bob); len(got) != 11 || slices.Contains(got, "acme-oncall/handover") {
		t.Fatalf("Bob's commands after the withdrawal: %v", got)
	}
	run := runCommand(t, w.bob, "acme-oncall", "handover", w.woke.Id, nil)
	wantExtProblem(t, "running a withdrawn command", http.StatusNotFound, "command_not_found", run.StatusCode(), run.ApplicationproblemJSONDefault)
	s := startInvocation(w.annasAgent, queued.Id)
	if s.JSON200 == nil || s.JSON200.State != client.CommandInvocationStateFailed || s.JSON200.Reason == nil || !strings.Contains(*s.JSON200.Reason, "withdrew") {
		t.Fatalf("start of a withdrawn command: %d %s", s.StatusCode(), s.Body)
	}

	again := withdrawExt(t, w.anna, "acme-oncall")
	wantExtProblem(t, "withdrawing again", http.StatusNotFound, "hub_extension_not_found", again.StatusCode(), again.ApplicationproblemJSONDefault)
	def := withdrawExt(t, w.anna, "hub")
	wantExtProblem(t, "withdrawing the default set", http.StatusConflict, "default_extension", def.StatusCode(), def.ApplicationproblemJSONDefault)
	// The version stays: offering the id again needs a newer one.
	same := offerExt(t, w.anna, oncallOffer("1.0.0"))
	wantExtProblem(t, "offering 1.0.0 again", http.StatusConflict, "extension_version_not_newer", same.StatusCode(), same.ApplicationproblemJSONDefault)
	if r := offerExt(t, w.anna, oncallOffer("1.0.1")); r.JSON201 == nil {
		t.Fatalf("offering 1.0.1: %s", r.Body)
	}
}

// A member who linked an extension under an id before it was offered keeps their own: the offer is left out for them.
func TestYourOwnExtensionKeepsItsIDWhenTheHubOffersIt(t *testing.T) {
	t.Parallel()
	w := newScopeWorld(t)
	mine := standupRequest()
	mine.Id = "acme-oncall"
	if r, _ := w.bob.RegisterExtensionWithResponse(context.Background(), &client.RegisterExtensionParams{IdempotencyKey: key()}, mine); r.JSON201 == nil {
		t.Fatalf("link: %s", r.Body)
	}
	if r := offerExt(t, w.anna, oncallOffer("1.0.0")); r.JSON201 == nil {
		t.Fatalf("offer: %s", r.Body)
	}
	if got := listed(t, w.bob); slices.Contains(got, "acme-oncall/handover") {
		t.Fatalf("Bob sees the offer under his own id: %v", got)
	}
	run := runCommand(t, w.bob, "acme-oncall", "handover", w.woke.Id, nil)
	wantExtProblem(t, "Bob running the offer under his id", http.StatusNotFound, "command_not_found", run.StatusCode(), run.ApplicationproblemJSONDefault)
	if got := listed(t, w.anna); !slices.Contains(got, "acme-oncall/handover") {
		t.Fatalf("Anna has the offer: %v", got)
	}
}

// Linking an id the hub offers is allowed at any time, and your own wins: the offer is left out for you until you unlink yours.
func TestLinkingAnOfferedIDYourOwnWins(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newScopeWorld(t)
	if r := offerExt(t, w.anna, oncallOffer("1.0.0")); r.JSON201 == nil {
		t.Fatalf("offer: %s", r.Body)
	}
	mine := standupRequest()
	mine.Id = "acme-oncall"
	if r, _ := w.bob.RegisterExtensionWithResponse(ctx, &client.RegisterExtensionParams{IdempotencyKey: key()}, mine); r.JSON201 == nil {
		t.Fatalf("Bob linking the offered id: %d %s", r.StatusCode(), r.Body)
	}
	got := listed(t, w.bob)
	if slices.Contains(got, "acme-oncall/handover") || !slices.Contains(got, "acme-oncall/standup") {
		t.Fatalf("Bob's commands while his own is linked: %v", got)
	}
	if got := listed(t, w.anna); !slices.Contains(got, "acme-oncall/handover") {
		t.Fatalf("Anna has the offer: %v", got)
	}
	if r, _ := w.bob.UnlinkExtensionWithResponse(ctx, "acme-oncall", &client.UnlinkExtensionParams{IdempotencyKey: key()}); r.StatusCode() != http.StatusNoContent {
		t.Fatalf("unlink: %d %s", r.StatusCode(), r.Body)
	}
	got = listed(t, w.bob)
	if !slices.Contains(got, "acme-oncall/handover") || slices.Contains(got, "acme-oncall/standup") {
		t.Fatalf("Bob's commands after unlinking: %v", got)
	}

	// `hub` stays the hub's own.
	hub := standupRequest()
	hub.Id = "hub"
	r, _ := w.bob.RegisterExtensionWithResponse(ctx, &client.RegisterExtensionParams{IdempotencyKey: key()}, hub)
	wantExtProblem(t, "linking hub", http.StatusUnprocessableEntity, "invalid_manifest", r.StatusCode(), r.ApplicationproblemJSONDefault)
}

func TestRebuildingReproducesTheHubsExtensions(t *testing.T) {
	t.Parallel()
	w := newScopeWorld(t)
	pool := openPool(t, w.databaseURL)
	other := oncallOffer("0.1.0")
	other.Id = "acme-other"
	for _, req := range []client.OfferExtensionRequest{oncallOffer("1.0.0"), oncallOffer("1.1.0"), other} {
		if r := offerExt(t, w.anna, req); r.JSON201 == nil {
			t.Fatalf("offer: %s", r.Body)
		}
	}
	setEnabled(t, w.anna, "hub", "gate", false)
	setEnabled(t, w.anna, "acme-oncall", "handover", false)
	setEnabled(t, w.anna, "acme-other", "handover", false)
	withdrawExt(t, w.anna, "acme-other")

	tables := []string{"hub_extensions", "hub_extension_commands", "hub_extension_versions", "hub_commands_off"}
	before := readModels(t, pool)
	for _, table := range tables {
		if before[table] == "[]" {
			t.Fatalf("%s is empty before the rebuild", table)
		}
	}
	if r := rebuild(t, w.anna, "extensions"); r.JSON200 == nil {
		t.Fatalf("rebuild: %d %s", r.StatusCode(), r.Body)
	}
	after := readModels(t, pool)
	for _, table := range tables {
		if after[table] != before[table] {
			t.Fatalf("%s changed by a rebuild:\n%s\n%s", table, before[table], after[table])
		}
	}
}
