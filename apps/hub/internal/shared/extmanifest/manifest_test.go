package extmanifest_test

import (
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
