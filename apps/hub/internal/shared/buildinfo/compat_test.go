package buildinfo

import "testing"

func TestAPICompatible(t *testing.T) {
	for _, tc := range []struct {
		client, hub string
		want        bool
	}{
		{"0.1.0", "0.1.0", true},
		{"0.1.0", "0.1.3", true}, // older patch: additive changes only
		{"0.1.3", "0.1.0", true},
		{"0.1.0", "0.2.0", true},  // the previous minor before 1.0 is inside the window
		{"0.2.0", "0.1.0", false}, // a client newer than the hub: upgrade the hub first
		{"0.1.0", "0.3.0", false}, // two minors back is outside it
		{"0.0.9", "0.1.0", true},
		{"1.0.0", "1.4.2", true},
		{"1.4.2", "1.0.0", true}, // additive: minors never matter from 1.0
		{"1.4.2", "2.0.0", true}, // the previous major is inside the window
		{"1.0.0", "3.0.0", false},
		{"2.0.0", "1.0.0", false},
		{"1.0.0", "0.9.0", false},
		{"0.9.0", "1.0.0", false}, // a 1.0 hub doesn't serve any 0.x
		{"", "0.1.0", false},
		{"0.1", "0.1.0", false},
		{"0.1.0-rc1", "0.1.0", false},
		{"abc", "0.1.0", false},
	} {
		if got := APICompatible(tc.client, tc.hub); got != tc.want {
			t.Errorf("APICompatible(%q, %q) = %v, want %v", tc.client, tc.hub, got, tc.want)
		}
	}
}

func TestOlder(t *testing.T) {
	for _, tc := range []struct {
		a, b string
		want bool
	}{
		{"v0.1.0", "v0.2.0", true},
		{"0.1.9", "0.1.10", true},
		{"v1.2.3", "v1.2.3", false},
		{"v0.3.0", "v0.2.9", false},
		{"v2.0.0", "v10.0.0", true},
		{"dev", "v0.2.0", false},
		{"v0.1.0", "dev", false},
		{"v0.1.0-3-gabc123", "v0.2.0", false}, // untagged builds are never older
		{"c9115e4", "v0.2.0", false},
		{"v01.0.0", "v2.0.0", false},
	} {
		if got := Older(tc.a, tc.b); got != tc.want {
			t.Errorf("Older(%q, %q) = %v, want %v", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestIsRelease(t *testing.T) {
	for v, want := range map[string]bool{"v0.1.0": true, "1.2.3": true, "dev": false, "v0.1.0-3-gabc123": false, "v0.1.0-dirty": false, "": false} {
		if got := IsRelease(v); got != want {
			t.Errorf("IsRelease(%q) = %v, want %v", v, got, want)
		}
	}
}

func TestAPIBehind(t *testing.T) {
	for _, tc := range []struct {
		client, hub string
		want        bool
	}{
		{"0.2.0", "0.2.5", false},
		{"0.1.9", "0.2.0", true},
		{"0.3.0", "0.2.0", false}, // not served at all
		{"1.0.0", "1.3.0", false}, // same generation
		{"1.9.0", "2.0.0", true},
		{"junk", "0.2.0", false},
	} {
		if got := APIBehind(tc.client, tc.hub); got != tc.want {
			t.Errorf("APIBehind(%q, %q) = %v, want %v", tc.client, tc.hub, got, tc.want)
		}
	}
}
