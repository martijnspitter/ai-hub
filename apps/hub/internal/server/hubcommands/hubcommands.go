// Package hubcommands embeds the hub extension (ADR-0038 amendment 1, #737): the commands every member of a hub has, with
// nothing linked. packages/hub-commands at the repository root is the source (a hub-extension.toml and its prompts); hub/
// here is a copy that `make assets` writes (a Go module can't embed files outside it), gitignored build output like the hub
// skill (ADR-0028, #142). Edit the source, never the copy; a fresh clone needs `make assets`.
//
// The hub checks it the way it checks any extension (extmanifest, prompt commands only, a size cap per prompt) and runs every
// prompt through the secret guard (ADR-0012) once, when hub-server starts: a prompt that fails stops the start, and a test
// keeps the shipped one passing.
package hubcommands

import (
	"embed"
	"fmt"
	"io/fs"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/extensions/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/secretguard"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/extmanifest"
)

//go:embed hub
var files embed.FS

// Load is the hub extension this hub-server carries.
func Load() (domain.HubExtension, error) {
	sub, err := fs.Sub(files, "hub")
	if err != nil {
		return domain.HubExtension{}, err
	}
	return FromFS(sub)
}

// FromFS reads and checks a hub extension from a folder: its manifest and prompt files (extmanifest, as for a linked one), the
// rules of a hub extension (domain.NewHubExtension) and the secret guard on every prompt.
func FromFS(fsys fs.FS) (domain.HubExtension, error) {
	m, err := extmanifest.Load(fsys)
	if err != nil {
		return domain.HubExtension{}, fmt.Errorf("the hub extension: %w", err)
	}
	prompts := map[string]string{}
	for _, c := range m.Commands {
		text, err := extmanifest.ReadPrompt(fsys, c.ID)
		if err != nil {
			return domain.HubExtension{}, fmt.Errorf("the hub extension: %w", err)
		}
		if found := secretguard.Scan(text); len(found) > 0 {
			f := found[0]
			return domain.HubExtension{}, fmt.Errorf("the hub extension: the prompt of %s looks like it contains %s (line %d): nothing in it may look like a secret (ADR-0012)",
				c.ID, f.Description, f.Line)
		}
		prompts[c.ID] = text
	}
	h, err := domain.NewHubExtension(m, prompts)
	if err != nil {
		return domain.HubExtension{}, fmt.Errorf("the hub extension: %w", err)
	}
	return h, nil
}
