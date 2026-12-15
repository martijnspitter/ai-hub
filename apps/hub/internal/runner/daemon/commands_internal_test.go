package daemon

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// The hub refuses a run with no thread now (#769); one recorded before that still waits in the queue, and is refused here, with the way out.
func TestAnInvocationRecordedWithNoThreadIsRefusedWithTheWayOut(t *testing.T) {
	t.Parallel()
	_, err := (&Daemon{}).prepareCommand(context.Background(), client.CommandInvocation{Id: "cmi_1", ExtensionId: "acme-gate", CommandId: "gate"})
	var no *refusal
	if !errors.As(err, &no) || !strings.Contains(no.reason, "only in a thread") || !strings.Contains(no.reason, "hub command run --thread") {
		t.Fatalf("a run with no thread: %v", err)
	}
}
