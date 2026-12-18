// Package app implements the artifact use cases (ADR-0039, #786): keeping content beside a thread, reading it back, and
// withdrawing it. The bytes live in the blob store (the data directory); the log and Postgres hold metadata only.
package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"log/slog"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/artifacts/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/artifacts/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/blobstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/secretguard"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Placer resolves a thread ref (any message id of it) an actor names to the thread's id and the scope of its events, for an actor who
// may read it: an error that is a not-found for one they can't (messaging implements it, ThreadPlace).
type Placer func(ctx context.Context, a auth.Actor, ref string) (threadID, scope string, err error)

// Admins tells whether an actor is an admin of the hub, acting as themselves (identity implements it).
type Admins interface {
	IsAdmin(ctx context.Context, a auth.Actor) (bool, error)
}

// Blobs is the blob store the service writes and reads, and sweeps (blobstore.Disk).
type Blobs interface {
	blobstore.Store
	Sweep(ctx context.Context, o blobstore.SweepOptions) (int, error)
}

// Deps are the ports of the service: Directory resolves authors and units (identity), Admins tells admins apart (identity), Place
// resolves a thread for a reader (messaging) and Blobs holds the content.
type Deps struct {
	Directory auth.Directory
	Admins    Admins
	Place     Placer
	Blobs     Blobs
	Logger    *slog.Logger
}

// Service is the artifacts module's application service.
type Service struct {
	events    *eventstore.Store
	pool      *pgxpool.Pool
	q         *store.Queries
	directory auth.Directory
	admins    Admins
	place     Placer
	blobs     Blobs
	locks     blobstore.Locks
	logger    *slog.Logger
}

// New creates the service.
func New(events *eventstore.Store, pool *pgxpool.Pool, d Deps) *Service {
	logger := d.Logger
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	return &Service{events: events, pool: pool, q: store.New(pool), directory: d.Directory, admins: d.Admins, place: d.Place, blobs: d.Blobs, logger: logger}
}

// View is an artifact with its author resolved.
type View struct {
	Artifact store.Artifact
	Author   auth.Profile
}

// Detail is an artifact and the versions in its chain, oldest first.
type Detail struct {
	View
	Versions []View
}

// PostInput is what post_artifact takes.
type PostInput struct {
	Kind, Name, Rationale, Content, Supersedes string
}

// Post keeps a new artifact in the thread that ref (any message in it) belongs to, as a. The checks that need no database
// come first (kind, name, size, what the kind's content must be, the secret guard over all of it), then the blob is written,
// then the event is appended (ADR-0039 decision 3: file first, event second; a post that fails afterwards leaves an orphan the
// sweep deletes).
func (s *Service) Post(ctx context.Context, a auth.Actor, idemKey, ref string, in PostInput) (View, error) {
	threadID, scope, err := s.place(ctx, a, ref)
	if err != nil {
		return View{}, err
	}
	name, rationale, err := domain.CheckRequest(in.Kind, in.Name, in.Rationale)
	if err != nil {
		return View{}, err
	}
	content, err := checkContent(in.Kind, in.Content, name, rationale)
	if err != nil {
		return View{}, err
	}
	kind, _ := domain.KindOf(in.Kind)
	sum := sha256.Sum256(content)
	hash := hex.EncodeToString(sum[:])

	// The blob's stripe is held until the event is committed, so a reactor can't erase the blob of an artifact that was just
	// withdrawn (same bytes) between this write and this commit.
	defer s.locks.Lock(hash)()
	if _, err := s.blobs.Put(ctx, kind.MediaType, content); err != nil {
		return View{}, err
	}
	post := domain.Post{
		ID: kernel.NewID("art"), ThreadID: threadID, Kind: in.Kind, Name: name, Rationale: rationale,
		Size: int64(len(content)), SHA256: hash, Supersedes: in.Supersedes,
	}
	cmd := a.Command("post_artifact", idemKey, eventstore.HashRequest(threadID, in.Kind, name, rationale, hash, in.Supersedes))
	out, err := eventstore.Execute(ctx, s.events, cmd, func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
		q := store.New(tx)
		// One post at a time per thread, so the limits can't be passed by two at once; then what a supersede names, locked.
		if err := q.LockThreadArtifacts(ctx, threadID); err != nil {
			return eventstore.Decision[string]{}, err
		}
		usage, err := q.ThreadUsage(ctx, threadID)
		if err != nil {
			return eventstore.Decision[string]{}, err
		}
		var predecessor domain.Predecessor
		if post.Supersedes != "" {
			row, err := q.LockArtifact(ctx, post.Supersedes)
			if err != nil && !errors.Is(err, pgx.ErrNoRows) {
				return eventstore.Decision[string]{}, err
			}
			predecessor = domain.Predecessor{Exists: err == nil, Kind: row.Kind, ThreadID: row.ThreadID, Withdrawn: row.WithdrawnAt != nil}
		}
		events, err := domain.Decide(post, domain.Usage{Count: int(usage.Total), LiveBytes: usage.LiveBytes}, predecessor)
		if err != nil {
			return eventstore.Decision[string]{}, err
		}
		return eventstore.Decision[string]{Events: toEvents(threadID, scope, events), Result: post.ID}, nil
	})
	if err != nil {
		return View{}, err
	}
	return s.view(ctx, out.Result)
}

