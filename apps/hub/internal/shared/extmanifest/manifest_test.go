package extmanifest_test

import (
	"os"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/extmanifest"
)

const good = `
id = "acme-standup"
name = "Standup"
version = "0.1.0"
min_hub_version = "0.1.0"

[[commands]]
kind = "prompt"
id = "standup"
title = "Write my standup"
description = "Three lines for the team channel."
effects = "write"
prompt = "prompts/standup.md"

[[commands.args]]
id = "since"
title = "Since"
type = "choice"
options = ["yesterday", "monday"]
default = "yesterday"

[[commands.args]]
id = "channel"
title = "Channel"
type = "string"
required = true
`

func TestParsesAManifest(t *testing.T) {
	t.Parallel()
	m, err := extmanifest.Parse([]byte(good))
	if err != nil {
		t.Fatal(err)
	}
	if m.ID != "acme-standup" || len(m.Commands) != 1 || m.Commands[0].Prompt != "prompts/standup.md" || len(m.Commands[0].Args) != 2 {
		t.Fatalf("parsed wrong: %+v", m)
	}
	if !m.Commands[0].Args[1].Required || m.Commands[0].Args[0].Default != "yesterday" {
		t.Fatalf("args wrong: %+v", m.Commands[0].Args)
	}
}

func TestRefusesWhatItDoesNotKnow(t *testing.T) {
	t.Parallel()
	cases := map[string]struct{ add, want string }{
		"unknown key":          {"TOP", "unknown key flavour"},
		"unknown command key":  {"\n[[commands]]\nkind=\"prompt\"\nid=\"b\"\ntitle=\"B\"\neffects=\"read\"\nprompt=\"prompts/b.md\"\nsparkle=true\n", "unknown key commands.sparkle"},
		"link handlers":        {"\n[[link_handlers]]\npattern = \"x\"\n", "[link_handlers] is not in v1"},
		"hooks":                {"\n[hooks]\non = \"x\"\n", "[hooks] is not in v1"},
		"schedules":            {"\n[[schedules]]\ncron = \"x\"\n", "[schedules] is not in v1"},
		"connector":            {"\n[connector]\nid = \"x\"\n", "[connector] is not in v1"},
		"script commands":      {"\n[[commands]]\nkind=\"script\"\nid=\"b\"\ntitle=\"B\"\neffects=\"read\"\n", `kind "script" is not in v1`},
		"duplicate command id": {"\n[[commands]]\nkind=\"prompt\"\nid=\"standup\"\ntitle=\"B\"\neffects=\"read\"\nprompt=\"prompts/b.md\"\n", "used by another command"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			src := good + c.add
			if c.add == "TOP" {
				src = "flavour = \"x\"\n" + good
			}
			_, err := extmanifest.Parse([]byte(src))
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("want a problem containing %q, got %v", c.want, err)
			}
		})
	}
}

func TestChecksTheFields(t *testing.T) {
	t.Parallel()
	cases := map[string]struct{ from, to, want string }{
		"id":          {`id = "acme-standup"`, `id = "Acme Standup"`, "id must be"},
		"version":     {`version = "0.1.0"`, `version = "soon"`, "version must be a semantic version"},
		"effects":     {`effects = "write"`, `effects = "maybe"`, `effects must be "read" or "write"`},
		"no effects":  {`effects = "write"`, ``, `effects must be`},
		"prompt up":   {`prompts/standup.md`, `../standup.md`, "plain relative path"},
		"prompt abs":  {`prompts/standup.md`, `/etc/passwd.md`, "plain relative path"},
		"prompt ext":  {`prompts/standup.md`, `prompts/standup.sh`, "Markdown file"},
		"arg type":    {`type = "string"`, `type = "date"`, "type must be"},
		"default":     {`default = "yesterday"`, `default = "tomorrow"`, "default is not valid"},
		"req default": {`required = true`, "required = true\ndefault = \"x\"", "no use for a default"},
		"kinds":       {`type = "string"`, "type = \"reference\"\nkinds = [\"commit\"]", "kinds must be"},
		"kinds twice": {`type = "string"`, "type = \"reference\"\nkinds = [\"issue\", \"issue\"]", "kinds lists issue twice"},
		"kinds type":  {`type = "string"`, "type = \"string\"\nkinds = [\"issue\"]", "kinds belong to type \"reference\" only"},
		"ref default": {"type = \"string\"\nrequired = true", "type = \"reference\"\ndefault = \"#1\"", "a reference has no default"},
		"ref options": {`type = "string"`, "type = \"reference\"\noptions = [\"a\"]", "options belong to type \"choice\" only"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			_, err := extmanifest.Parse([]byte(strings.Replace(good, c.from, c.to, 1)))
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("want a problem containing %q, got %v", c.want, err)
			}
		})
	}
}

