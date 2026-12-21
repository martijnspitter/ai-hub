// Package app implements the identity use cases: sign in (dev login, web and device sign-in through a login
// provider), tokens, and looking people and agents up.
package app

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// TokenPrefix marks hub API tokens so the secret guard (and people) recognise them.
const TokenPrefix = "hubt_"

// TokenTTL is how long an API token stays valid.
const TokenTTL = 90 * 24 * time.Hour

// Service is the identity module's application service.
type Service struct {
	events *eventstore.Store
	pool   *pgxpool.Pool
	q      *store.Queries
	clock  kernel.Clock
	allow  domain.AllowList // the environment's (WithAllowList); the database's is the Org's (ADR-0035)
	dev    bool

	hubURL, release string // this hub's public URL and release version, "" for none (WithHub)

	instanceID  string               // the audience of runner assertions (WithInstanceID)
	sessionLive auth.SessionLiveness // whether a session token's session still lives (WithSessionLiveness)
}

// Option configures the service.
type Option func(*Service)

// WithAllowList restricts who may sign in from the environment (ADR-0011). When it is set it wins over the list an
// admin keeps in the database (ADR-0035).
func WithAllowList(a domain.AllowList) Option { return func(s *Service) { s.allow = a } }

// WithDev says the hub runs in dev mode: an empty allow-list is fine there.
func WithDev(dev bool) Option { return func(s *Service) { s.dev = dev } }

// New creates the service.
func New(events *eventstore.Store, pool *pgxpool.Pool, clock kernel.Clock, opts ...Option) *Service {
	if clock == nil {
		clock = kernel.SystemClock{}
	}
	s := &Service{events: events, pool: pool, q: store.New(pool), clock: clock}
	for _, o := range opts {
		o(s)
	}
	return s
}

// SignIn signs a person in with a login identity, if the allow-list admits it, and returns them. Their first
// sign-in creates them and their personal agent; a new login with the verified email of someone who already joined
// is linked to that person (ADR-0005: one person, one agent, however they sign in).
func (s *Service) SignIn(ctx context.Context, id domain.ProviderIdentity) (store.User, error) {
	allow, err := s.EffectiveAllowList(ctx)
	if err != nil {
		return store.User{}, err
	}
	if err := allow.Admit(id); err != nil {
		return store.User{}, err
	}
	email := domain.NormalizeEmail(id.Email)
	ids := domain.NewIDs{UserID: kernel.NewID("usr"), AgentID: kernel.NewID("agt")}
	// The actor is whoever the sign-in turns out to be: the person who has this email, or the new one.
	actor := ids.UserID
	if owner, err := s.q.UserByEmail(ctx, email); err == nil {
		actor = owner.ID
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return store.User{}, err
	}
	// Signing in is the person themselves, vouched for by the login provider: it never comes with an agent token.
	via := eventstore.Via{Credential: string(auth.CredentialPerson)}
	out, err := eventstore.Execute(ctx, s.events, eventstore.Command{ActorID: actor, Via: via, Operation: "sign_in"},
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
			q := store.New(tx)
			existing, err := q.UserByLogin(ctx, store.UserByLoginParams{Provider: id.Provider, Subject: id.Subject})
			switch {
			case err == nil:
				state := domain.JoinState{AlreadyJoined: true, Deactivated: existing.DeactivatedAt != nil}
				events, err := domain.Join(state, id, ids)
				return eventstore.Decision[string]{Events: identityEvents(events), Result: existing.ID}, err
			case !errors.Is(err, pgx.ErrNoRows):
				return eventstore.Decision[string]{}, err
			}
			state := domain.JoinState{TakenHandles: map[string]bool{}}
			if owner, err := q.UserByEmail(ctx, email); err == nil {
				state.EmailOwner = owner.ID
				state.Deactivated = owner.DeactivatedAt != nil
			} else if !errors.Is(err, pgx.ErrNoRows) {
				return eventstore.Decision[string]{}, err
			}
			n, err := q.CountUsers(ctx)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			state.FirstUser = n == 0
			taken, err := q.HandlesLike(ctx, domain.PreferredHandle(id))
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			for _, h := range taken {
				state.TakenHandles[h] = true
			}
			events, err := domain.Join(state, id, ids)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			user := ids.UserID
			if state.EmailOwner != "" {
				user = state.EmailOwner
			}
			return eventstore.Decision[string]{Events: identityEvents(events), Result: user}, nil
		})
	if err != nil {
		return store.User{}, err
	}
	return s.q.UserByID(ctx, out.Result)
}

