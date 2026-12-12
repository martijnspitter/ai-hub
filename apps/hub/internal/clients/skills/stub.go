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

// Harness is a harness that reads a global skills folder.
type Harness struct {
	Name string
	// Roots are the harness's own folders, relative to the home folder: the harness is there when any exists.
	Roots []string
	// Skills is its skills folder, relative to a root.
	Skills string
	// ServedBy names the harness whose folder this one reads too. It gets no stub of its own there (a second copy would
	// collide with the first, #669): a stub of ours found in its folder is legacy, and removed.
	ServedBy string
}

// Harnesses are the harnesses the stub is written for. pi reads ~/.pi/agent/skills and ~/.agents/skills, so the stub goes
// into ~/.agents/skills only (pi is served by it); Claude Code reads ~/.claude/skills only. ~/.agents is written when
// ~/.agents or ~/.pi/agent exists.
func Harnesses() []Harness {
	return []Harness{
		{Name: "pi", Roots: []string{filepath.Join(".pi", "agent")}, Skills: "skills", ServedBy: "agents"},
		{Name: "Claude Code", Roots: []string{".claude"}, Skills: "skills"},
		{Name: "agents", Roots: []string{".agents", filepath.Join(".pi", "agent")}, Skills: "skills"},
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
	Served     State = "served"     // the harness reads another harness's folder (Location.ServedBy), which holds its stub
	Legacy     State = "legacy"     // a stub of ours in a folder the harness is served from elsewhere: Install removes it
	Collides   State = "collides"   // a hub skill that isn't ours in a served harness's folder: it collides with ours, left alone
)

// Location is one harness's folder and what is in it.
type Location struct {
	Harness  Harness
	Dir      string // <home>/<root>/<skills>/hub
	State    State
	Version  string // the version that wrote the stub, for Current, Stale and Legacy
	ServedBy string // the folder that serves a Served, Legacy or Collides harness
}

// Inspect looks at every harness folder under home.
func Inspect(home, version string) []Location {
	want := string(Stub(version))
	hs := Harnesses()
	dirs := map[string]string{}
	for _, h := range hs {
		dirs[h.Name] = filepath.Join(home, h.Roots[0], h.Skills, "hub")
	}
	out := make([]Location, 0, len(hs))
	for _, h := range hs {
		loc := Location{Harness: h, Dir: dirs[h.Name], ServedBy: dirs[h.ServedBy]}
		there := false
		for _, r := range h.Roots {
			if st, err := os.Stat(filepath.Join(home, r)); err == nil && st.IsDir() {
				there = true
			}
		}
		loc = inspectOne(loc, there, want)
		if h.ServedBy != "" {
			loc = served(loc)
		}
		out = append(out, loc)
	}
	return out
}

// served reads an inspected folder of a harness that is served by another one: nothing of ours is wanted there.
func served(loc Location) Location {
	switch loc.State {
	case Missing:
		loc.State = Served
	case Current, Stale:
		loc.State = Legacy
	case NotOurs:
		loc.State = Collides
	}
	return loc
}

func inspectOne(loc Location, there bool, want string) Location {
	if !there {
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

// Uninstall removes our stub (and its folder when nothing else is in it), a legacy one included; false when there was
// nothing of ours.
func Uninstall(loc Location) (bool, error) {
	if loc.State != Current && loc.State != Stale && loc.State != Legacy {
		return false, nil
	}
	if err := os.Remove(filepath.Join(loc.Dir, "SKILL.md")); err != nil {
		return false, err
	}
	_ = os.Remove(loc.Dir) // only when empty
	return true, nil
}
