package cli

import (
	"context"
	"fmt"
	"strings"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

const defaultServer = "http://127.0.0.1:8080"

// serverURL resolves the hub base URL: --server, then $HUB_SERVER, then the hub `hub login --server` saved as this
// machine's default (defaultserver.go), then the local default. Every command resolves it here, `hub daemon` included.
func serverURL(getenv func(string) string, flag string) string {
	if flag != "" {
		return strings.TrimRight(flag, "/")
	}
	if v := getenv("HUB_SERVER"); v != "" {
		return strings.TrimRight(v, "/")
	}
	if v := savedServer(getenv); v != "" {
		return v
	}
	return defaultServer
}

// session is an API client for one server, with the caller's credentials and provenance headers.
type session struct {
	server string
	api    *client.ClientWithResponses
	token  string
}

// newSession builds a client. The token decides who it acts as (ADR-0027). It comes from $HUB_TOKEN, else the file
// $HUB_TOKEN_FILE (agents get an agent token in one of these), else the person token `hub login` stored.
// Every request says which API version this CLI speaks, so an incompatible hub refuses it (exit code 12) before
// anything runs, and a CLI older than the hub warns once.
func newSession(opts *options) (*session, error) {
	return openSession(opts, true)
}

// openSession is newSession; without versioned, requests don't say which API version this CLI speaks, so even an
// incompatible hub answers them (hub logout must always work).
func openSession(opts *options, versioned bool) (*session, error) {
	if opts.sys.env("HUB_AS") != "" {
		// Without HUB_TOKEN, an agent following old instructions would act as its owner.
		return nil, &exitError{
			code: ExitUsage, msg: "HUB_AS was removed: the token decides who you act as (ADR-0027)",
			hint: "unset HUB_AS. Agents use the agent token their owner gave them (HUB_TOKEN or HUB_TOKEN_FILE; the owner runs hub agent token)",
		}
	}
	ctx := context.Background()
	server := serverURL(opts.sys.env, opts.server)
	token := opts.sys.env("HUB_TOKEN")
	var err error
	if token == "" && opts.sys.env("HUB_TOKEN_FILE") != "" {
		token, err = tokenFromFile(opts.sys.env("HUB_TOKEN_FILE"))
	} else if token == "" {
		token, err = loginToken(ctx, opts.sys, server)
	}
	if err != nil {
		return nil, err
	}
	return openSessionOf(opts, server, client.Credentials{
		Token: token, Harness: opts.sys.env("HUB_HARNESS"), Label: opts.sys.env("HUB_SESSION_LABEL"), Repo: opts.sys.env("HUB_REPO"),
	}, versioned)
}

// openSessionOf builds a client for server with creds; versioned as for openSession.
func openSessionOf(opts *options, server string, creds client.Credentials, versioned bool) (*session, error) {
	clientOpts := []client.ClientOption{client.WithCredentials(creds)}
	if versioned {
		versionOpt, err := versionOption(opts)
		if err != nil {
			return nil, err
		}
		clientOpts = append(clientOpts, versionOpt)
	}
	api, err := client.NewClientWithResponses(server+"/v1", clientOpts...)
	if err != nil {
		return nil, &exitError{code: ExitUsage, msg: err.Error()}
	}
	return &session{server: server, api: api, token: creds.Token}, nil
}

// versionOption makes a client send this CLI's API version and warn when the hub is newer.
func versionOption(opts *options) (client.ClientOption, error) {
	v, err := opts.sys.versions()
	if err != nil {
		return nil, err
	}
	return client.WithClientVersion(v.clientVersion(), warnWhenOlder(v, opts.stderr)), nil
}

func unreachable(server string, err error) error {
	return &exitError{
		code: ExitUnavailable, msg: "cannot reach hub at " + server + ": " + err.Error(),
		hint: "start one with `make dev`, pass --server, set HUB_SERVER, or sign in once with `hub login --server <url>` to make a hub your default",
	}
}

// problemError turns an API problem into a CLI error with a stable exit code and the API's hint.
func problemError(p *client.Problem, status int) error {
	if p == nil {
		return &exitError{code: ExitError, msg: fmt.Sprintf("unexpected response status %d", status)}
	}
	msg := p.Title + " (" + p.Code + ")"
	if p.Detail != nil && *p.Detail != "" {
		msg += ": " + *p.Detail
	}
	if p.Errors != nil {
		for _, e := range *p.Errors {
			msg += "\n  " + e.Field + ": " + e.Detail
		}
	}
	hint := ""
	if p.Hint != nil {
		hint = *p.Hint
	}
	if p.Code == "client_incompatible" {
		// The way out is always a CLI that matches the hub; the server's hint says which version.
		hint = strings.TrimSpace(hint + " Run `hub update` to install the latest hub CLI.")
	}
	return &exitError{code: exitCodeFor(p), msg: msg, hint: hint}
}

func exitCodeFor(p *client.Problem) int {
	if code, ok := artifactProblems[p.Code]; ok {
		return code
	}
	switch {
	case p.Code == "secret_detected":
		return ExitSecretDetected
	case p.Code == "client_incompatible":
		return ExitIncompatible
	case p.Code == "rate_limited":
		return ExitRateLimited
	case p.Code == "schedule_too_soon" || p.Code == "schedule_too_far" || p.Code == "schedule_cannot_answer_ask":
		return ExitUsage // send later (#309): a time or a reply the hub can't schedule; the hint says what to pass instead
	case p.Code == "agent_loop_limit" || p.Code == "agent_budget_exceeded":
		return ExitForbidden // the loop guard (#95): stop, a person's message lets agents answer again
	case p.Status == client.StatusUnauthorized:
		return ExitUnauthenticated
	case p.Status == client.StatusForbidden:
		return ExitForbidden
	case p.Status == client.StatusNotFound:
		return ExitNotFound
	case p.Status == client.StatusConflict || p.Status == client.StatusPreconditionFailed:
		return ExitConflict
	default:
		return ExitError
	}
}

// trigger is the message a woken session reacts to: hub daemon sets HUB_TRIGGER, and writes send it as Hub-Trigger
// so the loop guard can count (#95). nil without one.
func trigger(sys system) *string {
	if t := sys.env("HUB_TRIGGER"); t != "" {
		return &t
	}
	return nil
}

// checkBody is the one place a response is turned into an error: err (the call failed) is "cannot reach hub", and a
// response without a parsed 2xx body is the API's problem. resp is a pointer to a generated *WithResponse.
func checkBody(server string, resp any, err error) error {
	if err != nil {
		return unreachable(server, err)
	}
	if !client.HasBody(resp) {
		return problemOfResponse(resp)
	}
	return nil
}

// checkStatus is checkBody for operations that answer with a status and no body (204).
func checkStatus(server string, resp interface{ StatusCode() int }, err error, want int) error {
	if err != nil {
		return unreachable(server, err)
	}
	if resp.StatusCode() != want {
		return problemOfResponse(resp)
	}
	return nil
}

func problemOfResponse(resp any) error {
	p, status := client.ProblemOf(resp)
	return problemError(p, status)
}

// listAll follows a cursor-paged list to its end. page fetches the page after the given cursor (nil for the first)
// and returns its items and the next cursor (nil on the last page).
func listAll[T any](page func(after *string) (data []T, next *string, err error)) ([]T, error) {
	var all []T
	var after *string
	for {
		data, next, err := page(after)
		if err != nil {
			return nil, err
		}
		all = append(all, data...)
		if next == nil {
			return all, nil
		}
		after = next
	}
}