func identityEvents(events []kernel.Event) []eventstore.NewEvent {
	out := make([]eventstore.NewEvent, len(events))
	for i, e := range events {
		subject := ""
		switch ev := e.(type) {
		case domain.RunnerRevoked:
			out[i] = runnerEvent(ev)
			continue
		case domain.UserJoined:
			subject = "user:" + ev.UserID
		case domain.LoginLinked:
			subject = "user:" + ev.UserID
		case domain.UserDeactivated:
			subject = "user:" + ev.UserID
		case domain.UserReactivated:
			subject = "user:" + ev.UserID
		case domain.UserProfileUpdated:
			subject = "user:" + ev.UserID
		case domain.UserRoleChanged:
			subject = "user:" + ev.UserID
		case domain.TokensRevoked:
			subject = "user:" + ev.UserID
		case domain.AgentRegistered:
			subject = "agent:" + ev.AgentID
		case domain.OrgNamed:
			subject = "org"
		case domain.OrgAllowListChanged:
			// The allow-list holds emails, which only admins read (ADR-0035 decisions 5, 7 and 9): no member's and no
			// agent's stream carries it. The admin audit log reads by type, so it still lists it.
			out[i] = eventstore.NewEvent{Subject: "org", Scope: domain.ScopeAdmins, Data: e}
			continue
		case domain.RepoAdded:
			subject = "repo:" + ev.RepoID
		case domain.RepoRemoved:
			subject = "repo:" + ev.RepoID
		}
		out[i] = eventstore.NewEvent{Subject: subject, Scope: "org", Data: e}
	}
	return out
}

// Token kinds (api_tokens.kind): the token alone decides the actor (ADR-0027).
const (
	tokenKindPerson = string(auth.CredentialPerson)
	tokenKindAgent  = string(auth.CredentialAgent)
)

// IssueToken creates a person token for the user, after they signed in. The plaintext is returned once; only its
// hash is stored.
func (s *Service) IssueToken(ctx context.Context, userID, name string) (string, time.Time, error) {
	// Signing in is the person themselves (like SignIn): the command never comes with an agent token.
	cmd := eventstore.Command{ActorID: userID, Via: eventstore.Via{Credential: string(auth.CredentialPerson)}, Operation: "create_token"}
	issued, err := s.issue(ctx, cmd, userID, nil, name, "API token")
	return issued.Token, issued.ExpiresAt, err
}

// HasCLIToken reports whether the person ever signed in with `hub login` (the onboarding checklist, #260). Tokens
// are credentials, not events, so this reads them where they live; the name is how the CLI labels its tokens.
func (s *Service) HasCLIToken(ctx context.Context, userID string) (bool, error) {
	return s.q.HasCLIToken(ctx, userID)
}

// IssuedToken is a token just issued: the plaintext is in Token, shown once.
type IssuedToken struct {
	Token     string
	ID        string
	Name      string
	ExpiresAt time.Time
}

// AgentToken is an agent token just issued, and the agent it acts as.
type AgentToken struct {
	IssuedToken
	Agent store.Agent
}

// IssueAgentToken creates a token that acts only as the actor's personal agent, never as the person (ADR-0027).
// Owner-only: the caller must have checked that a came with a person token (auth.RequirePerson).
func (s *Service) IssueAgentToken(ctx context.Context, a auth.Actor, name string) (AgentToken, error) {
	agent, err := s.q.PersonalAgentOf(ctx, &a.UserID)
	if err != nil {
		return AgentToken{}, fmt.Errorf("personal agent of %s: %w", a.UserID, err)
	}
	issued, err := s.issue(ctx, a.Command("create_agent_token", "", ""), a.UserID, &agent.ID, name, "agent token")
	if err != nil {
		return AgentToken{}, err
	}
	return AgentToken{IssuedToken: issued, Agent: agent}, nil
}

