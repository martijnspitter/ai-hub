// Package cards is the hub's card catalog (ADR-0026): for every card type@version, how its data is checked and its
// text version for terminals and agents (the CLI, agent framing, wake-ups). The schemas marked `x-card` in
// packages/api/openapi.yaml are the contract; TestCatalogMatchesTheSpec keeps this package in step with them.
// Pure: stdlib and kernel only, so the messaging domain can use it.
package cards

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Limits.
const (
	MaxPerMessage = 5     // cards on one message
	MaxDataBytes  = 10000 // a card's data as JSON, like a message body's 10,000 characters (MaxBytes: one type has more)
)

// Card is a card on a message: its catalog entry (Type@Version) and its data (JSON).
type Card struct {
	Type    string          `json:"type"`
	Version int             `json:"version"`
	Data    json.RawMessage `json:"data"`
}

// Key is the card's catalog entry, e.g. "facts@1".
func (c Card) Key() string { return c.Type + "@" + strconv.Itoa(c.Version) }

// entry is one type@version of the catalog.
type entry struct {
	schema string                     // its schema in packages/api/openapi.yaml
	check  func(c *checker, data any) // checks the decoded data, reporting fields under c.path
	text   func(data []byte) (string, error)
	// hubOnly: only the hub attaches and updates cards of this type (an ask's approval card, #90); clients can't
	// send them (Validate refuses them, ValidateHub takes them).
	hubOnly bool
	// maxBytes: the data's limit as JSON when it isn't MaxDataBytes (command_result@1, ADR-0026 amendment 1).
	maxBytes int
}

var catalog = map[string]entry{
	"facts@1":  {schema: "FactsCardV1", check: checkFactsV1, text: factsV1Text},
	"status@1": {schema: "StatusCardV1", check: checkStatusV1, text: statusV1Text},
	"link@1":   {schema: "LinkCardV1", check: checkLinkV1, text: linkV1Text},
	"table@1":  {schema: "TableCardV1", check: checkTableV1, text: tableV1Text},
	"chart@1":  {schema: "ChartCardV1", check: checkChartV1, text: chartV1Text},
	"design@1": {schema: "DesignCardV1", check: checkDesignV1, text: designV1Text},
	"diff@1":   {schema: "DiffCardV1", check: checkDiffV1, text: diffV1Text, maxBytes: diffMaxBytes},
	"approval@1": {
		schema: "ApprovalCardV1", check: checkApprovalV1, text: approvalV1Text, hubOnly: true,
	},
	"handoff@1": {
		schema: "HandoffCardV1", check: checkHandoffV1, text: handoffV1Text, hubOnly: true,
	},
	"external_event@1": {
		schema: "ExternalEventCardV1", check: checkExternalEventV1, text: externalEventV1Text, hubOnly: true,
	},
	"command_result@1": {
		schema: "CommandResultCardV1", check: checkCommandResultV1, text: commandResultV1Text, hubOnly: true,
		maxBytes: MaxCommandResultBytes,
	},
}

// MaxBytes is the limit of a catalog entry's data as JSON: MaxDataBytes, except for command_result@1 (MaxCommandResultBytes).
func MaxBytes(key string) int {
	if e, ok := catalog[key]; ok && e.maxBytes > 0 {
		return e.maxBytes
	}
	return MaxDataBytes
}

