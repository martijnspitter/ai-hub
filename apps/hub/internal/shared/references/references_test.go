package references

import (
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