// issue stores a new token for the user: a person token, or with agentID an agent token, and appends token.issued in
// the same transaction.
func (s *Service) issue(ctx context.Context, cmd eventstore.Command, userID string, agentID *string, name, defaultName string) (IssuedToken, error) {
	token, hash, err := newToken()
	if err != nil {
		return IssuedToken{}, err
	}
	kind := tokenKindPerson
	if agentID != nil {
		kind = tokenKindAgent
	}
	out := IssuedToken{
		Token: token, ID: kernel.NewID("tok"),
		Name: strings.TrimSpace(name), ExpiresAt: s.clock.Now().Add(TokenTTL),
	}
	if out.Name == "" {
		out.Name = defaultName
	}
	ledger := domain.TokenKindPerson
	if agentID != nil {
		ledger = domain.TokenKindAgent
	}
	_, err = eventstore.Execute(ctx, s.events, cmd, func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
		err := store.New(tx).InsertToken(ctx, store.InsertTokenParams{
			ID: out.ID, UserID: userID, Kind: kind, AgentID: agentID, TokenHash: hash, Name: out.Name, ExpiresAt: out.ExpiresAt,
		})
		if err != nil {
			return eventstore.Decision[string]{}, fmt.Errorf("store token: %w", err)
		}
		ev := domain.TokenIssued{TokenID: out.ID, Kind: ledger, UserID: userID, Name: out.Name, ExpiresAt: out.ExpiresAt}
		if agentID != nil {
			ev.AgentID = *agentID
		}
		return eventstore.Decision[string]{Events: []eventstore.NewEvent{tokenEvent(ev)}, Result: out.ID}, nil
	})
	if err != nil {
		return IssuedToken{}, err
	}
	return out, nil
}

// newToken makes a new API token and the hash it is stored by.
func newToken() (token, hash string, err error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", "", err
	}
	token = TokenPrefix + base64.RawURLEncoding.EncodeToString(raw)
	return token, hashToken(token), nil
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// ErrInvalidToken is returned for unknown, expired or revoked tokens.
var ErrInvalidToken = kernel.Unauthenticated("invalid_token",
	"the API token is invalid, expired or revoked",
	"Sign in again with `hub login`.")

// Authenticate resolves a token to its actor: a person token to the person, an agent token to their personal agent.
// Nothing else in the request can change that (ADR-0027).
func (s *Service) Authenticate(ctx context.Context, token, harness, label, repo string) (auth.Actor, error) {
	if !strings.HasPrefix(token, TokenPrefix) {
		return auth.Actor{}, ErrInvalidToken
	}
	t, err := s.q.ActiveTokenByHash(ctx, hashToken(token))
	if errors.Is(err, pgx.ErrNoRows) {
		return auth.Actor{}, ErrInvalidToken
	}
	if err != nil {
		return auth.Actor{}, err
	}
	if t.Scope != nil { // a session token dies with its session (ADR-0034 decision 8): the same 401 as a revoked token
		if alive, err := s.sessionAlive(ctx, t); err != nil {
			return auth.Actor{}, err
		} else if !alive {
			return auth.Actor{}, ErrInvalidToken
		}
	}
	if err := s.q.TouchToken(ctx, t.ID); err != nil {
		return auth.Actor{}, err
	}
	a := auth.Actor{UserID: t.UserID, TokenID: t.ID, Harness: harness, Label: label, Repo: repo}
	if t.Scope != nil { // a session token: `via` is the token's own, the advisory headers are ignored (ADR-0034 decision 9)
		a.Harness, a.Label, a.Repo = deref(t.Harness), deref(t.Label), deref(t.Repo)
	}
	if t.RunnerID != nil {
		a.RunnerID = *t.RunnerID
	}
	if t.Scope == nil { // a session token's repo is the one checked at mint
		if err := s.checkRepo(ctx, a); err != nil {
			return auth.Actor{}, err
		}
	}
	switch {
	case t.Kind == tokenKindPerson && t.AgentID == nil:
		a.Kind, a.ID, a.Credential = auth.KindUser, t.UserID, auth.CredentialPerson
	case t.Kind == tokenKindAgent && t.AgentID != nil:
		a.Kind, a.ID, a.Credential = auth.KindAgent, *t.AgentID, auth.CredentialAgent
	default:
		return auth.Actor{}, fmt.Errorf("token %s has unknown kind %q", t.ID, t.Kind)
	}
	if t.Scope != nil { // a session token (ADR-0034): its scope is the row's, never the request's
		scope, ok := auth.ParseSessionScope(*t.Scope)
		if !ok || a.Credential != auth.CredentialAgent {
			return auth.Actor{}, fmt.Errorf("token %s has an invalid session scope %q", t.ID, *t.Scope)
		}
		a.Session = &auth.Session{Scope: scope, ThreadID: deref(t.ThreadID), TriggerIDs: triggerActors(t), SessionID: deref(t.SessionID), Mode: deref(t.Mode), Harness: deref(t.Harness), Repo: deref(t.Repo), Label: deref(t.Label)}
	}
	return a, nil
}

