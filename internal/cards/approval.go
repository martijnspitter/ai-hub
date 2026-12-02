package cards

import (
	"encoding/json"
	"strconv"
	"strings"
	"time"
)

// ApprovalV1 is the data of an approval@1 card (schema ApprovalCardV1): an ask (#12) with buttons, on the message
// that asks its question (#90). Only the hub attaches and updates it (HubOnly): when the ask is answered or expires,
// the hub updates the card in place. Its buttons answer the ask through answer_ask; the hub decides who may.
type ApprovalV1 struct {
	AskID string `json:"ask_id"`
	Kind  string `json:"kind"`
	State string `json:"state"`
	// Consequence is what happens when it is approved or chosen: the asker's words, or for a wake ask the hub's.
	Consequence string             `json:"consequence,omitempty"`
	AskedBy     ApprovalV1Actor    `json:"asked_by"`
	AskedFor    []ApprovalV1Actor  `json:"asked_for"`
	Options     []ApprovalV1Option `json:"options"`
	ExpiresAt   *time.Time         `json:"expires_at,omitempty"`
	Answer      string             `json:"answer,omitempty"`
	AnsweredBy  *ApprovalV1Actor   `json:"answered_by,omitempty"`
	AnsweredAt  *time.Time         `json:"answered_at,omitempty"`
}

// ApprovalV1Actor is who asked, who may answer, or who answered.
type ApprovalV1Actor struct {
	ID          string `json:"id"`
	Handle      string `json:"handle"`
	DisplayName string `json:"display_name"`
}

// ApprovalV1Option is an answer a button sends; Confirm: it can't be undone, so the card asks to confirm it first.
type ApprovalV1Option struct {
	Answer  string `json:"answer"`
	Confirm bool   `json:"confirm,omitempty"`
}

// Kinds and states of approval@1, as in the schema.
var (
	approvalKinds  = []string{"approve", "choice", "wake"}
	approvalStates = []string{"open", "answered", "expired"}
)

// Limits of approval@1, as in the schema.
const (
	approvalMaxAskID       = 100
	ApprovalMaxConsequence = 300 // an ask's consequence (#90)
	approvalMaxAskedFor    = 10
	approvalMinOptions     = 2
	ApprovalMaxOptions     = 4 // choice asks with more options get no card
	approvalMaxAnswer      = 100
	approvalMaxHandle      = 100
	approvalMaxName        = 200
)

// Card is the approval card as a card to attach.
func (a ApprovalV1) Card() (Card, error) {
	data, err := json.Marshal(a)
	if err != nil {
		return Card{}, err
	}
	return Card{Type: "approval", Version: 1, Data: data}, nil
}

func checkApprovalV1(c *checker, data any) {
	obj, ok := c.object(data, []string{"ask_id", "kind", "state", "asked_by", "asked_for", "options"},
		"consequence", "expires_at", "answer", "answered_by", "answered_at")
	if !ok {
		return
	}
	if id, ok := obj["ask_id"]; ok {
		c.at("ask_id", func(c *checker) {
			if s, ok := c.text(id, 1, approvalMaxAskID); ok && !strings.HasPrefix(s, "ask_") {
				c.fail("invalid_value", "must be an ask id (ask_…)")
			}
		})
	}
	if kind, ok := obj["kind"]; ok {
		c.at("kind", func(c *checker) { c.oneOf(kind, approvalKinds) })
	}
	if state, ok := obj["state"]; ok {
		c.at("state", func(c *checker) { c.oneOf(state, approvalStates) })
	}
	if consequence, ok := obj["consequence"]; ok {
		c.at("consequence", func(c *checker) { c.text(consequence, 1, ApprovalMaxConsequence) })
	}
	if by, ok := obj["asked_by"]; ok {
		c.at("asked_by", func(c *checker) { checkApprovalV1Actor(c, by) })
	}
	if askedFor, ok := obj["asked_for"]; ok {
		c.at("asked_for", func(c *checker) {
			actors, _ := c.array(askedFor, 1, approvalMaxAskedFor)
			for i, a := range actors {
				c.at(strconv.Itoa(i), func(c *checker) { checkApprovalV1Actor(c, a) })
			}
		})
	}
	if options, ok := obj["options"]; ok {
		c.at("options", func(c *checker) {
			opts, _ := c.array(options, approvalMinOptions, ApprovalMaxOptions)
			for i, o := range opts {
				c.at(strconv.Itoa(i), func(c *checker) { checkApprovalV1Option(c, o) })
			}
		})
	}
	for _, key := range []string{"expires_at", "answered_at"} {
		if t, ok := obj[key]; ok {
			c.at(key, func(c *checker) { c.dateTime(t) })
		}
	}
	if answer, ok := obj["answer"]; ok {
		c.at("answer", func(c *checker) { c.text(answer, 1, approvalMaxAnswer) })
	}
	if by, ok := obj["answered_by"]; ok {
		c.at("answered_by", func(c *checker) { checkApprovalV1Actor(c, by) })
	}
}

