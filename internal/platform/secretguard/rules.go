package secretguard

import (
	"regexp"
	"strings"
)

// rule detects one kind of secret. When the regexp has a capture group, group 1 is the secret
// (the rest is context) and the placeholder, length and entropy checks apply to it.
type rule struct {
	id          string
	description string
	re          *regexp.Regexp
	minEntropy  float64 // 0 = no entropy check
	minLength   int     // 0 = no length check on the captured secret
}

// rules are curated for what developers and coding agents paste by accident. Provider-specific
// formats first; context-based rules need high entropy so ordinary prose and placeholders pass.
var rules = []rule{
	{id: "hub_token", description: "an AI Hub API token", re: regexp.MustCompile(`\bhubt_[A-Za-z0-9_-]{43}\b`)},
	{id: "private_key", description: "a private key", re: regexp.MustCompile(`-----BEGIN (?:[A-Z0-9]+ )*PRIVATE KEY(?: BLOCK)?-----`)},
	{id: "aws_access_key_id", description: "an AWS access key id", re: regexp.MustCompile(`\b(?:AKIA|ASIA|ABIA|ACCA)[A-Z2-7]{16}\b`)},
	{id: "aws_secret_access_key", description: "an AWS secret access key", re: regexp.MustCompile(`(?i)aws.{0,24}?(?:secret|access).{0,24}?['"=:\s]\s*['"]?([A-Za-z0-9/+=]{40})\b`), minEntropy: 4.0},
	{id: "github_token", description: "a GitHub token", re: regexp.MustCompile(`\b(?:ghp|gho|ghu|ghs|ghr)_[A-Za-z0-9]{36}\b`)},
	{id: "github_fine_grained_token", description: "a GitHub fine-grained token", re: regexp.MustCompile(`\bgithub_pat_[A-Za-z0-9_]{82}\b`)},
	{id: "gitlab_token", description: "a GitLab token", re: regexp.MustCompile(`\bglpat-[A-Za-z0-9_-]{20,}`)},
	{id: "slack_token", description: "a Slack token", re: regexp.MustCompile(`\bxox[abposr]-[A-Za-z0-9-]{10,}`)},
	{id: "slack_webhook", description: "a Slack webhook URL", re: regexp.MustCompile(`https://hooks\.slack\.com/(?:services|workflows)/[A-Za-z0-9/_-]{20,}`)},
	{id: "stripe_key", description: "a Stripe live key", re: regexp.MustCompile(`\b(?:sk|rk)_live_[A-Za-z0-9]{20,}`)},
	{id: "anthropic_key", description: "an Anthropic API key", re: regexp.MustCompile(`\bsk-ant-[A-Za-z0-9_-]{32,}`)},
	{id: "openai_key", description: "an OpenAI API key", re: regexp.MustCompile(`\bsk-(?:proj-|svcacct-|admin-)?[A-Za-z0-9_-]{40,}`)},
	{id: "google_api_key", description: "a Google API key", re: regexp.MustCompile(`\bAIza[0-9A-Za-z_-]{35}\b`)},
	{id: "npm_token", description: "an npm token", re: regexp.MustCompile(`\bnpm_[A-Za-z0-9]{36}\b`)},
	{id: "linear_api_key", description: "a Linear API key", re: regexp.MustCompile(`\blin_api_[A-Za-z0-9]{40}\b`)},
	{id: "sendgrid_key", description: "a SendGrid API key", re: regexp.MustCompile(`\bSG\.[A-Za-z0-9_-]{22}\.[A-Za-z0-9_-]{43}\b`)},
	{id: "jwt", description: "a JSON Web Token", re: regexp.MustCompile(`\beyJ[A-Za-z0-9_-]{10,}\.eyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}`)},
	{id: "url_credentials", description: "a password in a URL", re: regexp.MustCompile(`\b[a-zA-Z][a-zA-Z0-9+.-]*://[^\s:/@]+:([^\s@/]+)@`), minEntropy: 3.0, minLength: 8},
	{id: "bearer_token", description: "a bearer token", re: regexp.MustCompile(`(?i)\bauthorization["']?\s*[:=]\s*["']?bearer\s+([A-Za-z0-9._~+/-]{20,}=*)`), minEntropy: 3.5},
	{id: "generic_secret", description: "a secret assigned to a key, token or password", re: regexp.MustCompile(
		`(?i)\b(?:api[_-]?key|secret(?:[_-]?key)?|access[_-]?key|auth[_-]?token|access[_-]?token|token|passw(?:or)?d|client[_-]?secret)\b["']?\s*[:=]\s*["']?([A-Za-z0-9/+_.=-]{16,})`), minEntropy: 3.5},
}

// placeholders are obviously fake values people use in docs and examples.
var placeholders = []string{"example", "xxxx", "dummy", "placeholder", "changeme", "redacted", "fake", "sample", "your_", "your-", "insert", "replace"}

func isPlaceholder(s string) bool {
	if s == "" {
		return true
	}
	l := strings.ToLower(s)
	for _, p := range placeholders {
		if strings.Contains(l, p) {
			return true
		}
	}
	// A run of one repeated character (e.g. "aaaaaaaa…").
	return strings.Count(l, l[:1]) == len(l)
}
