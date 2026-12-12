package skills

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

func TestEveryTopicHasAFileAndTheOtherWayRound(t *testing.T) {
	t.Parallel()
	listed := map[string]bool{}
	for _, tp := range Topics() {
		listed[tp.Name] = true
		text, ok := TopicText(tp.Name)
		if !ok || !strings.HasPrefix(text, "## ") {
			t.Errorf("topic %q: ok=%v, text should start with its heading", tp.Name, ok)
		}
		if strings.TrimSpace(tp.Summary) == "" {
			t.Errorf("topic %q has no summary", tp.Name)
		}
	}
	entries, err := fs.ReadDir(files, "hub/topics")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if name := strings.TrimSuffix(e.Name(), ".md"); !listed[name] {
			t.Errorf("hub/topics/%s is not in Topics()", e.Name())
		}
	}
	if len(entries) != len(listed) {
		t.Errorf("%d topic files, %d topics", len(entries), len(listed))
	}
	if _, ok := TopicText("nope"); ok {
		t.Error("an unknown topic was found")
	}
}

func TestCoreHasTheRulesAndTheTopicList(t *testing.T) {
	t.Parallel()
	core := Core()
	if strings.Contains(core, "<!--") {
		t.Errorf("core has an unreplaced placeholder:\n%s", core)
	}
	if !strings.Contains(core, strings.TrimSpace(Rules())) {
		t.Error("core lacks the rules")
	}
	for _, tp := range Topics() {
		if !strings.Contains(core, "`hub skill "+tp.Name+"`") {
			t.Errorf("core doesn't list %q", tp.Name)
		}
	}
	if n := strings.Count(core, "\n"); n > 60 {
		t.Errorf("core is %d lines: it is what every session loads, keep it small", n)
	}
}

// TestStubCarriesTheSameRules: the stub in skills/hub/SKILL.md is the one the ai-hub repo loads, so it is checked in with
// the rules written out; this keeps it the same as rules.md, which the CLI and the daemon's prompts read.
func TestStubCarriesTheSameRules(t *testing.T) {
	t.Parallel()
	stub := string(Stub("dev"))
	if !strings.Contains(stub, strings.TrimSpace(Rules())) {
		t.Error("skills/hub/SKILL.md doesn't contain skills/hub/rules.md verbatim: update the stub")
	}
	if !strings.HasPrefix(stub, "---\nname: hub\ndescription: ") {
		t.Error("the stub needs frontmatter with a name and a description")
	}
	if fm := frontmatter(t, stub); fm.Name != "hub" || fm.Description == "" {
		t.Errorf("the stub's frontmatter reads as name %q, description %q", fm.Name, fm.Description)
	}
	if n := strings.Count(stub, "\n"); n > 60 {
		t.Errorf("the stub is %d lines: it should stay a few dozen", n)
	}
	if v, ok := StubVersion(string(Stub("v1.2.3"))); !ok || v != "v1.2.3" {
		t.Errorf("StubVersion = %q, %v", v, ok)
	}
	if _, ok := StubVersion("# some other skill"); ok {
		t.Error("a file without the marker counted as ours")
	}
}

func TestRulesInlineIsOneLineWithEveryBullet(t *testing.T) {
	t.Parallel()
	inline := RulesInline()
	if strings.Contains(inline, "\n") {
		t.Errorf("not one line: %q", inline)
	}
	bullets := strings.Count(Rules(), "\n- ")
	if !strings.Contains(inline, "Check `hub inbox`") || !strings.Contains(inline, "never your owner") || bullets < 5 {
		t.Errorf("inline rules look wrong (%d bullets): %q", bullets+1, inline)
	}
}

