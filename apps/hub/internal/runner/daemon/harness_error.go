package daemon

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/termsafe"
)

// harnessError is a failed turn: its status and how much the harness wrote. The output's tail is kept apart from
// the message, because it can hold anything (secrets too) and must not reach a log unless the owner asks (#484).
type harnessError struct {
	bin  string
	err  error  // the exit status; nil when the harness exited 0 with an error of its own
	text string // what the harness itself says went wrong (its error event), "" when it says nothing
	hint string // what to do when text is a sign-in failure (Recipe.SignIn), "" when it isn't one
	size int
	tail string
}

func (e *harnessError) Error() string {
	status := "the harness reported an error"
	if e.err != nil {
		status = e.err.Error()
	}
	if e.text != "" {
		return fmt.Sprintf("%s: %s: %s (%d bytes of output)", e.bin, status, e.cleaned(), e.size)
	}
	return fmt.Sprintf("%s: %s (%d bytes of output)", e.bin, status, e.size)
}
func (e *harnessError) Unwrap() error { return e.err }

// maxReported caps the harness's message in a log line or a thread.
const maxReported = 500

// reported is what a thread and an invocation's reason say: what to do about a sign-in failure (#847), else the harness's
// own message.
func (e *harnessError) reported() string {
	if e.hint != "" {
		return e.hint
	}
	return e.cleaned()
}

// cleaned is the harness's message, cleaned of terminal control sequences, on one line and cut short.
func (e *harnessError) cleaned() string {
	text := strings.Join(strings.Fields(termsafe.Sanitize(e.text)), " ")
	if r := []rune(text); len(r) > maxReported {
		text = string(r[:maxReported]) + "…"
	}
	return text
}

// commandFailure is the reason a command's failed turn ends its invocation with, and the thread hears (#847): one sentence,
// from what the harness said (a sign-in failure says what to do), else its exit status. Never a path or the output's tail.
func commandFailure(err error) string {
	const plain = "the turn failed"
	var he *harnessError
	if !errors.As(err, &he) {
		return plain
	}
	switch {
	case he.hint != "":
		return he.hint
	case he.text != "":
		return plain + ": " + he.cleaned()
	}
	var exit *exec.ExitError
	if errors.As(he.err, &exit) {
		return fmt.Sprintf("%s (%s)", plain, exit)
	}
	return plain
}

// tellTurnFailed says in the thread why the turn failed, when the harness said (#710). The hub's secret guard reads
// it (ADR-0012): a message it refuses is replaced by a note that points to the daemon's log. Once per item.
func (d *Daemon) tellTurnFailed(ctx context.Context, threadID, itemID string, err error) {
	var he *harnessError
	if !errors.As(err, &he) || he.text == "" || ctx.Err() != nil {
		return
	}
	key := "turn-failed-" + itemID
	body := "My turn failed: " + he.reported()
	if d.sayInThreadErr(ctx, threadID, key, body) == nil {
		return
	}
	_ = d.sayInThreadErr(ctx, threadID, key+"-plain", "My turn failed: the harness ended it with an error. The details are in the daemon's log (hub daemon logs).")
}

// turnFailureAttrs are the log attributes of a failed turn: its error and the output size, and the tail of the output
// only with Config.LogHarnessOutput, cleaned of terminal control sequences.
func (d *Daemon) turnFailureAttrs(err error) []any {
	attrs := []any{"error", err}
	var he *harnessError
	if errors.As(err, &he) {
		attrs = append(attrs, "output_bytes", he.size)
		if d.cfg.LogHarnessOutput {
			attrs = append(attrs, "output_tail", termsafe.Sanitize(he.tail))
		}
	}
	return attrs
}
