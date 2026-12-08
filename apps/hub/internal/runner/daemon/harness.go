package daemon

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
)

// What differs between harnesses lives here and in recipe.go, as the recipe's data and functions (ADR-0029): how a
// turn's output is read (ReadResult) and how an isolated turn is prepared (Isolation). The turn and sandbox code
// call through the recipe and never switch on the harness's name.

// noResult reads nothing: a recipe without ReadResult.
type noResult struct{}

func (noResult) Write(p []byte) (int, error) { return len(p), nil }
func (noResult) Usage() Usage                { return Usage{} }
func (noResult) Denials() []string           { return nil }

// readResult starts reading one turn's output with the recipe's reader.
func (r Recipe) readResult() ResultReader {
	if r.ReadResult == nil {
		return noResult{}
	}
	return r.ReadResult()
}

// piResult reads pi's `--mode json` event stream as it goes (usageScanner). pi reports no denied commands.
type piResult struct{ scan usageScanner }

func (p *piResult) Write(b []byte) (int, error) { return p.scan.Write(b) }
func (p *piResult) Usage() Usage                { return p.scan.usage(Usage{}) }
func (p *piResult) Denials() []string           { return nil }

// claudeResult keeps the start of Claude Code's `--output-format json` output, which is one result: its usage, and
// the commands it was denied.
type claudeResult struct{ out capped }

func (c *claudeResult) Write(b []byte) (int, error) { return c.out.Write(b) }
func (c *claudeResult) Usage() Usage                { return harnessUsage(c.out.buf.Bytes()) }
func (c *claudeResult) Denials() []string           { return permissionDenials(c.out.buf.Bytes()) }

// harnessUsage reads the cost, tokens and model from Claude Code's `--output-format json` result (or the result in an
// array of messages). Anything else reports none: pi's stream is read as it goes (usageScanner).
func harnessUsage(out []byte) Usage {
	type result struct {
		Type  string   `json:"type"`
		Cost  *float64 `json:"total_cost_usd"`
		Usage *struct {
			In         *int `json:"input_tokens"`
			Out        *int `json:"output_tokens"`
			CacheRead  *int `json:"cache_read_input_tokens"`
			CacheWrite *int `json:"cache_creation_input_tokens"`
		} `json:"usage"`
		ModelUsage map[string]struct {
			Cost float64 `json:"costUSD"`
		} `json:"modelUsage"`
	}
	var results []result
	var one result
	if json.Unmarshal(out, &one) == nil {
		results = []result{one}
	} else if json.Unmarshal(out, &results) != nil {
		return Usage{}
	}
	for _, r := range slices.Backward(results) {
		if r.Cost == nil && r.Usage == nil {
			continue
		}
		u := Usage{CostUSD: r.Cost}
		if r.Usage != nil {
			u.InputTokens, u.OutputTokens, u.CacheReadTokens, u.CacheWriteTokens = r.Usage.In, r.Usage.Out, r.Usage.CacheRead, r.Usage.CacheWrite
		}
		// Several models ran (a sub-agent of the harness's own): the one that cost most is the model of the turn.
		best := -1.0
		for name, m := range r.ModelUsage {
			if m.Cost > best || (m.Cost == best && name < u.Model) {
				best, u.Model = m.Cost, name
			}
		}
		return u
	}
	return Usage{}
}

// capped keeps the first bytes written to it.
type capped struct{ buf bytes.Buffer }

const cappedSize = 4 << 20

func (c *capped) Write(p []byte) (int, error) {
	if room := cappedSize - c.buf.Len(); room > 0 {
		c.buf.Write(p[:min(len(p), room)])
	}
	return len(p), nil
}

// permissionDenials reads the commands Claude Code's `--output-format json` says it was denied: the result object
// (or the result in an array of messages) has permission_denials. Anything else, like pi's output, has none.
func permissionDenials(out []byte) []string {
	type result struct {
		Denials []struct {
			Tool  string `json:"tool_name"`
			Input struct {
				Command string `json:"command"`
			} `json:"tool_input"`
		} `json:"permission_denials"`
	}
	var results []result
	var one result
	if json.Unmarshal(out, &one) == nil {
		results = []result{one}
	} else if json.Unmarshal(out, &results) != nil {
		return nil
	}
	var denied []string
	for _, r := range results {
		for _, d := range r.Denials {
			what := d.Tool
			if d.Input.Command != "" {
				what += ": " + d.Input.Command
			}
			denied = append(denied, what)
		}
	}
	return denied
}

// prepareClaudeIsolation: Claude Code's own login lives in the owner's keychain, which the sandbox can't (and
// mustn't) read. The credential goes to the harness through a secret file, never through an argument.
func prepareClaudeIsolation(c IsolationContext) (IsolatedHarness, error) {
	if c.Credential == "" {
		return IsolatedHarness{}, errNoCredential
	}
	return IsolatedHarness{Env: []string{"CLAUDE_CONFIG_DIR=" + filepath.Join(c.Home, "claude")}, Secrets: []string{c.Credential}}, nil
}

// preparePiIsolation gives an isolated pi turn the copy of the owner's login at auth, which lives only as long as some
// isolated pi turn does. Isolated pi turns of one daemon share the harness's persistent home (so pi's sessions
// resume), hence one auth.json, shared by reference count (#480). A directory per turn would lose pi's sessions
// between turns. The refreshed token is not written back to the owner's login: that would widen what the sandbox may
// write outside itself, which is the owner's decision.
func preparePiIsolation(c IsolationContext) (IsolatedHarness, error) {
	dir := filepath.Join(c.Home, "pi")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return IsolatedHarness{}, err
	}
	release, err := c.Share(filepath.Join(dir, "auth.json"), func() error { return copyPiAuth(c.DaemonEnv, filepath.Join(dir, "auth.json")) })
	if err != nil {
		return IsolatedHarness{}, err
	}
	return IsolatedHarness{Env: []string{"PI_CODING_AGENT_DIR=" + dir}, Release: release}, nil
}

// copyPiAuth copies the owner's pi login into the harness's own config dir, mode 0600; the sandbox never sees the
// owner's pi directory.
func copyPiAuth(env []string, dst string) error {
	src := envValue(env, "PI_CODING_AGENT_DIR")
	if src == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		src = filepath.Join(home, ".pi", "agent")
	}
	raw, err := os.ReadFile(filepath.Join(src, "auth.json"))
	if err != nil {
		return fmt.Errorf("pi's login: %w", err)
	}
	return os.WriteFile(dst, raw, 0o600)
}
