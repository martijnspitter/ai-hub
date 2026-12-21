package domain

import (
	"encoding/json"
	"strings"
	"testing"
)

func patchOf(s string) *string { return &s }

func pullOf() GitHubPullRequest {
	return GitHubPullRequest{Repo: "acme/web-app", Number: 812, Title: "Fix the login", BaseRef: "main", BaseSHA: strings.Repeat("3", 40), HeadRef: "eng-1234", HeadSHA: strings.Repeat("1", 40)}
}

func TestAPatchBecomesHunksNumberedFromTheirStarts(t *testing.T) {
	t.Parallel()
	hunks, ok := parsePatch("@@ -1,3 +1,4 @@ func main\n one\n-two\n+2\n+2b\n three\n@@ -20 +21,2 @@\n-x\n+y\n+z\n\\ No newline at end of file")
	if !ok || len(hunks) != 2 {
		t.Fatalf("hunks %+v ok %v", hunks, ok)
	}
	h := hunks[0]
	if h.OldStart != 1 || h.OldLines != 3 || h.NewStart != 1 || h.NewLines != 4 || h.Header != "func main" || len(h.Lines) != 5 {
		t.Fatalf("first hunk: %+v", h)
	}
	if l := h.Lines[3]; l.T != "+" || l.O != nil || l.N == nil || *l.N != 3 || l.S != "2b" {
		t.Fatalf("an added row has only a new number: %+v", l)
	}
	if h := hunks[1]; h.OldStart != 20 || h.OldLines != 1 || h.NewStart != 21 || h.NewLines != 2 || *h.Lines[2].N != 22 {
		t.Fatalf("a header without counts means one row: %+v", h)
	}
}

func TestAnEmptyContextRowWhoseSpaceWasTrimmedIsStillARow(t *testing.T) {
	t.Parallel()
	hunks, ok := parsePatch("@@ -1,3 +1,3 @@\n a\n\n-b\n+c")
	if !ok || len(hunks[0].Lines) != 4 || hunks[0].Lines[1].T != " " || hunks[0].Lines[1].S != "" {
		t.Fatalf("%+v %v", hunks, ok)
	}
}

func TestAPatchThatIsNotWhatItsHeaderCountsIsNotKept(t *testing.T) {
	t.Parallel()
	for name, patch := range map[string]string{
		"cut":         "@@ -1,50 +1,50 @@\n-a\n+b",
		"a NUL":       "@@ -1 +1 @@\n-a\x00\n+b",
		"no header":   "-a\n+b",
		"unknown row": "@@ -1 +1 @@\n?a",
	} {
		if _, ok := parsePatch(patch); ok {
			t.Errorf("%s was accepted", name)
		}
	}
}

func TestADiffFromGitHubPassesTheChecksOfAnyDiff(t *testing.T) {
	t.Parallel()
	files := []GitHubFile{
		{Filename: "src/login.go", Status: "modified", Additions: 2, Deletions: 1, Patch: patchOf("@@ -1,3 +1,4 @@\n a\n-b\n+c\n+d\n e")},
		{Filename: "src/new.go", Status: "added", Additions: 1, Patch: patchOf("@@ -0,0 +1 @@\n+x")},
		{Filename: "docs/b.md", PreviousFilename: "docs/a.md", Status: "renamed"},
		{Filename: "logo.png", Status: "modified"},
		{Filename: "pnpm-lock.yaml", Status: "modified", Additions: 3, Deletions: 3, Patch: patchOf("@@ -1 +1 @@\n-a\n+b")},
		{Filename: "big.csv", Status: "modified", Additions: 9, Deletions: 9, BlobURL: "https://github.com/acme/web-app/blob/1111111/big.csv"},
	}
	gd := BuildPullRequestDiff(pullOf(), files, fakeScan)
	raw, err := json.Marshal(gd.Content)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := CheckDiff(string(raw), fakeScan); err != nil {
		t.Fatalf("CheckDiff: %v\n%s", err, raw)
	}
	if gd.Name != "Fix the login (acme/web-app#812)" || gd.Content.Stats.Collapsed != 3 || len(gd.Withheld) != 0 || gd.Content.Omitted != nil {
		t.Fatalf("%+v", gd)
	}
	if c := gd.Content.Files[5].Collapsed; c == nil || c.Reason != "large" || c.URL != "https://github.com/acme/web-app/blob/1111111/big.csv" || c.Lines != 18 {
		t.Fatalf("large: %+v", c)
	}
	if f := gd.Content.Files[2]; f.Status != "R" || f.OldPath != "docs/a.md" || f.Collapsed != nil {
		t.Fatalf("rename: %+v", f)
	}
	if source, revision := DiffSourceOf(gd.Content); source != "pr:acme/web-app#812" || revision != strings.Repeat("1", 40) {
		t.Fatalf("source %q revision %q", source, revision)
	}
}

