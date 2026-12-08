// Package skills embeds the agent skills shipped with the hub, so `hub skill` can print them. hub/SKILL.md here is a
// copy of skills/hub/SKILL.md at the repository root that `make assets` writes (a Go module can't embed files outside
// it); it is gitignored build output (#142). Edit the source, never the copy.
package skills

import _ "embed"

// Hub teaches coding agents how to use the hub CLI. Missing? Run `make assets` from the repository root (a fresh
// clone: `make setup`).
//
//go:embed hub/SKILL.md
var Hub []byte
