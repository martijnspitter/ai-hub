package daemon

import (
	"bytes"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestHarnessUsageReadsClaudeCodesJSONResult(t *testing.T) {
	t.Parallel()
	for name, out := range map[string]string{
		"an object": `{"type":"result","total_cost_usd":0.42,"usage":{"input_tokens":81000,"output_tokens":6400}}`,
		"an array":  `[{"type":"system"},{"type":"result","total_cost_usd":0.42,"usage":{"input_tokens":81000,"output_tokens":6400}}]`,
	} {
		u := harnessUsage([]byte(out))
		if u.CostUSD == nil || *u.CostUSD != 0.42 || u.InputTokens == nil || *u.InputTokens != 81000 || u.OutputTokens == nil || *u.OutputTokens != 6400 {
			t.Errorf("%s: %+v", name, u)
		}
	}
	// pi says nothing about cost: nothing is reported, never a made-up zero.
	if u := harnessUsage([]byte("done.")); u.CostUSD != nil || u.InputTokens != nil || u.OutputTokens != nil {
		t.Errorf("plain output: %+v", u)
	}
}

func TestTheModelOptionComesBeforeTheOtherArguments(t *testing.T) {
	t.Parallel()
	args := []string{"-p", "hi"}
	if got := ClaudeCode.WithModel(args, "haiku-sub"); !slices.Equal(got, []string{"--model", "haiku-sub", "-p", "hi"}) {
		t.Errorf("with a model: %q", got)
	}
	if got := ClaudeCode.WithModel(args, ""); !slices.Equal(got, args) {
		t.Errorf("without a model: %q", got)
	}
}

func golden(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile("testdata/usage/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func ptrTo[T any](v T) *T { return &v }

// Claude Code's result (a golden file): tokens, cache tokens, the cost, and the model that cost most; the result's text
// is never read.
func TestClaudeCodesUsageFromAGoldenResult(t *testing.T) {
	t.Parallel()
	got := harnessUsage(golden(t, "claude-code.json"))
	if got.Model != "claude-sonnet-4-5" || *got.CostUSD != 0.4213 || *got.InputTokens != 81000 || *got.OutputTokens != 6400 || *got.CacheReadTokens != 120000 || *got.CacheWriteTokens != 9000 {
		t.Errorf("%+v", got)
	}
}

// pi's `--mode json` stream (a golden file): the assistant's messages are summed, the model is the last one's, and
// what the user, the tools and the assistant said is never kept.
func TestPisUsageFromAGoldenEventStream(t *testing.T) {
	t.Parallel()
	var s usageScanner
	_, _ = s.Write(golden(t, "pi.jsonl"))
	got := s.usage(Usage{})
	if got.Model != "claude-opus-5-5" || *got.InputTokens != 1204 || *got.OutputTokens != 120 || *got.CacheReadTokens != 2400 || *got.CacheWriteTokens != 300 {
		t.Fatalf("%+v", got)
	}
	if got.CostUSD == nil || *got.CostUSD < 0.01132 || *got.CostUSD > 0.01133 {
		t.Fatalf("cost: %v", got.CostUSD)
	}
	// Nothing of the run's text is in what the scanner holds.
	if held := string(s.line) + s.model; strings.Contains(held, "SECRET") {
		t.Fatalf("the scanner holds text: %q", held)
	}
	// A model pi has no price for: tokens, and no cost (never a zero made up).
	var u usageScanner
	_, _ = u.Write(golden(t, "pi-unpriced.jsonl"))
	if got := u.usage(Usage{}); *got.InputTokens != 10 || got.CostUSD != nil || got.Model != "local-llama" {
		t.Fatalf("unpriced: %+v", got)
	}
}

// The stream arrives in arbitrary pieces: the same numbers whatever the chunking, and a long line of anything else
// is never buffered whole.
func TestUsageScannerReadsAnyChunking(t *testing.T) {
	t.Parallel()
	stream := golden(t, "pi.jsonl")
	var whole usageScanner
	_, _ = whole.Write(stream)
	for _, size := range []int{1, 3, 7, 64, 1000} {
		var s usageScanner
		for rest := stream; len(rest) > 0; {
			n := min(size, len(rest))
			if _, err := s.Write(rest[:n]); err != nil {
				t.Fatal(err)
			}
			rest = rest[n:]
		}
		if a, b := s.usage(Usage{}), whole.usage(Usage{}); *a.InputTokens != *b.InputTokens || *a.OutputTokens != *b.OutputTokens || *a.CostUSD != *b.CostUSD || a.Model != b.Model {
			t.Errorf("chunks of %d: %+v, whole %+v", size, a, b)
		}
	}
	var long usageScanner
	huge := append([]byte(`{"type":"tool_execution_end","result":"`), bytes.Repeat([]byte("x"), 64<<20)...)
	_, _ = long.Write(huge)
	if cap(long.line) > 1<<20 {
		t.Errorf("held %d bytes of a line that isn't a message", cap(long.line))
	}
	if got := long.usage(Usage{CostUSD: ptrTo(1.5)}); got.CostUSD == nil || *got.CostUSD != 1.5 {
		t.Errorf("nothing seen should fall back: %+v", got)
	}
}
