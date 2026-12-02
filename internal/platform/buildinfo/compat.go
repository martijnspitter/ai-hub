package buildinfo

import (
	"strconv"
	"strings"
)

// APICompatible reports whether a client built against API version client can talk to a hub serving API version
// hub (get_server_info, `ServerInfo.api_version`): the same major version, and before 1.0 also the same minor
// version. A version that isn't X.Y.Z is incompatible.
func APICompatible(client, hub string) bool {
	c, ok := parseRelease(client)
	if !ok {
		return false
	}
	h, ok := parseRelease(hub)
	if !ok {
		return false
	}
	if c[0] != h[0] {
		return false
	}
	return c[0] > 0 || c[1] == h[1]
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
