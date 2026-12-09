// Package domain holds the rules of asks (questions that wait for a person's answer) and of the wake policy that
// decides whether an agent may start working on its owner's machine (ADR-0008). Pure: no IO.
package domain

import (
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/cards"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Event types.
const (
	TypeAskCreated  = "ask.created"
	TypeAskAnswered = "ask.answered"
	TypeAskExpired  = "ask.expired"
	// TypeAskCancelled: the ask's question was deleted (#117).
	TypeAskCancelled = "ask.cancelled"
)

// Kinds of ask.
const (
	KindText    = "text"    // answered with free text
	KindChoice  = "choice"  // answered with one of its options
	KindApprove = "approve" // approve or deny
	KindWake    = "wake"    // may an agent wake up? Only the hub creates these (RequestWake)
)

// States of an ask. answered, expired and cancelled are final.
const (
	StateOpen      = "open"
	StateAnswered  = "answered"
	StateExpired   = "expired"
	StateCancelled = "cancelled" // its question was deleted
)

// AllStates are all states.
var AllStates = []string{StateOpen, StateAnswered, StateExpired, StateCancelled}

// Answers of approve and wake asks.
const (
	AnswerApprove     = "approve"
	AnswerApproveTalk = "approve_talk" // wake asks for work only: wake up, but read-only
	// AnswerApproveThread (talk wake asks only) wakes the agent and grants the sender follow-ups in the thread (#156).
	AnswerApproveThread = "approve_thread"
	AnswerDeny          = "deny"
)

// Limits.
const (
	MaxQuestion  = 4000
	MaxAnswer    = 4000
	MaxNote      = 4000 // the note of a choice or approve answer (#406)
	MaxAskedFor  = 10
	MaxOptions   = 8
	MaxOptionLen = 100
)

// WakeContext is what a wake ask is about: an agent that would wake up for an item in its inbox.
type WakeContext struct {
	AgentID         string `json:"agent_id"`
	Mode            string `json:"mode"`
	ItemID          string `json:"item_id"`
	ThreadID        string `json:"thread_id"`
	TriggerAuthorID string `json:"trigger_author_id"`
}

// AskCreated records a new ask. Its question is the message MessageID, posted in the same command.
type AskCreated struct {
	AskID     string       `json:"ask_id"`
	Kind      string       `json:"kind"`
	Question  string       `json:"question"`
	Options   []string     `json:"options,omitempty"`
	AskedBy   string       `json:"asked_by"`
	AskedFor  []string     `json:"asked_for"`
	MessageID string       `json:"message_id"`
	ThreadID  string       `json:"thread_id"`
	SpaceID   string       `json:"space_id"`
	ExpiresAt *time.Time   `json:"expires_at,omitempty"`
	Wake      *WakeContext `json:"wake,omitempty"`
	// Consequence is what happens when it is approved or chosen (#90): the asker's words, or the hub's for a wake
	// ask. It is part of what the question says, so deleting the question redacts it (QuestionFields).
	Consequence string `json:"consequence,omitempty"`
	// Irreversible: answering it (other than deny) can't be undone, so its approval card asks to confirm.
	Irreversible bool `json:"irreversible,omitempty"`
	// Context, Analyses, Recommendation and NoCodeReason (#609) are what the asker hands over so the person can decide
	// without a follow-up: Markdown. They are part of what the question says, so deleting the question redacts them
	// (ContextFields).
	Context        string           `json:"context,omitempty"`
	Analyses       []OptionAnalysis `json:"analyses,omitempty"`
	Recommendation string           `json:"recommendation,omitempty"`
	NoCodeReason   string           `json:"no_code_reason,omitempty"`
}

// EventType implements kernel.Event.
func (AskCreated) EventType() string { return TypeAskCreated }

// AskAnswered records the answer of one of the people asked.
type AskAnswered struct {
	AskID      string `json:"ask_id"`
	MessageID  string `json:"message_id"`
	Answer     string `json:"answer"`
	AnsweredBy string `json:"answered_by"`
	// Note (#406) is what a choice or approve answer came with: Markdown, up to MaxNote characters. It is also in the
	// answer message, so deleting that message redacts it (NoteFields).
	Note string `json:"note,omitempty"`
	// AnswerMessageID is the message the hub posted as the answer (text, choice and approve asks): it says which message's
	// deletion redacts the note.
	AnswerMessageID string `json:"answer_message_id,omitempty"`
}

// NoteFields are the ask.answered payload keys that hold what the answer's note said: deleting the answer message
// redacts them (#406), like the message's own content (messaging/domain.ContentFields).
var NoteFields = []string{"note"}

// EventType implements kernel.Event.
func (AskAnswered) EventType() string { return TypeAskAnswered }

// AskExpired records that an ask's deadline passed without an answer.
type AskExpired struct {
	AskID     string `json:"ask_id"`
	MessageID string `json:"message_id"`
}

// EventType implements kernel.Event.
func (AskExpired) EventType() string { return TypeAskExpired }

// AskCancelled records that an open ask was closed because its question (the message MessageID) was deleted, or its
// thread was closed anyway (#545).
// For a wake ask that means the agent stays asleep.
type AskCancelled struct {
	AskID     string `json:"ask_id"`
	MessageID string `json:"message_id"`
	// Reason is CancelThreadClosed when its thread was closed anyway (#545); empty means CancelQuestionDeleted.
	Reason string `json:"reason,omitempty"`
}

// EventType implements kernel.Event.
func (AskCancelled) EventType() string { return TypeAskCancelled }

// QuestionFields are the ask.created payload keys that hold what its question said: deleting the question message
// redacts them (#117), like the message's own content (messaging/domain.ContentFields).
var QuestionFields = append([]string{"question", "options", "consequence"}, ContextFields...)

// Ask is what decisions need to know about an ask.
type Ask struct {
	Exists    bool
	ID        string
	Kind      string
	State     string
	Options   []string
	AskedFor  []string
	MessageID string
	ThreadID  string // the thread it was asked in
	ExpiresAt *time.Time
}

// Errors.
var (
	// ErrAskNotFound is returned for unknown asks and for asks in threads the actor can't see.
	ErrAskNotFound = kernel.NotFound("ask_not_found", "no ask with this id",
		"List the asks for you with GET /v1/asks (hub asks).")
	// ErrNotAsked is returned when someone the ask isn't for tries to answer it.
	ErrNotAsked = kernel.Forbidden("not_asked", "only the people this ask is for can answer it",
		"Leave it to them; for a wake-up that is the agent's owner. Agents never answer asks (ADR-0027).")
	// ErrReplyCannotAnswer is returned when a reply names an ask that only an explicit answer can close (#271).
	ErrReplyCannotAnswer = kernel.Invalid("reply_cannot_answer", "only a text ask can be answered by replying in its thread",
		"Choose one of the ask's options (answer_ask, hub ask answer); a wake ask is only ever approved explicitly (ADR-0029).")
	// ErrAskNotInThread is returned when a reply names an ask that was asked in another thread (#271).
	ErrAskNotInThread = kernel.Invalid("ask_not_in_thread", "this ask was not asked in the thread you reply in",
		"Reply in the ask's own thread, or answer it with answer_ask (hub ask answer).")
	errAnswered = kernel.Conflict("ask_closed", "this ask was already answered",
		"Read the answer with GET /v1/asks/{ask_id} (hub ask show <id>).")
	errExpired = kernel.Conflict("ask_closed", "this ask expired before it was answered",
		"Ask again if it still matters (hub ask create).")
	errCancelled = kernel.Conflict("ask_closed", "this ask was cancelled: its question was deleted, or its thread was closed",
		"Nothing to answer; ask again if it still matters (hub ask create).")
)

// NewAsk is a question someone asks.
type NewAsk struct {
	ID        string
	Kind      string // KindText, KindChoice or KindApprove
	Question  string
	Options   []string // KindChoice only
	AskedBy   string
	AskedFor  []string // the people asked, resolved to ids
	ExpiresAt *time.Time
	// Consequence (approve and choice asks, and the hub's wake asks) is shown on the approval card (#90).
	Consequence  string
	Irreversible bool // approve and choice asks only
	// Context, Analyses, Recommendation and NoCodeReason (#609): required when an agent asks a person (requireContext),
	// optional from people.
	Context        string
	Analyses       []OptionAnalysis
	Recommendation string
	NoCodeReason   string
}

// Validate checks an ask someone creates and returns it normalized: trimmed question, approve's fixed options. It
// includes what an agent must hand over when it asks a person (RequireContext). Wake asks are the hub's
// (NewWakeAsk), never created directly.
func (n NewAsk) Validate(now time.Time) (NewAsk, error) {
	n, err := n.ValidateShape(now)
	if err != nil {
		return NewAsk{}, err
	}
	return n, n.RequireContext()
}

// ValidateShape is Validate without RequireContext: the ask is well-formed, its context within limits.
func (n NewAsk) ValidateShape(now time.Time) (NewAsk, error) {
	question, err := checkQuestion(n.Question)
	if err != nil {
		return NewAsk{}, err
	}
	n.Question = question
	switch n.Kind {
	case KindText:
		if len(n.Options) > 0 {
			return NewAsk{}, kernel.Invalid("options_not_allowed", "only choice asks have options",
				"Drop the options, or use kind choice.")
		}
	case KindApprove:
		if len(n.Options) > 0 {
			return NewAsk{}, kernel.Invalid("options_not_allowed", "approve asks are answered with approve or deny",
				"Drop the options, or use kind choice for named options.")
		}
		n.Options = []string{AnswerApprove, AnswerDeny}
	case KindChoice:
		if n.Options, err = checkOptions(n.Options); err != nil {
			return NewAsk{}, err
		}
	default:
		return NewAsk{}, kernel.Invalid("invalid_ask_kind", "unknown ask kind", "Use text, choice or approve.")
	}
	if err := checkAskedFor(n.AskedBy, n.AskedFor); err != nil {
		return NewAsk{}, err
	}
	if n.Consequence, err = checkConsequence(n.Kind, n.Consequence, n.Irreversible); err != nil {
		return NewAsk{}, err
	}
	if n.ExpiresAt != nil && !n.ExpiresAt.After(now) {
		return NewAsk{}, kernel.Invalid("invalid_expiry", "the ask would expire before it is asked",
			"Give it a deadline in the future, or none.")
	}
	return n.checkContext()
}

// Created is the event for a validated ask whose question was posted as messageID in threadID of spaceID.
func (n NewAsk) Created(messageID, threadID, spaceID string, wake *WakeContext) AskCreated {
	return AskCreated{
		AskID: n.ID, Kind: n.Kind, Question: n.Question, Options: n.Options, AskedBy: n.AskedBy, AskedFor: n.AskedFor,
		MessageID: messageID, ThreadID: threadID, SpaceID: spaceID, ExpiresAt: n.ExpiresAt, Wake: wake,
		Consequence: n.Consequence, Irreversible: n.Irreversible,
		Context: n.Context, Analyses: n.Analyses, Recommendation: n.Recommendation, NoCodeReason: n.NoCodeReason,
	}
}

func checkQuestion(q string) (string, error) {
	q = strings.TrimSpace(q)
	switch {
	case q == "":
		return "", kernel.Invalid("empty_question", "the question is empty", "Write the question you want answered.")
	case utf8.RuneCountInString(q) > MaxQuestion:
		return "", kernel.Invalid("question_too_long", "the question is longer than 4,000 characters",
			"Shorten it; put the details in the thread and ask about them.")
	}
	return q, nil
}

// checkConsequence checks what an approve or choice ask says happens when it is answered: one line of at most 300
// characters, without control or bidi control characters (it is shown on the approval card, in terminals too).
func checkConsequence(kind, consequence string, irreversible bool) (string, error) {
	consequence = strings.TrimSpace(consequence)
	if kind == KindText && (consequence != "" || irreversible) {
		return "", kernel.Invalid("consequence_not_allowed", "text asks have no approval card, so no consequence or irreversible",
			"Drop them, or use kind approve or choice.")
	}
	n := 0
	for _, r := range consequence {
		n++
		if r < 0x20 || r >= 0x7f && r <= 0x9f || unicode.Is(unicode.Bidi_Control, r) {
			return "", kernel.Invalid("invalid_consequence", "the consequence must be one line without control characters",
				"Say in one plain line what happens when it is approved.")
		}
	}
	if n > cards.ApprovalMaxConsequence {
		return "", kernel.Invalid("consequence_too_long", "the consequence is longer than 300 characters",
			"Say it in one short line; put the details in the question.")
	}
	return consequence, nil
}

func checkOptions(raw []string) ([]string, error) {
	var out []string
	for _, o := range raw {
		o = strings.TrimSpace(o)
		if o == "" || utf8.RuneCountInString(o) > MaxOptionLen {
			return nil, kernel.Invalid("invalid_option", "options need 1–100 characters", "Name each option briefly.")
		}
		if slices.ContainsFunc(out, func(x string) bool { return strings.EqualFold(x, o) }) {
			return nil, kernel.Invalid("duplicate_option", "two options are the same: "+o, "Give every option its own name.")
		}
		out = append(out, o)
	}
	if len(out) < 2 || len(out) > MaxOptions {
		return nil, kernel.Invalid("invalid_options", "a choice ask needs 2–8 options",
			"Pass the options to choose from, or use kind text for an open question.")
	}
	return out, nil
}

// checkAskedFor: asks are for people (only people answer them, ADR-0027), at least one, never the asker.
func checkAskedFor(askedBy string, askedFor []string) error {
	switch {
	case len(askedFor) == 0:
		return kernel.Invalid("nobody_asked", "name at least one person to ask", "Pass handles such as anna.")
	case len(askedFor) > MaxAskedFor:
		return kernel.Invalid("too_many_asked", "an ask can be for at most 10 people", "Ask the few who can decide.")
	}
	for _, id := range askedFor {
		if !strings.HasPrefix(id, "usr_") { // people; agents are agt_…
			return kernel.Invalid("ask_people_only", "asks are for people: agents can't answer them",
				"Ask the agent's owner (anna, not anna/agent), or mention the agent in a message.")
		}
		if id == askedBy {
			return kernel.Invalid("cannot_ask_yourself", "you can't ask yourself", "Ask someone else.")
		}
	}
	return nil
}

// Errors of an answer's note (#406).
var (
	// ErrNoteNotAllowed is returned for a note on an ask that takes none.
	ErrNoteNotAllowed = kernel.Invalid("note_not_allowed", "only a choice or approve ask takes a note with its answer",
		"A text ask's answer already is text; a wake ask is answered with an explicit yes or no, so reply in its thread instead.")
	errNoteTooLong = kernel.Invalid("note_too_long", "the note is longer than 4,000 characters",
		"Shorten it, and post the details in the thread.")
)

// Answer records answer, by answererID, to an open ask that is for them. For asks with options the answer must
// be one of them (approve-talk is read as approve_talk); free text is trimmed. A choice or approve ask also takes a
// note (#406), trimmed: blank means none; any other kind refuses one.
func Answer(a Ask, answererID, answer, note string, now time.Time) (AskAnswered, error) {
	if !a.Exists {
		return AskAnswered{}, ErrAskNotFound
	}
	if !slices.Contains(a.AskedFor, answererID) {
		return AskAnswered{}, ErrNotAsked
	}
	if err := a.stillOpen(now); err != nil {
		return AskAnswered{}, err
	}
	answer, note = strings.TrimSpace(answer), strings.TrimSpace(note)
	if note != "" {
		if a.Kind != KindChoice && a.Kind != KindApprove {
			return AskAnswered{}, ErrNoteNotAllowed
		}
		if utf8.RuneCountInString(note) > MaxNote {
			return AskAnswered{}, errNoteTooLong
		}
	}
	if a.Kind == KindText {
		switch {
		case answer == "":
			return AskAnswered{}, kernel.Invalid("empty_answer", "the answer is empty", "Write your answer.")
		case utf8.RuneCountInString(answer) > MaxAnswer:
			return AskAnswered{}, kernel.Invalid("answer_too_long", "the answer is longer than 4,000 characters",
				"Shorten it, and post the details in the thread.")
		}
		return AskAnswered{AskID: a.ID, MessageID: a.MessageID, Answer: answer, AnsweredBy: answererID}, nil
	}
	normalized := answer
	if a.Kind != KindChoice {
		normalized = strings.ReplaceAll(strings.ToLower(answer), "-", "_")
	}
	i := slices.IndexFunc(a.Options, func(o string) bool { return strings.EqualFold(o, normalized) })
	if i < 0 {
		return AskAnswered{}, kernel.Invalid("invalid_answer", "answer with one of: "+strings.Join(a.Options, ", "),
			"Pick one of the ask's options.")
	}
	return AskAnswered{AskID: a.ID, MessageID: a.MessageID, Answer: a.Options[i], AnsweredBy: answererID, Note: note}, nil
}

// AnswerByReply records body, the reply answererID posts in threadID, as the answer to an open text ask that is for
// them and was asked in that thread (#271). The reply is posted after the ask, because the ask is open: it was
// created before. Choice, approve and wake asks are never answered by a reply (the person chooses an option; a wake
// ask is a security decision, ADR-0029).
func AnswerByReply(a Ask, answererID, threadID, body string, now time.Time) (AskAnswered, error) {
	if !a.Exists {
		return AskAnswered{}, ErrAskNotFound
	}
	if !slices.Contains(a.AskedFor, answererID) {
		return AskAnswered{}, ErrNotAsked
	}
	if a.Kind != KindText {
		return AskAnswered{}, ErrReplyCannotAnswer
	}
	if a.ThreadID != threadID {
		return AskAnswered{}, ErrAskNotInThread
	}
	return Answer(a, answererID, body, "", now)
}

func (a Ask) stillOpen(now time.Time) error {
	switch {
	case a.State == StateAnswered:
		return errAnswered
	case a.State == StateCancelled:
		return errCancelled
	case a.State == StateExpired || a.due(now):
		return errExpired
	}
	return nil
}

func (a Ask) due(now time.Time) bool { return a.ExpiresAt != nil && !now.Before(*a.ExpiresAt) }

// Expire closes an open ask whose deadline has passed; other asks are left as they are.
func Expire(a Ask, now time.Time) []kernel.Event {
	if !a.Exists || a.State != StateOpen || !a.due(now) {
		return nil
	}
	return []kernel.Event{AskExpired{AskID: a.ID, MessageID: a.MessageID}}
}

// ErrQuestionLocked is returned when someone edits the question of an open ask (#128).
var ErrQuestionLocked = kernel.Conflict("ask_question_locked",
	"this message is the question of an open ask: editing it would change what people are answering",
	"Wait until the ask is answered or expires, or delete the message (that cancels the ask) and ask again (hub ask create).")

// CheckQuestionEdit says whether the question of a can be edited: not while the ask is open, so everyone answers
// what it recorded (ask.created). A closed ask keeps its record of what was asked.
func CheckQuestionEdit(a Ask) error {
	if a.Exists && a.State == StateOpen {
		return ErrQuestionLocked
	}
	return nil
}

// Cancel closes an open ask whose question was deleted; answered and expired asks stay as they are.
func Cancel(a Ask) []kernel.Event {
	if !a.Exists || a.State != StateOpen {
		return nil
	}
	return []kernel.Event{AskCancelled{AskID: a.ID, MessageID: a.MessageID}}
}

// Why an ask was cancelled (ask.cancelled's reason, the API's cancel_reason).
const (
	CancelQuestionDeleted = "question_deleted"
	CancelThreadClosed    = "thread_closed"
)

// ForOthersToo reports whether the ask is also for someone outside closer (the closer's unit: the person and their
// personal agent, or an agent alone).
func ForOthersToo(a Ask, closer []string) bool {
	return slices.ContainsFunc(a.AskedFor, func(id string) bool { return !slices.Contains(closer, id) })
}

// CancelForClosedThread cancels an open ask because the person it is for closed its thread anyway (#545): the asker
// sees it closed without an answer. It only does so for an ask that is for the closer alone (closer is their unit):
// an ask that is also for someone else stays open for them. Answered, expired and cancelled asks stay as they are.
func CancelForClosedThread(a Ask, closer []string) []kernel.Event {
	if !a.Exists || a.State != StateOpen || ForOthersToo(a, closer) {
		return nil
	}
	return []kernel.Event{AskCancelled{AskID: a.ID, MessageID: a.MessageID, Reason: CancelThreadClosed}}
}

// Answer labels of an approve ask, as a reader sees them.
const (
	LabelApproved = "Approved"
	LabelDenied   = "Denied"
)

// AnswerLabel is what an answer is called to a reader (#341): "Approved" or "Denied" for an approve ask, otherwise
// the answer itself (a choice ask's option, a text ask's text).
func AnswerLabel(kind, answer string) string {
	if kind == KindApprove {
		if answer == AnswerApprove {
			return LabelApproved
		}
		return LabelDenied
	}
	return answer
}

// AnswerBody is the message that carries an answer (#341), for readers that only see text: the answer's label in
// bold and the ask it answers, and under it the note the answer came with (#406). It never copies the question: that
// would put someone else's text in the answer's message (the question's author may delete it). The question is in the
// message's answers field.
func AnswerBody(askID, kind, answer, note string) string {
	body := "**" + AnswerLabel(kind, answer) + "** (answer to " + askID + ")"
	if note != "" {
		body += "\n\n" + note
	}
	return body
}
