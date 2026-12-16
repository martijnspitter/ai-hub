package secretguard

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Guard implements eventstore.Guard: it scans every string field of every event payload.
type Guard struct{}

var _ eventstore.Guard = Guard{}

// Check rejects the write when any event contains a secret.
func (Guard) Check(events []eventstore.NewEvent) error {
	var fields []kernel.FieldError
	for _, e := range events {
		raw, err := json.Marshal(e.Data)
		if err != nil {
			return fmt.Errorf("secretguard: marshal %s: %w", e.Data.EventType(), err)
		}
		var v any
		if err := json.Unmarshal(raw, &v); err != nil {
			return fmt.Errorf("secretguard: %w", err)
		}
		walk("", v, func(path, s string) {
			for _, f := range Scan(s) {
				fields = append(fields, findingField(path, f))
			}
		})
	}
	return refusal(fields)
}

// CheckDocument scans a document an operation stores outside the event log, such as an artifact's HTML (ADR-0039): the same
// refusal as the guard's for events (`secret_detected`, naming field and line, never the value), with the data URI rule of
// ScanDocument. field says what was scanned, e.g. "/content".
func CheckDocument(field, text string) error {
	var fields []kernel.FieldError
	for _, f := range ScanDocument(text) {
		fields = append(fields, findingField(field, f))
	}
	return refusal(fields)
}

func findingField(path string, f Finding) kernel.FieldError {
	return kernel.FieldError{Field: path, Code: f.Rule, Detail: fmt.Sprintf("line %d, column %d: looks like %s", f.Line, f.Column, f.Description)}
}

// refusal is the problem for the findings, nil for none.
func refusal(fields []kernel.FieldError) error {
	if len(fields) == 0 {
		return nil
	}
	first := fields[0]
	err := kernel.Invalid("secret_detected",
		fmt.Sprintf("This looks like it contains a secret (%s at %s). Nothing was saved.", strings.ReplaceAll(first.Code, "_", " "), first.Field),
		"Remove or redact the secret (for example, replace it with <redacted>) and send again. "+
			"Everyone in the org can read the hub, and agents may repeat what they read. If the credential is real, rotate it.")
	err.Fields = fields
	return err
}

// walk calls fn for every string in v with its JSON pointer.
func walk(path string, v any, fn func(path, s string)) {
	switch t := v.(type) {
	case string:
		if path == "" {
			path = "/"
		}
		fn(path, t)
	case map[string]any:
		keys := make([]string, 0, len(t))
		for k := range t {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			walk(path+"/"+escape(k), t[k], fn)
		}
	case []any:
		for i, e := range t {
			walk(path+"/"+strconv.Itoa(i), e, fn)
		}
	}
}

func escape(k string) string {
	return strings.ReplaceAll(strings.ReplaceAll(k, "~", "~0"), "/", "~1")
}