// ErrInvalidRepo refuses a Hub-Repo header that isn't a normalised remote, or, with a runner's token, isn't one of
// the repos that runner reported: the hub records it as the repo a session works in (via.repo, #139).
var ErrInvalidRepo = kernel.Invalid("invalid_repo", "Hub-Repo must be a normalised git remote your runner reported",
	"Send e.g. github.com/acme/web-app (never a local path, ADR-0013); with a runner's token, one of the repos it reports (hub daemon reports its --workdir's remotes).")

// checkRepo checks the Hub-Repo a request reports: well-formed, and with a runner's token one of its repos.
func (s *Service) checkRepo(ctx context.Context, a auth.Actor) error {
	if a.Repo == "" {
		return nil
	}
	if !kernel.ValidRepo(a.Repo) {
		return ErrInvalidRepo
	}
	if a.RunnerID == "" {
		return nil
	}
	repos, err := s.RunnerRepos(ctx, a.RunnerID)
	if err != nil {
		return err
	}
	serves, err := s.RunnerServes(ctx, a.RunnerID) // a repo it will clone at the first wake counts (#603)
	if err != nil {
		return err
	}
	if !slices.Contains(repos, a.Repo) && !slices.Contains(serves, a.Repo) {
		return ErrInvalidRepo
	}
	return nil
}

// TokenWorks reports whether the token still works: not revoked or expired, and its person not deactivated.
// Long-lived requests (the event stream) check it again while they run.
func (s *Service) TokenWorks(ctx context.Context, tokenID string) (bool, error) {
	return s.q.TokenWorks(ctx, tokenID)
}

// ErrActAsRemoved is returned for requests that still ask to act as someone (ADR-0027).
var ErrActAsRemoved = kernel.Invalid("act_as_removed",
	"the Hub-Act-As header was removed: the token alone decides who a request acts as",
	"To act as your agent, use an agent token: your owner runs `hub agent token` and gives it to you as HUB_TOKEN. "+
		"Drop Hub-Act-As (and HUB_AS / --as in the CLI).")

// RevokeToken revokes the token behind the actor.
func (s *Service) RevokeToken(ctx context.Context, a auth.Actor) error {
	return s.revokeToken(ctx, a.Command("revoke_token", "", ""), domain.RevokedSignedOut,
		func(ctx context.Context, q *store.Queries) (store.ApiToken, error) {
			return q.RevokeToken(ctx, a.TokenID)
		})
}

// ErrTokenNotFound is returned for tokens that don't exist or aren't the caller's.
var ErrTokenNotFound = kernel.NotFound("token_not_found", "you have no token with this id",
	"List your tokens with `hub tokens` (GET /v1/auth/tokens).")

