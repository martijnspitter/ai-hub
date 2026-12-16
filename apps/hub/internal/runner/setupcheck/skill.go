package setupcheck

import (
	"strings"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/clients/skills"
)

// Skill checks the hub skill stub in the folder of each harness found under home: installed, and written by version.
// A folder that isn't ours is left alone (hub skill install never touches it), so it isn't a failure either.
func Skill(home, version string) Result {
	var ok, bad []string
	for _, l := range skills.Inspect(home, version) {
		name := l.Harness.Name
		switch l.State {
		case skills.Current:
			ok = append(ok, name)
		case skills.Served:
			ok = append(ok, name+" (through "+l.ServedBy+")")
		case skills.Missing:
			bad = append(bad, name+": not installed")
		case skills.Stale:
			bad = append(bad, name+": stale (written by "+l.Version+", this hub is "+version+")")
		case skills.Legacy:
			bad = append(bad, name+": an old stub of ours that install removes")
		case skills.Unreadable:
			bad = append(bad, name+": can't be read")
		}
	}
	switch {
	case len(bad) > 0:
		return Failure(IDSkill, strings.Join(bad, "; "), "hub skill install")
	case len(ok) == 0:
		return Pass(IDSkill, "no harness folder found here: nothing to install into")
	}
	return Pass(IDSkill, "current for "+strings.Join(ok, ", "))
}
