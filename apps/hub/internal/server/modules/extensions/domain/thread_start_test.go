package domain

import (
	"errors"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

func TestARunNamesExactlyOneOfThreadAndSpace(t *testing.T) {
	for name, c := range map[string]struct {
		thread, space, title, repo string
		code                       string
	}{
		"a thread":                  {"msg_1", "", "", "", ""},
		"a channel":                 {"", "dev", "", "", ""},
		"a channel with a title":    {"", "dev", "Standup for Monday", "", ""},
		"a repo with a channel":     {"", "dev", "", "github.com/acme/api", ""},
		"a repo with a thread":      {"msg_1", "", "", "github.com/acme/api", "repo_needs_space"},
		"neither":                   {"", "", "", "", "thread_or_space"},
		"both":                      {"msg_1", "dev", "", "", "thread_or_space"},
		"a title with a thread":     {"msg_1", "", "Standup", "", "title_needs_space"},
		"a title of two lines":      {"", "dev", "one\ntwo", "", "invalid_title"},
		"a title of only blanks":    {"", "dev", "   ", "", "invalid_title"},
		"a title of 121 characters": {"", "dev", strings.Repeat("é", MaxTitleRunes+1), "", "invalid_title"},
		"a title of 120 characters": {"", "dev", strings.Repeat("é", MaxTitleRunes), "", ""},
	} {
		err := CheckTarget(c.thread, c.space, c.title, c.repo)
		if c.code == "" {
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			continue
		}
		var ke *kernel.Error
		if !errors.As(err, &ke) || ke.Code != c.code || ke.Hint == "" || len(ke.Fields) == 0 {
			t.Fatalf("%s: want %s with a hint and the fields it is about, got %+v", name, c.code, err)
		}
	}
	// Neither and both name both fields, and the hint both flags of the CLI.
	for _, err := range []error{CheckTarget("", "", "", ""), CheckTarget("msg_1", "dev", "", "")} {
		var ke *kernel.Error
		if !errors.As(err, &ke) || len(ke.Fields) != 2 || ke.Fields[0].Field != "/thread" || ke.Fields[1].Field != "/space" ||
			!strings.Contains(ke.Hint, "--thread") || !strings.Contains(ke.Hint, "--channel") {
			t.Fatalf("the refusal: %+v", err)
		}
	}
}

func TestTheCommandLineIsWhatWasTyped(t *testing.T) {
	review := Command{ID: "review", Args: []Arg{
		{ID: "pr", Type: "reference"}, {ID: "focus", Type: "string"}, {ID: "depth", Type: "choice", Default: "quick"},
	}}
	for name, c := range map[string]struct {
		cmd   Command
		slash string
		given map[string]string
		want  string
	}{
		"no arguments":                   {review, "review", nil, "/review"},
		"the first argument is plain":    {review, "review", map[string]string{"pr": "acme/web-app#812"}, "/review acme/web-app#812"},
		"the others are named":           {review, "review", map[string]string{"pr": "#812", "focus": "tests"}, "/review #812 focus=tests"},
		"in the order they are declared": {review, "review", map[string]string{"focus": "tests", "pr": "#812"}, "/review #812 focus=tests"},
		"a default is not typed":         {review, "review", map[string]string{"pr": "#812", "depth": ""}, "/review #812"},
		"a value of words is quoted":     {review, "review", map[string]string{"pr": "#812", "focus": "the tests"}, `/review #812 focus="the tests"`},
		"a first argument not given":     {review, "hub/review", map[string]string{"focus": "tests"}, "/hub/review focus=tests"},
		"a first value that looks named": {Command{ID: "gate", Args: []Arg{{ID: "subject"}}}, "gate", map[string]string{"subject": "a=b"}, "/gate subject=a=b"},
	} {
		if got := CommandLine(c.slash, c.cmd, c.given); got != c.want {
			t.Fatalf("%s: want %q, got %q", name, c.want, got)
		}
	}
}

func TestTheBareIDIsTypedUnlessAnotherCommandTakesIt(t *testing.T) {
	all := []Listed{
		{ExtensionID: "hub", ID: "gate", Source: SourceHub},
		{ExtensionID: "hub", ID: "review", Source: SourceHub},
		{ExtensionID: "acme-flow", ID: "gate", Source: SourceLinked},
		{ExtensionID: "acme-flow", ID: "ship", Source: SourceLinked},
		{ExtensionID: "acme-a", ID: "twin", Source: SourceLinked},
		{ExtensionID: "acme-b", ID: "twin", Source: SourceLinked},
	}
	for name, c := range map[string]struct {
		of   Listed
		want string
	}{
		"nobody competes":                {all[1], "review"},
		"your own wins the bare id":      {all[2], "gate"},
		"the hub's stays in full":        {all[0], "hub/gate"},
		"two of yours both go in full":   {all[4], "acme-a/twin"},
		"a linked command of its own id": {all[3], "ship"},
	} {
		if got := SlashID(c.of, all); got != c.want {
			t.Fatalf("%s: want %q, got %q", name, c.want, got)
		}
	}
}

func TestTheRootIsTheTitleAndTheCommandLine(t *testing.T) {
	// No title: the command line is the first line, and the whole root.
	if got := RootBody("", "/review acme/web-app#812"); got != "/review acme/web-app#812" {
		t.Fatalf("default title: %q", got)
	}
	// A title is the first line; the command line follows under it, as its own paragraph.
	if got := RootBody(" Review the login fix ", "/review #812"); got != "Review the login fix\n\n/review #812" {
		t.Fatalf("with a title: %q", got)
	}
}
