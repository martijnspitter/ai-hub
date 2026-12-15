package domain

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/cards"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// A command's answer is one result card (ADR-0038 amendment 2, #752, glossary: Command result). The invocation's own agent posts
// it while the invocation runs; the hub checks it against the [commands.output] the invocation recorded, adds the frame from its
// own record and posts it as that agent's message in the invocation's thread (messaging places it). One result per invocation:
// the agent may replace it in place while the run lasts.

// TypeCommandResultPosted is the event type of CommandResultPosted.
const TypeCommandResultPosted = "command.result_posted"

// ReasonNoResult is why a run of a command that declares an output, ending done without a result, is recorded as failed.
const ReasonNoResult = "the agent posted no result"

// CommandResultPosted records that the invocation's agent posted its result, or replaced it (Replaced). The message is
// messaging's, posted or edited in the same command.
type CommandResultPosted struct {
	InvocationID string `json:"invocation_id"`
	AgentID      string `json:"agent_id"`
	ThreadID     string `json:"thread_id"`
	MessageID    string `json:"message_id"`
	Replaced     bool   `json:"replaced,omitempty"`
	Outcome      string `json:"outcome,omitempty"`
}

// EventType implements kernel.Event.
func (CommandResultPosted) EventType() string { return TypeCommandResultPosted }

// Errors of posting a result.
var (
	ErrResultNotRunning = kernel.Conflict("invocation_not_running", "this invocation isn't running: a result is posted while it runs",
		"It ended (or hasn't started): run the command again (hub command run) for a new invocation.")
	ErrInvocationHasNoThread = kernel.Conflict("invocation_has_no_thread", "this invocation runs in no thread, so its result has nowhere to go",
		"Answer where you were asked (hub reply), or run the command in a thread (hub command run … --thread msg_…).")
	ErrCommandHasNoOutput = kernel.Conflict("command_has_no_output", "this command declares no output ([commands.output]), so it answers with a message",
		"Reply in the invocation's thread instead (hub reply msg_… -).")
	ErrSessionOfAnotherThread = kernel.Forbidden("token_scope", "this session token belongs to another thread than the invocation's",
		"Post the result from the session that runs the invocation (its token is bound to the invocation's thread).")
)

// ResultPost is a request to post (or replace, Replace: an If-Match was sent) the result of an invocation.
type ResultPost struct {
	Answer  cards.CommandResultAnswer
	Frame   cards.CommandResultV1Frame // the hub's, from its record of the invocation; PostResult sets its state and layout
	Replace bool
	// MessageID is the new message's id for a first result; a replacement keeps the invocation's.
	MessageID string
}

// PostedResult is what PostResult decided: the card, the message it goes on (Replaced: the existing one, edited) and the event.
type PostedResult struct {
	Card      cards.Card
	MessageID string
	Replaced  bool
	Event     CommandResultPosted
}

// PostResult decides an invocation's result: only while it runs, in its thread, for a command that declares an output, once
// (a second post must replace, with If-Match). The answer must hold every required section, only elements its sections allow,
// and an outcome the command declares (one is required when it declares any). The card holds every declared section, in the
// declared order, with its title, and fits MaxCommandResultBytes.
func PostResult(inv Invocation, p ResultPost) (PostedResult, error) {
	switch {
	case inv.State != StateRunning:
		return PostedResult{}, ErrResultNotRunning
	case inv.ThreadID == "":
		return PostedResult{}, ErrInvocationHasNoThread
	case inv.Output == nil:
		return PostedResult{}, ErrCommandHasNoOutput
	case inv.ResultMessageID != "" && !p.Replace:
		return PostedResult{}, kernel.Conflict("command_result_exists", "this invocation has its result already ("+inv.ResultMessageID+")",
			"Replace it in place while it runs: hub command result "+inv.ID+" --from-file result.json --if-match <version> (the version is in hub read "+inv.ResultMessageID+" --json).")
	}
	sections, err := checkAgainstOutput(*inv.Output, p.Answer)
	if err != nil {
		return PostedResult{}, err
	}
	frame := p.Frame
	frame.State, frame.Reason, frame.Layout = StateRunning, "", inv.Output.Layout
	card, err := cards.CommandResultV1{Frame: frame, Headline: p.Answer.Headline, Outcome: p.Answer.Outcome, Sections: sections}.Card()
	if err != nil {
		return PostedResult{}, err
	}
	if n := len(card.Data); n > cards.MaxCommandResultBytes {
		return PostedResult{}, resultError(kernel.Invalid("command_result_too_large",
			fmt.Sprintf("the result takes %d bytes as a card, at most %d", n, cards.MaxCommandResultBytes),
			"Keep to what the answer is about: the hunks the findings need, not the whole diff; shorter code excerpts."), "/sections", "too_long",
			fmt.Sprintf("%d bytes as a card, at most %d", n, cards.MaxCommandResultBytes))
	}
	out := PostedResult{Card: card, MessageID: p.MessageID}
	if inv.ResultMessageID != "" {
		out.MessageID, out.Replaced = inv.ResultMessageID, true
	}
	out.Event = CommandResultPosted{
		InvocationID: inv.ID, AgentID: inv.AgentID, ThreadID: inv.ThreadID, MessageID: out.MessageID, Replaced: out.Replaced, Outcome: p.Answer.Outcome,
	}
	return out, nil
}

