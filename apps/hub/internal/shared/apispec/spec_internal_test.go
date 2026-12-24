package apispec

import "testing"

func TestInfoVersionReadsTheInfoBlockOnly(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		doc, want string
	}{
		"between other keys": {"openapi: 3.1.0\ninfo:\n  title: Hub\n  version: 1.2.3\npaths: {}\n", "1.2.3"},
		"first key, a comment and a blank line in a block scalar": {"info:\n  description: |\n    One.\n\n    Two.\n# why\n  version: \"2.0.0\"\n", "2.0.0"},
		"nothing after it is parsed":                              {"info:\n  version: 3.0.0\npaths: [unclosed\n", "3.0.0"},
		"a later version key is not the info's":                   {"info:\n  title: Hub\nx:\n  version: 9.9.9\n", ""},
	} {
		got, err := infoVersion([]byte(tc.doc))
		if err != nil || got != tc.want {
			t.Errorf("%s: infoVersion() = %q, %v; want %q", name, got, err, tc.want)
		}
	}
	if _, err := infoVersion([]byte("openapi: 3.1.0\n")); err == nil {
		t.Error("a document without an info block has no version to report: want an error")
	}
}
