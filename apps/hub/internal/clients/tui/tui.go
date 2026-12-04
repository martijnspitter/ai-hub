// Package tui is `hub tui`: a keyboard-first terminal chat with people and agents: direct conversations,
// channels and your inbox.
// It talks to the hub only through the generated client (internal/shared/client).
package tui

import (
	"context"

	tea "charm.land/bubbletea/v2"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/clients/desktopnotify"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// Options configure one TUI session.
type Options struct {
	API    client.ClientWithResponsesInterface
	Server string    // shown in the header
	Me     client.Me // who the caller acts as
	// Updates tells the TUI when to refetch what is on screen. Nil means no live updates.
	Updates Updates
	// Notifier raises a desktop notification for each new inbox item (opt-in: `hub tui --notify`). Nil means none.
	Notifier desktopnotify.Notifier
}

// Run shows the TUI until the user quits or ctx is done.
func Run(ctx context.Context, opts Options) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	m := New(ctx, opts.API, opts.Server, opts.Me)
	m.notifier = opts.Notifier
	p := tea.NewProgram(m, tea.WithContext(ctx))
	if opts.Updates != nil {
		go func() {
			_ = opts.Updates.Run(ctx, func(c Change) { p.Send(changeMsg(c)) })
		}()
	}
	_, err := p.Run()
	return err
}
