package secretguard

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/problem"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Fixtures are assembled at runtime so no credential-shaped literal ever appears in the source
// (AGENTS.md rule 8; keeps secret scanners quiet once the repo is public).
func fake(prefix string, n int) string {
	const pool = "Zq8Xv2Lm9Tb4Nc7Rw1Ks6Hd3Jf5Gp0Yx"
	var b strings.Builder
	b.WriteString(prefix)
	for i := 0; b.Len() < len(prefix)+n; i++ {
		b.WriteByte(pool[(i*7+3)%len(pool)])
	}
	return b.String()
}

func join(parts ...string) string { return strings.Join(parts, "") }

func TestDetects(t *testing.T) {
	cases := map[string]string{
		"hub_token":             "token " + fake(join("hu", "bt_"), 43),
		"private_key":           join("-----BEGIN ", "RSA PRIVATE KEY-----\nMIIE..."),
		"aws_access_key_id":     "key: " + join("AKIA", "Q3MZ7TBLKX4NR2WH"),
		"aws_secret_access_key": "aws_secret_access_key = " + fake("", 40),
		"github_token":          "use " + fake(join("gh", "p_"), 36) + " for the API",
		"gitlab_token":          fake(join("glp", "at-"), 20),
		"slack_token":           fake(join("xox", "b-"), 24),
		"slack_webhook":         join("https://hooks.", "slack.com/services/") + fake("T", 10) + "/" + fake("B", 10) + "/" + fake("", 24),
		"stripe_key":            fake(join("sk_", "live_"), 24),
		"anthropic_key":         fake(join("sk-", "ant-api03-"), 40),
		"openai_key":            fake(join("sk-", "proj-"), 48),
		"google_api_key":        fake(join("AI", "za"), 35),
		"npm_token":             fake(join("np", "m_"), 36),
		"linear_api_key":        fake(join("lin_", "api_"), 40),
		"jwt":                   join("ey", "J") + fake("", 20) + "." + join("ey", "J") + fake("", 20) + "." + fake("", 20),
		"url_credentials":       "postgres://admin:" + fake("", 16) + "@db.internal:5432/app",
		"bearer_token":          "Authorization: Bearer " + fake("", 32),
		"generic_secret":        "client_secret = \"" + fake("", 24) + "\"",
	}
	for rule, text := range cases {
		fs := Scan(text)
		if len(fs) == 0 {
			t.Errorf("%s: not detected", rule)
			continue
		}
		if fs[0].Rule != rule {
			t.Errorf("%s: detected as %s", rule, fs[0].Rule)
		}
	}
}

func TestAllowsOrdinaryContent(t *testing.T) {
	allowed := []string{
		"Fixed the flaky test in acme/web-app, see ENG-1234 and PR #812.",
		"commit 9f2c4e1b7a3d5f6e8c0b1a2d3e4f5a6b7c8d9e0f",
		"thread msg_01h455vb4pex5vsknk084sn02q by usr_01h455vb4pex5vsknk084sn02r",
		"request 6ad4d4d7-7101-4405-b822-8604a387dd78",
		"HUB_DATABASE_URL=postgres://hub:hub@127.0.0.1:55432/hub?sslmode=disable",
		"AWS docs use " + join("AKIA", "IOSFODNN7EXAMPLE") + " as the example key",
		"api_key: <your-api-key-here>",
		"password = changeme-in-production",
		"token: ${GITHUB_TOKEN}",
		"set the token in your environment, never in the code",
		"secret: xxxxxxxxxxxxxxxxxxxxxxxx",
		"The ghp_ prefix marks GitHub personal access tokens.",
	}
	for _, text := range allowed {
		if fs := Scan(text); len(fs) > 0 {
			t.Errorf("false positive %s in %q", fs[0].Rule, text)
		}
	}
}

func TestPositionIsLineAndColumn(t *testing.T) {
	text := "first line\nsecond: ünïcode " + fake(join("gh", "p_"), 36)
	fs := Scan(text)
	if len(fs) != 1 || fs[0].Line != 2 || fs[0].Column != 17 {
		t.Fatalf("findings = %+v, want line 2 column 17", fs)
	}
}

type posted struct {
	Body  string   `json:"body"`
	Notes []string `json:"notes"`
}

func (posted) EventType() string { return "message.posted" }

