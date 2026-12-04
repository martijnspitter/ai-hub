package daemon

import (
	"slices"
	"testing"
)

func TestHarnessUsageReadsClaudeCodesJSONResult(t *testing.T) {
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
	args := []string{"-p", "hi"}
	if got := ClaudeCode.WithModel(args, "haiku-sub"); !slices.Equal(got, []string{"--model", "haiku-sub", "-p", "hi"}) {
		t.Errorf("with a model: %q", got)
	}
	if got := ClaudeCode.WithModel(args, ""); !slices.Equal(got, args) {
		t.Errorf("without a model: %q", got)
	}
}
