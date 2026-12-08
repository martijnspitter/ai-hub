package cli

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
)

// The CLI reads its environment through system.getenv, so each test has an environment of its own (set with setenv)
// and tests can run in parallel: t.Setenv forbids t.Parallel. A test sees what it and its parents set, nothing from
// the process (the agent session running the tests has HUB_* of its own), and a private HUB_CONFIG_DIR.
var testEnvs = struct {
	sync.Mutex
	vars map[string]map[string]string // by test name
	root string                       // holds the default HUB_CONFIG_DIR of each top-level test
}{vars: map[string]map[string]string{}}

// setenv sets name for the test and its subtests until the test ends. Like t.Setenv, an empty value counts as set.
func setenv(t *testing.T, name, value string) {
	t.Helper()
	key := t.Name()
	testEnvs.Lock()
	defer testEnvs.Unlock()
	if testEnvs.vars[key] == nil {
		testEnvs.vars[key] = map[string]string{}
	}
	prev, had := testEnvs.vars[key][name]
	testEnvs.vars[key][name] = value
	t.Cleanup(func() {
		testEnvs.Lock()
		defer testEnvs.Unlock()
		if had {
			testEnvs.vars[key][name] = prev
		} else {
			delete(testEnvs.vars[key], name)
		}
	})
}

// envMap is the environment of the test: what it and its parents set, the nearest first.
func envMap(t *testing.T) map[string]string {
	name := t.Name()
	testEnvs.Lock()
	defer testEnvs.Unlock()
	out := map[string]string{}
	for {
		for k, v := range testEnvs.vars[name] {
			if _, ok := out[k]; !ok {
				out[k] = v
			}
		}
		i := strings.LastIndex(name, "/")
		if i < 0 {
			break
		}
		name = name[:i]
	}
	if _, ok := out["HUB_CONFIG_DIR"]; !ok {
		top, _, _ := strings.Cut(t.Name(), "/")
		dir := filepath.Join(testEnvs.root, strings.NewReplacer("/", "_", "#", "_").Replace(top))
		if err := os.MkdirAll(dir, 0o700); err != nil {
			panic(err)
		}
		out["HUB_CONFIG_DIR"] = dir
	}
	return out
}

// getenvFor reads the environment of the test; it sees later setenv calls.
func getenvFor(t *testing.T) func(string) string {
	return func(name string) string { return envMap(t)[name] }
}

// environFor is the process environment with the test's variables on top, as KEY=value.
func environFor(t *testing.T) func() []string {
	return func() []string {
		all := map[string]string{}
		for _, kv := range os.Environ() {
			k, v, _ := strings.Cut(kv, "=")
			all[k] = v
		}
		for k, v := range envMap(t) {
			all[k] = v
		}
		out := make([]string, 0, len(all))
		for k, v := range all {
			out = append(out, k+"="+v)
		}
		sort.Strings(out)
		return out
	}
}