func TestGuardRejectsWithFieldsButNeverTheSecret(t *testing.T) {
	secret := fake(join("gh", "p_"), 36)
	err := Guard{}.Check([]eventstore.NewEvent{{Subject: "s", Scope: "org", Data: posted{
		Body:  "all good",
		Notes: []string{"fine", "line one\nuse " + secret},
	}}})

	var ke *kernel.Error
	if !errors.As(err, &ke) || ke.Code != "secret_detected" || ke.Hint == "" {
		t.Fatalf("err = %v", err)
	}
	if len(ke.Fields) != 1 || ke.Fields[0].Field != "/notes/1" || ke.Fields[0].Code != "github_token" ||
		!strings.Contains(ke.Fields[0].Detail, "line 2, column 5") {
		t.Fatalf("fields = %+v", ke.Fields)
	}

	p := problem.FromError(err)
	if p.Status != http.StatusUnprocessableEntity || len(p.Errors) != 1 {
		t.Fatalf("problem = %+v", p)
	}
	for _, s := range []string{err.Error(), ke.Message, ke.Hint, ke.Fields[0].Detail} {
		if strings.Contains(s, secret) || strings.Contains(s, secret[4:20]) {
			t.Fatal("the secret leaked into the error")
		}
	}
}

func TestGuardPassesCleanEvents(t *testing.T) {
	if err := (Guard{}).Check([]eventstore.NewEvent{{Subject: "s", Scope: "org", Data: posted{Body: "hello", Notes: []string{"PR #812"}}}}); err != nil {
		t.Fatal(err)
	}
}

func TestRedactReplacesSecretsAndKeepsTheRest(t *testing.T) {
	token := "ghp_" + strings.Repeat("aB3dE5gH7j", 3) + "aB3dE5"
	got := Redact("Bash: curl -H 'x: " + token + "' https://example.test")
	if strings.Contains(got, token) || !strings.Contains(got, Redacted) || !strings.HasPrefix(got, "Bash: curl -H 'x: ") || !strings.HasSuffix(got, "' https://example.test") {
		t.Fatalf("Redact: %q", got)
	}
	if got := Redact("Bash: make test"); got != "Bash: make test" {
		t.Fatalf("Redact changed text without a secret: %q", got)
	}
	if left := Scan(got); len(left) != 0 {
		t.Fatalf("a secret is left: %+v", left)
	}
}

// A design with a picture or a font inline must not be refused for its base64 payload (ADR-0039 decision 5): the rules that
// judge by entropy skip it, the rule-based ones don't, and everything outside a payload is scanned as ever.
func TestScanDocumentSkipsEntropyInBinaryDataURIsOnly(t *testing.T) {
	looksLikeASecret := "awssecret=" + fake("", 40) // the aws_secret_access_key rule, which judges by entropy
	for _, mime := range []string{"image/png", "image/svg+xml", "font/woff2"} {
		inPayload := `<img src="data:` + mime + `;base64,iVBORw0KGgo` + looksLikeASecret + `">`
		if len(Scan(inPayload)) == 0 {
			t.Fatalf("%s: Scan should find the fixture, or the test proves nothing", mime)
		}
		if fs := ScanDocument(inPayload); len(fs) != 0 {
			t.Errorf("%s: a payload was scanned for entropy: %+v", mime, fs)
		}
	}
	token := fake(join("gh", "p_"), 36)
	if fs := ScanDocument("<img src=\"data:image/png;base64,iVBORw0KGgo/" + token + "\">"); len(fs) != 1 || fs[0].Rule != "github_token" {
		t.Errorf("a rule-based match inside a payload must count: %+v", fs)
	}
	for name, text := range map[string]string{
		"text, not a payload":   "<p>" + looksLikeASecret + "</p>",
		"data:text/html":        `<a href="data:text/html;base64,` + looksLikeASecret + `">`,
		"a script's own string": "<script>const k = '" + looksLikeASecret + "'</script>",
	} {
		if len(ScanDocument(text)) == 0 {
			t.Errorf("%s: not detected", name)
		}
	}
}

func TestCheckDocumentNamesTheLineAndNeverTheSecret(t *testing.T) {
	secret := fake(join("gh", "p_"), 36)
	err := CheckDocument("/content", "<html>\n<body>\n<p>"+secret+"</p>")
	var ke *kernel.Error
	if !errors.As(err, &ke) || ke.Code != "secret_detected" || len(ke.Fields) != 1 || ke.Fields[0].Field != "/content" ||
		!strings.Contains(ke.Fields[0].Detail, "line 3, column 4") {
		t.Fatalf("err = %v", err)
	}
	for _, s := range []string{err.Error(), ke.Message, ke.Hint, ke.Fields[0].Detail} {
		if strings.Contains(s, secret[4:20]) {
			t.Fatal("the secret leaked into the error")
		}
	}
	if err := CheckDocument("/content", "<html><body>hello</body></html>"); err != nil {
		t.Fatal(err)
	}
}
