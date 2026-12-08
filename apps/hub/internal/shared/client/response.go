package client

import (
	"reflect"
	"regexp"
)

// The generated *WithResponse types share a shape: a JSON2xx field per success body, an
// ApplicationproblemJSONDefault field for the problem, and a StatusCode method. These helpers read that shape once,
// so callers don't repeat the nil-checks per operation.

var successField = regexp.MustCompile(`^JSON2\d\d$`)

// ProblemOf returns the problem and HTTP status of a generated response (resp is a pointer to one). The problem is
// nil when the body wasn't a problem; the status is 0 for a nil response.
func ProblemOf(resp any) (*Problem, int) {
	v := reflect.ValueOf(resp)
	if v.Kind() != reflect.Pointer || v.IsNil() {
		return nil, 0
	}
	var problem *Problem
	if f := v.Elem().FieldByName("ApplicationproblemJSONDefault"); f.IsValid() {
		problem, _ = f.Interface().(*Problem)
	}
	status := 0
	if m := v.MethodByName("StatusCode"); m.IsValid() {
		if out := m.Call(nil); len(out) == 1 {
			status = int(out[0].Int())
		}
	}
	return problem, status
}

// HasBody reports whether a generated response (a pointer to one) carries a parsed 2xx body.
func HasBody(resp any) bool {
	v := reflect.ValueOf(resp)
	if v.Kind() != reflect.Pointer || v.IsNil() {
		return false
	}
	t := v.Elem().Type()
	for i := range t.NumField() {
		if successField.MatchString(t.Field(i).Name) && !v.Elem().Field(i).IsNil() {
			return true
		}
	}
	return false
}