func TestInstallStatusUninstall(t *testing.T) {
	t.Parallel()
	home := t.TempDir()
	for _, loc := range Inspect(home, "v1") {
		if loc.State != NotFound {
			t.Errorf("%s in an empty home: %s", loc.Harness.Name, loc.State)
		}
	}
	// pi and Claude Code are there; ~/.agents isn't. Claude Code already has a hub skill of someone else's.
	mustMkdir(t, filepath.Join(home, ".pi", "agent"))
	mustMkdir(t, filepath.Join(home, ".claude", "skills", "hub"))
	mustWrite(t, filepath.Join(home, ".claude", "skills", "hub", "SKILL.md"), "my own hub skill\n")
	agentsDir := filepath.Join(home, ".agents", "skills", "hub")
	locs := Inspect(home, "v1")
	if locs[0].State != Served || locs[0].ServedBy != agentsDir || locs[1].State != NotOurs || locs[2].State != Missing {
		t.Fatalf("states: %+v", locs)
	}
	for _, loc := range locs {
		if _, err := Install(loc, "v1"); err != nil {
			t.Fatal(err)
		}
	}
	if b, _ := os.ReadFile(filepath.Join(home, ".claude", "skills", "hub", "SKILL.md")); string(b) != "my own hub skill\n" {
		t.Errorf("someone else's skill was changed: %q", b)
	}
	if _, err := os.Stat(filepath.Join(home, ".pi", "agent", "skills")); err == nil {
		t.Error("pi's own skills folder got a stub: it is served by ~/.agents")
	}
	locs = Inspect(home, "v1")
	if locs[2].State != Current || locs[2].Version != "v1" || locs[0].State != Served {
		t.Fatalf("after install: %+v", locs)
	}
	if locs = Inspect(home, "v2"); locs[2].State != Stale || locs[2].Version != "v1" {
		t.Fatalf("a newer hub: %+v", locs[2])
	}
	if done, err := Uninstall(locs[1]); done || err != nil {
		t.Errorf("uninstall of what isn't ours: %v %v", done, err)
	}
	if done, err := Uninstall(locs[0]); done || err != nil {
		t.Errorf("uninstall of a served harness: %v %v", done, err)
	}
	if done, err := Uninstall(locs[2]); !done || err != nil {
		t.Fatalf("uninstall: %v %v", done, err)
	}
	if _, err := os.Stat(agentsDir); err == nil {
		t.Error("the stub's folder is still there")
	}
	if got := Inspect(home, "v1")[2].State; got != Missing {
		t.Errorf("after uninstall: %s", got)
	}
}

func TestClaudeCodeOnlyGetsItsOwnFolder(t *testing.T) {
	t.Parallel()
	home := t.TempDir()
	mustMkdir(t, filepath.Join(home, ".claude"))
	locs := Inspect(home, "v1")
	if locs[0].State != NotFound || locs[1].State != Missing || locs[2].State != NotFound {
		t.Fatalf("states: %+v", locs)
	}
}

func TestAnAgentsFolderAloneServesPi(t *testing.T) {
	t.Parallel()
	home := t.TempDir()
	mustMkdir(t, filepath.Join(home, ".agents"))
	locs := Inspect(home, "v1")
	if locs[0].State != NotFound || locs[2].State != Missing {
		t.Fatalf("states: %+v", locs)
	}
}

func TestAStubOfOursInPisFolderIsLegacyAndAForeignOneCollides(t *testing.T) {
	t.Parallel()
	home := t.TempDir()
	mustMkdir(t, filepath.Join(home, ".pi", "agent", "skills", "hub"))
	piStub := filepath.Join(home, ".pi", "agent", "skills", "hub", "SKILL.md")
	mustWrite(t, piStub, string(Stub("v0")))
	loc := Inspect(home, "v1")[0]
	if loc.State != Legacy || loc.Version != "v0" {
		t.Fatalf("our old stub: %+v", loc)
	}
	if done, err := Uninstall(loc); !done || err != nil {
		t.Fatalf("remove: %v %v", done, err)
	}
	if _, err := os.Stat(filepath.Dir(piStub)); err == nil {
		t.Error("the legacy folder is still there")
	}
	mustMkdir(t, filepath.Dir(piStub))
	mustWrite(t, piStub, "my own hub skill\n")
	loc = Inspect(home, "v1")[0]
	if loc.State != Collides {
		t.Fatalf("foreign: %+v", loc)
	}
	if done, _ := Uninstall(loc); done {
		t.Error("removed a skill that isn't ours")
	}
	if b, _ := os.ReadFile(piStub); string(b) != "my own hub skill\n" {
		t.Error("the foreign skill changed")
	}
}