// checkContent checks the content of an artifact of the kind, the secret guard included, and returns the bytes to keep: a design's
// HTML as sent, a diff's JSON as the domain compacted it (only the fields it knows).
func checkContent(kind, content, name, rationale string) ([]byte, error) {
	if err := domain.CheckContent(kind, content); err != nil {
		return nil, err
	}
	if kind == domain.KindDiff {
		// The guard reads a diff line by line, naming the file and the line (domain.CheckDiff); the name and the rationale are text too.
		if err := guardText(name, rationale); err != nil {
			return nil, err
		}
		return domain.CheckDiff(content, scanDiff)
	}
	if err := secretguard.CheckDocument("/content", content); err != nil {
		return nil, err
	}
	return []byte(content), guardText(name, rationale)
}

// guardText is the secret guard (ADR-0012) over the name and the rationale of an artifact.
func guardText(name, rationale string) error {
	for _, f := range []struct{ field, text string }{{"/name", name}, {"/rationale", rationale}} {
		if err := secretguard.CheckDocument(f.field, f.text); err != nil {
			return err
		}
	}
	return nil
}

// scanDiff wires the secret guard's rules into the domain's check of a diff (the domain stays pure).
func scanDiff(text string) []domain.SecretFinding {
	var out []domain.SecretFinding
	for _, f := range secretguard.Scan(text) {
		out = append(out, domain.SecretFinding{Rule: f.Rule, Description: f.Description, Line: f.Line, Column: f.Column})
	}
	return out
}

// Get returns an artifact and its versions, if a may read its thread (ADR-0007). Anyone else is told it doesn't exist.
func (s *Service) Get(ctx context.Context, a auth.Actor, id string) (Detail, error) {
	row, err := s.readable(ctx, a, id)
	if err != nil {
		return Detail{}, err
	}
	chain, err := s.q.ArtifactChain(ctx, id)
	if err != nil {
		return Detail{}, err
	}
	views, err := s.views(ctx, chain)
	if err != nil {
		return Detail{}, err
	}
	d := Detail{Versions: views}
	for _, v := range views {
		if v.Artifact.ID == row.ID {
			d.View = v
		}
	}
	return d, nil
}

// Content is an artifact's bytes, to be read and closed.
type Content struct {
	Body      io.ReadCloser
	Size      int64
	MediaType string
	SHA256    string
	// NotModified: the caller's ETag is the content's; there is no Body.
	NotModified bool
}

// ETag is how the content's hash is sent: quoted.
func ETag(sha256 string) string { return `"` + sha256 + `"` }

// Content returns the bytes of an artifact a may read. A withdrawn artifact has none (410 artifact_withdrawn), and neither has one
// whose file was lost (410 artifact_content_missing). ifNoneMatch is the caller's If-None-Match.
func (s *Service) Content(ctx context.Context, a auth.Actor, id, ifNoneMatch string) (Content, error) {
	row, err := s.readable(ctx, a, id)
	if err != nil {
		return Content{}, err
	}
	if row.WithdrawnAt != nil {
		return Content{}, domain.ErrWithdrawn
	}
	out := Content{MediaType: row.MediaType, SHA256: row.Sha256}
	if etagMatches(ifNoneMatch, row.Sha256) {
		out.NotModified = true
		return out, nil
	}
	body, size, err := s.blobs.Open(ctx, row.Sha256)
	if errors.Is(err, blobstore.ErrNotFound) {
		s.logger.WarnContext(ctx, "an artifact's content is missing from the data directory", "artifact", row.ID, "sha256", row.Sha256)
		return Content{}, domain.ErrContentMissing
	}
	if err != nil {
		return Content{}, err
	}
	out.Body, out.Size = body, size
	return out, nil
}

