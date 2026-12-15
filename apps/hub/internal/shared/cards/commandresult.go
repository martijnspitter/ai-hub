package cards

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// CommandResultV1 is the data of a command_result@1 card (schema CommandResultCardV1, ADR-0038 amendment 2): a command's answer,
// tied to its invocation. The frame is the hub's (which command ran, for whom, by which agent, about what, where it stands);
// the headline, the outcome and the sections are what the agent posted (post_command_result), checked against the command's
// [commands.output]. Only the hub attaches it (HubOnly), as the invocation's agent's message in its thread.
type CommandResultV1 struct {
	Frame    CommandResultV1Frame     `json:"frame"`
	Headline string                   `json:"headline"`
	Outcome  string                   `json:"outcome,omitempty"`
	Sections []CommandResultV1Section `json:"sections"`
}

// CommandResultV1Frame is what the hub fills in: the agent can't set or fake it.
type CommandResultV1Frame struct {
	InvocationID     string                     `json:"invocation_id"`
	ExtensionID      string                     `json:"extension_id"`
	ExtensionVersion string                     `json:"extension_version,omitempty"`
	CommandID        string                     `json:"command_id"`
	CommandTitle     string                     `json:"command_title"`
	Invoker          ApprovalV1Actor            `json:"invoker"`
	Agent            ApprovalV1Actor            `json:"agent"`
	Args             map[string]string          `json:"args,omitempty"`
	References       []CommandResultV1Reference `json:"references,omitempty"`
	State            string                     `json:"state"`
	Reason           string                     `json:"reason,omitempty"`
	Layout           string                     `json:"layout"`
	AnsweredAt       time.Time                  `json:"answered_at"`
}

// CommandResultV1Reference is a pull request or issue an argument names, as the hub resolved it (#732): a reference tag.
type CommandResultV1Reference struct {
	Kind  string `json:"kind"`
	Label string `json:"label"`
	URL   string `json:"url,omitempty"`
	State string `json:"state"`
	Title string `json:"title,omitempty"`
}

// CommandResultV1Section is a section the command declares, with its title, and the elements the agent put in it (none for an
// optional one it left out).
type CommandResultV1Section struct {
	ID       string            `json:"id"`
	Title    string            `json:"title"`
	Elements []json.RawMessage `json:"elements"`
}

// States, layouts and limits of command_result@1, as in the schema.
var (
	commandResultStates  = []string{"running", "done", "failed"}
	commandResultLayouts = []string{"sections", "columns", "tabs"}
)

const (
	// MaxCommandResultBytes is a command_result@1 card's data as JSON (ADR-0026 amendment 1): a review's diffs don't fit the
	// 10,000 bytes of other cards.
	MaxCommandResultBytes = 64 << 10
	MaxResultSections     = 12 // per result (ADR-0038 amendment 2, point 6)
	MaxResultElements     = 40 // per result, all sections together
	ResultMaxHeadline     = 200
	ResultMaxOutcome      = 80
	resultMaxID           = 100
	resultMaxSectionID    = 40
	resultMaxSectionTitle = 80
	resultMaxArgs         = 10
	resultMaxArgValue     = 400
	resultMaxReferences   = 10
	resultMaxLabel        = 200
	resultMaxURL          = 500
	resultMaxTitle        = 500
	resultMaxReason       = 300
	resultMaxVersion      = 64
)

// Card is the result as a card to attach.
func (r CommandResultV1) Card() (Card, error) {
	data, err := json.Marshal(r)
	if err != nil {
		return Card{}, err
	}
	return Card{Type: "command_result", Version: 1, Data: data}, nil
}

// CommandResultAnswer is what the agent posts for an invocation (PostCommandResultRequest): checked in itself (every element
// against the catalog) by ParseCommandResultAnswer, and against the command's [commands.output] by the extensions domain.
type CommandResultAnswer struct {
	Headline string
	Outcome  string
	Sections []CommandResultAnswerSection
}

// CommandResultAnswerSection is a section of an answer: the declared section's id, and its elements, compacted, with their kinds.
type CommandResultAnswerSection struct {
	ID       string
	Elements []json.RawMessage
	Kinds    []string
}

