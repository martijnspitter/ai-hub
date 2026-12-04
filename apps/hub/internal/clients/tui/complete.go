package tui

import (
	"strings"

	"charm.land/bubbles/v2/textarea"
	tea "charm.land/bubbletea/v2"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// @ autocomplete: while the word before the cursor starts with @, the composer suggests people and their
// agents (from list_users) whose handle or name starts with what was typed.

const maxSuggestions = 8

// suggestion is a handle to complete to, and who it is.
type suggestion struct {
	handle string // anna or anna/agent
	who    string
}

// wordBeforeCursor is the word the cursor is at the end of.
func wordBeforeCursor(input textarea.Model) string {
	lines := strings.Split(input.Value(), "\n")
	if input.Line() >= len(lines) {
		return ""
	}
	line := []rune(lines[input.Line()])
	col := min(input.Column(), len(line))
	start := col
	for start > 0 && !strings.ContainsRune(" \t,;:()", line[start-1]) {
		start--
	}
	return string(line[start:col])
}

// suggest lists the people and agents matching prefix: handles first, then names.
func suggest(users []client.User, prefix string) []suggestion {
	prefix = strings.ToLower(prefix)
	var byHandle, byName []suggestion
	for _, u := range users {
		for _, s := range []suggestion{
			{handle: u.Handle, who: u.DisplayName},
			{handle: u.Handle + "/agent", who: textAgentOf + u.DisplayName},
		} {
			switch {
			case strings.HasPrefix(s.handle, prefix):
				byHandle = append(byHandle, s)
			case prefix != "" && strings.Contains(strings.ToLower(u.DisplayName), prefix):
				byName = append(byName, s)
			}
		}
	}
	byHandle = append(byHandle, byName...)
	return byHandle[:min(len(byHandle), maxSuggestions)]
}

// completeMention replaces prefix, the handle being typed, with handle and a space.
func completeMention(input *textarea.Model, prefix, handle string) {
	for range []rune(prefix) {
		*input, _ = input.Update(tea.KeyPressMsg{Code: tea.KeyBackspace})
	}
	input.InsertString(handle + " ")
}
