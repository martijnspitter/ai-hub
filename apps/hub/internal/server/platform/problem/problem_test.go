package problem

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/platform/kernel"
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

func TestFromErrorMapsKernelErrors(t *testing.T) {
	cases := map[*kernel.Error]int{
		kernel.Invalid("bad", "m", "h"):            http.StatusUnprocessableEntity,
		kernel.NotFound("gone", "m", "h"):          http.StatusNotFound,
		kernel.Conflict("taken", "m", "h"):         http.StatusConflict,
		kernel.Forbidden("nope", "m", "h"):         http.StatusForbidden,
		kernel.Unauthenticated("who", "m", "h"):    http.StatusUnauthorized,
		kernel.PreconditionFailed("old", "m", "h"): http.StatusPreconditionFailed,
		kernel.Limit("too_far", "m", "h"):          http.StatusTooManyRequests,
	}
	for ke, status := range cases {
		p := FromError(fmt.Errorf("wrapped: %w", ke))
		if p.Status != status || p.Code != ke.Code || p.Detail != "m" || p.Hint != "h" {
			t.Errorf("%s: got %+v", ke.Code, p)
		}
	}
}