// RevokeTokenOf revokes one of the actor's person's tokens by id. Owner-only (auth.RequirePerson). Revoking a
// revoked token is a no-op.
func (s *Service) RevokeTokenOf(ctx context.Context, a auth.Actor, tokenID string) error {
	t, err := s.q.TokenOfUser(ctx, store.TokenOfUserParams{ID: tokenID, UserID: a.UserID})
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrTokenNotFound
	}
	if err != nil {
		return err
	}
	return s.revokeToken(ctx, a.Command("revoke_token_of", "", ""), domain.RevokedByOwner,
		func(ctx context.Context, q *store.Queries) (store.ApiToken, error) { return q.RevokeToken(ctx, t.ID) })
}

// ListTokens returns a page of the actor's person's active tokens after the cursor (a token id), oldest first.
// Owner-only (auth.RequirePerson).
func (s *Service) ListTokens(ctx context.Context, a auth.Actor, after string, limit int) ([]store.ApiToken, string, error) {
	rows, err := s.q.ActiveTokensOfUser(ctx, store.ActiveTokensOfUserParams{UserID: a.UserID, After: after, MaxRows: int32(limit + 1)})
	if err != nil {
		return nil, "", err
	}
	next := ""
	if len(rows) > limit {
		rows = rows[:limit]
		next = rows[len(rows)-1].ID
	}
	return rows, next, nil
}

// RevokeTokenValue revokes a token by its plaintext (e.g. a web session cookie). Unknown tokens are a no-op.
func (s *Service) RevokeTokenValue(ctx context.Context, token string) error {
	t, err := s.q.TokenByHashAny(ctx, hashToken(token))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	// Signing out of the web is the person themselves.
	cmd := eventstore.Command{ActorID: t.UserID, Via: eventstore.Via{Credential: string(auth.CredentialPerson)}, Operation: "sign_out"}
	return s.revokeToken(ctx, cmd, domain.RevokedSignedOut,
		func(ctx context.Context, q *store.Queries) (store.ApiToken, error) {
			return q.RevokeTokenByHash(ctx, hashToken(token))
		})
}

// revokeToken ends one token and appends token.revoked in the same transaction. A token that ended already (or is
// unknown) changes nothing and writes nothing.
func (s *Service) revokeToken(ctx context.Context, cmd eventstore.Command, reason string,
	revoke func(ctx context.Context, q *store.Queries) (store.ApiToken, error),
) error {
	_, err := eventstore.Execute(ctx, s.events, cmd, func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
		t, err := revoke(ctx, store.New(tx))
		if errors.Is(err, pgx.ErrNoRows) {
			return eventstore.Decision[string]{}, nil
		}
		if err != nil {
			return eventstore.Decision[string]{}, err
		}
		return eventstore.Decision[string]{Events: []eventstore.NewEvent{tokenEvent(tokenRevokedOf(t, reason))}}, nil
	})
	return err
}

// Me is the signed-in person, their agent and who the request acts as.
type Me struct {
	User    store.User
	Agent   store.Agent
	ActorID string
}

// Me loads the identity behind the actor.
func (s *Service) Me(ctx context.Context, a auth.Actor) (Me, error) {
	u, err := s.q.UserByID(ctx, a.UserID)
	if err != nil {
		return Me{}, err
	}
	agent, err := s.q.PersonalAgentOf(ctx, &u.ID)
	if err != nil {
		return Me{}, err
	}
	return Me{User: u, Agent: agent, ActorID: a.ID}, nil
}

// ErrAdminRequired is returned when someone other than an admin tries to run the hub.
var ErrAdminRequired = kernel.Forbidden("admin_required", "only an admin of this hub, acting as themselves, can do this",
	"Ask an admin of this hub to do it. Agents never administer the hub, not even for their owner (ADR-0027).")

// RequireAdmin returns nil if the actor is a person with the admin role, acting as themselves.
func (s *Service) RequireAdmin(ctx context.Context, a auth.Actor) error {
	admin, err := s.IsAdmin(ctx, a)
	if err != nil {
		return err
	}
	if !admin {
		return ErrAdminRequired
	}
	return nil
}

