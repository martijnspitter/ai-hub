// Package seed fills a local hub with a demo organisation (#301), so a reviewer judges a design on a hub with
// something in it. It goes through the public API with the generated client, never SQL, so it stays valid as the
// schema changes. People sign in with dev login (dev-mode hubs only, ADR-0011): no new way in. The agents act with the
// short-lived token of a runner registered for them, the way `hub daemon` does.
//
// It is idempotent. Every write carries a fixed Idempotency-Key, so a second run replays the first one's results
// instead of posting again (the hub remembers keys for 7 days); its credentials (sign-in tokens, runners) are made
// fresh and the previous run's are revoked. Names are neutral (ADR-0003); nothing here looks like a credential
// (ADR-0012), and no token is ever printed or put on a command line.
package seed

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"time"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/daemon"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// Config says which hub to seed and where to report.
type Config struct {
	Server string    // base URL of the hub, e.g. http://127.0.0.1:8080
	Out    io.Writer // progress; nil is silent
}

// Run seeds the hub. When it returns without error the returned Presence keeps the demo agents' runners connected
// (idle, and working) until its Hold is stopped; call Close to revoke what Run created for itself.
func Run(ctx context.Context, cfg Config) (res *Result, err error) {
	if cfg.Out == nil {
		cfg.Out = io.Discard
	}
	s := &seeder{cfg: cfg, ctx: ctx}
	defer func() {
		if r := recover(); r != nil {
			var f failure
			if e, ok := r.(error); ok && errors.As(e, &f) {
				err = f
				res = nil
				s.Close()
				return
			}
			panic(r)
		}
	}()
	s.run()
	return &Result{s: s}, nil
}

// Result is a finished seed. Hold keeps the runners connected; Close revokes the seed's own credentials.
type Result struct{ s *seeder }

// Hold reports the runners' presence every 20 seconds until ctx ends, so the demo's agents stay idle and working
// (a runner nobody hears from for 90 seconds counts as offline), and renews the demo sessions.
func (r *Result) Hold(ctx context.Context) error { return r.s.hold(ctx) }

// Close signs the seed's people out again (revokes their tokens) and removes the runners' token files.
func (r *Result) Close() { r.s.Close() }

type failure struct{ msg string }

func (f failure) Error() string { return f.msg }

type person struct {
	handle string
	name   string
	email  string
	api    *client.ClientWithResponses // the person
	me     client.Me
}

// unit is a person and their agent, whose runner reports `presence`.
type unit struct {
	person
	agent    *client.ClientWithResponses // the agent, on its runner's tokens
	runnerID string
	tokens   *daemon.RunnerTokens
	presence client.RunnerPresence
	sessions []heldSession
}

type heldSession struct {
	id    string
	state client.HoldThreadSessionRequestState
}

type seeder struct {
	cfg  Config
	ctx  context.Context
	base *client.ClientWithResponses
	dir  string // token files of the runners
	// closers revoke the sign-ins.
	closers []func()

	anna, bob, carla *unit
}

const (
	holder   = "hub-daemon@demo-laptop/1"
	runnerNm = "demo laptop (seed)"
	repo     = "github.com/acme/web-app"
)

func (s *seeder) logf(format string, a ...any) { fmt.Fprintf(s.cfg.Out, format+"\n", a...) }

func (s *seeder) fail(format string, a ...any) { panic(failure{fmt.Sprintf(format, a...)}) }

// check fails the seed unless the generated client's response r is 2xx. Bodies of failed calls are problem+json: a
// code and a hint, no credentials.
func (s *seeder) check(op string, r any, err error) {
	if err != nil {
		s.fail("%s: %v", op, err)
	}
	v := reflect.ValueOf(r).Elem()
	hr, _ := v.FieldByName("HTTPResponse").Interface().(*http.Response)
	if hr == nil {
		s.fail("%s: no response", op)
	}
	if hr.StatusCode < 200 || hr.StatusCode > 299 {
		s.fail("%s: %d %s", op, hr.StatusCode, v.FieldByName("Body").Bytes())
	}
}

func key(name string) client.IdempotencyKey { return "seed-v1-" + name }

func ptr[T any](v T) *T { return &v }

func (s *seeder) newClient(creds client.Credentials) *client.ClientWithResponses {
	c, err := client.NewClientWithResponses(s.cfg.Server+"/v1", client.WithCredentials(creds))
	if err != nil {
		s.fail("client: %v", err)
	}
	return c
}

func (s *seeder) run() {
	ctx := s.ctx
	s.base = s.newClient(client.Credentials{})
	info, err := s.base.GetServerInfoWithResponse(ctx)
	s.check("get_server_info", info, err)
	if !info.JSON200.Dev {
		s.fail("this hub isn't in dev mode: the seed signs people in with dev login, which only a dev-mode hub allows (make dev)")
	}
	dir, err := os.MkdirTemp("", "ai-hub-seed-")
	if err != nil {
		s.fail("temp dir: %v", err)
	}
	s.dir = dir

	s.logf("people and their agents")
	s.anna = s.newUnit("anna", "Anna", "anna@acme.test", client.RunnerPresenceWorking, "claude-code", "#128 retry backoff")
	s.bob = s.newUnit("bob", "Bob", "bob@acme.test", client.RunnerPresenceIdle, "pi", "#131 flaky checkout test")
	s.carla = s.newPerson("carla", "Carla", "carla@acme.test")
	s.profiles()

	s.logf("channels and threads")
	web := s.channel(s.anna.api, "web-app", "acme/web-app: day-to-day")
	design := s.channel(s.anna.api, "design", "How the product looks and feels")
	releases := s.channel(s.bob.api, "releases", "What ships when")
	for _, u := range []*unit{s.bob, s.carla} {
		s.join(u, web)
		s.join(u, design)
	}
	s.join(s.carla, releases)
	s.join(s.anna, releases)

	retry := s.retryThread(web)
	s.shortThreads(web, design, releases)
	s.cardThreads(web)

	s.logf("direct conversations")
	s.directs()

	s.logf("asks and handoffs")
	s.asks(web)
	handoff := s.handoff(web)

	s.logf("tasks")
	s.tasks(web, retry, handoff)

	s.logf("sessions and a swarm")
	s.sessionsAndSwarm(retry, handoff)

	s.report()
	s.logf("seeded: Anna, Bob and Carla (dev login), channels #web-app #design #releases")
}

