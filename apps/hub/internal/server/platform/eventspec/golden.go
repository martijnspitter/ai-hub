package eventspec

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// update writes the golden of every event type and version that has none yet (never overwrites one):
// go test ./internal/server/platform/eventspec -update   (or: make golden-events)
var update = flag.Bool("update", false, "write the missing golden files in testdata/events")

// golden is the checked-in record of one event type at one version: what the server wrote then.
// Example has every field set; Required lists the keys that were always written (no omitempty).
type golden struct {
	Type     string          `json:"type"`
	Version  int             `json:"version"`
	Required []string        `json:"required"`
	Example  json.RawMessage `json:"example"`
}

// CheckGolden compares each event's struct with testdata/events/<type>@<version>.json (the golden of its current
// version) and fails when old stored events would no longer decode into it unchanged:
//   - a key of the golden example was removed or renamed, or its type changed (the old event decodes into a zero value);
//   - a key was added that is not omitempty (only optional fields may be added without a version bump, ADR-0015);
//   - the version is above 1 but an earlier version has no golden or no upcaster (upcastFrom: type -> the From
//     versions of its registered upcasters).
//
// The golden of a version never changes: a payload change that isn't an optional field is a new version with its
// own golden, an upcaster, and the old golden stays (eventstore/AGENTS.md, "Changing an event").
func CheckGolden(t *testing.T, events []kernel.Event, upcastFrom map[string][]int) {
	t.Helper()
	for _, e := range events {
		typ, cur := e.EventType(), kernel.VersionOf(e)
		t.Run(typ, func(t *testing.T) { checkGoldenOf(t, e, typ, cur, upcastFrom[typ]) })
	}
}

// checkGoldenOf runs CheckGolden's checks for one event type at its current version.
func checkGoldenOf(t *testing.T, e kernel.Event, typ string, cur int, upcasters []int) {
	t.Helper()
	rt := reflect.TypeOf(e)
	full := reflect.New(rt).Elem()
	fill(full)
	fullJSON := marshal(t, full.Interface())
	zeroKeys := keysOf(decode(t, marshal(t, reflect.New(rt).Elem().Interface())))

	g, ok := readGolden(t, typ, cur, zeroKeys, fullJSON)
	if !ok {
		return
	}
	checkDecodes(t, rt, typ, cur, g)
	checkOnlyOptionalAdded(t, typ, cur, g, zeroKeys)
	checkEarlierVersions(t, typ, cur, upcasters)
}

// readGolden reads the golden of typ at version cur; with -update it writes a missing one (and reports !ok).
func readGolden(t *testing.T, typ string, cur int, zeroKeys []string, fullJSON json.RawMessage) (golden, bool) {
	t.Helper()
	path := goldenPath(typ, cur)
	raw, err := os.ReadFile(path)
	switch {
	case os.IsNotExist(err) && *update:
		writeGolden(t, path, golden{Type: typ, Version: cur, Required: zeroKeys, Example: fullJSON})
		return golden{}, false
	case os.IsNotExist(err):
		t.Fatalf("no golden for %s at version %d (%s). New event type, or a version bump? Run `make golden-events` "+
			"and commit the file. If you changed an existing payload without bumping the version, that is the bug: see below.\n%s", typ, cur, path, howTo(typ, cur))
	case err != nil:
		t.Fatal(err)
	}
	var g golden
	if err := json.Unmarshal(raw, &g); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return g, true
}

// checkDecodes: today's struct must read what version cur wrote, without losing a field.
func checkDecodes(t *testing.T, rt reflect.Type, typ string, cur int, g golden) {
	t.Helper()
	back := reflect.New(rt)
	dec := json.NewDecoder(bytes.NewReader(g.Example))
	if err := dec.Decode(back.Interface()); err != nil {
		t.Errorf("%s no longer decodes its version %d example (a field's type changed?): %v\n%s", typ, cur, err, howTo(typ, cur))
		return
	}
	var lost []string
	diff(decode(t, g.Example), decode(t, marshal(t, back.Elem().Interface())), "payload", &lost)
	for _, l := range lost {
		t.Errorf("%s version %d: %s\n%s", typ, cur, l, howTo(typ, cur))
	}
}

// checkOnlyOptionalAdded: a field the golden doesn't have must be omitempty.
func checkOnlyOptionalAdded(t *testing.T, typ string, cur int, g golden, zeroKeys []string) {
	t.Helper()
	known := keysOf(decode(t, g.Example))
	for _, k := range zeroKeys {
		if !contains(known, k) {
			t.Errorf("%s version %d: new field %q is always written (no omitempty). Old events don't have it: make it optional "+
				"(`omitempty`), or bump the version.\n%s", typ, cur, k, howTo(typ, cur))
		}
	}
}

// checkEarlierVersions: every earlier version keeps its golden and has an upcaster.
func checkEarlierVersions(t *testing.T, typ string, cur int, upcasters []int) {
	t.Helper()
	for v := 1; v < cur; v++ {
		if _, err := os.Stat(goldenPath(typ, v)); err != nil {
			t.Errorf("%s is at version %d but %s is missing: keep the old golden of every earlier version", typ, cur, goldenPath(typ, v))
		}
		if !slicesContains(upcasters, v) {
			t.Errorf("%s is at version %d but has no upcaster from version %d: register an eventstore.Upcaster{Type, From: %d}", typ, cur, v, v)
		}
	}
}

func howTo(typ string, cur int) string {
	return fmt.Sprintf("To change %s's payload other than by adding an optional field: bump its version (EventVersion() %d), KEEP the "+
		"golden testdata/events/%s@%d.json, register an eventstore.Upcaster{Type: %q, From: %d} (the log is immutable; "+
		"old events would otherwise decode into zero values and Rebuild would silently differ), then run `make golden-events` "+
		"to write the new version's golden. See eventstore/AGENTS.md.", typ, cur+1, typ, cur, typ, cur)
}

func goldenPath(typ string, version int) string {
	return filepath.Join("testdata", "events", fmt.Sprintf("%s@%d.json", typ, version))
}

func writeGolden(t *testing.T, path string, g golden) {
	t.Helper()
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetIndent("", "  ")
	if err := enc.Encode(g); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Logf("wrote %s", path)
}

// diff records every value of want that got doesn't carry unchanged. Extra keys in got are fine.
func diff(want, got any, path string, lost *[]string) {
	switch w := want.(type) {
	case map[string]any:
		g, ok := got.(map[string]any)
		if !ok {
			*lost = append(*lost, fmt.Sprintf("%s was an object, now decodes as %T", path, got))
			return
		}
		keys := keysOf(w)
		for _, k := range keys {
			gv, ok := g[k]
			if !ok {
				*lost = append(*lost, fmt.Sprintf("%s.%s is lost: the field was removed or renamed, so old events decode it as a zero value", path, k))
				continue
			}
			diff(w[k], gv, path+"."+k, lost)
		}
	case []any:
		g, ok := got.([]any)
		if !ok || len(g) != len(w) {
			*lost = append(*lost, fmt.Sprintf("%s was an array of %d, now %v", path, len(w), got))
			return
		}
		for i := range w {
			diff(w[i], g[i], path+"[]", lost)
		}
	default:
		if !reflect.DeepEqual(want, got) {
			*lost = append(*lost, fmt.Sprintf("%s was %v, now %v: its type or meaning changed", path, want, got))
		}
	}
}

func keysOf(v any) []string {
	m, _ := v.(map[string]any)
	var out []string
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func contains(list []string, s string) bool { return has(list, s) }

func slicesContains(list []int, n int) bool {
	for _, x := range list {
		if x == n {
			return true
		}
	}
	return false
}
