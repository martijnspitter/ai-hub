// Package events is the read-only vocabulary of the artifacts module's events (ADR-0015, #487): the event type constants and
// the payload structs, for the modules, the projectors and the tests that read them. artifacts/domain owns and emits them (this
// package only re-exports, so the shape has one definition). The same payloads are described in packages/api/openapi.yaml
// (EventPayloads), and a test of this package fails when the two drift.
package events

import (
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/artifacts/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Event types.
const (
	TypeArtifactPosted    = domain.TypeArtifactPosted    // artifact.posted
	TypeArtifactWithdrawn = domain.TypeArtifactWithdrawn // artifact.withdrawn
	// TypeArtifactDiffWithheld is artifact.diff_withheld.
	TypeArtifactDiffWithheld = domain.TypeArtifactDiffWithheld
)

// Payloads.
type (
	// ArtifactPosted is artifact.posted: records that an artifact was posted in a thread: its metadata, never its content.
	ArtifactPosted = domain.ArtifactPosted
	// ArtifactWithdrawn is artifact.withdrawn: records that an artifact was taken back.
	ArtifactWithdrawn = domain.ArtifactWithdrawn
	// ArtifactDiffWithheld is artifact.diff_withheld: the secret guard withheld files of a diff fetched from GitHub.
	ArtifactDiffWithheld = domain.ArtifactDiffWithheld
)

// All has one zero value of every event this module emits, in a stable order.
var All = []kernel.Event{
	ArtifactPosted{},
	ArtifactWithdrawn{},
	ArtifactDiffWithheld{},
}
