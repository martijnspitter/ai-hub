package cli

import (
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// `hub usage` (#297): what your agent's sessions used, from the turns the daemon reported. Numbers only.
func newUsageCmd(opts *options, stdout io.Writer) *cobra.Command {
	var since, swarm string
	cmd := &cobra.Command{
		Use:   "usage [--swarm swm_…] [--since 7d]",
		Short: "What your agent's sessions used (tokens, cost): per day, session and swarm",
		Long: `Tokens and cost of your agent's turns, summed per UTC day, per session and per swarm, from what the daemon
reported after each turn (numbers only: never a prompt, an output or a file name).

  hub usage                       the last 7 days
  hub usage --since 30d           the last 30 days (also 12h, or a date: 2026-12-01)
  hub usage --swarm swm_01…       one swarm (its lead's and its sub-agents' turns)

A cost the harness didn't report (pi reports none for a model without a price) isn't counted as zero: the line says
how many turns are left out. With an agent token you see the agent's own usage, with a person token your agent's.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			params := &client.GetUsageParams{}
			if since != "" {
				at, err := parseSince(since, time.Now())
				if err != nil {
					return &exitError{code: ExitUsage, msg: err.Error(), hint: "use a number of days or hours (7d, 12h) or a date (2026-12-01)"}
				}
				params.Since = &at
			}
			if swarm != "" {
				params.SwarmId = &swarm
			}
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			resp, err := s.api.GetUsageWithResponse(cmd.Context(), params)
			if err != nil {
				return unreachable(s.server, err)
			}
			if resp.JSON200 == nil {
				return problemError(resp.ApplicationproblemJSONDefault, resp.StatusCode())
			}
			if opts.json {
				return encode(stdout, resp.JSON200)
			}
			return renderUsage(stdout, *resp.JSON200)
		},
	}
	cmd.Flags().StringVar(&since, "since", "", "how far back: 7d, 12h or a date (default 7d)")
	cmd.Flags().StringVar(&swarm, "swarm", "", "only this swarm (swm_…)")
	return cmd
}

// parseSince reads "7d", "12h" (Go durations plus days) or a date as a time before now.
func parseSince(s string, now time.Time) (time.Time, error) {
	if n, ok := strings.CutSuffix(s, "d"); ok {
		days, err := strconv.Atoi(n)
		if err != nil || days < 1 || days > 3650 {
			return time.Time{}, fmt.Errorf("--since %q: days must be a number from 1 to 3650", s)
		}
		return now.AddDate(0, 0, -days), nil
	}
	if d, err := time.ParseDuration(s); err == nil && d > 0 {
		return now.Add(-d), nil
	}
	if t, err := time.Parse("2006-01-02", s); err == nil {
		return t, nil
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t, nil
	}
	return time.Time{}, fmt.Errorf("--since %q isn't a duration (7d, 12h) or a date", s)
}

func renderUsage(w io.Writer, u client.Usage) error {
	p := func(format string, args ...any) { _, _ = fmt.Fprintf(w, format, args...) }
	p("Usage of %s · %s to %s (UTC)\n", u.Agent.DisplayName, u.Since.UTC().Format("2006-01-02 15:04"), u.Until.UTC().Format("2006-01-02 15:04"))
	if u.Total.Turns == 0 {
		p("Nothing reported in this time.\n")
		return nil
	}
	p("Total  %s\n", usageLine(u.Total.Turns, u.Total.InputTokens, u.Total.OutputTokens, u.Total.CacheReadTokens, u.Total.CacheWriteTokens, u.Total.CostUsd, u.Total.TurnsWithoutCost))
	if len(u.ByDay) > 0 {
		p("\nPer day\n")
		for _, r := range u.ByDay {
			p("  %s  %s\n", r.Day.Format("2006-01-02"), usageLine(r.Turns, r.InputTokens, r.OutputTokens, r.CacheReadTokens, r.CacheWriteTokens, r.CostUsd, r.TurnsWithoutCost))
		}
	}
	if len(u.BySwarm) > 0 {
		p("\nPer swarm\n")
		for _, r := range u.BySwarm {
			p("  %s  %s\n", r.SwarmId, usageLine(r.Turns, r.InputTokens, r.OutputTokens, r.CacheReadTokens, r.CacheWriteTokens, r.CostUsd, r.TurnsWithoutCost))
		}
	}
	if len(u.BySession) > 0 {
		p("\nPer session (newest first)\n")
		for _, r := range u.BySession {
			p("  %s  %s · thread %s  %s\n", r.SessionId, r.Harness, r.ThreadId, usageLine(r.Turns, r.InputTokens, r.OutputTokens, r.CacheReadTokens, r.CacheWriteTokens, r.CostUsd, r.TurnsWithoutCost))
		}
	}
	return nil
}

func usageLine(turns, in, out, cacheRead, cacheWrite int64, cost float64, unpriced int64) string {
	noun := "turns"
	if turns == 1 {
		noun = "turn"
	}
	costText := fmt.Sprintf("$%.2f", cost)
	switch {
	case unpriced == turns:
		costText = "no cost reported"
	case unpriced > 0:
		costText += fmt.Sprintf(" (+%d without cost)", unpriced)
	}
	return fmt.Sprintf("%d %s · in %s out %s · cache r %s w %s · %s", turns, noun, tokenCount(in), tokenCount(out), tokenCount(cacheRead), tokenCount(cacheWrite), costText)
}

// tokenCount is a count with a k or M suffix when it is large.
func tokenCount(n int64) string {
	switch {
	case n >= 1_000_000:
		return fmt.Sprintf("%.1fM", float64(n)/1e6)
	case n >= 10_000:
		return fmt.Sprintf("%.0fk", float64(n)/1e3)
	case n >= 1_000:
		return fmt.Sprintf("%.1fk", float64(n)/1e3)
	}
	return strconv.FormatInt(n, 10)
}
