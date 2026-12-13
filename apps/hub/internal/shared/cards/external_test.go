package cards

import "testing"

func TestSourceName(t *testing.T) {
	for source, want := range map[string]string{"github": "GitHub", "linear": "Linear", "gitlab": "gitlab", "": ""} {
		if got := SourceName(source); got != want {
			t.Errorf("SourceName(%q) = %q, want %q", source, got, want)
		}
	}
}

// The hub's entry has the event line as its body; the card adds only what the body lacks, so a terminal shows the line once.
func TestExternalEventTextHoldsNoSecondLine(t *testing.T) {
	for name, tc := range map[string]struct {
		data string
		want string
	}{
		"github pull request": {
			`{"source":"github","kind":"pull_request","repo":"acme/web-app","number":812,"change":"merged","state":"merged","title":"Fix the login","url":"https://github.com/acme/web-app/pull/812"}`,
			"https://github.com/acme/web-app/pull/812",
		},
		"linear status": {
			`{"source":"linear","kind":"issue","repo":"ENG","number":1234,"change":"In progress","state":"open","title":"Fix the login","url":"https://linear.app/acme/issue/ENG-1234"}`,
			"https://linear.app/acme/issue/ENG-1234",
		},
		"without url": {
			`{"source":"github","kind":"issue","repo":"acme/web-app","number":3,"change":"closed","state":"closed","title":"x"}`,
			"",
		},
		"linear comment": {
			`{"source":"linear","kind":"issue","repo":"ENG","number":1234,"change":"commented","state":"open","comment_id":"c1","author":"Bob","body":"Looks wrong.\nSee the trace."}`,
			"Looks wrong.\nSee the trace.",
		},
		"linear comment edited": {
			`{"source":"linear","kind":"issue","repo":"ENG","number":1234,"change":"commented","state":"open","comment_id":"c1","author":"Bob","body":"Safari only","edited":true}`,
			"(edited)\nSafari only",
		},
		"linear comment withheld": {
			`{"source":"linear","kind":"issue","repo":"ENG","number":1234,"change":"commented","state":"open","comment_id":"c1","body_withheld":true}`,
			"withheld: secret detected",
		},
	} {
		got := Text(card("external_event", tc.data))
		if got != tc.want {
			t.Errorf("%s: %q, want %q", name, got, tc.want)
		}
	}
}
