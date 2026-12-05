package daemon

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// What a turn used goes to the hub after the turn (#297): the model, the tokens and the cost, as the harness said.
// Numbers and a model identifier only (ADR-0012): the request type has no field for anything else, and nothing of the
// harness's output is read beyond the numbers (usageScanner decodes the usage out of a line and drops the line).

// reportUsage sends one turn's usage while the session is still held (before its release). A harness that reported
// nothing sends nothing. A failure is logged and never fails the turn: usage is bookkeeping.
func (d *Daemon) reportUsage(sessionID, swarmID string, u Usage, log *slog.Logger) {
	if u.CostUSD == nil && u.InputTokens == nil && u.OutputTokens == nil && u.CacheReadTokens == nil && u.CacheWriteTokens == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	req := client.ReportThreadSessionUsageRequest{
		Holder: d.cfg.Holder, Model: optional(u.Model), SwarmId: optional(swarmID), CostUsd: u.CostUSD,
		InputTokens: int64p(u.InputTokens), OutputTokens: int64p(u.OutputTokens), CacheReadTokens: int64p(u.CacheReadTokens), CacheWriteTokens: int64p(u.CacheWriteTokens),
	}
	resp, err := d.cfg.API.ReportThreadSessionUsageWithResponse(ctx, sessionID, &client.ReportThreadSessionUsageParams{IdempotencyKey: uuid.NewString()}, req)
	if err == nil && resp.StatusCode() != 204 {
		err = problemError("report_thread_session_usage", resp.StatusCode(), resp.ApplicationproblemJSONDefault)
	}
	if err != nil {
		log.Warn("couldn't report the turn's usage", "session", sessionID, "error", err)
	}
}

func int64p(n *int) *int64 {
	if n == nil {
		return nil
	}
	v := int64(*n)
	return &v
}

// usageScanner reads pi's `--mode json` event stream as it is written: one JSON object per line, and the assistant's
// finished messages (`message_end`) carry their usage. It keeps the sums and the last model, and nothing else: a line
// is looked at only when it starts as a message_end, decoded into a struct that holds numbers and the model name, and
// dropped. Lines that are too long, or are anything else (tool output, thinking), are never buffered.
type usageScanner struct {
	line  []byte
	skip  bool
	seen  bool
	model string
	in    int64
	out   int64
	cr    int64
	cw    int64
	cost  float64
}

const (
	messageEndPrefix = `{"type":"message_end"`
	maxScannedLine   = 4 << 20
)

// Write implements io.Writer; it never fails, so the harness's output is never held up by it.
func (s *usageScanner) Write(p []byte) (int, error) {
	rest := p
	for len(rest) > 0 {
		i := bytes.IndexByte(rest, '\n')
		chunk := rest
		if i >= 0 {
			chunk = rest[:i]
		}
		if !s.skip {
			s.line = append(s.line, chunk...)
			switch {
			case len(s.line) >= len(messageEndPrefix) && !bytes.HasPrefix(s.line, []byte(messageEndPrefix)),
				len(s.line) < len(messageEndPrefix) && !bytes.HasPrefix([]byte(messageEndPrefix), s.line),
				len(s.line) > maxScannedLine:
				s.skip, s.line = true, nil
			}
		}
		if i < 0 {
			break
		}
		if !s.skip && len(s.line) > 0 {
			s.add(s.line)
		}
		s.line, s.skip = s.line[:0], false
		rest = rest[i+1:]
	}
	return len(p), nil
}

func (s *usageScanner) add(line []byte) {
	var ev struct {
		Message struct {
			Role  string `json:"role"`
			Model string `json:"model"`
			Usage *struct {
				Input      int64 `json:"input"`
				Output     int64 `json:"output"`
				CacheRead  int64 `json:"cacheRead"`
				CacheWrite int64 `json:"cacheWrite"`
				Cost       struct {
					Total float64 `json:"total"`
				} `json:"cost"`
			} `json:"usage"`
		} `json:"message"`
	}
	if json.Unmarshal(line, &ev) != nil || ev.Message.Role != "assistant" || ev.Message.Usage == nil {
		return
	}
	u := ev.Message.Usage
	s.seen = true
	s.in, s.out, s.cr, s.cw, s.cost = s.in+u.Input, s.out+u.Output, s.cr+u.CacheRead, s.cw+u.CacheWrite, s.cost+u.Cost.Total
	if m := ev.Message.Model; m != "" {
		s.model = m
	}
}

// usage is what the scanner read, or fallback (Claude Code's result) when the stream had none. pi prices a model from
// its own catalogue: a total of zero means it knew no price, so no cost is reported rather than a zero.
func (s *usageScanner) usage(fallback Usage) Usage {
	if !s.seen {
		return fallback
	}
	in, out, cr, cw := int(s.in), int(s.out), int(s.cr), int(s.cw)
	u := Usage{Model: s.model, InputTokens: &in, OutputTokens: &out, CacheReadTokens: &cr, CacheWriteTokens: &cw}
	if s.cost > 0 {
		cost := s.cost
		u.CostUSD = &cost
	}
	return u
}