// ParseCommandResultAnswer checks an answer as the agent sent it: a headline, optionally an outcome, and sections of elements
// from the catalog, each matching its schema, within the limits (at most MaxResultSections sections and MaxResultElements
// elements). Field errors point into the request (/sections/1/elements/0/body).
func ParseCommandResultAnswer(raw []byte) (CommandResultAnswer, error) {
	ch := &checker{}
	var out CommandResultAnswer
	var data any
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&data); err != nil {
		ch.fail("invalid_json", "the result is not valid JSON")
		return out, answerError(ch.errs)
	}
	obj, ok := ch.object(data, []string{"headline", "sections"}, "outcome")
	if !ok {
		return out, answerError(ch.errs)
	}
	if v, ok := obj["headline"]; ok {
		ch.at("headline", func(c *checker) { out.Headline, _ = c.text(v, 1, ResultMaxHeadline) })
	}
	if v, ok := obj["outcome"]; ok {
		ch.at("outcome", func(c *checker) { out.Outcome, _ = c.text(v, 1, ResultMaxOutcome) })
	}
	if v, ok := obj["sections"]; ok {
		ch.at("sections", func(c *checker) { out.Sections = answerSections(c, v) })
	}
	if len(ch.errs) > 0 {
		return CommandResultAnswer{}, answerError(ch.errs)
	}
	return out, nil
}

func answerSections(c *checker, v any) []CommandResultAnswerSection {
	sections, ok := c.array(v, 0, MaxResultSections)
	if !ok {
		return nil
	}
	out := make([]CommandResultAnswerSection, len(sections))
	total := 0
	for i, s := range sections {
		c.at(strconv.Itoa(i), func(c *checker) {
			obj, ok := c.object(s, []string{"id", "elements"})
			if !ok {
				return
			}
			if id, ok := obj["id"]; ok {
				c.at("id", func(c *checker) { out[i].ID, _ = c.text(id, 1, resultMaxSectionID) })
			}
			if els, ok := obj["elements"]; ok {
				c.at("elements", func(c *checker) {
					list, ok := c.array(els, 0, MaxResultElements)
					if !ok {
						return
					}
					total += len(list)
					for j, e := range list {
						c.at(strconv.Itoa(j), func(c *checker) {
							kind := checkElement(c, e)
							compact, _ := json.Marshal(e)
							out[i].Elements = append(out[i].Elements, compact)
							out[i].Kinds = append(out[i].Kinds, kind)
						})
					}
				})
			}
		})
	}
	if total > MaxResultElements {
		c.fail("too_many_elements", fmt.Sprintf("the sections hold %d elements, at most %d together", total, MaxResultElements))
	}
	return out
}

func answerError(fields []kernel.FieldError) error {
	f := fields[0]
	err := kernel.Invalid("invalid_command_result", "the result is not valid: "+f.Field+" "+f.Detail,
		"Make it match PostCommandResultRequest in GET /v1/openapi.json (the elements are CommandResultElement); errors lists every field to fix. "+
			"Fix it and post it again.")
	err.Fields = fields
	return err
}

func checkCommandResultV1(c *checker, data any) {
	obj, ok := c.object(data, []string{"frame", "headline", "sections"}, "outcome")
	if !ok {
		return
	}
	if v, ok := obj["frame"]; ok {
		c.at("frame", func(c *checker) { checkCommandResultV1Frame(c, v) })
	}
	if v, ok := obj["headline"]; ok {
		c.at("headline", func(c *checker) { c.text(v, 1, ResultMaxHeadline) })
	}
	if v, ok := obj["outcome"]; ok {
		c.at("outcome", func(c *checker) { c.text(v, 1, ResultMaxOutcome) })
	}
	if v, ok := obj["sections"]; ok {
		c.at("sections", func(c *checker) { checkResultSections(c, v) })
	}
}

// checkResultSections checks the card's sections: an id, a title and elements each, at most MaxResultElements together.
func checkResultSections(c *checker, v any) {
	sections, ok := c.array(v, 0, MaxResultSections)
	if !ok {
		return
	}
	total := 0
	for i, s := range sections {
		c.at(strconv.Itoa(i), func(c *checker) {
			sec, ok := c.object(s, []string{"id", "title", "elements"})
			if !ok {
				return
			}
			if id, ok := sec["id"]; ok {
				c.at("id", func(c *checker) { c.text(id, 1, resultMaxSectionID) })
			}
			if title, ok := sec["title"]; ok {
				c.at("title", func(c *checker) { c.text(title, 1, resultMaxSectionTitle) })
			}
			if els, ok := sec["elements"]; ok {
				c.at("elements", func(c *checker) {
					list, _ := c.array(els, 0, MaxResultElements)
					total += len(list)
					for j, e := range list {
						c.at(strconv.Itoa(j), func(c *checker) { checkElement(c, e) })
					}
				})
			}
		})
	}
	if total > MaxResultElements {
		c.fail("too_many_elements", fmt.Sprintf("the sections hold %d elements, at most %d together", total, MaxResultElements))
	}
}

