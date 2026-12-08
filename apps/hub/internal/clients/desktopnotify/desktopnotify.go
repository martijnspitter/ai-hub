// Package desktopnotify raises notifications on the person's desktop for
// `hub watch --notify` (#100). It is a notifier adapter (ADR-0009): it runs the platform's own tool
// (terminal-notifier or osascript on macOS, notify-send on Linux) with the text as arguments, never through a shell.
package desktopnotify

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"unicode"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/termsafe"
)

// Notification is what a desktop notification shows.
type Notification struct {
	Title string
	Body  string
}

// Notifier shows desktop notifications.
type Notifier interface {
	Notify(ctx context.Context, n Notification) error
}

// ErrUnavailable means this machine has no tool to show desktop notifications with.
var ErrUnavailable = errors.New("desktop notifications aren't available on this machine")

// Hint says how to make desktop notifications available.
const Hint = "on macOS they use osascript (or terminal-notifier if installed); on Linux install notify-send (libnotify)"

// Limits keep a notification readable; longer text is cut with an ellipsis.
const (
	maxTitle = 100
	maxBody  = 200
)

// New returns the notifier for this machine, or ErrUnavailable.
func New() (Notifier, error) {
	return detect(runtime.GOOS, exec.LookPath)
}

// tool runs a notification command; args builds its arguments from a cleaned notification.
type tool struct {
	name string
	args func(n Notification) []string
}

func detect(goos string, lookPath func(string) (string, error)) (Notifier, error) {
	has := func(name string) bool {
		_, err := lookPath(name)
		return err == nil
	}
	switch {
	case goos == "darwin" && has("terminal-notifier"):
		return tool{name: "terminal-notifier", args: func(n Notification) []string {
			return []string{"-group", "ai-hub", "-title", n.Title, "-message", n.Body}
		}}, nil
	case goos == "darwin" && has("osascript"):
		// The text arrives as script arguments (argv), so it is never parsed as AppleScript.
		return tool{name: "osascript", args: func(n Notification) []string {
			return []string{
				"-e", "on run argv",
				"-e", "display notification (item 2 of argv) with title (item 1 of argv)",
				"-e", "end run",
				n.Title, n.Body,
			}
		}}, nil
	case goos != "darwin" && goos != "windows" && has("notify-send"):
		return tool{name: "notify-send", args: func(n Notification) []string {
			return []string{"--app-name=" + messages.appName, "--", n.Title, n.Body}
		}}, nil
	}
	return nil, ErrUnavailable
}

// Notify implements Notifier.
func (t tool) Notify(ctx context.Context, n Notification) error {
	n = Notification{Title: clean(n.Title, maxTitle), Body: clean(n.Body, maxBody)}
	out, err := exec.CommandContext(ctx, t.name, t.args(n)...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s: %w: %s", t.name, err, strings.TrimSpace(string(out)))
	}
	return nil
}

// clean puts text from other people on one line without control characters or bidi controls (termsafe: no
// escape sequences reach the notification tool, no text displays differently from how it reads) and cuts it to
// at most limit characters.
func clean(s string, limit int) string {
	s = strings.Join(strings.FieldsFunc(s, func(r rune) bool { return unicode.IsSpace(r) || termsafe.Unsafe(r) }), " ")
	if r := []rune(s); len(r) > limit {
		return string(r[:limit-1]) + "…"
	}
	return s
}

// messages are every user-facing string this package shows, in one place. The CLI is English-only: its help, errors
// and output are plain strings (ADR-0019 covers the web app's UI), so a catalogue here alone would be the only one
// in the client. Keeping them together makes translating them one change, if the CLI is ever localised.
var messages = struct {
	appName, replied, mentioned, directMessage, asks, confused string
}{
	appName:       "AI Hub",
	replied:       "%s replied in your thread",
	mentioned:     "%s mentioned you",
	directMessage: "%s sent you a message",
	asks:          "%s asks you",
	confused:      "Someone is confused by your agent's message",
}

// ForInboxItem is the notification for a new inbox item: who and why, then the start of the message.
func ForInboxItem(it client.InboxItem) Notification {
	format := messages.replied
	switch it.Kind {
	case client.InboxItemKindMention:
		format = messages.mentioned
	case client.InboxItemKindDM:
		format = messages.directMessage
	case client.InboxItemKindAsk:
		format = messages.asks
	case client.InboxItemKindConfused:
		return Notification{Title: messages.confused, Body: it.Message.Body}
	}
	return Notification{Title: fmt.Sprintf(format, it.Message.Author.DisplayName), Body: it.Message.Body}
}