// IsAdmin reports whether the actor is a person with the admin role, acting as themselves (never their agent).
func (s *Service) IsAdmin(ctx context.Context, a auth.Actor) (bool, error) {
	if a.Kind != auth.KindUser || a.Credential != auth.CredentialPerson {
		return false, nil
	}
	u, err := s.q.UserByID(ctx, a.UserID)
	if err != nil {
		return false, err
	}
	return u.Role == domain.RoleAdmin, nil
}

// CanSeeScope reports whether a may see events with the "admins" scope (domain.ScopeAdmins, #860): an admin with a
// person token, exactly who may call get_org_settings (ADR-0035 decision 5). Their agent may not (ADR-0027). It says no
// to every other scope; the event stream combines it with the other modules' hooks.
func (s *Service) CanSeeScope(ctx context.Context, a auth.Actor, scope string) (bool, error) {
	if scope != domain.ScopeAdmins {
		return false, nil
	}
	return s.IsAdmin(ctx, a)
}

// ReadScope is the scope an identity event is read under (domain.ReadScope); the event stream asks it for every
// event, so a stored event follows today's visibility rule, not the one in force when it was written.
func ReadScope(eventType, stored string) string { return domain.ReadScope(eventType, stored) }

// ListUsers returns a page of people after the cursor (a user id), oldest first.
func (s *Service) ListUsers(ctx context.Context, after string, limit int) ([]store.User, string, error) {
	rows, err := s.q.ListUsers(ctx, store.ListUsersParams{After: after, MaxRows: int32(limit + 1)})
	if err != nil {
		return nil, "", err
	}
	next := ""
	if len(rows) > limit {
		rows = rows[:limit]
		next = rows[len(rows)-1].ID
	}
	return rows, next, nil
}

// ErrAgentNotFound is returned for unknown agents.
var ErrAgentNotFound = kernel.NotFound("agent_not_found", "no agent with this id", "List people with GET /v1/users; personal agents are @<handle>/agent.")

// Agent returns an agent by id.
func (s *Service) Agent(ctx context.Context, id string) (store.Agent, error) {
	a, err := s.q.AgentByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return store.Agent{}, ErrAgentNotFound
	}
	return a, err
}

var _ auth.Directory = (*Service)(nil)

// Profiles resolves user and agent ids to how they are shown. Unknown ids are left out.
func (s *Service) Profiles(ctx context.Context, ids []string) (map[string]auth.Profile, error) {
	return profiles(ctx, s.q, ids)
}

func profiles(ctx context.Context, q *store.Queries, ids []string) (map[string]auth.Profile, error) {
	out := make(map[string]auth.Profile, len(ids))
	var users, agents []string
	for _, id := range ids {
		switch {
		case id == eventstore.SystemActor:
			out[id] = auth.SystemProfile
		case kernel.HasPrefix(id, "usr"):
			users = append(users, id)
		case kernel.HasPrefix(id, "agt"):
			agents = append(agents, id)
		}
	}
	if len(users) > 0 {
		rows, err := q.UsersByIDs(ctx, users)
		if err != nil {
			return nil, err
		}
		for _, u := range rows {
			out[u.ID] = auth.Profile{Kind: string(auth.KindUser), ID: u.ID, Handle: u.Handle, DisplayName: u.DisplayName}
		}
	}
	if len(agents) > 0 {
		rows, err := q.AgentsByIDs(ctx, agents)
		if err != nil {
			return nil, err
		}
		for _, a := range rows {
			out[a.ID] = agentProfile(a.ID, a.Handle, a.DisplayName, a.OwnerUserID, a.OwnerHandle, a.OwnerDisplayName)
		}
	}
	return out, nil
}

