package domain

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

const (
	headOld = "1111111111111111111111111111111111111111"
	headNew = "2222222222222222222222222222222222222222"
)

func prVersion(head string) DiffContent {
	d := validDiff()
	d.Source = DiffSource{Kind: SourceKindPR, Repo: "acme/web-app", PR: 812}
	d.Head = DiffRevision{Ref: "eng-1234", SHA: head}
	return d
}

func codeOf(t *testing.T, err error) string {
	t.Helper()
	var ke *kernel.Error
	if err == nil || !errors.As(err, &ke) {
		t.Fatalf("want a typed error, got %v", err)
	}
	return ke.Code
}

func TestTwoVersionsOfAPullRequestCanBeComparedThroughItsHeads(t *testing.T) {
	t.Parallel()
	plan, err := PlanCompare(prVersion(headOld), prVersion(headNew))
	if err != nil || plan != (ComparePlan{Repo: "acme/web-app", PR: 812, FromSHA: headOld, ToSHA: headNew}) {
		t.Fatalf("plan %+v, %v", plan, err)
	}
}

func TestAVersionWithoutACommitCantBeComparedAtAll(t *testing.T) {
	t.Parallel()
	worktree := validDiff()
	worktree.Head = DiffRevision{Ref: "agent/x", Dirty: true}
	for name, pair := range map[string][2]DiffContent{
		"the earlier is a worktree": {worktree, prVersion(headNew)},
		"the later is a worktree":   {prVersion(headOld), worktree},
		"a head with no commit":     {prVersion(""), prVersion(headNew)},
	} {
		if _, err := PlanCompare(pair[0], pair[1]); codeOf(t, err) != "comparison_needs_commits" {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestOnlyVersionsOfOnePullRequestAreAskedOfGitHubAndTheHintGivesTheCommandForTheRest(t *testing.T) {
	t.Parallel()
	local := func(head string) DiffContent {
		d := prVersion(head)
		d.Source = DiffSource{Kind: "range", Repo: "acme/web-app"}
		return d
	}
	other := prVersion(headNew)
	other.Source.PR = 99
	noRepo := prVersion(headNew)
	noRepo.Source.Repo = ""
	for name, pair := range map[string][2]DiffContent{
		"a local range":                 {local(headOld), local(headNew)},
		"a range then a PR":             {local(headOld), prVersion(headNew)},
		"another pull request":          {prVersion(headOld), other},
		"a pull request without a repo": {prVersion(headOld), noRepo},
	} {
		err := mustFail(t, pair[0], pair[1])
		var ke *kernel.Error
		if codeOf(t, err) != "comparison_not_available" || !errors.As(err, &ke) || !strings.Contains(ke.Hint, "hub diff post --range 1111111..2222222") {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func mustFail(t *testing.T, from, to DiffContent) error {
	t.Helper()
	_, err := PlanCompare(from, to)
	return err
}

func TestOnlyAHeadThatFollowsTheEarlierOneIsWhatAPushChanged(t *testing.T) {
	t.Parallel()
	for status, want := range map[string]bool{"ahead": true, "identical": true, "behind": false, "diverged": false, "": false} {
		body := `{"status":"` + status + `","files":[]}`
		c, err := ParseGitHubComparison([]byte(body))
		if status == "" {
			if codeOf(t, err) != "github_unavailable" {
				t.Errorf("no status: %v", err)
			}
			continue
		}
		if err != nil || c.Followed() != want {
			t.Errorf("%s: followed %v, %v", status, c.Followed(), err)
		}
	}
	for name, body := range map[string]string{"not an object": `[]`, "files not a list": `{"status":"ahead","files":{}}`, "a file without a name": `{"status":"ahead","files":[{"status":"added"}]}`} {
		if _, err := ParseGitHubComparison([]byte(body)); codeOf(t, err) != "github_unavailable" {
			t.Errorf("%s: %v", name, err)
		}
	}
	if c, err := ParseGitHubComparison([]byte(`{"status":"identical"}`)); err != nil || len(c.Files) != 0 {
		t.Errorf("no files: %+v %v", c, err)
	}
}

func TestAComparisonIsADiffThatPassesTheChecksOfAnyDiffAndGuardsEveryFile(t *testing.T) {
	t.Parallel()
	pr := pullOf()
	pr.Title = "Rotate " + fakeSecret
	files := []GitHubFile{
		{Filename: "src/login.go", Status: "modified", Additions: 2, Deletions: 1, Patch: patchOf("@@ -1,3 +1,4 @@\n a\n-b\n+c\n+d\n e")},
		{Filename: "leak.env", Status: "added", Additions: 1, Patch: patchOf("@@ -0,0 +1 @@\n+key = " + fakeSecret)},
		{Filename: "big.csv", Status: "modified", Additions: 9, Deletions: 9},
	}
	plan := ComparePlan{Repo: "acme/web-app", PR: 812, FromSHA: headOld, ToSHA: headNew}
	gd := BuildComparisonDiff(pr, plan, "v1", files, fakeScan)
	raw, err := json.Marshal(gd.Content)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), fakeSecret) {
		t.Fatalf("a secret is in the content: %s", raw)
	}
	if _, err := CheckDiff(string(raw), fakeScan); err != nil {
		t.Fatalf("CheckDiff: %v\n%s", err, raw)
	}
	c := gd.Content
	if gd.Name != "Changes since v1 (acme/web-app#812)" || c.Title != "Changes since 1111111" || c.Source != (DiffSource{Kind: "compare", Repo: "acme/web-app"}) ||
		c.Base.SHA != headOld || c.Head.SHA != headNew || c.Head.Ref != "eng-1234" || c.Stats.Files != 3 || c.Stats.Collapsed != 2 || len(gd.Withheld) != 1 || gd.Withheld[0].Path != "leak.env" {
		t.Fatalf("%+v %+v", gd, c)
	}
	if got := c.Files[2].Collapsed; got == nil || got.Reason != "large" || got.URL != "https://github.com/acme/web-app/compare/"+headOld+"..."+headNew {
		t.Fatalf("a file GitHub gave no patch for links to the comparison on GitHub: %+v", got)
	}
	// A comparison is no source (a push must never supersede it), and it still knows its head commit.
	if source, revision := DiffSourceOf(c); source != "" || revision != headNew {
		t.Fatalf("source %q revision %q", source, revision)
	}
}

func TestAComparisonOfMoreFilesThanAreListedSaysSo(t *testing.T) {
	t.Parallel()
	files := make([]GitHubFile, MaxGitHubFiles+1)
	for i := range files {
		files[i] = GitHubFile{Filename: "f" + strings.Repeat("x", i%7) + string(rune('a'+i%26)) + "/" + strconv.Itoa(i), Status: "added", Additions: 1, Patch: patchOf("@@ -0,0 +1 @@\n+x")}
	}
	gd := BuildComparisonDiff(pullOf(), ComparePlan{Repo: "acme/web-app", PR: 812, FromSHA: headOld, ToSHA: headNew}, "v3", files, fakeScan)
	if len(gd.Content.Files) != MaxGitHubFiles || gd.Content.Omitted == nil || gd.Content.Omitted.Files != 1 || !strings.HasPrefix(gd.Content.Omitted.URL, "https://github.com/acme/web-app/compare/") {
		t.Fatalf("%d files, omitted %+v", len(gd.Content.Files), gd.Content.Omitted)
	}
}

func TestAComparisonIsKeptInNoChainAndNamesTheTwoVersions(t *testing.T) {
	t.Parallel()
	post := Post{
		ID: "art_c", ThreadID: "msg_t", Kind: KindDiff, Name: "Changes since v1", Size: 10, SHA256: "ab", CompareFrom: "art_1", CompareTo: "art_2", WithheldSource: "pr:acme/web-app#812",
		Withheld: []WithheldFile{{Path: "leak.env", Rule: "fake_key"}},
	}
	events, err := Decide(post, Usage{}, Predecessor{})
	if err != nil || len(events) != 2 {
		t.Fatalf("%v %+v", err, events)
	}
	if e := events[0].(ArtifactPosted); e.CompareFrom != "art_1" || e.CompareTo != "art_2" || e.Supersedes != "" || e.Source != "" {
		t.Fatalf("%+v", e)
	}
	if e := events[1].(ArtifactDiffWithheld); e.Source != "pr:acme/web-app#812" {
		t.Fatalf("the admin is told of which pull request: %+v", e)
	}
	// A comparison that is also a version, or names one side only, is not one.
	asVersion, oneSide := post, post
	asVersion.Supersedes = "art_0"
	oneSide.CompareTo = ""
	for name, bad := range map[string]Post{"a version": asVersion, "one side": oneSide} {
		if _, err := Decide(bad, Usage{}, Predecessor{Exists: true, Kind: KindDiff, ThreadID: "msg_t"}); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}
