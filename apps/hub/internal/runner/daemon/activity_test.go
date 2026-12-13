package daemon_test

import (
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/daemon"
)

func TestPausedReasonShowsOnlyWhatTheHubAlreadyShows(t *testing.T) {
	t.Parallel()
	for note, want := range map[string]string{
		"paused: usage limit until 14:30 (model=opus, resume_after=2026-12-12T13:30:00Z)": "usage limit until 14:30",
		"paused: usage limit on opus, waiting for the probe turn (model=opus)":            "usage limit",
		"paused: connection lost":                     "connection lost",
		"commands denied: curl https://example.com/x": "",
		"": "",
	} {
		if got := daemon.PausedReason(note); got != want {
			t.Errorf("PausedReason(%q) = %q, want %q", note, got, want)
		}
	}
}
