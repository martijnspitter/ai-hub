package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// `hub diff compare` (#849): what changed in a diff since an earlier version. The success path needs GitHub (the hub asks it for the compare of two
// pull request heads) and is tested against the fake GitHub in internal/server; here the CLI's part: naming the versions, the exit codes
// and the hints of the cases where there is none, and what it prints.

func TestDiffCompareSaysWhyAWorktreeOrALocalRangeHasNoComparison(t *testing.T) {
	t.Parallel()
	thread, r := signedInAgentWithRepo(t)
	r.write("src/app.go", appSource("func App() { one() }"))
	one := r.commit("One call")
	r.write("src/app.go", appSource("func App() { one(); two() }"))
	two := r.commit("Two calls")

	// A worktree has no commit: refused with the way out, nothing asked of anyone.
	r.write("src/app.go", appSource("func App() { three() }"))
	_, out, _ := run(t, "diff", "post", thread, "--worktree", "--dir", r.dir)
	w1 := artifactIDRe.FindString(out)
	_, out, _ = run(t, "diff", "post", thread, "--worktree", "--dir", r.dir, "--supersedes", w1, "--context", "4")
	w2 := artifactIDRe.FindString(out)
	for _, args := range [][]string{{w1, w2}, {w2, "v1..v2"}} {
		code, out, errOut := run(t, append([]string{"diff", "compare"}, args...)...)
		if code != ExitConflict || out != "" || !strings.Contains(errOut, "comparison_needs_commits") || !strings.Contains(errOut, "hint: ") || !strings.Contains(errOut, "Commit it") {
			t.Errorf("%v: %d %q %q", args, code, out, errOut)
		}
	}

	// A local range has commits, but the hub only asks GitHub about a pull request: the hint is the command that posts the same change.
	r.git("checkout", "-q", "--", ".")
	_, out, _ = run(t, "diff", "post", thread, "--range", "main.."+one, "--dir", r.dir)
	r1 := artifactIDRe.FindString(out)
	_, out, _ = run(t, "diff", "post", thread, "--range", "main.."+two, "--dir", r.dir, "--supersedes", r1)
	r2 := artifactIDRe.FindString(out)
	code, out, errOut := run(t, "diff", "compare", r1, r2)
	if code != ExitConflict || out != "" || !strings.Contains(errOut, "comparison_not_available") || !strings.Contains(errOut, "hub diff post --range "+one[:7]+".."+two[:7]) {
		t.Fatalf("a local range: %d %q %q", code, out, errOut)
	}

	// Versions are named oldest first, and only the ones there are; the earlier one comes first.
	if code, _, errOut := run(t, "diff", "compare", r1, "v1..v9"); code != ExitUsage || !strings.Contains(errOut, "v9 is not a version of this diff: it has 2 versions") {
		t.Errorf("v9: %d %q", code, errOut)
	}
	if code, _, errOut := run(t, "diff", "compare", r1, "v2..v1"); code != ExitUsage || !strings.Contains(errOut, "invalid_comparison") || !strings.Contains(errOut, "hint: ") {
		t.Errorf("the later first: %d %q", code, errOut)
	}
	if code, _, errOut := run(t, "diff", "compare", r1, r1); code != ExitUsage || !strings.Contains(errOut, "invalid_comparison") {
		t.Errorf("the same version: %d %q", code, errOut)
	}
	if code, _, errOut := run(t, "diff", "compare", r1); code != ExitUsage || errOut == "" {
		t.Errorf("one argument: %d %q", code, errOut)
	}
}

func TestAComparisonIsPrintedAsCountsAndFilesWithTheWayToItsRows(t *testing.T) {
	t.Parallel()
	art := client.Artifact{
		Id: "art_01jd7k6n9fexbr5q2w8y3zt4he", ThreadId: "msg_01jd7k6n9fexbr5q2w8y3zt4hq", Name: "Changes since v1 (acme/web-app#812)",
		Compare: &client.ArtifactComparison{From: "art_01jd7k6n9fexbr5q2w8y3zt4hc", To: "art_01jd7k6n9fexbr5q2w8y3zt4hd"},
	}
	doc := client.DiffContentV1{
		Stats: client.DiffStats{Files: 2, Additions: 3, Deletions: 1, Collapsed: 1},
		Files: []client.DiffFile{
			{Path: "src/token.go", Status: "A", Additions: 2},
			{Path: "pnpm-lock.yaml", Status: "M", Additions: 1, Deletions: 1},
		},
		Omitted: &client.DiffOmitted{Files: 1, Url: "https://github.com/acme/web-app/compare/aaa...bbb"},
	}
	var out bytes.Buffer
	if err := printComparison(&out, "http://hub.test", art, doc); err != nil {
		t.Fatal(err)
	}
	want := `Changes from art_01jd7k6n9fexbr5q2w8y3zt4hc to art_01jd7k6n9fexbr5q2w8y3zt4hd (kept as art_01jd7k6n9fexbr5q2w8y3zt4he): Changes since v1 (acme/web-app#812)
  2 files, +3 -1, 1 collapsed
  A src/token.go  +2 -0
  M pnpm-lock.yaml  +1 -1
  …and 1 more files, on GitHub: https://github.com/acme/web-app/compare/aaa...bbb
  open: http://hub.test/threads/msg_01jd7k6n9fexbr5q2w8y3zt4hq/diff/art_01jd7k6n9fexbr5q2w8y3zt4he
  the rows: hub artifact get art_01jd7k6n9fexbr5q2w8y3zt4he
`
	if out.String() != want {
		t.Fatalf("got:\n%s\nwant:\n%s", out.String(), want)
	}
}
