package domain

import (
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel/kerneltest"
)

func apply(c Connection, ev kernel.Event) Connection {
	switch ev := ev.(type) {
	case ConnectionCreated:
		c = Connection{Exists: true, ID: ev.ConnectionID, Kind: ev.Kind, Status: StatusActive}
	case ConnectionRevoked:
		c.Status = StatusRevoked
	}
	return c
}

var created = ConnectionCreated{ConnectionID: "con_1", Kind: KindGitHub, AppID: 123, InstallationID: 456}

func TestCreateNeedsAGitHubAppAndOnlyOnePerKind(t *testing.T) {
	create := func(kind string, app, inst int64, active bool) func(Connection) ([]kernel.Event, error) {
		return func(Connection) ([]kernel.Event, error) { return Create("con_1", kind, app, inst, active) }
	}
	kerneltest.Given(t, Connection{}, apply).When(create("github", 123, 456, false)).Then(created)
	kerneltest.Given(t, Connection{}, apply).When(create("gitlab", 123, 456, false)).ThenError("invalid_connection_kind")
	kerneltest.Given(t, Connection{}, apply).When(create("github", 0, 456, false)).ThenError("invalid_github_app")
	kerneltest.Given(t, Connection{}, apply).When(create("github", 123, -1, false)).ThenError("invalid_github_app")
	kerneltest.Given(t, Connection{}, apply).When(create("github", 123, 456, true)).ThenError("connection_exists")
}

func TestRevokeEndsAConnectionOnce(t *testing.T) {
	kerneltest.Given(t, Connection{}, apply, created).When(func(c Connection) ([]kernel.Event, error) { return Revoke(c) }).
		Then(ConnectionRevoked{ConnectionID: "con_1", Kind: KindGitHub})
	kerneltest.Given(t, Connection{}, apply, created, ConnectionRevoked{ConnectionID: "con_1", Kind: KindGitHub}).
		When(func(c Connection) ([]kernel.Event, error) { return Revoke(c) }).ThenNothing()
	kerneltest.Given(t, Connection{}, apply).When(func(c Connection) ([]kernel.Event, error) { return Revoke(c) }).ThenError("connection_not_found")
}

func TestReceiveNeedsAnActiveConnectionAndANewDelivery(t *testing.T) {
	recv := func(seen bool) func(Connection) ([]kernel.Event, error) {
		return func(c Connection) ([]kernel.Event, error) {
			return Receive(c, EventReceived{DeliveryID: "d1", Event: "issues"}, seen)
		}
	}
	want := EventReceived{ConnectionID: "con_1", Source: "github", DeliveryID: "d1", Event: "issues"}
	kerneltest.Given(t, Connection{}, apply, created).When(recv(false)).Then(want)
	kerneltest.Given(t, Connection{}, apply, created).When(recv(true)).ThenError("delivery_replayed")
	kerneltest.Given(t, Connection{}, apply).When(recv(false)).ThenError("connection_not_found")
	kerneltest.Given(t, Connection{}, apply, created, ConnectionRevoked{ConnectionID: "con_1", Kind: KindGitHub}).When(recv(false)).ThenError("connection_not_found")
}

const pullRequest = `{"action":"opened","number":812,"pull_request":{"number":812,"title":"Fix the login","state":"open","draft":true,
"html_url":"https://github.example/acme/web-app/pull/812","updated_at":"2026-12-10T10:00:00Z","user":{"login":"anna"},
"labels":[{"name":"bug"},{"name":"p1"}],"head":{"ref":"eng-1234-login"},"base":{"ref":"main"}},
"repository":{"full_name":"acme/web-app"},"sender":{"login":"bob"}}`

func TestParseGitHubKeepsWhatTheReadModelNeeds(t *testing.T) {
	got, err := ParseGitHub(GitHubPullRequest, []byte(pullRequest), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := EventReceived{
		Source: "github", Event: "pull_request", Action: "opened", Repository: "acme/web-app", Number: 812, Title: "Fix the login",
		State: "open", Draft: true, URL: "https://github.example/acme/web-app/pull/812", HeadBranch: "eng-1234-login", BaseBranch: "main",
		Author: "anna", Sender: "bob", Labels: []string{"bug", "p1"}, UpdatedAt: "2026-12-10T10:00:00Z", Withheld: []string{},
	}
	if got.Title != want.Title || got.Number != 812 || got.HeadBranch != want.HeadBranch || got.Repository != want.Repository || !got.Draft ||
		strings.Join(got.Labels, ",") != "bug,p1" || got.Sender != "bob" || got.Author != "anna" || len(got.Withheld) != 0 {
		t.Fatalf("got %+v", got)
	}
}

func TestParseGitHubWithholdsASecretAndNeverKeepsIt(t *testing.T) {
	hit := func(s string) bool { return strings.Contains(s, "SECRETLOOKING") }
	body := strings.Replace(strings.Replace(pullRequest, "Fix the login", "rotate SECRETLOOKING now", 1), `"bug"`, `"SECRETLOOKING"`, 1)
	got, err := ParseGitHub(GitHubPullRequest, []byte(body), hit)
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "" || strings.Join(got.Labels, ",") != "p1" || strings.Join(got.Withheld, ",") != "title,labels" {
		t.Fatalf("got %+v", got)
	}
}

func TestParseGitHubBoundsAndCleansTexts(t *testing.T) {
	body := strings.Replace(pullRequest, "Fix the login", strings.Repeat("é", 600)+`\u001b[2J\nline`, 1)
	got, err := ParseGitHub(GitHubPullRequest, []byte(body), nil)
	if err != nil || len([]rune(got.Title)) != maxTitleRunes || strings.ContainsRune(got.Title, 0x1b) {
		t.Fatalf("title %d runes, err %v", len([]rune(got.Title)), err)
	}
}

func TestParseGitHubRefusesWhatIsNoItem(t *testing.T) {
	for _, body := range []string{`not json`, `{"action":"opened"}`, `{"pull_request":{"number":1}}`} {
		if _, err := ParseGitHub(GitHubPullRequest, []byte(body), nil); err == nil {
			t.Errorf("%q: no error", body)
		}
	}
	got, err := ParseGitHub(GitHubIssues, []byte(`{"action":"labeled","issue":{"number":7,"title":"Crash","state":"open","labels":[{"name":"bug"}]},"repository":{"full_name":"acme/web-app"}}`), nil)
	if err != nil || got.Number != 7 || got.Labels[0] != "bug" {
		t.Fatalf("issue: %+v, %v", got, err)
	}
	if Recorded("push") || !Recorded("issues") || !Recorded("pull_request") {
		t.Fatal("Recorded")
	}
}
