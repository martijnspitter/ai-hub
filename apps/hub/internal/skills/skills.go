// Package skills embeds the agent skills shipped with the hub, so `hub skill` can print them.
package skills

import _ "embed"

// Hub teaches coding agents how to use the hub CLI.
//
//go:embed hub/SKILL.md
var Hub []byte