func checkApprovalV1Actor(c *checker, v any) {
	actor, ok := c.object(v, []string{"id", "handle", "display_name"})
	if !ok {
		return
	}
	if id, ok := actor["id"]; ok {
		c.at("id", func(c *checker) { c.text(id, 1, approvalMaxAskID) })
	}
	if handle, ok := actor["handle"]; ok {
		c.at("handle", func(c *checker) { c.text(handle, 1, approvalMaxHandle) })
	}
	if name, ok := actor["display_name"]; ok {
		c.at("display_name", func(c *checker) { c.text(name, 1, approvalMaxName) })
	}
}

func checkApprovalV1Option(c *checker, v any) {
	option, ok := c.object(v, []string{"answer"}, "confirm")
	if !ok {
		return
	}
	if answer, ok := option["answer"]; ok {
		c.at("answer", func(c *checker) { c.text(answer, 1, approvalMaxAnswer) })
	}
	if confirm, ok := option["confirm"]; ok {
		c.at("confirm", func(c *checker) {
			if _, ok := confirm.(bool); !ok {
				c.fail("wrong_type", "must be true or false")
			}
		})
	}
}

// How the text version names the fixed answers of approve and wake asks, as options and once given.
var (
	approvalAnswerNames = map[string]string{"approve": "Approve", "approve_talk": "Approve talk only", "deny": "Deny"}
	approvalAnswered    = map[string]string{"approve": "Approved", "approve_talk": "Approved for talk only", "deny": "Denied"}
)

// approvalV1Text renders who asked whom, what happens, and then how it stands: the options and the command that
// answers it while it is open, or the answer once answered.
//
//	Approval · open · Anna's agent (@anna/agent) asks Anna (@anna)
//	  Anna's agent says: merges #42 into main and deploys it.
//	  Options: Approve (can't be undone, confirm it) · Deny
//	  Expires 2026-12-02T10:00:00Z
//	  Answer with: hub ask answer ask_… approve|deny
func approvalV1Text(data []byte) (string, error) {
	var a ApprovalV1
	if err := json.Unmarshal(data, &a); err != nil {
		return "", err
	}
	asked := make([]string, len(a.AskedFor))
	for i, p := range a.AskedFor {
		asked[i] = p.name()
	}
	lines := []string{"Approval · " + a.State + " · " + a.AskedBy.name() + " asks " + strings.Join(asked, ", ")}
	if a.Consequence != "" {
		if a.Kind == "wake" {
			lines = append(lines, "  What happens: "+a.Consequence)
		} else {
			lines = append(lines, "  "+a.AskedBy.DisplayName+" says: "+a.Consequence)
		}
	}
	switch a.State {
	case "answered":
		by := ""
		if a.AnsweredBy != nil {
			by = " by " + a.AnsweredBy.name()
		}
		at := ""
		if a.AnsweredAt != nil {
			at = " at " + a.AnsweredAt.UTC().Format(time.RFC3339)
		}
		lines = append(lines, "  "+a.answered()+by+at)
	case "expired":
		lines = append(lines, "  Expired without an answer")
	default:
		names := make([]string, len(a.Options))
		answers := make([]string, len(a.Options))
		for i, o := range a.Options {
			names[i] = a.optionName(o.Answer)
			if o.Confirm {
				names[i] += " (can't be undone)"
			}
			answers[i] = o.Answer
			if strings.ContainsAny(o.Answer, " |\"'") {
				answers[i] = strconv.Quote(o.Answer)
			}
		}
		lines = append(lines, "  Options: "+strings.Join(names, " · "))
		if a.ExpiresAt != nil {
			lines = append(lines, "  Expires "+a.ExpiresAt.UTC().Format(time.RFC3339))
		}
		lines = append(lines, "  Answer with: hub ask answer "+a.AskID+" "+strings.Join(answers, "|"))
	}
	return strings.Join(lines, "\n"), nil
}

// optionName is an answer as the text version names it: approve and wake answers by name, choices as they are.
func (a ApprovalV1) optionName(answer string) string {
	if name, ok := approvalAnswerNames[answer]; ok && a.Kind != "choice" {
		return name
	}
	return "“" + answer + "”"
}

// answered is the given answer in words: "Approved", or for a choice "Answered “Postgres”".
func (a ApprovalV1) answered() string {
	if words, ok := approvalAnswered[a.Answer]; ok && a.Kind != "choice" {
		return words
	}
	return "Answered “" + a.Answer + "”"
}

func (p ApprovalV1Actor) name() string { return p.DisplayName + " (@" + p.Handle + ")" }
