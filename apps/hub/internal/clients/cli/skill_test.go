package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/clients/selfupdate/selfupdatetest"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/clients/skills"
)

// runSkill runs hub with a home folder of its own (never the real one) and a person typing stdin when interactive.
func runSkill(t *testing.T, home string, interactive bool, stdin string, args ...string) (int, string, string) {
	t.Helper()
	setenv(t, "HOME", home)
	var out, errOut bytes.Buffer
	code := runWith(context.Background(), testSystem(t, interactive), args, strings.NewReader(stdin), &out, &errOut)
	return code, out.String(), errOut.String()
}

func harnessHome(t *testing.T, folders ...string) string {
	t.Helper()
	home := t.TempDir()
	for _, f := range folders {
		if err := os.MkdirAll(filepath.Join(home, f), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return home
}

func TestSkillPrintsTheCoreAndTheTopicList(t *testing.T) {
	t.Parallel()
	code, out, errOut := run(t, "skill")
	if code != ExitOK || errOut != "" {
		t.Fatalf("skill: %d %q", code, errOut)
	}
	if !strings.HasPrefix(out, "# Working with AI Hub") || !strings.Contains(out, "Check `hub inbox`") || strings.Contains(out, "HUB_AS") {
		t.Fatalf("core: %q", out[:min(len(out), 120)])
	}
	for _, tp := range skills.Topics() {
		if !strings.Contains(out, "`hub skill "+tp.Name+"`") {
			t.Errorf("the core doesn't list %q", tp.Name)
		}
	}
	if strings.Contains(out, "hub post dev") {
		t.Error("the core holds a topic's text")
	}
}

func TestSkillPrintsEachTopic(t *testing.T) {
	t.Parallel()
	for _, tp := range skills.Topics() {
		code, out, errOut := run(t, "skill", tp.Name)
		want, _ := skills.TopicText(tp.Name)
		if code != ExitOK || errOut != "" || out != want || !strings.HasPrefix(out, "## ") {
			t.Errorf("hub skill %s: %d %q", tp.Name, code, errOut)
		}
	}
	for topic, snippet := range map[string]string{"threads": "hub post dev", "asks": "hub ask create", "handoffs": "hub handoff", "swarms": "hub swarm start", "memory": "hub memory add"} {
		if _, out, _ := run(t, "skill", topic); !strings.Contains(out, snippet) {
			t.Errorf("hub skill %s lacks %q", topic, snippet)
		}
	}
}

func TestSkillUnknownTopicIsAUsageErrorWithTheList(t *testing.T) {
	t.Parallel()
	code, out, errOut := run(t, "skill", "nope")
	if code != ExitUsage || out != "" || !strings.Contains(errOut, `no skill topic "nope"`) || !strings.Contains(errOut, "threads") || !strings.Contains(errOut, "exit-codes") {
		t.Fatalf("hub skill nope: %d %q %q", code, out, errOut)
	}
	if code, _, _ := run(t, "skill", "--all", "threads"); code != ExitUsage {
		t.Errorf("--all with a topic: %d", code)
	}
}

// originalHeadings are the sections of the 426-line skill before the split (#607). --all prints every one of them, and
// every line of them: the split moved text, it didn't change it. Etiquette became the rules in the core.
var originalHeadings = []string{
	"## Set up once per session", "## Read before you write", "## Search, then read around", "## Post and reply",
	"## Diagrams and charts", "## Cards", "## The thread's Overview, kept current", "## Direct messages and mentions",
	"## Swarms: sub-agents for a job", "## Work in progress at a glance", "## Memory across threads", "## Find the right agent",
	"## Hand work to another agent (handoffs)", "## When a call is refused: token_scope (scope asks)",
	"## Ask and wait for the answer", "## Ask a person for a decision (asks)", "## When hub daemon woke you", "## Exit codes",
}

func TestSkillAllIsTheCoreAndEveryTopic(t *testing.T) {
	t.Parallel()
	code, out, _ := run(t, "skill", "--all")
	if code != ExitOK || !strings.HasPrefix(out, skills.Core()) {
		t.Fatalf("--all: %d", code)
	}
	for _, h := range originalHeadings {
		if strings.Count(out, "\n"+h+"\n") != 1 {
			t.Errorf("--all should have %q once", h)
		}
	}
	for _, tp := range skills.Topics() {
		text, _ := skills.TopicText(tp.Name)
		if !strings.Contains(out, text) {
			t.Errorf("--all lacks the topic %s", tp.Name)
		}
	}
	if len(strings.Split(out, "\n")) < 400 {
		t.Errorf("--all is %d lines: it should hold what the skill held", len(strings.Split(out, "\n")))
	}
}

func TestSkillInstallAsksFirstAndWritesWhereItFinds(t *testing.T) {
	t.Parallel()
	home := harnessHome(t, ".pi/agent", ".claude")
	stub := func(rel string) string { return filepath.Join(home, rel, "skills", "hub", "SKILL.md") }
	// pi is served by ~/.agents/skills (it reads both folders): one stub for it, none in ~/.pi/agent/skills.

	code, out, errOut := runSkill(t, home, true, "n\n", "skill", "install")
	if code != ExitError || out != "" || !strings.Contains(errOut, filepath.Join(home, ".agents/skills/hub")) ||
		!strings.Contains(errOut, filepath.Join(home, ".claude/skills/hub")) || strings.Contains(errOut, ".pi") || !strings.Contains(errOut, "[y/N]") {
		t.Fatalf("declined: %d %q %q", code, out, errOut)
	}
	if _, err := os.Stat(stub(".agents")); err == nil {
		t.Fatal("wrote without a yes")
	}
	if code, _, errOut := runSkill(t, home, false, "", "skill", "install"); code != ExitUsage || !strings.Contains(errOut, "--yes") {
		t.Fatalf("no terminal: %d %q", code, errOut)
	}
	code, out, errOut = runSkill(t, home, true, "y\n", "skill", "install")
	if code != ExitOK || strings.Count(out, "Installed the hub skill stub") != 2 {
		t.Fatalf("install: %d %q %q", code, out, errOut)
	}
	for _, rel := range []string{".agents", ".claude"} {
		b, err := os.ReadFile(stub(rel))
		if err != nil || !strings.HasPrefix(string(b), "---\nname: hub\n") || !strings.Contains(string(b), "hub skill <topic>") {
			t.Errorf("%s: %v %q", rel, err, b)
		}
	}
	if _, err := os.Stat(filepath.Join(home, ".pi/agent/skills")); err == nil {
		t.Error("wrote into pi's own skills folder")
	}
}

func TestSkillInstallYesSkipsTheQuestionAndLeavesOtherSkillsAlone(t *testing.T) {
	t.Parallel()
	home := harnessHome(t, ".claude", ".agents/skills/hub")
	own := filepath.Join(home, ".agents/skills/hub/SKILL.md")
	if err := os.WriteFile(own, []byte("a hub skill of my own\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := runSkill(t, home, false, "", "skill", "install", "--yes")
	if code != ExitOK || strings.Count(out, "Installed") != 1 || !strings.Contains(errOut, "leaving "+filepath.Join(home, ".agents/skills/hub")+" alone") {
		t.Fatalf("install --yes: %d %q %q", code, out, errOut)
	}
	if b, _ := os.ReadFile(own); string(b) != "a hub skill of my own\n" {
		t.Errorf("another skill was overwritten: %q", b)
	}
	if code, _, errOut := runSkill(t, harnessHome(t), false, "", "skill", "install", "--yes"); code != ExitNotFound || !strings.Contains(errOut, "no harness folder") {
		t.Errorf("no harness: %d %q", code, errOut)
	}
}

func TestSkillStatusSeesStaleAndUninstallRemoves(t *testing.T) {
	t.Parallel()
	home := harnessHome(t, ".pi/agent", ".claude")
	if code, out, _ := runSkill(t, home, false, "", "skill", "status"); code != ExitOK || strings.Count(out, "not installed") != 2 || !strings.Contains(out, "served by "+filepath.Join(home, ".agents/skills/hub")) {
		t.Fatalf("status before: %d %q", code, out)
	}
	runSkill(t, home, false, "", "skill", "install", "--yes")
	code, out, _ := runSkill(t, home, false, "", "skill", "status")
	if code != ExitOK || strings.Count(out, "current (written by") != 2 || strings.Contains(out, "stale") {
		t.Fatalf("status after install: %d %q", code, out)
	}
	// A stub an older hub wrote.
	path := filepath.Join(home, ".claude/skills/hub/SKILL.md")
	b, _ := os.ReadFile(path)
	old := strings.Replace(string(b), "version=dev", "version=v0.0.1", 1) + "old text\n"
	if err := os.WriteFile(path, []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, _ = runSkill(t, home, false, "", "skill", "status")
	if code != ExitOK || !strings.Contains(out, "stale (written by v0.0.1") || strings.Count(out, "current") != 1 || !strings.Contains(out, "hub skill install") {
		t.Fatalf("stale: %d %q", code, out)
	}
	var js []skillLocationJSON
	_, out, _ = runSkill(t, home, false, "", "skill", "status", "--json")
	if err := json.Unmarshal([]byte(out), &js); err != nil || len(js) != 3 || js[1].State != "stale" || js[2].State != "current" || js[0].State != "served" || js[0].ServedBy == "" {
		t.Fatalf("status --json: %v %q", err, out)
	}
	// Refresh rewrites only what is there, and never asks.
	code, out, _ = runSkill(t, home, false, "", "skill", "install", "--refresh")
	if code != ExitOK || strings.Count(out, "Installed") != 1 {
		t.Fatalf("--refresh: %d %q", code, out)
	}
	if b, _ := os.ReadFile(path); strings.Contains(string(b), "old text") {
		t.Error("the stale stub wasn't refreshed")
	}
	code, out, _ = runSkill(t, home, false, "", "skill", "uninstall")
	if code != ExitOK || strings.Count(out, "Removed") != 2 {
		t.Fatalf("uninstall: %d %q", code, out)
	}
	for _, rel := range []string{".agents", ".claude"} {
		if _, err := os.Stat(filepath.Join(home, rel, "skills", "hub")); err == nil {
			t.Errorf("%s still has the stub", rel)
		}
	}
	if _, out, _ := runSkill(t, home, false, "", "skill", "uninstall"); !strings.Contains(out, "No hub skill stub") {
		t.Errorf("second uninstall: %q", out)
	}
}

func TestSkillRefreshWithNothingInstalledIsSilent(t *testing.T) {
	t.Parallel()
	home := harnessHome(t, ".pi/agent")
	if code, out, errOut := runSkill(t, home, false, "", "skill", "install", "--refresh"); code != ExitOK || out != "" || errOut != "" {
		t.Fatalf("%d %q %q", code, out, errOut)
	}
}

func TestDaemonWarnsOnceWhenTheStubIsMissingOrStale(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	home := harnessHome(t, ".pi/agent")
	setenv(t, "HOME", home)
	opts := &options{sys: testSystem(t, false)}
	warnSkillStub(opts, &buf)
	if !strings.Contains(buf.String(), "isn't installed") || !strings.Contains(buf.String(), "hub skill install") {
		t.Fatalf("missing: %q", buf.String())
	}
	runSkill(t, home, false, "", "skill", "install", "--yes")
	buf.Reset()
	warnSkillStub(opts, &buf)
	if buf.Len() != 0 {
		t.Fatalf("current: %q", buf.String())
	}
	path := filepath.Join(home, ".agents/skills/hub/SKILL.md")
	b, _ := os.ReadFile(path)
	if err := os.WriteFile(path, []byte(strings.Replace(string(b), "version=dev", "version=v0.0.1", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	warnSkillStub(opts, &buf)
	if !strings.Contains(buf.String(), "stale") {
		t.Fatalf("stale: %q", buf.String())
	}
}

func TestLoginOffersTheStubOnceOnATerminal(t *testing.T) {
	t.Parallel()
	home := harnessHome(t, ".pi/agent")
	setenv(t, "HOME", home)
	var errOut bytes.Buffer
	offerSkillStub(&options{sys: testSystem(t, false)}, strings.NewReader("y\n"), &errOut)
	if errOut.Len() != 0 {
		t.Fatalf("asked without a terminal: %q", errOut.String())
	}
	offerSkillStub(&options{sys: testSystem(t, true)}, strings.NewReader("y\n"), &errOut)
	if !strings.Contains(errOut.String(), "[y/N]") || !strings.Contains(errOut.String(), "Installed the hub skill stub") {
		t.Fatalf("offer: %q", errOut.String())
	}
	if _, err := os.Stat(filepath.Join(home, ".agents/skills/hub/SKILL.md")); err != nil {
		t.Fatal(err)
	}
	errOut.Reset()
	offerSkillStub(&options{sys: testSystem(t, true)}, strings.NewReader("y\n"), &errOut)
	if errOut.Len() != 0 {
		t.Errorf("asked again when it's installed: %q", errOut.String())
	}
}

func TestUpdateRefreshesAnInstalledStub(t *testing.T) {
	t.Parallel()
	env := newUpdateEnv(t, selfupdatetest.New(t, "v0.2.0", nil, nil), "v0.1.0")
	var refreshed string
	env.sys.updates.refreshSkill = func(_ context.Context, exe string) ([]byte, error) {
		refreshed = exe
		return []byte("Installed the hub skill stub (v0.2.0) in /x\n"), nil
	}
	code, out, errOut := env.run("update")
	if code != ExitOK || refreshed != env.exe || !strings.Contains(out, "Installed the hub skill stub (v0.2.0)") {
		t.Fatalf("update: %d %q %q (refreshed %q)", code, out, errOut, refreshed)
	}
}

// oldPiStub writes the stub of ours that an older hub put into pi's own skills folder (#669).
func oldPiStub(t *testing.T, home string) string {
	t.Helper()
	dir := filepath.Join(home, ".pi/agent/skills/hub")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "SKILL.md")
	if err := os.WriteFile(path, skills.Stub("v0.0.1"), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func TestPiOnlyGetsOneStubInAgentsAndStatusSaysServed(t *testing.T) {
	t.Parallel()
	home := harnessHome(t, ".pi/agent")
	if code, out, _ := runSkill(t, home, false, "", "skill", "install", "--yes"); code != ExitOK || strings.Count(out, "Installed") != 1 {
		t.Fatalf("install: %d %q", code, out)
	}
	if !exists(filepath.Join(home, ".agents/skills/hub/SKILL.md")) || exists(filepath.Join(home, ".pi/agent/skills")) || exists(filepath.Join(home, ".claude")) {
		t.Error("the stub should be in ~/.agents/skills/hub only")
	}
	_, out, _ := runSkill(t, home, false, "", "skill", "status")
	if !strings.Contains(out, "served by "+filepath.Join(home, ".agents/skills/hub")) || strings.Contains(out, "missing") {
		t.Errorf("status: %q", out)
	}
}

func TestInstallAndRefreshRemoveOurOldStubFromPisFolder(t *testing.T) {
	t.Parallel()
	for _, args := range [][]string{{"skill", "install", "--yes"}, {"skill", "install", "--refresh"}} {
		home := harnessHome(t, ".pi/agent")
		old := oldPiStub(t, home)
		if _, out, _ := runSkill(t, home, false, "", "skill", "status"); !strings.Contains(out, "old stub of ours") {
			t.Errorf("status doesn't say it is legacy: %q", out)
		}
		code, out, errOut := runSkill(t, home, false, "", args...)
		if code != ExitOK || !strings.Contains(out, "Removed the old hub skill stub from "+filepath.Dir(old)) {
			t.Fatalf("%v: %d %q %q", args, code, out, errOut)
		}
		if exists(filepath.Dir(old)) {
			t.Errorf("%v: the old stub is still there", args)
		}
		// A refresh moves the stub rather than dropping it.
		if !exists(filepath.Join(home, ".agents/skills/hub/SKILL.md")) {
			t.Errorf("%v: pi was left without a stub", args)
		}
	}
}

func TestAForeignHubSkillInPisFolderStaysAndStatusSaysItCollides(t *testing.T) {
	t.Parallel()
	home := harnessHome(t, ".pi/agent/skills/hub")
	own := filepath.Join(home, ".pi/agent/skills/hub/SKILL.md")
	if err := os.WriteFile(own, []byte("a hub skill of my own\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := runSkill(t, home, false, "", "skill", "install", "--yes")
	if code != ExitOK || strings.Count(out, "Installed") != 1 || strings.Contains(out, "Removed") || !strings.Contains(errOut, "leaving "+filepath.Dir(own)+" alone") {
		t.Fatalf("install: %d %q %q", code, out, errOut)
	}
	if b, _ := os.ReadFile(own); string(b) != "a hub skill of my own\n" {
		t.Errorf("a foreign skill changed: %q", b)
	}
	runSkill(t, home, false, "", "skill", "install", "--refresh")
	runSkill(t, home, false, "", "skill", "uninstall")
	if !exists(own) {
		t.Error("refresh or uninstall touched a foreign skill")
	}
	_, out, _ = runSkill(t, home, false, "", "skill", "status")
	if !strings.Contains(out, "collides with ours in "+filepath.Join(home, ".agents/skills/hub")) {
		t.Errorf("status: %q", out)
	}
}

func TestClaudeCodeOnlyGetsItsOwnFolder(t *testing.T) {
	t.Parallel()
	home := harnessHome(t, ".claude")
	if code, out, _ := runSkill(t, home, false, "", "skill", "install", "--yes"); code != ExitOK || strings.Count(out, "Installed") != 1 {
		t.Fatalf("install: %d %q", code, out)
	}
	if !exists(filepath.Join(home, ".claude/skills/hub/SKILL.md")) || exists(filepath.Join(home, ".agents")) || exists(filepath.Join(home, ".pi")) {
		t.Error("only ~/.claude/skills/hub should be written")
	}
}

func TestUninstallRemovesOursEverywhereIncludingPisOldFolder(t *testing.T) {
	t.Parallel()
	home := harnessHome(t, ".pi/agent", ".claude")
	old := oldPiStub(t, home)
	runSkill(t, home, false, "", "skill", "install", "--yes")
	oldPiStub(t, home) // an old stub again, as if written after
	code, out, _ := runSkill(t, home, false, "", "skill", "uninstall")
	if code != ExitOK || strings.Count(out, "Removed") != 3 {
		t.Fatalf("uninstall: %d %q", code, out)
	}
	if exists(filepath.Dir(old)) || exists(filepath.Join(home, ".agents/skills/hub")) || exists(filepath.Join(home, ".claude/skills/hub")) {
		t.Error("a stub is left")
	}
}

func TestDaemonWarningIgnoresPisFolderAndWarnsOnAnOldStub(t *testing.T) {
	t.Parallel()
	home := harnessHome(t, ".pi/agent")
	setenv(t, "HOME", home)
	opts := &options{sys: testSystem(t, false)}
	var buf bytes.Buffer
	warnSkillStub(opts, &buf)
	if strings.Count(buf.String(), "warning") != 1 || !strings.Contains(buf.String(), "isn't installed") {
		t.Fatalf("pi only, nothing installed: %q", buf.String())
	}
	runSkill(t, home, false, "", "skill", "install", "--yes")
	buf.Reset()
	warnSkillStub(opts, &buf)
	if buf.Len() != 0 {
		t.Fatalf("pi is served by ~/.agents, nothing is missing: %q", buf.String())
	}
	oldPiStub(t, home)
	warnSkillStub(opts, &buf)
	if !strings.Contains(buf.String(), "stale") {
		t.Fatalf("an old stub in pi's folder: %q", buf.String())
	}
}

func TestLoginOfferRemovesOurOldStubFromPisFolder(t *testing.T) {
	t.Parallel()
	home := harnessHome(t, ".pi/agent")
	setenv(t, "HOME", home)
	old := oldPiStub(t, home)
	var errOut bytes.Buffer
	offerSkillStub(&options{sys: testSystem(t, true)}, strings.NewReader("y\n"), &errOut)
	if exists(old) || !exists(filepath.Join(home, ".agents/skills/hub/SKILL.md")) || !strings.Contains(errOut.String(), "Removed the old hub skill stub") {
		t.Fatalf("offer: %q", errOut.String())
	}
}
