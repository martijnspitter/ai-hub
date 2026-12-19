// Package problem writes RFC 9457 problem details with a stable code and an actionable hint (ADR-0016).
// The JSON shape matches the Problem schema in packages/api/openapi.yaml.
package problem

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// ContentType is the media type of problem responses.
const ContentType = "application/problem+json"

// Details is an RFC 9457 problem.
type Details struct {
	Type      string       `json:"type"`
	Title     string       `json:"title"`
	Status    int          `json:"status"`
	Code      string       `json:"code"`
	Detail    string       `json:"detail,omitempty"`
	Hint      string       `json:"hint,omitempty"`
	RequestID string       `json:"request_id,omitempty"`
	DocsURL   string       `json:"docs_url,omitempty"`
	Errors    []FieldError `json:"errors,omitempty"`
	// RetryAfter is, with 429 rate_limited, the seconds until a retry can succeed.
	RetryAfter int `json:"retry_after,omitempty"`
}

// FieldError is a field-level validation error.
type FieldError struct {
	Field  string `json:"field"`
	Code   string `json:"code"`
	Detail string `json:"detail"`
}

// New builds a problem with the standard title for status.
func New(status int, code, detail, hint string) Details {
	return Details{Type: "about:blank", Title: http.StatusText(status), Status: status, Code: code, Detail: detail, Hint: hint}
}

// Error is implemented by errors that know their problem representation (typed domain errors, #5).
type Error interface {
	error
	Problem() Details
}

var kindStatus = map[kernel.Kind]int{
	kernel.KindInvalid:         http.StatusUnprocessableEntity,
	kernel.KindNotFound:        http.StatusNotFound,
	kernel.KindConflict:        http.StatusConflict,
	kernel.KindForbidden:       http.StatusForbidden,
	kernel.KindUnauthenticated: http.StatusUnauthorized,
	kernel.KindPrecondition:    http.StatusPreconditionFailed,
	kernel.KindLimit:           http.StatusTooManyRequests,
	kernel.KindGone:            http.StatusGone,
	kernel.KindUnavailable:     http.StatusBadGateway,
}

// FromError maps err to a problem: typed domain errors (kernel.Error) keep their code and hint;
// unknown errors become a generic 500 that leaks nothing.
func FromError(err error) Details {
	var pe Error
	if errors.As(err, &pe) {
		return pe.Problem()
	}
	var ke *kernel.Error
	if errors.As(err, &ke) {
		status, ok := kindStatus[ke.Kind]
		if !ok {
			status = http.StatusUnprocessableEntity
		}
		d := New(status, ke.Code, ke.Message, ke.Hint)
		for _, f := range ke.Fields {
			d.Errors = append(d.Errors, FieldError{Field: f.Field, Code: f.Code, Detail: f.Detail})
		}
		return d
	}
	return New(http.StatusInternalServerError, "internal", "",
		"Retry the request. If it keeps failing, report the request id.")
}

// Write sends p as application/problem+json, stamping the request id if missing.
func Write(w http.ResponseWriter, requestID string, p Details) {
	if p.RequestID == "" {
		p.RequestID = requestID
	}
	if p.Type == "" {
		p.Type = "about:blank"
	}
	w.Header().Set("Content-Type", ContentType)
	w.WriteHeader(p.Status)
	_ = json.NewEncoder(w).Encode(p)
}