// checkAgainstOutput checks an answer against the declared output and returns the card's sections: every declared one, in order.
func checkAgainstOutput(out Output, a cards.CommandResultAnswer) ([]cards.CommandResultV1Section, error) {
	if err := checkOutcome(out, a.Outcome); err != nil {
		return nil, err
	}
	given := map[string]cards.CommandResultAnswerSection{}
	for i, s := range a.Sections {
		at := "/sections/" + strconv.Itoa(i)
		decl := out.Section(s.ID)
		switch {
		case decl == nil:
			return nil, resultError(kernel.Invalid("command_result_section_unknown", "the command declares no section "+strconv.Quote(s.ID),
				"Use the sections it declares: "+sectionIDs(out)+" (hub command show <command> lists them)."), at+"/id", "unknown_section", "not a section of this command")
		case given[s.ID].ID != "":
			return nil, resultError(kernel.Invalid("command_result_section_unknown", "the section "+s.ID+" is given twice",
				"Put all of a section's elements in one entry."), at+"/id", "duplicate_section", "given twice")
		}
		for j, kind := range s.Kinds {
			if !slices.Contains(decl.Elements, kind) {
				return nil, resultError(kernel.Invalid("command_result_element_not_allowed", "the section "+s.ID+" doesn't allow "+kind+" elements",
					"It allows: "+strings.Join(decl.Elements, ", ")+". Move the element to a section that allows it, or use one of those."),
					at+"/elements/"+strconv.Itoa(j)+"/kind", "element_not_allowed", "allowed here: "+strings.Join(decl.Elements, ", "))
			}
		}
		given[s.ID] = s
	}
	sections := make([]cards.CommandResultV1Section, len(out.Sections))
	for i, decl := range out.Sections {
		s := given[decl.ID]
		if decl.Required && len(s.Elements) == 0 {
			return nil, resultError(kernel.Invalid("command_result_section_missing", "the section "+decl.ID+" ("+decl.Title+") is required and has no element",
				"Add it to sections with at least one element ("+strings.Join(decl.Elements, ", ")+") and post the result again."),
				"/sections", "section_missing", "required: "+decl.ID)
		}
		elements := s.Elements
		if elements == nil {
			elements = []json.RawMessage{}
		}
		sections[i] = cards.CommandResultV1Section{ID: decl.ID, Title: decl.Title, Elements: elements}
	}
	return sections, nil
}

func checkOutcome(out Output, outcome string) error {
	switch {
	case len(out.Outcomes) == 0 && outcome != "":
		return resultError(kernel.Invalid("command_result_outcome_unknown", "this command declares no outcomes",
			"Leave outcome out."), "/outcome", "unknown_outcome", "the command declares none")
	case len(out.Outcomes) > 0 && outcome == "":
		return resultError(kernel.Invalid("command_result_outcome_missing", "this command's result needs an outcome",
			"Set outcome to one of: "+quoted(out.Outcomes)+"."), "/outcome", "required", "one of: "+quoted(out.Outcomes))
	case len(out.Outcomes) > 0 && !slices.Contains(out.Outcomes, outcome):
		return resultError(kernel.Invalid("command_result_outcome_unknown", "the command declares no outcome "+strconv.Quote(outcome),
			"Use one of: "+quoted(out.Outcomes)+", exactly as written."), "/outcome", "unknown_outcome", "one of: "+quoted(out.Outcomes))
	}
	return nil
}

// resultError names the field an error is about, with a code and a short detail.
func resultError(e *kernel.Error, field, code, detail string) *kernel.Error {
	e.Fields = []kernel.FieldError{{Field: field, Code: code, Detail: detail}}
	return e
}

func sectionIDs(out Output) string {
	ids := make([]string, len(out.Sections))
	for i, s := range out.Sections {
		ids[i] = s.ID
	}
	return strings.Join(ids, ", ")
}

func quoted(ss []string) string {
	out := make([]string, len(ss))
	for i, s := range ss {
		out[i] = strconv.Quote(s)
	}
	return strings.Join(out, ", ")
}

// FinishedCard is the result card once its invocation ended: the frame's state (and the reason of a failed one). ok is false
// when the card isn't a command result or didn't change.
func FinishedCard(c cards.Card, state, reason string) (cards.Card, bool, error) {
	if c.Key() != "command_result@1" {
		return cards.Card{}, false, nil
	}
	var r cards.CommandResultV1
	if err := json.Unmarshal(c.Data, &r); err != nil {
		return cards.Card{}, false, err
	}
	if state != StateFailed {
		reason = ""
	}
	if r.Frame.State == state && r.Frame.Reason == reason {
		return cards.Card{}, false, nil
	}
	r.Frame.State, r.Frame.Reason = state, reason
	out, err := r.Card()
	return out, err == nil, err
}
