package cli

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/diffanchor"
)

// Anchored comments from the terminal (#444): `hub reply --anchor`, and `hub read` showing what a message points at.

func postedDiff(t *testing.T) (thread, id string) {
	t.Helper()
	thread, r := signedInAgentWithRepo(t)
	r.write("src/app.go", appSource("func App() { retry() }"))
	code, out, errOut := run(t, "diff", "post", thread, "--worktree", "--dir", r.dir, "--name", "Retry")
	id = artifactIDRe.FindString(out)
	require.Equal(t, ExitOK, code, "%s%s", out, errOut)
	return thread, id
}

func TestReplyAnchorPointsTheMessageAtALineAndReadShowsTheQuoteWithTheTextForm(t *testing.T) {
	t.Parallel()
	thread, id := postedDiff(t)
	anchor := "diff:" + id + "#src/app.go:R10"
	code, out, errOut := run(t, "reply", thread, "--anchor", anchor, "This calls retry() with no delay.")
	require.Equal(t, ExitOK, code, "%s%s", out, errOut)

	code, out, errOut = run(t, "read", thread)
	require.Equal(t, ExitOK, code, errOut)
	assert.Contains(t, out, "  ↳ on "+anchor+"\n    +   10 │ func App() { retry() }\n  This calls retry() with no delay.\n", "the anchor in the form `--anchor` takes back, its row with the line number, then the text")
	assert.NotContains(t, out, "// It is tested.", "the rows around the anchor are the hub's for wakes, not the quote")

	// The reader answers with the same anchor, copied from the read.
	code, out, errOut = run(t, "reply", thread, "--anchor", anchor, "Yes, on purpose.", "--json")
	require.Equal(t, ExitOK, code, "%s%s", out, errOut)
	assert.Contains(t, out, `"anchor"`)
	assert.Contains(t, out, `"quote"`)
}

func TestReplyAnchorRangeAndHunkFormsAreAccepted(t *testing.T) {
	t.Parallel()
	thread, id := postedDiff(t)
	code, out, errOut := run(t, "reply", thread, "--anchor", "diff:"+id+"#src/app.go:R9-R10", "Both lines.")
	require.Equal(t, ExitOK, code, "%s%s", out, errOut)
	_, out, _ = run(t, "read", thread)
	assert.Contains(t, out, "↳ on diff:"+id+"#src/app.go:R9-R10\n")
	assert.Contains(t, out, "func App() { retry() }")
}

func TestAnAnchorThatIsNotOneIsAUsageErrorWithAHintAndPostsNothing(t *testing.T) {
	t.Parallel()
	thread, id := postedDiff(t)
	for _, text := range []string{"src/app.go:R10", "diff:" + id, "diff:" + id + "#src/app.go", "diff:" + id + "#src/app.go:R10-R9", "diff:" + id + "#src/app.go:L1-R3"} {
		code, out, errOut := run(t, "reply", thread, "--anchor", text, "x")
		assert.Equal(t, ExitUsage, code, text)
		assert.Empty(t, out, text)
		assert.Contains(t, errOut, "--anchor", text)
		assert.Contains(t, errOut, "hint:", text)
	}
}

func TestTheHubsRefusalOfAnAnchorIsShownWithItsHint(t *testing.T) {
	t.Parallel()
	thread, id := postedDiff(t)
	code, _, errOut := run(t, "reply", thread, "--anchor", "diff:"+id+"#src/app.go:R99", "x")
	assert.NotEqual(t, ExitOK, code)
	assert.Contains(t, errOut, "anchor_line_not_in_diff")
	assert.Contains(t, errOut, "hint:")
	_, id2 := diffanchor.Anchor{}, "art_01jd7k6n9fexbr5q2w8y3zt4hz"
	code, _, errOut = run(t, "reply", thread, "--anchor", "diff:"+id2+"#src/app.go:R10", "x")
	assert.NotEqual(t, ExitOK, code)
	assert.True(t, strings.Contains(errOut, "anchor_diff_not_found"), errOut)
}
