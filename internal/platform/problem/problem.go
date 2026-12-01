// Package problem writes RFC 9457 problem details with a stable code and an actionable hint (ADR-0016).
// The JSON shape matches the Problem schema in api/openapi.yaml.
package problem

import (
	"encoding/json"
	"errors"
	"net/http"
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

// FromError maps err to a problem. Unknown errors become a generic 500 that leaks nothing.
func FromError(err error) Details {
	var pe Error
	if errors.As(err, &pe) {
		return pe.Problem()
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
