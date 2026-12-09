package domain

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

func noSecret(string) bool { return false }

const issueDelivery = `{"action":"update","type":"Issue","url":"https://linear.app/acme/issue/ENG-1234/fix","webhookTimestamp":1796899200000,
 "data":{"id":"iss-1","number":1234,"title":"Fix the login","updatedAt":"2026-12-10T10:00:00.000Z","priority":2,
 "state":{"name":"In progress","type":"started"},"team":{"key":"ENG"},"assignee":{"name":"Anna"}}}`

func TestAnIssueDeliveryIsTrimmedToWhatTheHubShows(t *testing.T) {
	t.Parallel()
	e, err := ParseLinear([]byte(issueDelivery), noSecret)
	if err != nil {
		t.Fatal(err)
	}
	if e.Source != KindLinear || e.Event != LinearIssue || e.Action != "update" || e.Repository != "ENG" || e.Number != 1234 || e.IssueID != "iss-1" ||
		e.Title != "Fix the login" || e.Status != "In progress" || e.State != ItemOpen || e.Assignee != "Anna" || e.Priority != "High" ||
		e.URL != "https://linear.app/acme/issue/ENG-1234/fix" {
		t.Fatalf("%+v", e)
	}
	if !e.ProviderTime().Equal(time.Date(2026, 12, 10, 10, 0, 0, 0, time.UTC)) {
		t.Fatalf("provider time %v", e.ProviderTime())
	}
}

func TestACompletedOrCanceledIssueIsClosed(t *testing.T) {
	t.Parallel()
	for state, want := range map[string]string{"triage": ItemOpen, "backlog": ItemOpen, "unstarted": ItemOpen, "started": ItemOpen, "completed": ItemClosed, "canceled": ItemClosed} {
		if got := LinearItemState(state); got != want {
			t.Errorf("%s: %s, want %s", state, got, want)
		}
	}
}

func TestACommentKeepsItsTextInFullAndNamesItsIssueByID(t *testing.T) {
	t.Parallel()
	body := `{"action":"create","type":"Comment","webhookTimestamp":1796899200000,"url":"https://linear.app/acme/issue/ENG-1234#comment-1",
	 "data":{"id":"c-1","body":"Line one\nLine two\u0007 with a bell","issueId":"iss-1","user":{"name":"Bob"}}}`
	e, err := ParseLinear([]byte(body), noSecret)
	if err != nil {
		t.Fatal(err)
	}
	if e.CommentID != "c-1" || e.IssueID != "iss-1" || e.CommentAuthor != "Bob" || e.CommentBody != "Line one\nLine two with a bell" {
		t.Fatalf("%+v", e)
	}
}

func TestAnOverlongCommentIsCutWithAnEllipsis(t *testing.T) {
	t.Parallel()
	body := fmt.Sprintf(`{"action":"create","type":"Comment","data":{"id":"c-1","body":%q,"issueId":"iss-1"}}`, strings.Repeat("x", 6000))
	e, err := ParseLinear([]byte(body), noSecret)
	if err != nil {
		t.Fatal(err)
	}
	if n := len([]rune(e.CommentBody)); n != maxCommentRunes || !strings.HasSuffix(e.CommentBody, "…") {
		t.Fatalf("%d runes, ends %q", n, e.CommentBody[len(e.CommentBody)-4:])
	}
}

func TestATextWithASecretIsWithheldAndNeverKept(t *testing.T) {
	t.Parallel()
	secret := func(s string) bool { return strings.Contains(s, "SECRET") }
	e, err := ParseLinear([]byte(strings.Replace(issueDelivery, "Fix the login", "rotate SECRET", 1)), secret)
	if err != nil {
		t.Fatal(err)
	}
	if e.Title != "" || fmt.Sprint(e.Withheld) != "[title]" {
		t.Fatalf("%+v", e)
	}
	c, err := ParseLinear([]byte(`{"action":"create","type":"Comment","data":{"id":"c-1","body":"the SECRET is","issueId":"i"}}`), secret)
	if err != nil || c.CommentBody != "" || fmt.Sprint(c.Withheld) != "[comment_body]" {
		t.Fatalf("%+v %v", c, err)
	}
}

