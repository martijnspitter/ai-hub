package app

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/secretguard"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/apispec"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// What the app adds to the domain's check of a diff is the secret guard's real rules (ADR-0012): these tests run them over a diff, with no database.

// specDiff is the spec's example of a diff's content, as a generic document a test can change.
func specDiff(t *testing.T) map[string]any {
	t.Helper()
	doc, err := apispec.Document()
	if err != nil {
		t.Fatal(err)
	}
	value, ok := doc["components"].(map[string]any)["examples"].(map[string]any)["DiffContentV1"].(map[string]any)["value"].(map[string]any)
	if !ok {
		t.Fatal("the spec has no DiffContentV1 example")
	}
	return value
}

func asJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func lineOf(t *testing.T, d map[string]any, row int) map[string]any {
	t.Helper()
	return d["files"].([]any)[0].(map[string]any)["hunks"].([]any)[0].(map[string]any)["lines"].([]any)[row].(map[string]any)
}

func TestTheSpecsExampleOfADiffPassesTheChecks(t *testing.T) {
	stored, err := checkContent("diff", asJSON(t, specDiff(t)), "Retry with capped backoff", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(stored) == 0 || stored[0] != '{' {
		t.Fatalf("stored: %s", stored)
	}
}

func TestTheRealSecretRulesReadEveryRowOfADiff(t *testing.T) {
	token := "ghp_" + strings.Repeat("aB3dE5gH7j", 3) + "aB3dE5" // the same shape the secret guard's own tests use
	for name, tc := range map[string]struct {
		row    int
		detail string
	}{
		"a context row": {0, "src/jobs/export-job.ts, line 14 (new side)"},
		"a removed row": {4, "src/jobs/export-job.ts, line 17 (old side)"},
		"an added row":  {6, "src/jobs/export-job.ts, line 19 (new side)"},
	} {
		t.Run(name, func(t *testing.T) {
			d := specDiff(t)
			lineOf(t, d, tc.row)["s"] = "const key = '" + token + "';"
			stored, err := checkContent("diff", asJSON(t, d), "Retry", "")
			var ke *kernel.Error
			if !errors.As(err, &ke) || ke.Code != "secret_detected" || stored != nil {
				t.Fatalf("want secret_detected and nothing to store, got %v / %s", err, stored)
			}
			f := ke.Fields[0]
			if f.Code != "github_token" || !strings.Contains(f.Detail, tc.detail) || !strings.Contains(f.Detail, "a GitHub token") {
				t.Fatalf("the rule and where: %+v", f)
			}
			if all := ke.Error() + ke.Hint + asJSON(t, ke.Fields); strings.Contains(all, token) || strings.Contains(all, "aB3dE5gH7j") {
				t.Fatalf("the refusal echoes the value: %s", all)
			}
		})
	}
}

func TestTheRefusalOfADiffIsTheSecretGuardsOwn(t *testing.T) {
	token := "ghp_" + strings.Repeat("aB3dE5gH7j", 3) + "aB3dE5"
	d := specDiff(t)
	lineOf(t, d, 1)["s"] = token
	_, err := checkContent("diff", asJSON(t, d), "Retry", "")
	own := secretguard.CheckDocument("/content", token)
	var a, b *kernel.Error
	if !errors.As(err, &a) || !errors.As(own, &b) {
		t.Fatalf("want two refusals: %v / %v", err, own)
	}
	// The same code and the same advice (the trailing sentences), so a client handles one problem, not two.
	const tail = "Everyone in the org can read the hub, and agents may repeat what they read. If the credential is real, rotate it."
	if a.Code != b.Code || !strings.HasSuffix(a.Hint, tail) || !strings.HasSuffix(b.Hint, tail) || a.Kind != b.Kind {
		t.Fatalf("diff: %+v\nguard: %+v", a, b)
	}
}

func TestADiffsNameAndRationaleAreGuardedToo(t *testing.T) {
	token := "ghp_" + strings.Repeat("aB3dE5gH7j", 3) + "aB3dE5"
	for name, tc := range map[string]struct{ name, rationale string }{"name": {token, ""}, "rationale": {"Retry", "use " + token}} {
		t.Run(name, func(t *testing.T) {
			var ke *kernel.Error
			if _, err := checkContent("diff", asJSON(t, specDiff(t)), tc.name, tc.rationale); !errors.As(err, &ke) || ke.Code != "secret_detected" {
				t.Fatalf("want secret_detected, got %v", err)
			}
		})
	}
}

func TestADesignIsStillCheckedAsHTML(t *testing.T) {
	html := "<html>\n<p>ok</p>\n</html>"
	stored, err := checkContent("design", html, "B", "")
	if err != nil || string(stored) != html {
		t.Fatalf("a design is stored as sent: %q %v", stored, err)
	}
}