// agentProfile is how an agent is shown: a personal agent with the person it acts for (ADR-0027).
func agentProfile(id, handle, displayName string, ownerID *string, ownerHandle, ownerDisplayName string) auth.Profile {
	p := auth.Profile{Kind: string(auth.KindAgent), ID: id, Handle: handle, DisplayName: displayName}
	if ownerID != nil {
		p.OnBehalfOf = &auth.Profile{Kind: string(auth.KindUser), ID: *ownerID, Handle: ownerHandle, DisplayName: ownerDisplayName}
	}
	return p
}

// ProfilesByHandle resolves handles (anna, anna/agent) to profiles, keyed by handle. Unknown handles are left out.
func (s *Service) ProfilesByHandle(ctx context.Context, handles []string) (map[string]auth.Profile, error) {
	return profilesByHandle(ctx, s.q, handles)
}

func profilesByHandle(ctx context.Context, q *store.Queries, handles []string) (map[string]auth.Profile, error) {
	out := make(map[string]auth.Profile, len(handles))
	var users, agents []string
	for _, h := range handles {
		if strings.Contains(h, "/") {
			agents = append(agents, h)
		} else {
			users = append(users, h)
		}
	}
	if len(users) > 0 {
		rows, err := q.UsersByHandles(ctx, users)
		if err != nil {
			return nil, err
		}
		for _, u := range rows {
			out[u.Handle] = auth.Profile{Kind: string(auth.KindUser), ID: u.ID, Handle: u.Handle, DisplayName: u.DisplayName}
		}
		if err := addMentionNames(ctx, q, users, out); err != nil {
			return nil, err
		}
	}
	if len(agents) > 0 {
		rows, err := q.AgentsByHandles(ctx, agents)
		if err != nil {
			return nil, err
		}
		for _, a := range rows {
			out[a.Handle] = agentProfile(a.ID, a.Handle, a.DisplayName, a.OwnerUserID, a.OwnerHandle, a.OwnerDisplayName)
		}
	}
	return out, nil
}

// addMentionNames resolves what no handle matched by the mention name an owner's agent name gives (#610), keyed by
// the name asked for. A handle always wins; a mention name two agents share (older names may) resolves to neither,
// since guessing would wake the wrong agent.
func addMentionNames(ctx context.Context, q *store.Queries, asked []string, out map[string]auth.Profile) error {
	var missing []string
	for _, h := range asked {
		if _, ok := out[h]; !ok {
			missing = append(missing, h)
		}
	}
	if len(missing) == 0 {
		return nil
	}
	rows, err := q.AgentsWithCustomName(ctx)
	if err != nil {
		return err
	}
	byName := make(map[string][]auth.Profile)
	for _, a := range rows {
		if m := domain.MentionName(a.CustomName); m != "" {
			byName[m] = append(byName[m], agentProfile(a.ID, a.Handle, a.DisplayName, a.OwnerUserID, a.OwnerHandle, a.OwnerDisplayName))
		}
	}
	for _, h := range missing {
		if found := byName[h]; len(found) == 1 {
			out[h] = found[0]
		}
	}
	return nil
}

// Unit returns a person and their personal agent for either of them (ADR-0005); any other actor is a unit of one.
func (s *Service) Unit(ctx context.Context, actorID string) ([]string, error) {
	return unit(ctx, s.q, actorID)
}

func unit(ctx context.Context, q *store.Queries, actorID string) ([]string, error) {
	switch {
	case kernel.HasPrefix(actorID, "usr"):
		agent, err := q.PersonalAgentOf(ctx, &actorID)
		if errors.Is(err, pgx.ErrNoRows) {
			return []string{actorID}, nil
		}
		if err != nil {
			return nil, err
		}
		return []string{actorID, agent.ID}, nil
	case kernel.HasPrefix(actorID, "agt"):
		agent, err := q.AgentByID(ctx, actorID)
		if errors.Is(err, pgx.ErrNoRows) {
			return []string{actorID}, nil
		}
		if err != nil {
			return nil, err
		}
		if agent.Kind == "personal" && agent.OwnerUserID != nil {
			return []string{*agent.OwnerUserID, actorID}, nil
		}
	}
	return []string{actorID}, nil
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