func checkCommandResultV1Frame(c *checker, v any) {
	f, ok := c.object(v, []string{"invocation_id", "extension_id", "command_id", "command_title", "invoker", "agent", "state", "layout", "answered_at"},
		"extension_version", "args", "references", "reason")
	if !ok {
		return
	}
	if id, ok := f["invocation_id"]; ok {
		c.at("invocation_id", func(c *checker) {
			if s, ok := c.text(id, 1, resultMaxID); ok && !strings.HasPrefix(s, "cmi_") {
				c.fail("invalid_value", "must be a command invocation id (cmi_…)")
			}
		})
	}
	for _, k := range []string{"extension_id", "command_id"} {
		if s, ok := f[k]; ok {
			c.at(k, func(c *checker) { c.text(s, 1, resultMaxSectionID) })
		}
	}
	if s, ok := f["extension_version"]; ok {
		c.at("extension_version", func(c *checker) { c.text(s, 1, resultMaxVersion) })
	}
	if s, ok := f["command_title"]; ok {
		c.at("command_title", func(c *checker) { c.text(s, 1, resultMaxSectionTitle) })
	}
	for _, k := range []string{"invoker", "agent"} {
		if a, ok := f[k]; ok {
			c.at(k, func(c *checker) { checkApprovalV1Actor(c, a) })
		}
	}
	if args, ok := f["args"]; ok {
		c.at("args", func(c *checker) { checkResultArgs(c, args) })
	}
	if refs, ok := f["references"]; ok {
		c.at("references", func(c *checker) {
			list, _ := c.array(refs, 1, resultMaxReferences)
			for i, r := range list {
				c.at(strconv.Itoa(i), func(c *checker) { checkResultReference(c, r) })
			}
		})
	}
	if s, ok := f["state"]; ok {
		c.at("state", func(c *checker) { c.oneOf(s, commandResultStates) })
	}
	if s, ok := f["reason"]; ok {
		c.at("reason", func(c *checker) { c.text(s, 1, resultMaxReason) })
	}
	if s, ok := f["layout"]; ok {
		c.at("layout", func(c *checker) { c.oneOf(s, commandResultLayouts) })
	}
	if t, ok := f["answered_at"]; ok {
		c.at("answered_at", func(c *checker) { c.dateTime(t) })
	}
}

func checkResultArgs(c *checker, v any) {
	args, ok := v.(map[string]any)
	if !ok {
		c.fail("wrong_type", "must be an object")
		return
	}
	if len(args) > resultMaxArgs {
		c.fail("too_many", fmt.Sprintf("must have at most %d arguments", resultMaxArgs))
		return
	}
	keys := make([]string, 0, len(args))
	for k := range args {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, k := range keys {
		c.at(k, func(c *checker) { c.lines(args[k], 0, resultMaxArgValue) })
	}
}

func checkResultReference(c *checker, v any) {
	r, ok := c.object(v, []string{"kind", "label", "state"}, "url", "title")
	if !ok {
		return
	}
	for _, k := range []string{"kind", "state"} {
		if s, ok := r[k]; ok {
			c.at(k, func(c *checker) { c.text(s, 1, elementMaxState) })
		}
	}
	if s, ok := r["label"]; ok {
		c.at("label", func(c *checker) { c.text(s, 1, resultMaxLabel) })
	}
	if s, ok := r["url"]; ok {
		c.at("url", func(c *checker) { c.webURL(s, resultMaxURL) })
	}
	if s, ok := r["title"]; ok {
		c.at("title", func(c *checker) { c.text(s, 1, resultMaxTitle) })
	}
}

// commandResultV1Text renders the frame (which command, where it stands, the outcome; who asked, which agent answered, about
// what), then every section with its elements' text versions indented. The headline is the message's body, so it isn't
// repeated.
//
//	/review (Review a pull request) · done · ready after small fixes
//	Asked by Anna (@anna) · answered by Anna's agent (@anna/agent) · acme/web-app#812 · cmi_…
//
//	Findings
//	  [high] apps/web/src/upload/queue.ts:42 Retries never stop
//	    …
func commandResultV1Text(data []byte) (string, error) {
	var r CommandResultV1
	if err := json.Unmarshal(data, &r); err != nil {
		return "", err
	}
	f := r.Frame
	head := "/" + f.CommandID + " (" + f.CommandTitle + ") · " + f.State
	if r.Outcome != "" {
		head += " · " + r.Outcome
	}
	who := []string{"Asked by " + f.Invoker.name(), "answered by " + f.Agent.name()}
	for _, ref := range f.References {
		who = append(who, ref.Label)
	}
	lines := []string{head, strings.Join(append(who, f.InvocationID), " · ")}
	if f.Reason != "" {
		lines = append(lines, "Failed: "+f.Reason)
	}
	for _, s := range r.Sections {
		lines = append(lines, "", s.Title)
		if len(s.Elements) == 0 {
			lines = append(lines, "  (nothing)")
		}
		for _, e := range s.Elements {
			for _, l := range strings.Split(elementText(e), "\n") {
				lines = append(lines, strings.TrimRight("  "+l, " "))
			}
		}
	}
	return strings.Join(lines, "\n"), nil
}
