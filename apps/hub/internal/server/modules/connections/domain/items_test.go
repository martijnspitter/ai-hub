package domain

import "testing"

func TestItemStateFromADelivery(t *testing.T) {
	for _, tc := range []struct {
		state         string
		merged, draft bool
		want          string
	}{
		{"open", false, false, ItemOpen},
		{"open", false, true, ItemDraft},
		{"closed", false, false, ItemClosed},
		{"closed", true, false, ItemMerged},
		{"closed", true, true, ItemMerged},
	} {
		if got := ItemState(tc.state, tc.merged, tc.draft); got != tc.want {
			t.Errorf("%+v: %s, want %s", tc, got, tc.want)
		}
	}
}

func TestWhatChangedIsAStateChangeAndNothingElseGetsALine(t *testing.T) {
	for _, tc := range []struct {
		name, previous, state, action string
		fetched                       bool
		want                          string
	}{
		{"a new pull request", "", ItemOpen, "opened", false, "opened"},
		{"a first delivery that is no opening says nothing", "", ItemOpen, "edited", false, ""},
		{"a first delivery of an ended item is news", "", ItemMerged, "closed", false, "merged"},
		{"first knowledge by a fetch is no change", "", ItemMerged, "reconciled", true, ""},
		{"merged", ItemOpen, ItemMerged, "closed", false, "merged"},
		{"closed", ItemOpen, ItemClosed, "closed", false, "closed"},
		{"reopened", ItemClosed, ItemOpen, "reopened", false, "reopened"},
		{"ready for review", ItemDraft, ItemOpen, "ready_for_review", false, "ready for review"},
		{"back to draft", ItemOpen, ItemDraft, "converted_to_draft", false, "converted to draft"},
		{"a fetch that finds a missed merge", ItemOpen, ItemMerged, "reconciled", true, "merged"},
		{"the same state", ItemOpen, ItemOpen, "synchronize", false, ""},
	} {
		if got := Change(tc.previous, tc.state, tc.action, tc.fetched); got != tc.want {
			t.Errorf("%s: %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestTheEventLineMarksItsSourceAndNeverCarriesAWithheldTitle(t *testing.T) {
	i := Item{Repository: "acme/web-app", Number: 812, Kind: ItemPullRequest, Title: "Fix\nthe   login", State: ItemMerged}
	if got := Line(i, "merged"); got != "GitHub · pull request acme/web-app#812 merged: Fix the login" {
		t.Errorf("line %q", got)
	}
	i = Item{Repository: "acme/web-app", Number: 7, Kind: ItemIssue, Withheld: []string{"title"}}
	if got := Line(i, "closed"); got != "GitHub · issue acme/web-app#7 closed: withheld: secret detected" {
		t.Errorf("line %q", got)
	}
	ev, line := Announce("msg_1", ItemOpen, Item{Repository: "acme/web-app", Number: 1, Kind: ItemIssue, State: ItemOpen}, "edited", false)
	if line != "" || ev.Change != "" || ev.Reviewers == nil || ev.Withheld == nil {
		t.Errorf("an edit: %+v %q", ev, line)
	}
}

// #761: a GitHub issue's status moves the thread's tag (linked_item.changed) but adds no event line; open and closed keep theirs.
func TestAStatusMoveIsAnnouncedWithoutAnEventLine(t *testing.T) {
	next := Item{Repository: "acme/web-app", Number: 7, Kind: ItemIssue, Title: "Crash", State: ItemOpen, Status: "In review", StateType: "started"}
	ev, line := Announce("msg_1", ItemOpen, next, "status_changed", false)
	if line != "" || ev.Change != "" || ev.Status != "In review" || ev.StateType != "started" {
		t.Errorf("a status move: %+v %q", ev, line)
	}
	next.State, next.Status, next.StateType = ItemClosed, "Done", "completed"
	ev, line = Announce("msg_1", ItemOpen, next, "closed", false)
	if line != "GitHub · issue acme/web-app#7 closed: Crash" || ev.Change != "closed" || ev.Status != "Done" || ev.StateType != "completed" {
		t.Errorf("closing: %+v %q", ev, line)
	}
}
