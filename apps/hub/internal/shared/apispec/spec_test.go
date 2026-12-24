package apispec_test

import (
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/apispec"
)

// InfoVersion reads only the info block; it must say what the whole document says.
func TestInfoVersionIsTheDocumentsVersion(t *testing.T) {
	t.Parallel()
	doc, err := apispec.Document()
	if err != nil {
		t.Fatal(err)
	}
	got, err := apispec.InfoVersion()
	if err != nil || got == "" || got != apispec.Version(doc) {
		t.Fatalf("InfoVersion() = %q, %v; the document says %q", got, err, apispec.Version(doc))
	}
}
