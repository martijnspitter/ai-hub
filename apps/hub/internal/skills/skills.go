// Package skills embeds the agent skills shipped with the hub, so `hub skill` can print them. hub/SKILL.md here is a
// copy of skills/hub/SKILL.md at the repository root that `make gen` writes (a Go module can't embed files outside
// it); edit the source, never the copy. `make gen-check` fails when the copy is stale.
package skills

import _ "embed"

// Hub teaches coding agents how to use the hub CLI.
//
//go:embed hub/SKILL.md
var Hub []byte