// Keys lists the catalog's entries, sorted ("facts@1", …).
func Keys() []string {
	keys := make([]string, 0, len(catalog))
	for k := range catalog {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

// Schema is the name of the schema of a catalog entry in packages/api/openapi.yaml (components/schemas). Only
// TestCatalogMatchesTheSpec calls it: the test seam that keeps the catalog in step with the spec.
func Schema(key string) (string, bool) {
	e, ok := catalog[key]
	return e.schema, ok
}

// Latest is the newest version of a card type in the catalog, or 0 if the catalog has no such type.
func Latest(cardType string) int {
	latest := 0
	for k := range catalog {
		if t, v, ok := strings.Cut(k, "@"); ok && t == cardType {
			if n, err := strconv.Atoi(v); err == nil && n > latest {
				latest = n
			}
		}
	}
	return latest
}

// HubOnly reports whether only the hub attaches cards of this catalog entry (e.g. "approval@1").
func HubOnly(key string) bool { return catalog[key].hubOnly }

// Validate checks the cards a client sends with a message: at most MaxPerMessage, each one in the catalog and not
// the hub's own (HubOnly), with data that matches its schema and holds no control or bidi control characters (they
// would reach terminals and agents, #116). It returns the cards with their data compacted. Field errors point into
// the request, e.g. /cards/0/data/rows/2/label.
func Validate(cs []Card) ([]Card, error) {
	for i, c := range cs {
		if HubOnly(c.Key()) {
			return nil, kernel.Invalid("card_type_reserved", fmt.Sprintf("card %d: only the hub attaches %s cards", i+1, c.Key()),
				"Drop it. To ask for an approval, create an ask (POST /v1/asks, hub ask create --kind approve): the hub "+
					"shows it as an approval card and keeps the card up to date.")
		}
	}
	return validate(cs)
}

// ValidateHub checks cards the hub attaches itself, such as an ask's approval card: like Validate, but cards of
// the hub's own types are allowed.
func ValidateHub(cs []Card) ([]Card, error) { return validate(cs) }

func validate(cs []Card) ([]Card, error) {
	if len(cs) > MaxPerMessage {
		return nil, kernel.Invalid("too_many_cards", fmt.Sprintf("a message can carry at most %d cards", MaxPerMessage),
			"Put the rest in a follow-up message, or combine them into one card.")
	}
	out := make([]Card, len(cs))
	var fields []kernel.FieldError
	first := -1
	for i, c := range cs {
		e, ok := catalog[c.Key()]
		if !ok {
			return nil, kernel.Invalid("unknown_card_type", fmt.Sprintf("card %d: the catalog has no card type %s", i+1, c.Key()),
				"Use one of: "+strings.Join(slices.DeleteFunc(Keys(), HubOnly), ", ")+". Their schemas are marked x-card in GET /v1/openapi.json.")
		}
		path := "/cards/" + strconv.Itoa(i) + "/data"
		ch := &checker{path: path}
		var compact bytes.Buffer
		switch trimmed := bytes.TrimSpace(c.Data); {
		case len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")):
			ch.fail("required", "the card has no data")
		case json.Compact(&compact, trimmed) != nil:
			ch.fail("invalid_json", "the data is not valid JSON")
		case compact.Len() > MaxBytes(c.Key()):
			ch.fail("too_long", fmt.Sprintf("the data is longer than %d bytes as JSON", MaxBytes(c.Key())))
		default:
			var data any
			dec := json.NewDecoder(bytes.NewReader(compact.Bytes()))
			dec.UseNumber()
			if err := dec.Decode(&data); err != nil {
				ch.fail("invalid_json", "the data is not valid JSON")
				break
			}
			e.check(ch, data)
		}
		if len(ch.errs) > 0 && first < 0 {
			first = i
		}
		fields = append(fields, ch.errs...)
		out[i] = Card{Type: c.Type, Version: c.Version, Data: compact.Bytes()}
	}
	if first >= 0 {
		bad := cs[first]
		f := fields[0]
		err := kernel.Invalid("invalid_card", fmt.Sprintf("card %d (%s) is not valid: %s %s", first+1, bad.Key(), f.Field, f.Detail),
			fmt.Sprintf("Make the data match the %s schema (%s) in GET /v1/openapi.json; errors lists every field to fix.", catalog[bad.Key()].schema, bad.Key()))
		err.Fields = fields
		return nil, err
	}
	return out, nil
}

// Text is the card as plain text: several lines, no trailing newline. A card the catalog doesn't know, or data
// that doesn't decode, gives a one-line placeholder.
func Text(c Card) string {
	if e, ok := catalog[c.Key()]; ok {
		if s, err := e.text(c.Data); err == nil {
			return s
		}
	}
	return "[" + c.Key() + " card]"
}

// checker collects field errors while walking decoded JSON.
type checker struct {
	path string
	errs []kernel.FieldError
}

func (c *checker) fail(code, detail string) {
	c.errs = append(c.errs, kernel.FieldError{Field: c.path, Code: code, Detail: detail})
}

// at returns a checker for a member or an element below the current path; its errors go to the same list.
func (c *checker) at(key string, do func(*checker)) {
	sub := &checker{path: c.path + "/" + strings.ReplaceAll(strings.ReplaceAll(key, "~", "~0"), "/", "~1")}
	do(sub)
	c.errs = append(c.errs, sub.errs...)
}

// object checks that v is an object with only the known keys and all the required ones, and returns it.
func (c *checker) object(v any, required []string, optional ...string) (map[string]any, bool) {
	obj, ok := v.(map[string]any)
	if !ok {
		c.fail("wrong_type", "must be an object")
		return nil, false
	}
	keys := make([]string, 0, len(obj))
	for k := range obj {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, k := range keys {
		if !slices.Contains(required, k) && !slices.Contains(optional, k) {
			c.at(k, func(c *checker) { c.fail("unknown_field", "is not part of the schema") })
		}
	}
	for _, k := range required {
		if _, ok := obj[k]; !ok {
			c.at(k, func(c *checker) { c.fail("required", "is required") })
		}
	}
	return obj, true
}

// text checks a single-line string of minLen to maxLen characters without control or bidi control characters.
func (c *checker) text(v any, minLen, maxLen int) (string, bool) {
	s, ok := v.(string)
	if !ok {
		c.fail("wrong_type", "must be a string")
		return "", false
	}
	n := 0
	for _, r := range s {
		n++
		if isControl(r) {
			c.fail("control_character", "contains a control character (such as a newline or a terminal escape sequence)")
			return "", false
		}
		if unicode.Is(unicode.Bidi_Control, r) {
			c.fail("bidi_control", fmt.Sprintf("contains a bidi control character (U+%04X), which makes text display differently from how it reads", r))
			return "", false
		}
	}
	switch {
	case n < minLen:
		c.fail("too_short", fmt.Sprintf("must have at least %d characters", minLen))
		return "", false
	case n > maxLen:
		c.fail("too_long", fmt.Sprintf("must have at most %d characters", maxLen))
		return "", false
	}
	return s, true
}

// lines is text for a string that may span lines (a comment): line breaks and tabs are allowed, other control characters are not.
func (c *checker) lines(v any, minLen, maxLen int) {
	s, ok := v.(string)
	if !ok {
		c.fail("wrong_type", "must be a string")
		return
	}
	n := 0
	for _, r := range s {
		n++
		if r != '\n' && r != '\t' && isControl(r) {
			c.fail("control_character", "contains a control character (other than a line break or a tab)")
			return
		}
		if unicode.Is(unicode.Bidi_Control, r) {
			c.fail("bidi_control", fmt.Sprintf("contains a bidi control character (U+%04X), which makes text display differently from how it reads", r))
			return
		}
	}
	switch {
	case n < minLen:
		c.fail("too_short", fmt.Sprintf("must have at least %d characters", minLen))
	case n > maxLen:
		c.fail("too_long", fmt.Sprintf("must have at most %d characters", maxLen))
	}
}

// array checks that v is an array of minItems to maxItems elements.
func (c *checker) array(v any, minItems, maxItems int) ([]any, bool) {
	a, ok := v.([]any)
	switch {
	case !ok:
		c.fail("wrong_type", "must be an array")
		return nil, false
	case len(a) < minItems:
		c.fail("too_few", fmt.Sprintf("must have at least %d items", minItems))
		return nil, false
	case len(a) > maxItems:
		c.fail("too_many", fmt.Sprintf("must have at most %d items", maxItems))
		return nil, false
	}
	return a, true
}

// isControl reports C0 and C1 control characters and DEL: terminals act on them (escape sequences, carriage
// returns), so card data never carries them.
func isControl(r rune) bool {
	return r < 0x20 || r >= 0x7f && r <= 0x9f
}