func TestALinkedFolderIsNeverWrittenThrough(t *testing.T) {
	t.Parallel()
	home, target := t.TempDir(), t.TempDir()
	mustWrite(t, filepath.Join(target, "SKILL.md"), string(Stub("dev")))
	mustMkdir(t, filepath.Join(home, ".agents", "skills"))
	if err := os.Symlink(target, filepath.Join(home, ".agents", "skills", "hub")); err != nil {
		t.Fatal(err)
	}
	loc := Inspect(home, "v1")[2]
	if loc.State != NotOurs {
		t.Fatalf("state = %s", loc.State)
	}
	if done, _ := Install(loc, "v1"); done {
		t.Error("installed through a link")
	}
	if b, _ := os.ReadFile(filepath.Join(target, "SKILL.md")); string(b) != string(Stub("dev")) {
		t.Error("the link's target changed")
	}
}

func mustMkdir(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
}

func mustWrite(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// The rule to say what you'll do before you act (#608) is for turns a person's message started: the stub and the rules
// have it, the inline rules of the prompts of other turns don't.
func TestTheSayFirstRuleIsInTheRulesAndOnlyInThePersonRulesInline(t *testing.T) {
	t.Parallel()
	if !strings.Contains(Rules(), SayFirst) || !strings.Contains(PersonRulesInline(), SayFirst) {
		t.Fatal("the rule to say first is missing from the rules")
	}
	if strings.Contains(RulesInline(), "Say what you'll do") || strings.Contains(RulesInline(), "first reply") {
		t.Fatalf("the rule to say first is in the rules of turns no person started: %q", RulesInline())
	}
	// Leaving it out takes only its own lines: the next rule stays whole.
	if !strings.Contains(RulesInline(), "**Be short and concrete.** Others skim.") || strings.Contains(PersonRulesInline(), "\n") {
		t.Fatalf("the inline rules are broken: %q", RulesInline())
	}
}

type skillFrontmatter struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
}

// frontmatter parses a SKILL.md's frontmatter as YAML, as harnesses do: an unquoted description with ": " in it is a
// nested mapping, which pi refuses ("Nested mappings are not allowed in compact mappings") and skips the skill.
func frontmatter(t *testing.T, text string) skillFrontmatter {
	t.Helper()
	body, ok := strings.CutPrefix(text, "---\n")
	head, _, closed := strings.Cut(body, "\n---\n")
	if !ok || !closed {
		t.Fatal("no frontmatter between --- lines")
	}
	var fm skillFrontmatter
	if err := yaml.Unmarshal([]byte(head), &fm); err != nil {
		t.Fatalf("frontmatter isn't valid YAML (quote the description): %v", err)
	}
	return fm
}

// TestTheRepoSkillsHaveValidFrontmatter: the repo's own skills (.agents/skills) load in pi and Claude Code only when
// their frontmatter is valid YAML.
func TestTheRepoSkillsHaveValidFrontmatter(t *testing.T) {
	t.Parallel()
	paths, err := filepath.Glob(filepath.Join("..", "..", "..", "..", "..", ".agents", "skills", "*", "SKILL.md"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("no skills found: %v", err)
	}
	for _, p := range paths {
		text, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		t.Run(filepath.Base(filepath.Dir(p)), func(t *testing.T) {
			if fm := frontmatter(t, string(text)); fm.Name == "" || fm.Description == "" {
				t.Errorf("%s: name %q, description %q", p, fm.Name, fm.Description)
			}
		})
	}
}