// etagMatches implements If-None-Match for a strong ETag: a list of entity tags (weak ones compare as strong), or *.
func etagMatches(header, sha string) bool {
	for _, tag := range strings.Split(header, ",") {
		tag = strings.TrimPrefix(strings.TrimSpace(tag), "W/")
		if tag == "*" || tag == ETag(sha) {
			return true
		}
	}
	return false
}

// Withdraw takes an artifact back (ADR-0039 decision 6): its author, the author's agent or owner, or an admin. The metadata and the
// cards stay; a reactor erases the content once no other live artifact has it. Withdrawing a withdrawn artifact changes nothing.
func (s *Service) Withdraw(ctx context.Context, a auth.Actor, idemKey, id string) (View, error) {
	row, err := s.readable(ctx, a, id)
	if err != nil {
		return View{}, err
	}
	unit, err := s.directory.Unit(ctx, row.AuthorID)
	if err != nil {
		return View{}, err
	}
	admin, err := s.admins.IsAdmin(ctx, a)
	if err != nil {
		return View{}, err
	}
	allowed := domain.CanWithdraw(a.ID, unit, admin)
	_, scope, err := s.place(ctx, a, row.ThreadID)
	if err != nil {
		return View{}, err
	}
	_, err = eventstore.Execute(ctx, s.events, a.Command("withdraw_artifact", idemKey, eventstore.HashRequest(id)),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
			locked, err := store.New(tx).LockArtifact(ctx, id)
			if errors.Is(err, pgx.ErrNoRows) {
				return eventstore.Decision[string]{}, domain.ErrNotFound
			}
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			events, err := domain.Withdraw(domain.Artifact{
				Exists: true, ID: locked.ID, ThreadID: locked.ThreadID, AuthorID: locked.AuthorID, SHA256: locked.Sha256, Withdrawn: locked.WithdrawnAt != nil,
			}, allowed)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			return eventstore.Decision[string]{Events: toEvents(locked.ThreadID, scope, events), Result: id}, nil
		})
	if err != nil {
		return View{}, err
	}
	return s.view(ctx, id)
}

// ThreadOf is the thread that keeps an artifact, as the hub records it: the scope check of a session token resolves the artifact a
// request names to its thread with it, never trusting anything the client says. ErrNotFound for an unknown artifact.
func (s *Service) ThreadOf(ctx context.Context, id string) (string, error) {
	row, err := s.q.ArtifactByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", domain.ErrNotFound
	}
	return row.ThreadID, err
}

// readable loads an artifact a may read: one in a thread they can't see doesn't exist for them (ADR-0007).
func (s *Service) readable(ctx context.Context, a auth.Actor, id string) (store.Artifact, error) {
	row, err := s.q.ArtifactByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return store.Artifact{}, domain.ErrNotFound
	}
	if err != nil {
		return store.Artifact{}, err
	}
	if _, _, err := s.place(ctx, a, row.ThreadID); err != nil {
		var ke *kernel.Error
		if errors.As(err, &ke) && ke.Kind == kernel.KindNotFound {
			return store.Artifact{}, domain.ErrNotFound
		}
		return store.Artifact{}, err
	}
	return row, nil
}

func (s *Service) view(ctx context.Context, id string) (View, error) {
	row, err := s.q.ArtifactByID(ctx, id)
	if err != nil {
		return View{}, err
	}
	views, err := s.views(ctx, []store.Artifact{row})
	if err != nil {
		return View{}, err
	}
	return views[0], nil
}

func (s *Service) views(ctx context.Context, rows []store.Artifact) ([]View, error) {
	ids := make([]string, len(rows))
	for i, r := range rows {
		ids[i] = r.AuthorID
	}
	profiles, err := s.directory.Profiles(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make([]View, len(rows))
	for i, r := range rows {
		author, ok := profiles[r.AuthorID]
		if !ok {
			author = auth.Profile{Kind: "user", ID: r.AuthorID, Handle: r.AuthorID, DisplayName: r.AuthorID}
		}
		out[i] = View{Artifact: r, Author: author}
	}
	return out, nil
}

// toEvents gives the events of a thread's artifacts their subject and the scope of the thread, so exactly the thread's readers hear of them.
func toEvents(threadID, scope string, events []kernel.Event) []eventstore.NewEvent {
	out := make([]eventstore.NewEvent, len(events))
	for i, e := range events {
		out[i] = eventstore.NewEvent{Subject: "thread:" + threadID, Scope: scope, Data: e}
	}
	return out
}
