package daemon

import (
	"fmt"
	"regexp"
	"strings"
)

// SignInRecipe is how to recognise that a failed turn's own error text is a sign-in failure (#847) and what to tell the owner:
// data, not code (ADR-0029). The texts follow each harness's own wording; they are matched only against the harness's error text
// (LimitRecipe.ErrorText), never a tool's output.
type SignInRecipe struct {
	// Patterns are case-insensitive regular expressions: error text matching one is a sign-in failure.
	Patterns []string
	// Providers are case-insensitive regular expressions with one group that names the provider whose sign-in failed, when the
	// text says so (pi signs in to several).
	Providers []string
	// Say is the sentence for the owner: %s is the provider's name, "" when the text names none. The hint never holds the
	// harness's own text, so it carries no path and no secret.
	Say func(provider string) string
}

// Hint is the sentence that says what to do about text, or "" when text isn't a sign-in failure.
func (s SignInRecipe) Hint(text string) string {
	if s.Say == nil || !matchesAny(s.Patterns, text) {
		return ""
	}
	provider := ""
	for _, p := range s.Providers {
		if re, err := regexp.Compile(`(?i)` + p); err == nil {
			if m := re.FindStringSubmatch(text); len(m) == 2 {
				provider = strings.ToLower(m[1])
				break
			}
		}
	}
	return s.Say(provider)
}

func matchesAny(patterns []string, text string) bool {
	for _, p := range patterns {
		if re, err := regexp.Compile(`(?i)` + p); err == nil && re.MatchString(text) {
			return true
		}
	}
	return false
}

var (
	// pi words it as `Authentication failed for "anthropic". Credentials may have expired or network is unavailable. Run
	// '/login anthropic' to re-authenticate.`, `No API key found for anthropic.`, and the provider's own refresh error
	// (`Anthropic token refresh request failed …`, `invalid_grant`); an API's 401 is `authentication_error`.
	piSignIn = SignInRecipe{
		Patterns: []string{
			`authentication failed for`, `no api key (?:found )?for`, `token refresh`, `invalid_grant`, `re-authenticate`,
			`authentication_error`, `invalid x-api-key`, `\b401\b`,
		},
		Providers: []string{`authentication failed for "([^"]+)"`, `no api key (?:found )?for ([a-z0-9][a-z0-9_-]*)`, `\b([a-z0-9][a-z0-9_-]*) token refresh`},
		Say: func(provider string) string {
			if provider == "" {
				return "pi's sign-in failed; run `/login` in pi"
			}
			return fmt.Sprintf("pi's sign-in to %s failed; run `/login %s` in pi", provider, provider)
		},
	}
	// Claude Code words it as `Invalid API key · Please run /login`, `Not logged in · Please run /login` and `OAuth token has
	// expired. Please obtain a new token or refresh your existing token.`
	claudeCodeSignIn = SignInRecipe{
		Patterns: []string{
			`please run /login`, `not logged in`, `invalid api key`, `oauth token has (?:expired|been revoked)`, `token (?:has )?expired`,
			`authentication_error`, `invalid x-api-key`, `\b401\b`,
		},
		Say: func(string) string { return "Claude Code's sign-in failed; run `/login` in Claude Code" },
	}
)
