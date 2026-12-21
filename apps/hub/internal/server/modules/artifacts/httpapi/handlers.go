// Package httpapi implements the artifact operations of the generated API (ADR-0016, ADR-0039).
package httpapi

import (
	"context"
	"io"
	"net/http"
	"strconv"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/api"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/artifacts/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/artifacts/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
)

// Artifacts serves the artifact operations.
type Artifacts struct {
	svc *app.Service
}

// New creates the handlers.
func New(svc *app.Service) *Artifacts { return &Artifacts{svc: svc} }

// PostArtifact implements post_artifact.
func (h *Artifacts) PostArtifact(ctx context.Context, req api.PostArtifactRequestObject) (api.PostArtifactResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	in := app.PostInput{Kind: string(req.Body.Kind), Name: req.Body.Name, Content: req.Body.Content}
	if req.Body.Rationale != nil {
		in.Rationale = *req.Body.Rationale
	}
	if req.Body.Supersedes != nil {
		in.Supersedes = *req.Body.Supersedes
	}
	v, err := h.svc.Post(ctx, a, req.Params.IdempotencyKey, req.ThreadId, in)
	if err != nil {
		return nil, err
	}
	return api.PostArtifact201JSONResponse(toArtifact(v)), nil
}

// GetPullRequestDiff implements get_pull_request_diff.
func (h *Artifacts) GetPullRequestDiff(ctx context.Context, req api.GetPullRequestDiffRequestObject) (api.GetPullRequestDiffResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	d, err := h.svc.OpenPullRequestDiff(ctx, a, req.ThreadId, req.Body.Link)
	if err != nil {
		return nil, err
	}
	return api.GetPullRequestDiff200JSONResponse(toDetail(d)), nil
}

// GetCommitDiff implements get_commit_diff.
func (h *Artifacts) GetCommitDiff(ctx context.Context, req api.GetCommitDiffRequestObject) (api.GetCommitDiffResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	d, err := h.svc.OpenCommitDiff(ctx, a, req.ThreadId, req.Body.Link)
	if err != nil {
		return nil, err
	}
	return api.GetCommitDiff200JSONResponse(toDetail(d)), nil
}

// GetDiffComparison implements get_diff_comparison.
func (h *Artifacts) GetDiffComparison(ctx context.Context, req api.GetDiffComparisonRequestObject) (api.GetDiffComparisonResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	d, err := h.svc.CompareVersions(ctx, a, req.ArtifactId, req.Body.From)
	if err != nil {
		return nil, err
	}
	return api.GetDiffComparison200JSONResponse(toDetail(d)), nil
}

// GetArtifact implements get_artifact.
func (h *Artifacts) GetArtifact(ctx context.Context, req api.GetArtifactRequestObject) (api.GetArtifactResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	d, err := h.svc.Get(ctx, a, req.ArtifactId)
	if err != nil {
		return nil, err
	}
	return api.GetArtifact200JSONResponse(toDetail(d)), nil
}

func toDetail(d app.Detail) api.ArtifactDetail {
	out := api.ArtifactDetail{Artifact: toArtifact(d.View), Versions: make([]api.Artifact, len(d.Versions))}
	for i, v := range d.Versions {
		out.Versions[i] = toArtifact(v)
	}
	return out
}

// The headers of the content endpoint, exactly (ADR-0039 decision 4): the HTML runs only in a sandbox with an opaque origin and no
// network. One test pins this set.
const (
	contentSecurityPolicy = "sandbox allow-scripts; default-src 'none'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; " +
		"img-src data:; font-src data:; media-src data:; form-action 'none'; base-uri 'none'; frame-ancestors 'self'"
	permissionsPolicy = "camera=(), microphone=(), geolocation=(), usb=(), payment=(), clipboard-read=()"
)

// diffContentSecurityPolicy is the second line for a diff, which is data and never runs (ADR-0036): nothing may load or run if a browser
// opens it on its own.
const diffContentSecurityPolicy = "default-src 'none'; sandbox"

// diffContent is the 200 of get_artifact_content for a diff: the stored bytes as they are (so the ETag, their sha256, is theirs), as
// application/vnd.ai-hub.diff+json. The generated response for that media type would encode a DiffContentV1 again; the spec types the
// body for clients, and this is the one place that serves it. It needs no HTML sandbox: nosniff, and a CSP that allows nothing.
type diffContent struct {
	body io.ReadCloser
	size int64
	id   string
	etag string
}

