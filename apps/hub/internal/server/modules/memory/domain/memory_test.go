package domain

import (
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/platform/kernel"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/platform/kernel/kerneltest"
)

func applyEntry(e Entry, ev kernel.Event) Entry {
	switch ev := ev.(type) {
	case EntryAdded:
		e = Entry{Exists: true, ID: ev.EntryID, AgentID: ev.AgentID, Text: ev.Text, Version: 1}
	case EntryEdited:
		e.Text, e.Version = ev.Text, ev.Version
	case EntryDeleted:
		e = Entry{}
	}
	return e
}

var added = EntryAdded{EntryID: "mem_1", AgentID: "agt_anna", Text: "Anna prefers short answers"}

func add(text string, count int) func(Entry) ([]kernel.Event, error) {
	return func(Entry) ([]kernel.Event, error) { return Add("agt_anna", "mem_1", text, count) }
}

func TestAddChecksTheTextAndTheSize(t *testing.T) {
	kerneltest.Given(t, Entry{}, applyEntry).When(add("  Anna prefers short answers \n", 0)).Then(added)
	kerneltest.Given(t, Entry{}, applyEntry).When(add("line one\nline two", 99)).Then(
		EntryAdded{EntryID: "mem_1", AgentID: "agt_anna", Text: "line one\nline two"})
	kerneltest.Given(t, Entry{}, applyEntry).When(add("   ", 0)).ThenError("invalid_memory_text")
	kerneltest.Given(t, Entry{}, applyEntry).When(add("a\x1b[2J", 0)).ThenError("invalid_memory_text")
	kerneltest.Given(t, Entry{}, applyEntry).When(add(strings.Repeat("x", MaxEntryRunes+1), 0)).ThenError("invalid_memory_text")
	kerneltest.Given(t, Entry{}, applyEntry).When(add("one more", MaxEntries)).ThenError("memory_full")
}

func edit(text string, ifMatch int) func(Entry) ([]kernel.Event, error) {
	return func(e Entry) ([]kernel.Event, error) { return Edit(e, text, ifMatch) }
}

func TestEditNeedsTheCurrentVersion(t *testing.T) {
	kerneltest.Given(t, Entry{}, applyEntry, added).When(edit("Anna wants short answers", 1)).Then(
		EntryEdited{EntryID: "mem_1", AgentID: "agt_anna", Text: "Anna wants short answers", Version: 2})
	kerneltest.Given(t, Entry{}, applyEntry, added).When(edit("Anna wants short answers", 2)).ThenError("memory_version_mismatch")
	kerneltest.Given(t, Entry{}, applyEntry, added).When(edit(" Anna prefers short answers ", 1)).ThenNothing()
	kerneltest.Given(t, Entry{}, applyEntry, added).When(edit("", 1)).ThenError("invalid_memory_text")
	kerneltest.Given(t, Entry{}, applyEntry).When(edit("x", 1)).ThenError("memory_entry_not_found")
}

func TestDeleteRemovesAnEntry(t *testing.T) {
	remove := Delete
	kerneltest.Given(t, Entry{}, applyEntry, added).When(remove).Then(EntryDeleted{EntryID: "mem_1", AgentID: "agt_anna"})
	kerneltest.Given(t, Entry{}, applyEntry, added, EntryDeleted{EntryID: "mem_1", AgentID: "agt_anna"}).When(remove).ThenError("memory_entry_not_found")
}
