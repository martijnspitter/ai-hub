package cli

import (
	"bytes"
	"strings"
	"testing"
	"time"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// The output of `hub usage` (golden): the total, then per day, swarm and session; a turn without a reported cost is
// said, never counted as zero.
func TestRenderUsageGolden(t *testing.T) {
	t.Parallel()
	var u client.Usage
	u.Agent.DisplayName = "Anna's agent"
	u.Since = time.Date(2026, 11, 28, 0, 0, 0, 0, time.UTC)
	u.Until = time.Date(2026, 12, 5, 10, 40, 0, 0, time.UTC)
	u.Total = client.UsageTotals{Turns: 3, InputTokens: 162000, OutputTokens: 12800, CacheReadTokens: 240000, CacheWriteTokens: 900, CostUsd: 0.84, TurnsWithoutCost: 1}
	u.ByDay = []client.UsageDay{{Day: openapi_types.Date{Time: time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC)}, Turns: 3, InputTokens: 162000, OutputTokens: 12800, CacheReadTokens: 240000, CacheWriteTokens: 900, CostUsd: 0.84, TurnsWithoutCost: 1}}
	u.BySwarm = []client.UsageSwarm{{SwarmId: "swm_01a", Turns: 1, InputTokens: 40, OutputTokens: 60, TurnsWithoutCost: 1}}
	u.BySession = []client.UsageSession{{SessionId: "ses_01a", ThreadId: "msg_01a", Harness: "pi", Turns: 1, InputTokens: 1500, OutputTokens: 1, CostUsd: 0.5}}
	var out bytes.Buffer
	if err := renderUsage(&out, u); err != nil {
		t.Fatal(err)
	}
	want := `Usage of Anna's agent · 2026-11-28 00:00 to 2026-12-05 10:40 (UTC)
Total  3 turns · in 162k out 13k · cache r 240k w 900 · $0.84 (+1 without cost)

Per day
  2026-12-05  3 turns · in 162k out 13k · cache r 240k w 900 · $0.84 (+1 without cost)

Per swarm
  swm_01a  1 turn · in 40 out 60 · cache r 0 w 0 · no cost reported

Per session (newest first)
  ses_01a  pi · thread msg_01a  1 turn · in 1.5k out 1 · cache r 0 w 0 · $0.50
`
	if out.String() != want {
		t.Fatalf("got:\n%s\nwant:\n%s", out.String(), want)
	}
	out.Reset()
	empty := u
	empty.Total = client.UsageTotals{}
	if err := renderUsage(&out, empty); err != nil || !strings.Contains(out.String(), "Nothing reported") {
		t.Fatalf("empty: %q %v", out.String(), err)
	}
}

func TestParseSince(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)
	for in, want := range map[string]time.Time{
		"7d": now.AddDate(0, 0, -7), "12h": now.Add(-12 * time.Hour), "2026-12-01": time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC),
	} {
		if got, err := parseSince(in, now); err != nil || !got.Equal(want) {
			t.Errorf("%s: %v %v", in, got, err)
		}
	}
	for _, bad := range []string{"0d", "-3d", "soon", "7", "99999d"} {
		if _, err := parseSince(bad, now); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}