// VisitGetArtifactContentResponse implements api.GetArtifactContentResponseObject.
func (r diffContent) VisitGetArtifactContentResponse(w http.ResponseWriter) error {
	defer r.body.Close()
	h := w.Header()
	h.Set("Content-Type", domain.DiffMediaType)
	h.Set("Content-Length", strconv.FormatInt(r.size, 10))
	h.Set("Content-Security-Policy", diffContentSecurityPolicy)
	h.Set("Content-Disposition", `inline; filename="`+r.id+`.json"`)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Cross-Origin-Resource-Policy", "same-origin")
	h.Set("Cache-Control", "private, no-cache")
	h.Set("ETag", r.etag)
	w.WriteHeader(http.StatusOK)
	_, err := io.Copy(w, r.body)
	return err
}

// GetArtifactContent implements get_artifact_content.
func (h *Artifacts) GetArtifactContent(ctx context.Context, req api.GetArtifactContentRequestObject) (api.GetArtifactContentResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	var ifNoneMatch string
	if req.Params.IfNoneMatch != nil {
		ifNoneMatch = *req.Params.IfNoneMatch
	}
	c, err := h.svc.Content(ctx, a, req.ArtifactId, ifNoneMatch)
	if err != nil {
		return nil, err
	}
	etag := app.ETag(c.SHA256)
	if c.NotModified {
		return api.GetArtifactContent304Response{Headers: api.GetArtifactContent304ResponseHeaders{ETag: &etag}}, nil
	}
	if c.MediaType == domain.DiffMediaType {
		return diffContent{body: c.Body, size: c.Size, id: req.ArtifactId, etag: etag}, nil
	}
	disposition := `inline; filename="` + req.ArtifactId + `.html"`
	csp, nosniff, noReferrer, sameOrigin, permissions, cache := contentSecurityPolicy, "nosniff", "no-referrer", "same-origin", permissionsPolicy, "private, no-cache"
	return api.GetArtifactContent200TexthtmlCharsetUtf8Response{
		Body: c.Body, ContentLength: c.Size,
		Headers: api.GetArtifactContent200ResponseHeaders{
			ContentSecurityPolicy: &csp, ContentDisposition: &disposition, XContentTypeOptions: &nosniff, ReferrerPolicy: &noReferrer,
			CrossOriginResourcePolicy: &sameOrigin, PermissionsPolicy: &permissions, CacheControl: &cache, ETag: &etag,
		},
	}, nil
}

// WithdrawArtifact implements withdraw_artifact.
func (h *Artifacts) WithdrawArtifact(ctx context.Context, req api.WithdrawArtifactRequestObject) (api.WithdrawArtifactResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	v, err := h.svc.Withdraw(ctx, a, req.Params.IdempotencyKey, req.ArtifactId)
	if err != nil {
		return nil, err
	}
	return api.WithdrawArtifact200JSONResponse(toArtifact(v)), nil
}

func toArtifact(v app.View) api.Artifact {
	r := v.Artifact
	out := api.Artifact{
		Id: r.ID, Kind: api.ArtifactKind(r.Kind), ThreadId: r.ThreadID, Author: toActor(v.Author), Name: r.Name, MediaType: r.MediaType,
		Size: int(r.Size), Sha256: r.Sha256, Supersedes: r.Supersedes, Withdrawn: r.WithdrawnAt != nil, WithdrawnAt: r.WithdrawnAt, CreatedAt: r.CreatedAt,
	}
	if r.Rationale != "" {
		out.Rationale = &r.Rationale
	}
	if r.Revision != "" {
		out.Revision = &r.Revision
	}
	if r.CompareFrom != nil && r.CompareTo != nil {
		out.Compare = &api.ArtifactComparison{From: *r.CompareFrom, To: *r.CompareTo}
	}
	return out
}

func toActor(p auth.Profile) api.Actor {
	a := api.Actor{Type: api.ActorType(p.Kind), Id: p.ID, Handle: p.Handle, DisplayName: p.DisplayName}
	if p.OnBehalfOf != nil {
		owner := toActor(*p.OnBehalfOf)
		a.OnBehalfOf = &owner
	}
	return a
}
