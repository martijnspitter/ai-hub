package client

import (
	"net/http"
	"reflect"
	"strings"
	"testing"
)

// ProblemOf and HasBody read every generated *WithResponse by reflection (response.go). A regenerate that changes the
// shape silently makes them answer "no problem" and "no body" for the operation, so this walks all of them (#436,
// #501): the fields and the method they rely on must exist on every response type the client returns.
func TestGeneratedResponsesKeepTheShapeTheHelpersRead(t *testing.T) {
	clientT := reflect.TypeOf(&ClientWithResponses{})
	problemT := reflect.TypeOf((*Problem)(nil))
	checked := 0
	for i := range clientT.NumMethod() {
		m := clientT.Method(i)
		if !strings.HasSuffix(m.Name, "WithResponse") || m.Type.NumOut() != 2 {
			continue
		}
		respPtr := m.Type.Out(0)
		if respPtr.Kind() != reflect.Pointer || respPtr.Elem().Kind() != reflect.Struct {
			t.Errorf("%s returns %s, want a pointer to a response struct", m.Name, respPtr)
			continue
		}
		checked++
		respT := respPtr.Elem()
		t.Run(m.Name, func(t *testing.T) {
			if f, ok := respT.FieldByName("Body"); !ok || f.Type != reflect.TypeOf([]byte(nil)) {
				t.Errorf("%s: no Body []byte", respT.Name())
			}
			if f, ok := respT.FieldByName("HTTPResponse"); !ok || f.Type != reflect.TypeOf((*http.Response)(nil)) {
				t.Errorf("%s: no HTTPResponse *http.Response", respT.Name())
			}
			// ProblemOf: a *Problem in ApplicationproblemJSONDefault.
			if f, ok := respT.FieldByName("ApplicationproblemJSONDefault"); !ok || f.Type != problemT {
				t.Errorf("%s: no ApplicationproblemJSONDefault *Problem (does the operation lack a default problem response?)", respT.Name())
			}
			// ProblemOf: StatusCode() int, callable through the pointer.
			sc, ok := respPtr.MethodByName("StatusCode")
			if !ok || sc.Type.NumIn() != 1 || sc.Type.NumOut() != 1 || sc.Type.Out(0).Kind() != reflect.Int {
				t.Errorf("%s: no StatusCode() int", respT.Name())
			}
			// HasBody: every JSON2xx field is a pointer (it calls IsNil on it).
			for j := range respT.NumField() {
				f := respT.Field(j)
				if successField.MatchString(f.Name) && f.Type.Kind() != reflect.Pointer {
					t.Errorf("%s.%s is a %s, want a pointer (HasBody calls IsNil)", respT.Name(), f.Name, f.Type.Kind())
				}
			}
			// Both helpers must run on the zero value without panicking, and read "no problem, no body".
			zero := reflect.New(respT).Interface()
			if HasBody(zero) {
				t.Errorf("%s: HasBody is true for an empty response", respT.Name())
			}
			if p, _ := ProblemOf(zero); p != nil {
				t.Errorf("%s: ProblemOf found a problem in an empty response", respT.Name())
			}
		})
	}
	if checked < 50 {
		t.Fatalf("found only %d *WithResponse methods on ClientWithResponses; is the walk broken?", checked)
	}
}