func TestAReferenceArgument(t *testing.T) {
	t.Parallel()
	src := strings.Replace(good, "type = \"string\"\nrequired = true", "type = \"reference\"\nkinds = [\"pull_request\"]\nrequired = true", 1)
	m, err := extmanifest.Parse([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	if a := m.Commands[0].Args[1]; a.Type != extmanifest.ArgReference || len(a.Kinds) != 1 || a.Kinds[0] != extmanifest.RefPullRequest {
		t.Fatalf("parsed wrong: %+v", a)
	}
	if err := extmanifest.CheckCatalog(m); err != nil {
		t.Fatalf("the catalog is valid: %v", err)
	}
}

func TestCheckValue(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		a  extmanifest.Arg
		v  string
		ok bool
	}{
		{extmanifest.Arg{Type: "integer"}, "12", true},
		{extmanifest.Arg{Type: "integer"}, "twelve", false},
		{extmanifest.Arg{Type: "boolean"}, "true", true},
		{extmanifest.Arg{Type: "boolean"}, "yes", false},
		{extmanifest.Arg{Type: "choice", Options: []string{"a", "b"}}, "b", true},
		{extmanifest.Arg{Type: "choice", Options: []string{"a", "b"}}, "c", false},
		{extmanifest.Arg{Type: "string"}, "x\x1b[31m", false},
		{extmanifest.Arg{Type: "string"}, strings.Repeat("x", 401), false},
		{extmanifest.Arg{Type: "reference"}, "acme/web-app#812", true},
		{extmanifest.Arg{Type: "reference"}, "#812", true},
		{extmanifest.Arg{Type: "reference"}, "https://github.com/acme/web-app/pull/812", true},
		{extmanifest.Arg{Type: "reference"}, "ENG-1234", true},
		{extmanifest.Arg{Type: "reference"}, "the login fix", false},
		{extmanifest.Arg{Type: "reference", Kinds: []string{"pull_request"}}, "https://github.com/acme/web-app/issues/9", false},
		{extmanifest.Arg{Type: "reference", Kinds: []string{"pull_request"}}, "acme/web-app#9", true},
		{extmanifest.Arg{Type: "reference", Kinds: []string{"pull_request"}}, "ENG-9", false},
		{extmanifest.Arg{Type: "reference", Kinds: []string{"issue"}}, "https://github.com/acme/web-app/issues/9", true},
	} {
		if err := extmanifest.CheckValue(c.a, c.v); (err == nil) != c.ok {
			t.Errorf("CheckValue(%+v, %q) = %v, want ok=%v", c.a, c.v, err, c.ok)
		}
	}
}

func TestLoadChecksThePromptFiles(t *testing.T) {
	t.Parallel()
	fsys := fstest.MapFS{"hub-extension.toml": {Data: []byte(good)}}
	if _, err := extmanifest.Load(fsys); err == nil || !strings.Contains(err.Error(), "prompts/standup.md doesn't exist") {
		t.Fatalf("missing prompt: %v", err)
	}
	fsys["prompts/standup.md"] = &fstest.MapFile{Data: []byte("Write three lines.")}
	if _, err := extmanifest.Load(fsys); err != nil {
		t.Fatal(err)
	}
	if _, err := extmanifest.Load(fstest.MapFS{}); err == nil {
		t.Fatal("a folder with no manifest loaded")
	}
}

func TestReadsAPromptFromTheFolderAndRendersIt(t *testing.T) {
	t.Parallel()
	fsys := fstest.MapFS{
		extmanifest.ManifestFile: {Data: []byte(good)},
		"prompts/standup.md":     {Data: []byte("Write the standup since {{arg.since}} for #{{arg.channel}} in {{thread}}. Never {{arg.since}}.")},
	}
	text, err := extmanifest.ReadPrompt(fsys, "standup")
	if err != nil {
		t.Fatal(err)
	}
	// One pass: a value that holds a placeholder isn't filled again; a placeholder nobody gave stays as written.
	got := extmanifest.RenderPrompt(text, map[string]string{"arg.since": "monday {{arg.channel}}", "thread": "msg_1"})
	if want := "Write the standup since monday {{arg.channel}} for #{{arg.channel}} in msg_1. Never monday {{arg.channel}}."; got != want {
		t.Fatalf("rendered:\n%s\nwant:\n%s", got, want)
	}
}

func TestReadingAPromptFailsInShortSentencesWithoutAPath(t *testing.T) {
	t.Parallel()
	cases := map[string]struct {
		fsys fstest.MapFS
		want string
	}{
		"no manifest":       {fstest.MapFS{}, "no hub-extension.toml any more"},
		"broken manifest":   {fstest.MapFS{extmanifest.ManifestFile: {Data: []byte("id = ")}}, "manifest isn't valid any more"},
		"no prompt file":    {fstest.MapFS{extmanifest.ManifestFile: {Data: []byte(good)}}, "missing, empty or not a regular file"},
		"an empty prompt":   {fstest.MapFS{extmanifest.ManifestFile: {Data: []byte(good)}, "prompts/standup.md": {Data: nil}}, "missing, empty or not a regular file"},
		"a huge prompt":     {fstest.MapFS{extmanifest.ManifestFile: {Data: []byte(good)}, "prompts/standup.md": {Data: make([]byte, extmanifest.MaxPromptFileBytes+1)}}, "is over 64 KiB"},
		"not text":          {fstest.MapFS{extmanifest.ManifestFile: {Data: []byte(good)}, "prompts/standup.md": {Data: []byte{0xff, 0xfe}}}, "isn't UTF-8 text"},
		"a command it lost": {fstest.MapFS{extmanifest.ManifestFile: {Data: []byte(good)}}, ""},
	}
	for name, c := range cases {
		id := "standup"
		if name == "a command it lost" {
			id, c.want = "gone", "has no command gone any more"
		}
		_, err := extmanifest.ReadPrompt(c.fsys, id)
		if err == nil || !strings.Contains(err.Error(), c.want) || strings.Contains(err.Error(), "prompts/") {
			t.Errorf("%s: %v, want %q and no path", name, err, c.want)
		}
	}
}

// The example extension of the repository (packages/hub-examples) stays a valid one: it parses, every prompt reads, and a prompt
// asks only for placeholders a run fills.
func TestTheExampleExtensionIsValid(t *testing.T) {
	t.Parallel()
	fsys := os.DirFS("../../../../../packages/hub-examples")
	m, err := extmanifest.Load(fsys)
	if err != nil {
		t.Fatal(err)
	}
	if m.ID != "hub-examples" || len(m.Commands) != 4 {
		t.Fatalf("the example's catalog: %+v", m)
	}
	known := regexp.MustCompile(`\{\{(thread|invoker|command|arg\.([a-z][a-z0-9-]*))\}\}`)
	anyPlaceholder := regexp.MustCompile(`\{\{[^}]*\}\}`)
	for _, c := range m.Commands {
		text, err := extmanifest.ReadPrompt(fsys, c.ID)
		if err != nil {
			t.Fatalf("%s: %v", c.ID, err)
		}
		declared := map[string]bool{}
		for _, a := range c.Args {
			declared[a.ID] = true
		}
		for _, p := range anyPlaceholder.FindAllString(text, -1) {
			sub := known.FindStringSubmatch(p)
			if sub == nil || (sub[2] != "" && !declared[sub[2]]) {
				t.Errorf("%s: the prompt uses %s, which a run doesn't fill", c.ID, p)
			}
		}
		if c.Effects != extmanifest.EffectsRead {
			t.Errorf("%s: the examples only read", c.ID)
		}
	}
}
