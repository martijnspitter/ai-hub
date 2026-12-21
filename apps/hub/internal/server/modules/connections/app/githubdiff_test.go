package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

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

// GitHub's compare of two commits is read page by page into one answer: its first page's object with every file listed, at most the most asked for
// (#849). A commit GitHub doesn't have is not found, and nothing that isn't a commit or a repo goes into the URL.
func TestACompareIsReadPageByPageIntoOneAnswerWithTheFilesOfAllPages(t *testing.T) {
	t.Parallel()
	const head, base = "2222222222222222222222222222222222222222", "1111111111111111111111111111111111111111"
	var pages []string
	gh := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pages = append(pages, r.URL.Path+"?"+r.URL.RawQuery)
		if r.Header.Get("Authorization") != "Bearer tok" {
			http.Error(w, "no", http.StatusUnauthorized)
			return
		}
		if !strings.Contains(r.URL.Path, base+"..."+head) {
			http.Error(w, `{"message":"Not Found"}`, http.StatusNotFound)
			return
		}
		n := filesPerPage
		if r.URL.Query().Get("page") == "3" {
			n = 7 // the last, short page
		}
		files := make([]map[string]any, n)
		for i := range files {
			files[i] = map[string]any{"filename": fmt.Sprintf("f-%s-%d", r.URL.Query().Get("page"), i), "status": "added"}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"status": "ahead", "ahead_by": 2, "files": files})
	}))
	t.Cleanup(gh.Close)
	c := &GitHubClient{BaseURL: gh.URL}
	tok := InstallationToken{Token: "tok"}

	body, found, err := c.Compare(context.Background(), tok, "acme/web-app", base, head, 500)
	if err != nil || !found {
		t.Fatalf("found %v, %v", found, err)
	}
	var got struct {
		Status string
		Files  []struct{ Filename string }
	}
	if err := json.Unmarshal(body, &got); err != nil || got.Status != "ahead" || len(got.Files) != 2*filesPerPage+7 || got.Files[0].Filename != "f-1-0" || got.Files[len(got.Files)-1].Filename != "f-3-6" {
		t.Fatalf("%s: %v", body, err)
	}
	if len(pages) != 3 || !strings.Contains(pages[1], "page=2") {
		t.Fatalf("pages: %v", pages)
	}

	// No more than asked for.
	body, _, _ = c.Compare(context.Background(), tok, "acme/web-app", base, head, 60)
	if err := json.Unmarshal(body, &got); err != nil || len(got.Files) != 60 {
		t.Fatalf("%d files: %v", len(got.Files), err)
	}

	// A commit GitHub doesn't have is not found; what isn't a repo or a commit never reaches GitHub.
	pages = nil
	if _, found, err := c.Compare(context.Background(), tok, "acme/web-app", "9999999", head, 500); found || err != nil {
		t.Fatalf("a missing commit: found %v, %v", found, err)
	}
	for name, args := range map[string][3]string{"repo": {"acme/web-app/../x", base, head}, "base": {"acme/web-app", base + "/..", head}, "head": {"acme/web-app", base, "main"}} {
		if _, found, err := c.Compare(context.Background(), tok, args[0], args[1], args[2], 500); found || err != nil {
			t.Errorf("%s: found %v, %v", name, found, err)
		}
	}
	if len(pages) != 1 {
		t.Fatalf("something not valid was sent to GitHub: %v", pages)
	}
}
