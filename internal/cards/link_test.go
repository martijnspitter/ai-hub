package cards

import "testing"

func TestLinkText(t *testing.T) {
	for name, tc := range map[string]struct{ data, want string }{
		"pull request": {
			`{"kind": "pull_request", "title": "agent CLI", "url": "https://github.com/acme/web-app/pull/42", "state": "open", "repo": "acme/web-app", "number": 42}`,
			"Pull request acme/web-app#42: agent CLI (open)\n  https://github.com/acme/web-app/pull/42",
		},
		"commit without number or state": {
			`{"kind": "commit", "title": "Fix the flaky test", "url": "https://github.com/acme/web-app/commit/abc123", "repo": "acme/web-app"}`,
			"Commit acme/web-app: Fix the flaky test\n  https://github.com/acme/web-app/commit/abc123",
		},
		"deploy": {
			`{"kind": "deploy", "title": "web-app to staging", "url": "https://deploy.acme.test/runs/7", "state": "succeeded"}`,
			"Deploy: web-app to staging (succeeded)\n  https://deploy.acme.test/runs/7",
		},
		"issue without repo": {
			`{"kind": "issue", "title": "Edit messages", "url": "https://github.com/acme/web-app/issues/87", "number": 87}`,
			"Issue #87: Edit messages\n  https://github.com/acme/web-app/issues/87",
		},
	} {
		t.Run(name, func(t *testing.T) {
			if got := Text(card("link", tc.data)); got != tc.want {
				t.Fatalf("got\n%s\nwant\n%s", got, tc.want)
			}
		})
	}
}

func TestInvalidLinkCardsNameTheField(t *testing.T) {
	for name, tc := range map[string]struct{ data, field, code string }{
		"no url":         {`{"kind": "issue", "title": "t"}`, "/cards/0/data/url", "required"},
		"unknown kind":   {`{"kind": "branch", "title": "t", "url": "https://e.test"}`, "/cards/0/data/kind", "invalid_value"},
		"unknown state":  {`{"kind": "issue", "title": "t", "url": "https://e.test", "state": "wontfix"}`, "/cards/0/data/state", "invalid_value"},
		"script url":     {`{"kind": "issue", "title": "t", "url": "javascript:alert(1)"}`, "/cards/0/data/url", "invalid_url"},
		"number 0":       {`{"kind": "issue", "title": "t", "url": "https://e.test", "number": 0}`, "/cards/0/data/number", "invalid_number"},
		"number text":    {`{"kind": "issue", "title": "t", "url": "https://e.test", "number": "42"}`, "/cards/0/data/number", "invalid_number"},
		"fraction":       {`{"kind": "issue", "title": "t", "url": "https://e.test", "number": 4.2}`, "/cards/0/data/number", "invalid_number"},
		"bidi in title":  {`{"kind": "issue", "title": "a\u202eb", "url": "https://e.test"}`, "/cards/0/data/title", "bidi_control"},
		"escape in repo": {`{"kind": "issue", "title": "t", "url": "https://e.test", "repo": "\u001b[2J"}`, "/cards/0/data/repo", "control_character"},
	} {
		t.Run(name, func(t *testing.T) {
			if f := fieldError(t, card("link", tc.data)); f.Field != tc.field || f.Code != tc.code {
				t.Fatalf("want %s at %s, got %+v", tc.code, tc.field, f)
			}
		})
	}
}
