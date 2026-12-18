package gitdiff

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// pullRequest compares a pull request's head with the base branch it is for, from the local checkout: the PR's head ref is
// fetched from origin (GitHub keeps it at pull/<n>/head, even for a fork) and diffed against its merge base. The base
// branch and the title come from the GitHub CLI when it is there; without it the default branch is the base, and the
// person is told.
func (c *computer) pullRequest(ctx context.Context) (*side, error) {
	if c.PR < 1 {
		return nil, usage(fmt.Sprintf("--pr %d is not a pull request number", c.PR), "pass the number, e.g. --pr 123")
	}
	head, err := c.fetchPR(ctx)
	if err != nil {
		return nil, err
	}
	meta := c.prMeta(ctx)
	baseRef, baseName, err := c.prBase(ctx, meta)
	if err != nil {
		return nil, err
	}
	baseSHA, err := c.mergeBase(ctx, baseRef, head)
	if err != nil {
		return nil, err
	}
	files, err := c.patch(ctx, nil, baseSHA, head, "--")
	if err != nil {
		return nil, err
	}
	headName := fmt.Sprintf("pull/%d/head", c.PR)
	if meta.HeadRefName != "" {
		headName = meta.HeadRefName
	}
	pr := c.PR
	return &side{
		source: client.DiffSource{Kind: "pr", Pr: &pr},
		base:   client.DiffRevision{Ref: &baseName, Sha: &baseSHA}, head: client.DiffRevision{Ref: &headName, Sha: &head},
		title: meta.Title, fallback: fmt.Sprintf("PR #%d", c.PR), files: files,
	}, nil
}

// fetchPR brings the pull request's head commit in and returns its sha.
func (c *computer) fetchPR(ctx context.Context) (string, error) {
	ref := fmt.Sprintf("pull/%d/head", c.PR)
	if _, err := c.g.runRaw(ctx, "fetch", "--quiet", "--no-tags", "origin", ref); err != nil {
		msg := err.Error()
		if strings.Contains(msg, "couldn't find remote ref") {
			return "", &Error{
				Code: NotFound, Msg: fmt.Sprintf("origin has no pull request #%d", c.PR),
				Hint: "check the number, and that this checkout's origin remote is the repository the pull request is in",
			}
		}
		return "", &Error{
			Code: Unavailable, Msg: fmt.Sprintf("cannot fetch pull request #%d from origin: %s", c.PR, strings.TrimPrefix(msg, "git fetch: ")),
			Hint: "check the network and your access to the repository, then run the command again",
		}
	}
	return c.resolve(ctx, "FETCH_HEAD", "fetched pull request")
}

type prInfo struct {
	BaseRefName string `json:"baseRefName"`
	HeadRefName string `json:"headRefName"`
	Title       string `json:"title"`
}

// prMeta asks the GitHub CLI about the pull request; an empty answer when it isn't there or can't tell.
func (c *computer) prMeta(ctx context.Context) prInfo {
	var meta prInfo
	if c.GH == nil {
		c.Notef("note: the GitHub CLI (gh) isn't available, so this compares the pull request with the default branch")
		return meta
	}
	out, err := c.GH(ctx, c.root, "pr", "view", fmt.Sprint(c.PR), "--json", "baseRefName,headRefName,title")
	if err != nil || json.Unmarshal(out, &meta) != nil {
		c.Notef("note: gh could not tell the pull request's base branch, so this compares it with the default branch")
		return prInfo{}
	}
	return meta
}

// prBase is the base branch to compare with: the pull request's own (fetched, so it is current), else the default one.
func (c *computer) prBase(ctx context.Context, meta prInfo) (ref, name string, err error) {
	if c.Base == "" && meta.BaseRefName != "" && !strings.HasPrefix(meta.BaseRefName, "-") {
		name = meta.BaseRefName
		spec := fmt.Sprintf("+refs/heads/%s:refs/remotes/origin/%s", name, name)
		if _, ferr := c.g.runRaw(ctx, "fetch", "--quiet", "--no-tags", "origin", spec); ferr != nil {
			c.Notef("note: could not fetch origin/%s; using the copy this checkout has", name)
		}
		if _, rerr := c.resolve(ctx, "origin/"+name, "base branch"); rerr == nil {
			return "origin/" + name, name, nil
		}
	}
	ref, name, err = c.defaultBranch(ctx)
	if err == nil && meta.BaseRefName != "" && meta.BaseRefName != name {
		c.Notef("note: the pull request's base branch %s isn't in this checkout; comparing with %s", meta.BaseRefName, name)
	}
	return ref, name, err
}