// --- people ---

func (s *seeder) newPerson(handle, name, email string) *unit {
	r, err := s.base.CreateDevTokenWithResponse(s.ctx, client.DevTokenRequest{Email: openapi_types.Email(email), DisplayName: &name})
	s.check("sign in "+handle, r, err)
	c := s.newClient(client.Credentials{Token: r.JSON201.Token})
	s.closers = append(s.closers, func() { _, _ = c.RevokeCurrentTokenWithResponse(context.WithoutCancel(s.ctx)) })
	return &unit{person: person{handle: handle, name: name, email: email, api: c, me: r.JSON201.Me}}
}

// newUnit signs the person in and registers a runner for their agent, replacing the one an earlier seed made.
func (s *seeder) newUnit(handle, name, email string, presence client.RunnerPresence, harness, label string) *unit {
	u := s.newPerson(handle, name, email)
	u.presence = presence

	list, err := u.api.ListRunnersWithResponse(s.ctx, &client.ListRunnersParams{})
	s.check("list_runners "+handle, list, err)
	for _, r := range list.JSON200.Data {
		if r.Name == runnerNm {
			rv, err := u.api.RevokeRunnerWithResponse(s.ctx, r.Id)
			s.check("revoke_runner "+handle, rv, err)
		}
	}
	// The runner's key lives for this run only: it is never stored or printed.
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		s.fail("runner key: %v", err)
	}
	reg, err := u.api.RegisterRunnerWithResponse(s.ctx, &client.RegisterRunnerParams{IdempotencyKey: randomKey()},
		client.RegisterRunnerRequest{Name: ptr(runnerNm), PublicKey: base64.RawURLEncoding.EncodeToString(pub)})
	s.check("register_runner "+handle, reg, err)
	u.runnerID = reg.JSON201.Id

	info, err := s.base.GetServerInfoWithResponse(s.ctx)
	s.check("get_server_info", info, err)
	file := filepath.Join(s.dir, handle+"-agent-token")
	u.tokens = daemon.NewRunnerTokens(daemon.RunnerKey{RunnerID: u.runnerID, InstanceID: info.JSON200.InstanceId.String(), PrivateKey: priv}, s.base, file)
	u.agent = s.newClient(client.Credentials{TokenSource: u.tokens.Token, Harness: harness, Label: label})
	s.reportRunner(u)
	return u
}

func (s *seeder) reportRunner(u *unit) {
	r, err := u.agent.ReportRunnerStatusWithResponse(s.ctx, &client.ReportRunnerStatusParams{IdempotencyKey: randomKey()},
		client.RunnerStatusRequest{Presence: u.presence, Harnesses: &[]string{"claude-code", "pi"}, Repos: &[]string{repo}})
	s.check("report_runner_status "+u.handle, r, err)
}

func randomKey() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func (s *seeder) profiles() {
	for _, c := range []struct {
		u    *unit
		desc string
		tags []string
	}{
		{s.anna, "Backend work on acme/web-app: the sync job, retries and migrations.", []string{"backend", "go"}},
		{s.bob, "Frontend and tests on acme/web-app: checkout, forms, flaky tests.", []string{"frontend", "testing"}},
	} {
		r, err := c.u.api.SetAgentProfileWithResponse(s.ctx, &client.SetAgentProfileParams{IdempotencyKey: key("profile-" + c.u.handle)},
			client.SetAgentProfileRequest{Description: &c.desc, Tags: &c.tags})
		s.check("set_agent_profile "+c.u.handle, r, err)
	}
}

// Close revokes the sign-ins the seed made and removes the runners' token files.
func (s *seeder) Close() {
	for _, c := range s.closers {
		c()
	}
	s.closers = nil
	if s.dir != "" {
		_ = os.RemoveAll(s.dir)
		s.dir = ""
	}
}

// --- hold ---

func (s *seeder) report() {
	for _, u := range []*unit{s.anna, s.bob} {
		s.reportRunner(u)
	}
}

func (s *seeder) hold(ctx context.Context) (err error) {
	defer func() {
		if r := recover(); r != nil {
			var f failure
			if e, ok := r.(error); ok && errors.As(e, &f) {
				err = f
				return
			}
			panic(r)
		}
	}()
	t := time.NewTicker(20 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			// The runners go offline by themselves 90 seconds later, which is what they are.
			return nil
		case <-t.C:
			s.ctx = ctx
			s.report()
			for _, u := range []*unit{s.anna, s.bob} {
				for _, hs := range u.sessions {
					r, err := u.agent.HoldThreadSessionWithResponse(ctx, hs.id, &client.HoldThreadSessionParams{IdempotencyKey: randomKey()},
						client.HoldThreadSessionRequest{Holder: holder, State: hs.state, HoldSeconds: ptr(120)})
					s.check("hold_thread_session", r, err)
				}
			}
		}
	}
}
