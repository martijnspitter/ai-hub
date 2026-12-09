package skills

import (
	"os"
	"path/filepath"
	"strings"
)

// The stub (#607) is the small SKILL.md a harness loads from its global skills folder: frontmatter, the core rules and
// "run hub skill <topic>". It carries the version of the hub that wrote it, in a marker line; a folder whose SKILL.md
// has no marker isn't ours and is never touched.
const stubMarker = "<!-- ai-hub-skill-stub version="

// Stub is the stub written by hub version.
func Stub(version string) []byte {
	out := []byte(read("SKILL.md"))
	return []byte(strings.Replace(string(out), stubMarker+"dev -->", stubMarker+version+" -->", 1))
}

// StubVersion is the version that wrote an installed stub; false when the text has no marker (not ours).
func StubVersion(text string) (string, bool) {
	_, after, ok := strings.Cut(text, stubMarker)
	if !ok {
		return "", false
	}
	v, _, ok := strings.Cut(after, " -->")
	return v, ok
}

// Harness is a harness whose global skills folder the stub goes into.
type Harness struct {
	Name string
	// Root is the harness's own folder, relative to the home folder: it exists when the harness was used.
	Root string
	// Skills is its skills folder, relative to Root.
	Skills string
}

// Harnesses are the global skill folders the stub is written to: pi, Claude Code and the shared agents folder.
func Harnesses() []Harness {
	return []Harness{
		{"pi", filepath.Join(".pi", "agent"), "skills"},
		{"Claude Code", ".claude", "skills"},
		{"agents", ".agents", "skills"},
	}
}

// State says what is at one harness's hub skill folder.
type State string

const (
	NotFound   State = "not found"  // the harness has no folder on this machine
	Missing    State = "missing"    // the harness is there, the stub isn't
	Current    State = "current"    // our stub, written by this hub with this text
	Stale      State = "stale"      // our stub, from another version or text
	NotOurs    State = "not ours"   // a hub skill we didn't write (no marker, or a link): never touched
	Unreadable State = "unreadable" // the stub's file can't be read
)

// Location is one harness's folder and what is in it.
type Location struct {
	Harness Harness
	Dir     string // <home>/<root>/<skills>/hub
	State   State
	Version string // the version that wrote the stub, for Current and Stale
}

// Inspect looks at every harness folder under home.
func Inspect(home, version string) []Location {
	want := string(Stub(version))
	out := make([]Location, 0, len(Harnesses()))
	for _, h := range Harnesses() {
		loc := Location{Harness: h, Dir: filepath.Join(home, h.Root, h.Skills, "hub")}
		out = append(out, inspectOne(loc, filepath.Join(home, h.Root), want))
	}
	return out
}

func inspectOne(loc Location, root, want string) Location {
	if st, err := os.Stat(root); err != nil || !st.IsDir() {
		loc.State = NotFound
		return loc
	}
	dirInfo, err := os.Lstat(loc.Dir)
	if err != nil {
		loc.State = Missing
		return loc
	}
	// A link (the ai-hub repo's own skills/hub, say) or a plain file isn't ours: writing through it would change its target.
	file := filepath.Join(loc.Dir, "SKILL.md")
	fileInfo, ferr := os.Lstat(file)
	if !dirInfo.IsDir() || ferr != nil || !fileInfo.Mode().IsRegular() {
		if dirInfo.IsDir() && ferr != nil {
			loc.State = NotOurs
			return loc
		}
		loc.State = NotOurs
		return loc
	}
	b, err := os.ReadFile(file)
	if err != nil {
		loc.State = Unreadable
		return loc
	}
	v, ours := StubVersion(string(b))
	switch {
	case !ours:
		loc.State = NotOurs
	case string(b) == want:
		loc.State, loc.Version = Current, v
	default:
		loc.State, loc.Version = Stale, v
	}
	return loc
}

// Install writes the stub into loc, for a harness that is there and has no stub of someone else's. It reports false
// when it left the folder alone.
func Install(loc Location, version string) (bool, error) {
	switch loc.State {
	case Missing, Stale, Current:
	default:
		return false, nil
	}
	if err := os.MkdirAll(loc.Dir, 0o755); err != nil {
		return false, err
	}
	return true, os.WriteFile(filepath.Join(loc.Dir, "SKILL.md"), Stub(version), 0o644)
}

// Uninstall removes our stub (and its folder when nothing else is in it); false when there was nothing of ours.
func Uninstall(loc Location) (bool, error) {
	if loc.State != Current && loc.State != Stale {
		return false, nil
	}
	if err := os.Remove(filepath.Join(loc.Dir, "SKILL.md")); err != nil {
		return false, err
	}
	_ = os.Remove(loc.Dir) // only when empty
	return true, nil
}
