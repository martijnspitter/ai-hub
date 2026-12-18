package gitdiff

import (
	"encoding/json"
	"strings"
	"unicode/utf8"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// The diff@1 card's limits (schema DiffCardV1, shared/cards/diff.go).
const (
	cardMaxFiles = 20
	cardMaxBytes = 8 * 1024
	cardMaxPath  = 300
	cardMaxName  = 200
	cardShortSHA = 7
)

// Card is the diff@1 card for a diff posted as artifact id: the same document's counts and its first 20 files, never a
// hunk, and at most 8 KB as JSON (files are dropped from the end, with the totals kept, until it fits).
func Card(doc client.DiffContentV1, artifactID string) client.DiffCardV1 {
	card := client.DiffCardV1{
		ArtifactId: artifactID,
		Source:     client.DiffCardV1Source{Kind: doc.Source.Kind, Pr: doc.Source.Pr, Repo: clampPtr(doc.Source.Repo, cardMaxName)},
		Base:       cardRevision(doc.Base),
		Head:       cardRevision(doc.Head),
		Stats:      doc.Stats,
		Files:      []client.DiffCardV1File{},
	}
	if doc.Title != nil {
		t := clamp(*doc.Title, cardMaxName)
		card.Title = &t
	}
	for _, f := range doc.Files[:min(cardMaxFiles, len(doc.Files))] {
		cf := client.DiffCardV1File{Path: tail(f.Path, cardMaxPath), Status: f.Status, Additions: f.Additions, Deletions: f.Deletions}
		if f.Collapsed != nil {
			r := f.Collapsed.Reason
			cf.Collapsed = &r
		}
		card.Files = append(card.Files, cf)
	}
	for len(card.Files) > 1 {
		if b, err := json.Marshal(card); err == nil && len(b) <= cardMaxBytes {
			break
		}
		card.Files = card.Files[:len(card.Files)-1]
	}
	return card
}

func cardRevision(r client.DiffRevision) client.DiffCardV1Revision {
	out := client.DiffCardV1Revision{Ref: clampPtr(r.Ref, cardMaxName), Dirty: r.Dirty}
	if r.Sha != nil && len(*r.Sha) >= cardShortSHA {
		s := (*r.Sha)[:cardShortSHA]
		out.Sha = &s
	}
	return out
}

func clamp(s string, max int) string {
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	return string([]rune(s)[:max-1]) + "…"
}

func clampPtr(s *string, max int) *string {
	if s == nil {
		return nil
	}
	v := clamp(*s, max)
	return &v
}

// tail keeps the end of a long path, where the file's name is.
func tail(p string, max int) string {
	r := []rune(p)
	if len(r) <= max {
		return p
	}
	return "…" + strings.TrimLeft(string(r[len(r)-(max-1):]), "")
}
