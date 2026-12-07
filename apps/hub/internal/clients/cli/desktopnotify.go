package cli

import "github.com/martijnspitter/ai-hub/apps/hub/internal/clients/desktopnotify"

const notifyFlagUsage = "raise a desktop notification for each new inbox item (mentions, direct messages, replies)"

// desktopNotifier returns this machine's notifier when asked for (--notify), nil otherwise.
func desktopNotifier(enabled bool) (desktopnotify.Notifier, error) {
	if !enabled {
		return nil, nil
	}
	n, err := desktopnotify.New()
	if err != nil {
		return nil, &exitError{code: ExitUsage, msg: err.Error(), hint: desktopnotify.Hint}
	}
	return n, nil
}
