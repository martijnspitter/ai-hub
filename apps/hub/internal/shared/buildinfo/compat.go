package buildinfo

import (
	"strconv"
	"strings"
)

// APICompatible reports whether a hub serving API version hub accepts a client built against API version client
// (get_server_info, `ServerInfo.api_version`; ADR-0032 point 3): the hub's own version and the previous one. Before
// 1.0 "previous" is the previous minor (0.2.x accepts 0.2.y and 0.1.y), from 1.0 the previous major (2.x accepts 1.y
// and 2.y). A client newer than the hub is never accepted (upgrade the hub first), and neither is a version that
// isn't X.Y.Z. Patch and, from 1.0, minor versions are additive, so they never matter.
//
// The hub-server and the hub CLI both use this one rule. A major 0 client is outside a 1.x hub's window: the last
// 0.y a 1.0 hub should still serve isn't knowable here.
func APICompatible(client, hub string) bool {
	c, ok := parseRelease(client)
	if !ok {
		return false
	}
	h, ok := parseRelease(hub)
	if !ok {
		return false
	}
	if h[0] == 0 {
		return c[0] == 0 && (c[1] == h[1] || c[1]+1 == h[1])
	}
	return c[0] == h[0] || (c[0] > 0 && c[0]+1 == h[0])
}

// APIBehind reports whether client speaks an earlier API generation than hub, one the hub still serves: the case
// where the hub shapes requests and answers for the previous version (packages/api/AGENTS.md, "Making a breaking
// change"). A generation is the minor version before 1.0 and the major version from then on.
func APIBehind(client, hub string) bool {
	return APICompatible(client, hub) && generation(client) != generation(hub)
}

func generation(v string) [2]int {
	r, _ := parseRelease(v)
	if r[0] == 0 {
		return [2]int{0, r[1]}
	}
	return [2]int{r[0], 0}
}

// Older reports whether version a is older than version b. Both must be releases (X.Y.Z, optionally with a leading
// v); anything else (dev and untagged builds such as v0.1.0-3-gabc123) is never older.
func Older(a, b string) bool {
	x, ok := parseRelease(a)
	if !ok {
		return false
	}
	y, ok := parseRelease(b)
	if !ok {
		return false
	}
	for i := range x {
		if x[i] != y[i] {
			return x[i] < y[i]
		}
	}
	return false
}

// IsRelease reports whether v is a release version (X.Y.Z, optionally with a leading v), not a dev or untagged build.
func IsRelease(v string) bool {
	_, ok := parseRelease(v)
	return ok
}

// parseRelease parses X.Y.Z (with an optional leading v) into its three numbers.
func parseRelease(v string) ([3]int, bool) {
	var out [3]int
	parts := strings.Split(strings.TrimPrefix(v, "v"), ".")
	if len(parts) != len(out) {
		return out, false
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 || p != strconv.Itoa(n) {
			return out, false
		}
		out[i] = n
	}
	return out, true
}
