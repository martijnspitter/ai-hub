package references

import (
	"fmt"
	"slices"
	"testing"
)

func labels(refs []Reference) []string {
	out := []string{}
	for _, r := range refs {
		out = append(out, r.Label)
	}
	return out
}

func TestReferencesAreReadAsTheWebReadsThem(t *testing.T) {
	for _, tc := range []struct {
		name, text, repo string
		want             []string
	}{
		{"a URL, a short form and a bare number in a thread with a repo", "see https://github.com/acme/web-app/pull/12 and acme/api#3 and #7", "github.com/acme/web-app", []string{"acme/web-app#12", "acme/api#3", "acme/web-app#7"}},
		{"a bare number without a repo stays text", "fixes #7", "", []string{}},
		{"the same item once, whichever way it is written", "acme/web-app#12 https://github.com/acme/web-app/issues/12#issuecomment-5 #12", "acme/web-app", []string{"acme/web-app#12"}},
		{"code is skipped", "run `acme/web-app#1`\n```\nacme/web-app#2\n```\nacme/web-app#3", "", []string{"acme/web-app#3"}},
		{"an ordinal is no issue", "step #1 then #2", "acme/web-app", []string{"acme/web-app#2"}},
		{"commits and other hosts are no pull requests or issues", "https://github.com/acme/web-app/commit/1a2b3c4d https://example.com/acme/web-app/pull/9", "", []string{}},
		{"a longer word around it is no reference", "xacme/web-app#12y mail@acme/web-app#4", "", []string{}},
	} {
		if got := labels(Extract(tc.text, tc.repo)); !slices.Equal(got, tc.want) {
			t.Errorf("%s: %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestAOfURL(t *testing.T) {
	if r, ok := OfURL("https://github.com/acme/web-app/pull/42"); !ok || r.Kind != KindPullRequest || r.Number != 42 || r.Key != "acme/web-app#42" {
		t.Errorf("a pull request: %+v %v", r, ok)
	}
	for _, u := range []string{"https://github.com/acme/web-app/actions/runs/1", "https://example.com/a/b/pull/1", "see https://github.com/acme/web-app/pull/42"} {
		if _, ok := OfURL(u); ok {
			t.Errorf("%q is no reference", u)
		}
	}
}

func TestMentionsSplitsNamedFromBareReferences(t *testing.T) {
	named, bare := Mentions("see acme/web-app#12 and #7, step #1, `#9` and #7 again, https://github.com/acme/api/issues/3")
	if got := labels(named); !slices.Equal(got, []string{"acme/web-app#12", "acme/api#3"}) {
		t.Errorf("named %v", got)
	}
	if !slices.Equal(bare, []int{7}) {
		t.Errorf("bare %v", bare)
	}
}

func TestLinearKeysAndURLs(t *testing.T) {
	t.Parallel()
	got := Linear("Fix ENG-1234 (see https://linear.app/acme/issue/web-77/the-slug), not eng-5, UTF-8 or `ENG-9`.\n```\nENG-10\n```")
	var keys []string
	for _, r := range got {
		keys = append(keys, r.Identifier())
	}
	// UTF-8 looks like a key: whether the team is covered is the caller's call.
	if want := "[ENG-1234 WEB-77 UTF-8]"; fmt.Sprint(keys) != want {
		t.Fatalf("got %v, want %s", keys, want)
	}
	if got := Linear("see https://example.com/ENG-1 and acme/ENG-2 and ENG-3-x and xENG-4"); len(got) != 0 {
		t.Fatalf("not keys: %v", got)
	}
}

func TestLinearKeysInABranchOrATitle(t *testing.T) {
	t.Parallel()
	got := LinearInBranchOrTitle("martijn/eng-1234-fix-login", "ENG-1234: Fix the login, also web-9")
	if fmt.Sprint(got) != "[eng-1234 web-9]" {
		t.Fatalf("got %v", got)
	}
	if got := LinearInBranchOrTitle("agent/abcd1234", "no key"); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
}

func TestTypedReferencesAreTheFormsAPersonTypes(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		in   string
		want Typed
	}{
		{"acme/web-app#812", Typed{Kind: KindEither, Repo: "acme/web-app", Number: 812}},
		{"  #812 ", Typed{Kind: KindEither, Number: 812}},
		{"812", Typed{Kind: KindEither, Number: 812}},
		{"https://github.com/acme/web-app/pull/812", Typed{Kind: KindPullRequest, Repo: "acme/web-app", Number: 812}},
		{"https://github.com/acme/web-app/issues/9#issuecomment-5", Typed{Kind: KindIssue, Repo: "acme/web-app", Number: 9}},
		{"ENG-1234", Typed{Kind: KindIssue, Linear: "ENG-1234", Number: 1234}},
		{"eng-1234", Typed{Kind: KindIssue, Linear: "ENG-1234", Number: 1234}},
		{"https://linear.app/acme/issue/ENG-77/the-slug", Typed{Kind: KindIssue, Linear: "ENG-77", Number: 77}},
	} {
		got, ok := ParseTyped(tc.in)
		if !ok || got != tc.want {
			t.Errorf("ParseTyped(%q) = %+v, %v; want %+v", tc.in, got, ok, tc.want)
		}
	}
	for _, in := range []string{"", "fix the login", "#0", "acme/web-app", "https://github.com/acme/web-app/commit/1a2b3c4d", "https://example.com/a/b/pull/1", "acme/web-app#12 and #13", "-3"} {
		if got, ok := ParseTyped(in); ok {
			t.Errorf("ParseTyped(%q) = %+v, want no reference", in, got)
		}
	}
}

func TestATypedReferenceHasTheKeyOfTheThreadsReferences(t *testing.T) {
	t.Parallel()
	ty, _ := ParseTyped("Acme/Web-App#12")
	if ty.Key() != "acme/web-app#12" || ty.Label() != "Acme/Web-App#12" {
		t.Errorf("key %q, label %q", ty.Key(), ty.Label())
	}
	lin, _ := ParseTyped("eng-5")
	if lin.Key() != "linear:eng-5" || lin.Label() != "ENG-5" {
		t.Errorf("Linear key %q, label %q", lin.Key(), lin.Label())
	}
}

func TestALineSaysTheStateAndTheCI(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		label, title, state string
		ci                  *CI
		want                string
	}{
		{"acme/web-app#812", "Fix login", "open", &CI{State: "passed", Done: 5, Total: 5}, "acme/web-app#812 Fix login (open, CI passed)"},
		{"acme/web-app#812", "Fix login", "open", &CI{State: "failed", Done: 5, Total: 5, Failed: 2}, "acme/web-app#812 Fix login (open, CI failed: 2 of 5 checks)"},
		{"acme/web-app#812", "", "draft", &CI{State: "running", Done: 3, Total: 5}, "acme/web-app#812 (draft, CI running: 3 of 5 checks done)"},
		{"acme/web-app#9", "A\ntitle  on\tlines", "closed", nil, "acme/web-app#9 A title on lines (closed)"},
		{"acme/web-app#9", "", "unknown", nil, "acme/web-app#9 (state unknown)"},
	} {
		if got := Line(tc.label, tc.title, tc.state, tc.ci); got != tc.want {
			t.Errorf("Line = %q, want %q", got, tc.want)
		}
	}
}

func TestCommitsAreReadFromTheirGitHubURLs(t *testing.T) {
	t.Parallel()
	const full = "4e1c9d2a7b8f0123456789abcdef0123456789ab"
	for _, tc := range []struct {
		name, text string
		want       []string
	}{
		{"a short sha", "see https://github.com/acme/web-app/commit/4E1C9D2 for it", []string{"acme/web-app@4e1c9d2"}},
		{"a full sha", "https://github.com/acme/web-app/commit/" + full, []string{"acme/web-app@4e1c9d2"}},
		{"a commit of a pull request", "https://github.com/acme/web-app/pull/12/commits/4e1c9d2.", []string{"acme/web-app@4e1c9d2"}},
		{"a page of the commit", "https://github.com/acme/web-app/commit/4e1c9d2#diff-abc and https://github.com/acme/web-app/commit/4e1c9d2/checks", []string{"acme/web-app@4e1c9d2"}},
		{"the same sha written two ways is two (the thread merges a prefix)", "https://github.com/acme/web-app/commit/4e1c9d2 https://github.com/acme/web-app/commit/" + full, []string{"acme/web-app@4e1c9d2", "acme/web-app@4e1c9d2"}},
		{"too short", "https://github.com/acme/web-app/commit/4e1c9d", nil},
		{"longer than a sha", "https://github.com/acme/web-app/commit/" + full + "0", nil},
		{"not hex", "https://github.com/acme/web-app/commit/4e1c9dz", nil},
		{"another host", "https://example.com/acme/web-app/commit/4e1c9d2", nil},
		{"a bare sha is no reference", "fixed in 4e1c9d2, commit 4e1c9d2", nil},
		{"code is skipped", "`https://github.com/acme/web-app/commit/4e1c9d2`\n```\nhttps://github.com/acme/web-app/commit/aaaaaaa\n```", nil},
		{"part of a longer word", "xhttps://github.com/acme/web-app/commit/4e1c9d2 and a@https://github.com/acme/web-app/commit/bbbbbbb", nil},
		{"a pull request is none", "https://github.com/acme/web-app/pull/12", nil},
	} {
		var got []string
		for _, r := range Commits(tc.text) {
			got = append(got, r.Label)
		}
		if !slices.Equal(got, tc.want) {
			t.Errorf("%s: %v, want %v", tc.name, got, tc.want)
		}
	}
	r := Commits("https://github.com/Acme/Web-App/commit/" + full)[0]
	if r.Repo != "Acme/Web-App" || r.SHA != full || r.Key != "acme/web-app@"+full || r.URL != "https://github.com/Acme/Web-App/commit/"+full || r.Label != "Acme/Web-App@4e1c9d2" {
		t.Errorf("the parts: %+v", r)
	}
	// Commits are no pull requests or issues: Extract and Mentions never see them.
	if refs := Extract("https://github.com/acme/web-app/commit/4e1c9d2 https://github.com/acme/web-app/pull/12/commits/4e1c9d2", "acme/web-app"); len(refs) != 0 {
		t.Errorf("Extract: %v", labels(refs))
	}
}

func TestACommitTypedForAnOperation(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{
		"https://github.com/acme/web-app/commit/4e1c9d2":        "acme/web-app@4e1c9d2",
		"https://github.com/acme/web-app/commit/4e1c9d2#diff-1": "acme/web-app@4e1c9d2",
		"acme/web-app@4E1C9D2":                                  "acme/web-app@4e1c9d2",
		"  4e1c9d2  ":                                           "acme/web-app@4e1c9d2",
	} {
		if r, ok := ParseTypedCommit(in, "github.com/acme/web-app"); !ok || r.Label != want {
			t.Errorf("%q: %+v %v", in, r, ok)
		}
	}
	for _, in := range []string{"", "the login fix", "acme/web-app#12", "https://github.com/acme/web-app/pull/12", "4e1c9d", "https://github.com/acme/web-app/commit/4e1c9d2 and more", "acme/web-app@4e1c9d2 acme/web-app@aaaaaaa"} {
		if r, ok := ParseTypedCommit(in, "acme/web-app"); ok {
			t.Errorf("%q is no commit: %+v", in, r)
		}
	}
	if _, ok := ParseTypedCommit("4e1c9d2", ""); ok {
		t.Error("a bare sha in a thread without a repo names no commit")
	}
	if !SameCommit("4e1c9d2", "4e1c9d2a7b8f") || SameCommit("4e1c9d2", "4e1c9d3a7b8f") || SameCommit("4e1c9d", "4e1c9d2") {
		t.Error("SameCommit")
	}
}
