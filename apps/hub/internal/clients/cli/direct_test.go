package cli

import (
	"reflect"
	"regexp"
	"strings"
	"testing"
)

var conversationID = regexp.MustCompile(`spc_[0-9a-z]{26}`)

func TestDMArgsSplitHandlesFromText(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		args          []string
		handles, text []string
	}{
		{[]string{"bob", "hi", "there"}, []string{"bob"}, []string{"hi", "there"}},
		{[]string{"@bob", "@carol/agent", "-"}, []string{"@bob", "@carol/agent"}, []string{"-"}},
		{[]string{"bob", "@carol please look"}, []string{"bob"}, []string{"@carol please look"}},
		{[]string{"bob"}, []string{"bob"}, []string{}},
	} {
		handles, text := dmArgs(tc.args)
		if !reflect.DeepEqual(handles, tc.handles) || !reflect.DeepEqual(text, tc.text) {
			t.Errorf("dmArgs(%q) = %q, %q; want %q, %q", tc.args, handles, text, tc.handles, tc.text)
		}
	}
}

func TestDirectMessagesThroughTheCLI(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")
	dirs := map[string]string{}
	for _, who := range []string{"anna", "bob", "carol"} {
		dirs[who] = t.TempDir()
		setenv(t, "HUB_CONFIG_DIR", dirs[who])
		if code, _, errOut := run(t, "login", "--email", who+"@acme.test", "--name", strings.ToUpper(who[:1])+who[1:]); code != ExitOK {
			t.Fatalf("login %s: %s", who, errOut)
		}
	}
	as := func(who string) { setenv(t, "HUB_CONFIG_DIR", dirs[who]) }

	// Anna's agent messages Bob twice: the second message continues the same conversation.
	as("anna")
	setenv(t, "HUB_TOKEN", mintAgentToken(t))
	code, out, errOut := run(t, "dm", "bob", "Can you review the migration?")
	if code != ExitOK || !strings.Contains(out, "Sent to Anna's agent (@anna/agent), Bob (@bob) as Anna's agent") {
		t.Fatalf("dm: %d %q %q", code, out, errOut)
	}
	conv, thread := conversationID.FindString(out), threadID.FindString(out)
	code, out, errOut = runIn(t, "Second topic.\nDetails follow.", "dm", "@bob", "-")
	if code != ExitOK || conversationID.FindString(out) != conv {
		t.Fatalf("dm again: %d %q %q", code, out, errOut)
	}
	setenv(t, "HUB_TOKEN", "")

	as("bob")
	if code, out, _ := run(t, "conversations"); code != ExitOK || !strings.Contains(out, conv) || !strings.Contains(out, "Anna's agent (@anna/agent)") {
		t.Fatalf("conversations: %d %q", code, out)
	}
	if code, out, _ := run(t, "read", conv); code != ExitOK || !strings.Contains(out, "Direct conversation "+conv) ||
		!strings.Contains(out, "Second topic.") || !strings.Contains(out, thread) {
		t.Fatalf("read conversation: %d\n%s", code, out)
	}

	// Carol can't see it until Bob mentions her.
	as("carol")
	if code, _, errOut := run(t, "read", thread); code != ExitNotFound || !strings.Contains(errOut, "hint:") {
		t.Fatalf("carol reads before the mention: %d %q", code, errOut)
	}
	as("bob")
	if code, out, errOut := run(t, "reply", thread, "@carol knows the backfill"); code != ExitOK {
		t.Fatalf("reply with a mention: %d %q %q", code, out, errOut)
	}
	as("carol")
	code, out, _ = run(t, "read", thread)
	if code != ExitOK || !strings.Contains(out, "Direct conversation with Anna's agent (@anna/agent), Bob (@bob), Carol (@carol)") ||
		!strings.Contains(out, "Bob (@bob) · mentions Carol (@carol)") || !strings.Contains(out, "Can you review the migration?") {
		t.Fatalf("carol reads after the mention: %d\n%s", code, out)
	}

	if code, _, errOut := run(t, "dm", "nobody", "hi"); code != ExitNotFound || !strings.Contains(errOut, "/agent") {
		t.Fatalf("dm unknown handle: %d %q", code, errOut)
	}
}
