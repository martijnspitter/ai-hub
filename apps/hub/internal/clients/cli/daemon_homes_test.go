package cli

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func realDir(t *testing.T) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

// reposDirWith makes a folder with the named git repos and a plain folder in it.
func reposDirWith(t *testing.T, repos ...string) string {
	t.Helper()
	parent := realDir(t)
	for _, name := range repos {
		if err := os.MkdirAll(filepath.Join(parent, name, ".git"), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(parent, "notes"), 0o700); err != nil {
		t.Fatal(err)
	}
	return parent
}

func TestHomeFlagIsRepeatable(t *testing.T) {
	t.Parallel()
	cmd := newDaemonCmd(&options{}, nil, nil, nil)
	if err := cmd.ParseFlags([]string{"--home", "/a", "--home", "/b"}); err != nil {
		t.Fatal(err)
	}
	homes, _ := cmd.Flags().GetStringArray("home")
	if !slices.Equal(homes, []string{"/a", "/b"}) || !cmd.Flags().Changed("home") {
		t.Fatalf("--home twice: %v", homes)
	}
}

func TestHomesComeFromTheFlagsFirst(t *testing.T) {
	t.Parallel()
	a, b := realDir(t), realDir(t)
	setenv(t, "HUB_DAEMON_HOMES", "/elsewhere")
	got, err := daemonHomeDirs(getenvFor(t), []string{a, b, a}, true, "")
	if err != nil || !slices.Equal(got, []string{a, b}) {
		t.Fatalf("flags: %v, %v", got, err)
	}
}

func TestHomesComeFromHubDaemonHomes(t *testing.T) {
	t.Parallel()
	a, b := realDir(t), realDir(t)
	setenv(t, "HUB_DAEMON_HOMES", a+", "+b)
	setenv(t, "HUB_DAEMON_HOME", "")
	got, err := daemonHomeDirs(getenvFor(t), nil, false, "")
	if err != nil || !slices.Equal(got, []string{a, b}) {
		t.Fatalf("HUB_DAEMON_HOMES: %v, %v", got, err)
	}
}

// One home through HUB_DAEMON_HOME works as it always did, and so does none at all (the working directory).
func TestASingleHomeStillWorks(t *testing.T) {
	t.Parallel()
	a := realDir(t)
	setenv(t, "HUB_DAEMON_HOMES", "")
	setenv(t, "HUB_DAEMON_HOME", a)
	if got, err := daemonHomeDirs(getenvFor(t), nil, false, ""); err != nil || !slices.Equal(got, []string{a}) {
		t.Fatalf("HUB_DAEMON_HOME: %v, %v", got, err)
	}
	setenv(t, "HUB_DAEMON_HOME", "")
	wd, _ := os.Getwd()
	wd, _ = filepath.EvalSymlinks(wd)
	if got, err := daemonHomeDirs(getenvFor(t), nil, false, ""); err != nil || !slices.Equal(got, []string{wd}) {
		t.Fatalf("no home: %v, %v", got, err)
	}
}

// --repos-dir adds the git repos among a folder's direct children, after the explicit homes, and no other folder.
func TestReposDirScansDirectChildrenForGitRepos(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_DAEMON_HOMES", "")
	setenv(t, "HUB_DAEMON_HOME", "")
	parent := reposDirWith(t, "web", "api")
	got, err := daemonHomeDirs(getenvFor(t), nil, false, parent)
	if want := []string{filepath.Join(parent, "api"), filepath.Join(parent, "web")}; err != nil || !slices.Equal(got, want) {
		t.Fatalf("--repos-dir alone: %v, %v", got, err)
	}
	extra := realDir(t)
	got, err = daemonHomeDirs(getenvFor(t), []string{extra}, true, parent)
	if want := []string{extra, filepath.Join(parent, "api"), filepath.Join(parent, "web")}; err != nil || !slices.Equal(got, want) {
		t.Fatalf("--home and --repos-dir: %v, %v", got, err)
	}
	if _, err := daemonHomeDirs(getenvFor(t), nil, false, reposDirWith(t)); err == nil {
		t.Fatal("a --repos-dir without git repos was accepted")
	}
}

func TestEnvDurationRejectsABadValue(t *testing.T) {
	t.Parallel()
	get := func(v string) func(string) string { return func(string) string { return v } }
	if d, err := envDuration(get(""), "X", time.Hour); err != nil || d != time.Hour {
		t.Fatalf("unset: %v %v", d, err)
	}
	if d, err := envDuration(get("90m"), "X", time.Hour); err != nil || d != 90*time.Minute {
		t.Fatalf("90m: %v %v", d, err)
	}
	for _, bad := range []string{"5hours", "-1h", "0"} {
		_, err := envDuration(get(bad), "HUB_DAEMON_LIMIT_WINDOW", time.Hour)
		code, hint := exitCodeAndHint(err)
		if code != ExitConfig || !strings.Contains(err.Error(), "HUB_DAEMON_LIMIT_WINDOW") || hint == "" {
			t.Fatalf("%q: code %d err %v hint %q", bad, code, err, hint)
		}
	}
}