func TestTheSecretGuardWithholdsTheFileNotTheDiff(t *testing.T) {
	t.Parallel()
	files := []GitHubFile{
		{Filename: "ok.go", Status: "added", Additions: 1, Patch: patchOf("@@ -0,0 +1 @@\n+fine")},
		{Filename: "leak.env", Status: "added", Additions: 2, Patch: patchOf("@@ -0,0 +1,2 @@\n+a\n+key = " + fakeSecret)},
		{Filename: "old.txt", Status: "modified", Additions: 1, Deletions: 1, Patch: patchOf("@@ -1 +1 @@\n-" + fakeSecret + "\n+gone")}, // a removed row is read too
		{Filename: "docs/" + fakeSecret + ".md", Status: "added", Additions: 1, Patch: patchOf("@@ -0,0 +1 @@\n+x")},
	}
	pr := pullOf()
	pr.HeadRef = "branch-" + fakeSecret
	pr.Title = "Rotate " + fakeSecret
	gd := BuildPullRequestDiff(pr, files, fakeScan)
	raw, _ := json.Marshal(gd.Content)
	if strings.Contains(string(raw), fakeSecret) {
		t.Fatalf("the secret is in the content: %s", raw)
	}
	if _, err := CheckDiff(string(raw), fakeScan); err != nil {
		t.Fatalf("CheckDiff: %v", err)
	}
	if len(gd.Withheld) != 3 || gd.Withheld[0].Path != "leak.env" || gd.Withheld[0].Rule != "fake_key" || gd.Withheld[1].Path != "old.txt" || !strings.HasPrefix(gd.Withheld[2].Path, "(withheld file") {
		t.Fatalf("withheld: %+v", gd.Withheld)
	}
	for _, f := range gd.Content.Files[1:] {
		if f.Collapsed == nil || f.Collapsed.Reason != "withheld" || len(f.Hunks) != 0 {
			t.Errorf("%s: %+v", f.Path, f.Collapsed)
		}
	}
	if gd.Content.Files[0].Collapsed != nil || gd.Content.Title != "" || gd.Content.Head.Ref != "" || gd.Name != "acme/web-app#812" {
		t.Fatalf("the rest is whole and the title and the ref that held the secret are left out: %+v %q", gd.Content, gd.Name)
	}
	if gd.Content.Files[1].Additions != 2 || gd.Content.Files[2].Additions != 1 || gd.Content.Files[2].Deletions != 1 {
		t.Fatal("a withheld file keeps its counts")
	}
}

func TestAPullRequestOfMoreFilesThanTheDiffListsSaysHowManyAreLeftOut(t *testing.T) {
	t.Parallel()
	var files []GitHubFile
	for i := 0; i < 3; i++ {
		files = append(files, GitHubFile{Filename: "f" + string(rune('a'+i)), Status: "added", Additions: 1, Patch: patchOf("@@ -0,0 +1 @@\n+x")})
	}
	pr := pullOf()
	pr.ChangedFiles = 3 + 700
	gd := BuildPullRequestDiff(pr, files, fakeScan)
	if gd.Content.Omitted == nil || gd.Content.Omitted.Files != 700 || gd.Content.Omitted.URL != "https://github.com/acme/web-app/pull/812/files" || gd.Content.Stats.Files != 3 {
		t.Fatalf("%+v", gd.Content.Omitted)
	}
}

func TestADiffThatOutgrowsItsBudgetCollapsesTheFilesThatNoLongerFit(t *testing.T) {
	t.Parallel()
	row := strings.Repeat("x", 1500)
	var patch strings.Builder
	patch.WriteString("@@ -0,0 +1,1000 @@\n")
	for i := 0; i < 1000; i++ {
		patch.WriteString("+" + row + "\n")
	}
	p := strings.TrimSuffix(patch.String(), "\n")
	var files []GitHubFile
	for i := 0; i < 3; i++ { // 1.5 MB each
		files = append(files, GitHubFile{Filename: "f" + string(rune('a'+i)) + ".txt", Status: "added", Additions: 1000, Patch: &p})
	}
	gd := BuildPullRequestDiff(pullOf(), files, fakeScan)
	raw, _ := json.Marshal(gd.Content)
	if _, err := CheckDiff(string(raw), fakeScan); err != nil {
		t.Fatalf("CheckDiff: %v", err)
	}
	if gd.Content.Files[0].Collapsed != nil || gd.Content.Files[1].Collapsed == nil || gd.Content.Files[1].Collapsed.Reason != "large" || gd.Content.Files[1].Collapsed.URL == "" {
		t.Fatalf("%+v %+v", gd.Content.Files[0].Collapsed, gd.Content.Files[1].Collapsed)
	}
}

func TestOnlyAPullRequestOfARepoHasASource(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		source DiffSource
		want   string
	}{
		"a pull request":    {DiffSource{Kind: "pr", Repo: "Acme/Web-App", PR: 7}, "pr:acme/web-app#7"},
		"no repo":           {DiffSource{Kind: "pr", PR: 7}, ""},
		"a worktree":        {DiffSource{Kind: "worktree", Repo: "acme/web-app"}, ""},
		"not a github name": {DiffSource{Kind: "pr", Repo: "git.example/acme/web-app", PR: 7}, ""},
	} {
		if got, _ := DiffSourceOf(DiffContent{Source: c.source}); got != c.want {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
	}
}

func TestTheLinksAndTheOmittedFilesOfADiffAreChecked(t *testing.T) {
	t.Parallel()
	d := validDiff()
	d.Files[3].Collapsed.URL = "http://github.com/acme/web-app/pull/1/files"
	d.Omitted = &DiffOmitted{Files: 0, URL: "https://github.com/x"}
	_, err := CheckDiff(diffJSON(t, d), fakeScan)
	if err == nil || !strings.Contains(err.Error(), "invalid_diff") {
		t.Fatalf("%v", err)
	}
	d = validDiff()
	d.Files[3].Collapsed = &DiffCollapsed{Reason: "withheld", Lines: 800}
	d.Omitted = &DiffOmitted{Files: 2, URL: "https://github.com/acme/web-app/pull/1/files"}
	if _, err := CheckDiff(diffJSON(t, d), fakeScan); err != nil {
		t.Fatalf("a withheld file and an omitted count are valid: %v", err)
	}
}
