package problem

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

type conflictErr struct{}

func (conflictErr) Error() string { return "already claimed" }
func (conflictErr) Problem() Details {
	return New(http.StatusConflict, "task_already_claimed", "Someone else claimed this task.", "Pick another ready task.")
}

func TestFromErrorUsesTypedProblem(t *testing.T) {
	p := FromError(fmt.Errorf("wrapped: %w", conflictErr{}))
	if p.Status != http.StatusConflict || p.Code != "task_already_claimed" {
		t.Fatalf("got %+v", p)
	}
}

func TestFromErrorHidesUnknownErrors(t *testing.T) {
	p := FromError(errors.New("pq: password authentication failed for user hub"))
	if p.Status != http.StatusInternalServerError || p.Code != "internal" || p.Detail != "" {
		t.Fatalf("unknown errors must not leak: %+v", p)
	}
}

func TestWrite(t *testing.T) {
	rr := httptest.NewRecorder()
	Write(rr, "req-1", New(http.StatusNotFound, "not_found", "nope", "look elsewhere"))
	if rr.Code != http.StatusNotFound || rr.Header().Get("Content-Type") != ContentType {
		t.Fatalf("status %d, content type %q", rr.Code, rr.Header().Get("Content-Type"))
	}
	var got Details
	if err := json.Unmarshal(rr.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.RequestID != "req-1" || got.Type != "about:blank" || got.Title != "Not Found" {
		t.Fatalf("got %+v", got)
	}
}
