package diffanchor_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/diffanchor"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

const id = "art_01m9a2k7ve6ptx6tse9xpqbz3x"

func TestTextFormRoundTrips(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		text string
		want diffanchor.Anchor
	}{
		{"diff:" + id + "#src/jobs/retry.ts:R9", diffanchor.Anchor{Kind: "diff", DiffID: id, Path: "src/jobs/retry.ts", Side: "new", Line: 9, EndLine: 9}},
		{"diff:" + id + "#src/jobs/retry.ts:R9-R12", diffanchor.Anchor{Kind: "diff", DiffID: id, Path: "src/jobs/retry.ts", Side: "new", Line: 9, EndLine: 12}},
		{"diff:" + id + "#a.go:L14", diffanchor.Anchor{Kind: "diff", DiffID: id, Path: "a.go", Side: "old", Line: 14, EndLine: 14}},
		{"diff:" + id + "#a:b/c d.go:L3-L4", diffanchor.Anchor{Kind: "diff", DiffID: id, Path: "a:b/c d.go", Side: "old", Line: 3, EndLine: 4}},
		{"diff:" + id + "#src/x.ts@-14,9+14,17", diffanchor.Anchor{Kind: "diff", DiffID: id, Path: "src/x.ts", Hunk: "-14,9+14,17"}},
	} {
		got, err := diffanchor.Parse(tc.text)
		require.NoError(t, err, tc.text)
		assert.Equal(t, tc.want, got, tc.text)
		assert.Equal(t, tc.text, got.String())
	}
}

func TestParseAcceptsARangeWithoutTheSecondSide(t *testing.T) {
	t.Parallel()
	a, err := diffanchor.Parse(" diff:" + id + "#a.go:R9-12 ")
	require.NoError(t, err)
	assert.Equal(t, 12, a.EndLine)
}

func TestParseRefusesWhatIsNotAnAnchorWithAHint(t *testing.T) {
	t.Parallel()
	for _, text := range []string{
		"", "retry.ts:R9", "diff:", "diff:" + id, "diff:" + id + "#", "diff:" + id + "#a.go", "diff:" + id + "#a.go:R0",
		"diff:" + id + "#a.go:R12-R9", "diff:" + id + "#a.go:L9-R12", "diff:" + id + "#:R9", "diff:nope#a.go:R9", "diff:" + id + "#a.go@-1,2",
	} {
		_, err := diffanchor.Parse(text)
		var ke *kernel.Error
		require.ErrorAs(t, err, &ke, text)
		assert.Equal(t, "invalid_anchor", ke.Code, text)
		assert.NotEmpty(t, ke.Hint, text)
	}
}

func TestCheckRefusesAHunkWithLines(t *testing.T) {
	t.Parallel()
	_, err := diffanchor.Anchor{Kind: "diff", DiffID: id, Path: "a.go", Hunk: "-1,2+1,3", Side: "new", Line: 1}.Check()
	require.Error(t, err)
}

func TestHunkNumbersRoundTrip(t *testing.T) {
	t.Parallel()
	h := diffanchor.Hunk(14, 9, 14, 17)
	assert.Equal(t, "-14,9+14,17", h)
	a, b, c, d, ok := diffanchor.ParseHunk(h)
	assert.True(t, ok)
	assert.Equal(t, []int{14, 9, 14, 17}, []int{a, b, c, d})
}
