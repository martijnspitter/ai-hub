package domain

import (
	"fmt"
	"unicode/utf8"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/extmanifest"
)

// The hub extension (ADR-0038 amendment 1, #737): the commands every member of a hub has, with nothing linked. hub-server
// embeds it (packages/hub-commands) and serves it under one id. Unlike a linked extension, the hub holds its prompts: a prompt
// is words the invoker's own agent follows in a turn bound by the usual rules, not code, so the hub may hold and offer it
// (it still runs nothing). Prompt commands only.

// HubExtensionID is the id of the hub's own extension; nobody links an extension under it.
const HubExtensionID = "hub"

// Where a command comes from.
const (
	SourceHub    = "hub"
	SourceLinked = "linked"
)

// MaxHubPromptBytes bounds one prompt of a hub extension (the same cap a runner applies to a linked prompt file).
const MaxHubPromptBytes = extmanifest.MaxPromptFileBytes

// ReasonHubVersionChanged is why an invocation of a hub command ends at start when the hub holds another version of it.
const ReasonHubVersionChanged = "the hub was upgraded since this command was run and holds another version of it: run it again"

// HubExtension is a hub extension: its declared catalog and the prompt of each command, by command id.
type HubExtension struct {
	ID       string
	Name     string
	Version  string
	Commands []Command
	Prompts  map[string]string
}

// NewHubExtension checks a hub extension: the manifest rules of the CLI (extmanifest), the id `hub`, prompt commands only, and
// one non-empty UTF-8 prompt per command within MaxHubPromptBytes. The secret guard is the caller's (the platform's scanner).
func NewHubExtension(m extmanifest.Manifest, prompts map[string]string) (HubExtension, error) {
	if m.ID != HubExtensionID {
		return HubExtension{}, fmt.Errorf("the hub extension's id is %q, not %q", HubExtensionID, m.ID)
	}
	return checkHubExtension(m, prompts)
}

// checkHubExtension checks what every extension the hub holds must be (the default set and an offered one): the manifest rules
// of the CLI, prompt commands only, and one non-empty UTF-8 prompt per command within MaxHubPromptBytes.
func checkHubExtension(m extmanifest.Manifest, prompts map[string]string) (HubExtension, error) {
	if err := extmanifest.CheckCatalog(m); err != nil {
		return HubExtension{}, err
	}
	h := HubExtension{ID: m.ID, Name: m.Name, Version: m.Version, Prompts: map[string]string{}}
	for _, c := range m.Commands {
		text := prompts[c.ID]
		switch {
		case c.Kind != extmanifest.KindPrompt:
			return HubExtension{}, fmt.Errorf("command %s: a hub extension holds prompt commands only (code is installed by each person)", c.ID)
		case text == "":
			return HubExtension{}, fmt.Errorf("command %s: no prompt", c.ID)
		case len(text) > MaxHubPromptBytes:
			return HubExtension{}, fmt.Errorf("command %s: the prompt is over %d KiB", c.ID, MaxHubPromptBytes>>10)
		case !utf8.ValidString(text):
			return HubExtension{}, fmt.Errorf("command %s: the prompt isn't UTF-8 text", c.ID)
		}
		h.Commands = append(h.Commands, toDomainCommand(c))
		h.Prompts[c.ID] = text
	}
	return h, nil
}

// Command is the hub extension's command by id, nil when it has none.
func (h HubExtension) Command(id string) *Command {
	for i := range h.Commands {
		if h.Commands[i].ID == id {
			c := h.Commands[i]
			return &c
		}
	}
	return nil
}

func toDomainCommand(c extmanifest.Command) Command {
	cmd := Command{ID: c.ID, Kind: c.Kind, Title: c.Title, Description: c.Description, Effects: c.Effects, Output: c.Output}
	for _, a := range c.Args {
		cmd.Args = append(cmd.Args, Arg(a))
	}
	return cmd
}