func TestADeliveryThatIsNotWhatItsTypeSaysIsRefused(t *testing.T) {
	t.Parallel()
	for name, body := range map[string]string{
		"not JSON":                `nope`,
		"no action":               `{"type":"Issue","data":{"id":"x","number":1,"team":{"key":"ENG"}}}`,
		"an issue with no team":   `{"action":"create","type":"Issue","data":{"id":"x","number":1}}`,
		"a comment with no issue": `{"action":"create","type":"Comment","data":{"id":"c"}}`,
		"another type":            `{"action":"create","type":"Project","data":{"id":"x"}}`,
	} {
		if _, err := ParseLinear([]byte(body), noSecret); !errors.Is(err, ErrInvalidLinearPayload) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestADeliveryMustBeFreshToTheMinute(t *testing.T) {
	t.Parallel()
	now := time.UnixMilli(1796899200000)
	sent, ok := LinearTimestamp([]byte(issueDelivery))
	if !ok || !LinearFresh(sent, now) || !LinearFresh(sent, now.Add(59*time.Second)) {
		t.Fatal("a fresh delivery was refused")
	}
	if LinearFresh(sent, now.Add(2*time.Minute)) || LinearFresh(sent, now.Add(-2*time.Minute)) {
		t.Fatal("a stale delivery was accepted")
	}
	if _, ok := LinearTimestamp([]byte(`{"action":"x"}`)); ok {
		t.Fatal("a delivery without a timestamp")
	}
}

func TestOnlyAStatusChangeGetsALine(t *testing.T) {
	t.Parallel()
	item := LinearItem{Team: "ENG", Number: 1234, Title: "Fix the login", State: ItemOpen, Status: "In progress"}
	for _, tc := range []struct{ name, previous, want string }{
		{"first knowledge is no change", "", ""},
		{"the same status", "In progress", ""},
		{"a new status", "Todo", "Linear · issue ENG-1234 → In progress: Fix the login"},
	} {
		_, line := AnnounceLinear("msg_1", tc.previous, item)
		if line != tc.want {
			t.Errorf("%s: %q, want %q", tc.name, line, tc.want)
		}
	}
	if ev, _ := AnnounceLinear("msg_1", "Todo", item); ev.Source != KindLinear || ev.Change != "In progress" || ev.Status != "In progress" || ev.Kind != ItemIssue {
		t.Fatalf("%+v", ev)
	}
}

func TestAWithheldTitleIsNamedInTheLine(t *testing.T) {
	t.Parallel()
	_, line := AnnounceLinear("msg_1", "Todo", LinearItem{Team: "ENG", Number: 1, Status: "Done", Withheld: []string{"title"}})
	if line != "Linear · issue ENG-1 → Done: withheld: secret detected" {
		t.Fatal(line)
	}
}

func TestLinkingIsAnEventUnlessItIsLinkedByHand(t *testing.T) {
	t.Parallel()
	ref := "ENG-1234"
	if ev := LinkIssue("msg_1", ref, false); len(ev) != 1 || ev[0].(ThreadIssueLinked).Issue != "ENG-1234" {
		t.Fatalf("%v", ev)
	}
	if ev := LinkIssue("msg_1", ref, true); len(ev) != 0 {
		t.Fatalf("linking again recorded %v", ev)
	}
	if ev := UnlinkIssue("msg_1", ref, true); len(ev) != 1 || ev[0].(ThreadIssueUnlinked).Issue != "ENG-1234" {
		t.Fatalf("%v", ev)
	}
	if ev := UnlinkIssue("msg_1", ref, false); len(ev) != 0 {
		t.Fatalf("unlinking what is not linked recorded %v", ev)
	}
}

func TestOnlyAnAdminSetUpWithWorkspaceAndTeamsCreatesTheLinearConnection(t *testing.T) {
	t.Parallel()
	if ev, err := CreateLinear("con_1", "acme", []string{"ENG"}, false); err != nil || ev[0].(ConnectionCreated).Kind != KindLinear {
		t.Fatalf("%v %v", ev, err)
	}
	if _, err := CreateLinear("con_1", "acme", nil, false); !errors.Is(err, ErrInvalidLinear) {
		t.Fatal(err)
	}
	if _, err := CreateLinear("con_1", "acme", []string{"ENG"}, true); !errors.Is(err, ErrConnectionExists) {
		t.Fatal(err)
	}
}
