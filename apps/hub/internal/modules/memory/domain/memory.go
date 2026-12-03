// Package domain holds the agent memory rules (#84, glossary: Agent memory): short entries an agent carries across
// threads, written by its owner and by the agent itself, read by their unit. Pure: no IO.
package domain

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/platform/kernel"
)

// Event types.
const (
	TypeEntryAdded   = "memory.entry_added"
	TypeEntryEdited  = "memory.entry_edited"
	TypeEntryDeleted = "memory.entry_deleted"
)

// Limits.
const (
	MaxEntries    = 100
	MaxEntryRunes = 1000
)

// EntryAdded records a new memory entry of an agent.
type EntryAdded struct {
	EntryID string `json:"entry_id"`
	AgentID string `json:"agent_id"`
	Text    string `json:"text"`
}

// EventType implements kernel.Event.
func (EntryAdded) EventType() string { return TypeEntryAdded }

// EntryEdited records the new text of an entry and its new version.
type EntryEdited struct {
	EntryID string `json:"entry_id"`
	AgentID string `json:"agent_id"`
	Text    string `json:"text"`
	Version int    `json:"version"`
}

// EventType implements kernel.Event.
func (EntryEdited) EventType() string { return TypeEntryEdited }

// EntryDeleted records that an entry was removed (the event's actor is who removed it). It never holds the text.
type EntryDeleted struct {
	EntryID string `json:"entry_id"`
	AgentID string `json:"agent_id"`
}

// EventType implements kernel.Event.
func (EntryDeleted) EventType() string { return TypeEntryDeleted }

// ContentFields are, per event type, the payload keys that hold what an entry said. Removing an entry blanks them
// in every such event about it (eventstore.Redaction), as deleting a message does (messaging/domain.ContentFields).
// Every event type or key that carries an entry's text must be listed here.
var ContentFields = map[string][]string{
	TypeEntryAdded:  {"text"},
	TypeEntryEdited: {"text"},
}

// Entry is what deciding about an entry needs to know; Exists is false for unknown entries and entries of other agents.
type Entry struct {
	Exists  bool
	ID      string
	AgentID string
	Text    string
	Version int
}

// Errors.
var (
	ErrInvalidText = kernel.Invalid("invalid_memory_text", "an entry needs plain text of 1 to 1000 characters",
		"Write one short note, without control characters; newlines are fine.")
	ErrMemoryFull = kernel.Conflict("memory_full", "the memory holds 100 entries already",
		"Correct or remove entries you don't need (hub memory rm <id>) before adding more.")
	ErrEntryNotFound = kernel.NotFound("memory_entry_not_found", "no such entry in your agent's memory",
		"List the entries with hub memory (GET /v1/me/agent/memory).")
	ErrVersionMismatch = kernel.PreconditionFailed("memory_version_mismatch", "the entry changed since you read it",
		"Read the memory again and retry with the entry's current version.")
)

// CleanText trims an entry's text and checks it.
func CleanText(text string) (string, error) {
	text = strings.TrimSpace(text)
	n := utf8.RuneCountInString(text)
	if n == 0 || n > MaxEntryRunes {
		return "", ErrInvalidText
	}
	for _, r := range text {
		if r != '\n' && unicode.IsControl(r) {
			return "", ErrInvalidText
		}
	}
	return text, nil
}

// Add adds an entry to an agent's memory that holds count entries.
func Add(agentID, entryID, text string, count int) ([]kernel.Event, error) {
	text, err := CleanText(text)
	if err != nil {
		return nil, err
	}
	if count >= MaxEntries {
		return nil, ErrMemoryFull
	}
	return []kernel.Event{EntryAdded{EntryID: entryID, AgentID: agentID, Text: text}}, nil
}

// Edit changes an entry's text; ifMatch must be the entry's current version. The same text records nothing.
func Edit(e Entry, text string, ifMatch int) ([]kernel.Event, error) {
	if !e.Exists {
		return nil, ErrEntryNotFound
	}
	text, err := CleanText(text)
	if err != nil {
		return nil, err
	}
	if ifMatch != e.Version {
		return nil, ErrVersionMismatch
	}
	if text == e.Text {
		return nil, nil
	}
	return []kernel.Event{EntryEdited{EntryID: e.ID, AgentID: e.AgentID, Text: text, Version: e.Version + 1}}, nil
}

// Delete removes an entry.
func Delete(e Entry) ([]kernel.Event, error) {
	if !e.Exists {
		return nil, ErrEntryNotFound
	}
	return []kernel.Event{EntryDeleted{EntryID: e.ID, AgentID: e.AgentID}}, nil
}
