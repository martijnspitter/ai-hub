package app

import "testing"

func TestALinkNamesAPullRequestWholeOrNotAtAll(t *testing.T) {
	t.Parallel()
	for link, want := range map[string]string{
		"https://github.com/acme/web-app/pull/812":                "acme/web-app#812",
		"https://github.com/acme/web-app/pull/812#issuecomment-5": "acme/web-app#812", // a comment on it is still the pull request
		"acme/web-app#812": "acme/web-app#812",
		"#812":             "acme/web-app#812", // the thread's repo
		"https://github.com/acme/web-app/issues/812":     "",
		"https://github.com/acme/web-app/commit/1234567": "",
		"see acme/web-app#812":                           "",
		"":                                               "",
	} {
		ref, ok := pullRequestOf(link, "acme/web-app")
		if got := ref.Label; ok && got != want || !ok && want != "" {
			t.Errorf("%q: %q %v, want %q", link, got, ok, want)
		}
	}
	if _, ok := pullRequestOf("#812", ""); ok {
		t.Error("a bare #812 in a thread with no repo names nothing")
	}
}
