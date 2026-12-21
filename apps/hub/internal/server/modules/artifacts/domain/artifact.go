// Package domain holds the artifact rules (ADR-0039, #786, glossary: Artifact): immutable content a thread keeps beside its
// messages, typed by a kind from the hub's catalog. Pure: no IO. The content itself is never in an event (only its metadata
// is), and never in this package: callers pass its size and hash, once the app has stored the bytes.
package domain

import (
	"cmp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Event types.
const (
	TypeArtifactPosted    = "artifact.posted"
	TypeArtifactWithdrawn = "artifact.withdrawn"
	// TypeArtifactDiffWithheld records that the secret guard withheld files of a diff the hub fetched from GitHub (#445).
	TypeArtifactDiffWithheld = "artifact.diff_withheld"
)

// Limits (ADR-0039 decision 5).
const (
	MaxNameRunes      = 80
	MaxRationaleRunes = 280
	MaxPerThread      = 200      // artifacts one thread keeps, withdrawn ones included
	MaxThreadBytes    = 50 << 20 // content one thread keeps live: 50 MiB
	MaxDesignBytes    = 1 << 20  // a design: 1 MiB of UTF-8, inline images included
	MaxRequestBytes   = 8 << 20  // what a post's request may take: the content, JSON-escaped (up to six bytes for one), and the rest
)

// KindDesign is the first kind: an HTML page that shows a UI (ADR-0039).
const KindDesign = "design"

// Kind is one entry of the hub's catalog of artifact kinds: it fixes the media type and the limits.
type Kind struct {
	Name      string
	MediaType string
	MaxBytes  int
	TooLarge  *kernel.Error // what a content over MaxBytes is refused with
}

// catalog lists the kinds. A new kind is a hub change with its own ticket and an amendment to ADR-0039. A diff is the second
// (ADR-0036); its content is parsed and checked by CheckDiff, which the app calls after CheckContent.
var catalog = map[string]Kind{
	KindDesign: {Name: KindDesign, MediaType: "text/html", MaxBytes: MaxDesignBytes, TooLarge: ErrTooLarge},
	KindDiff:   {Name: KindDiff, MediaType: DiffMediaType, MaxBytes: MaxDiffBytes, TooLarge: ErrDiffTooLarge},
}

// KindOf returns the catalog's kind.
func KindOf(name string) (Kind, bool) {
	k, ok := catalog[name]
	return k, ok
}

// ArtifactPosted records that an artifact was posted in a thread: its metadata, never its content. The event's actor is the author.
type ArtifactPosted struct {
	ArtifactID string `json:"artifact_id"`
	Kind       string `json:"kind"`
	ThreadID   string `json:"thread_id"`
	Name       string `json:"name"`
	Rationale  string `json:"rationale,omitempty"`
	MediaType  string `json:"media_type"`
	Size       int64  `json:"size"`
	SHA256     string `json:"sha256"`
	Supersedes string `json:"supersedes,omitempty"`
	// Source and Revision say what a diff is a diff of (DiffSourceOf): "pr:acme/web-app#812" and the commit its head is. A push to
	// that pull request adds a version in every thread that holds one (#445).
	Source   string `json:"source,omitempty"`
	Revision string `json:"revision,omitempty"`
	// CompareFrom and CompareTo are set on the comparison of two versions of a diff (#849): the versions it compares. Such a diff is in no
	// version chain, so it supersedes nothing.
	CompareFrom string `json:"compare_from,omitempty"`
	CompareTo   string `json:"compare_to,omitempty"`
}

// EventType implements kernel.Event.
func (ArtifactPosted) EventType() string { return TypeArtifactPosted }

// WithheldFile is a file of a fetched diff that the secret guard withheld: its path and the rule that matched, never the value.
type WithheldFile struct {
	Path string `json:"path"`
	Rule string `json:"rule"`
}

// ArtifactDiffWithheld records that the secret guard withheld files of a diff the hub fetched from GitHub, for the admin (#445): the
// artifact keeps the file's path and counts, with no rows. Its scope is internal, so nobody gets it on the stream.
type ArtifactDiffWithheld struct {
	ArtifactID string         `json:"artifact_id"`
	ThreadID   string         `json:"thread_id"`
	Source     string         `json:"source"`
	Files      []WithheldFile `json:"files"`
}

// EventType implements kernel.Event.
func (ArtifactDiffWithheld) EventType() string { return TypeArtifactDiffWithheld }

// ArtifactWithdrawn records that an artifact was taken back; the event's actor is who withdrew it. The hash is what a reactor erases
// from the blob store, once no other live artifact has it.
type ArtifactWithdrawn struct {
	ArtifactID string `json:"artifact_id"`
	ThreadID   string `json:"thread_id"`
	SHA256     string `json:"sha256"`
}

// EventType implements kernel.Event.
func (ArtifactWithdrawn) EventType() string { return TypeArtifactWithdrawn }

// Errors. A hint says what to do next.
var (
	ErrUnknownKind = kernel.Invalid("invalid_artifact", "the kind of this artifact is not one the hub knows",
		`Use kind "design" (an HTML page) or "diff" (a code change, hub diff post). Other kinds come with later versions of the hub.`)
	ErrInvalidName = kernel.Invalid("invalid_artifact", "an artifact needs a name of 1 to 80 characters on one line",
		"Give it a short title such as \"B · Compact\", without line breaks or control characters.")
	ErrInvalidRationale = kernel.Invalid("invalid_artifact", "the rationale is 1 to 280 characters on one line, or left out",
		"Say in one line why this variant, without line breaks or control characters, or leave it out.")
	ErrEmptyContent = kernel.Invalid("invalid_artifact", "the content is empty",
		"Send the content as a JSON string: the HTML of a design, or the JSON document of a diff.")
	ErrBadContent = kernel.Invalid("invalid_artifact", "the content is not text the hub can keep (it has a NUL byte or isn't valid UTF-8)",
		"Send UTF-8 text: a design's HTML with images and fonts inline as data: URIs, or a diff's JSON document.")
	ErrTooLarge = kernel.Invalid("artifact_too_large", "this design is larger than 1 MiB",
		"Make it smaller: compress or shrink inline images, drop what the design doesn't need, or split it into variants.")
	ErrThreadFull = kernel.Invalid("artifact_thread_full", "this thread holds as many artifacts or as much content as a thread may (200 artifacts, 50 MiB)",
		"Start a new thread for more designs, or withdraw the ones you don't need (withdraw_artifact).")
	ErrSupersedesInvalid = kernel.Invalid("invalid_supersedes", "supersedes must name an artifact of the same kind in this thread",
		"Name the artifact this one replaces (art_…), posted in this thread with the same kind, or leave supersedes out for a new design.")
	ErrSupersedesWithdrawn = kernel.Invalid("supersedes_withdrawn", "the artifact you supersede was withdrawn",
		"Name one that is still there, or leave supersedes out.")
	ErrNotFound = kernel.NotFound("artifact_not_found", "no such artifact, or it is in a thread you can't see",
		"Check the id (art_…); the card of the message that shows it has it.")
	ErrNotAuthor = kernel.Forbidden("not_artifact_author", "only the author of an artifact, their agent or owner, or an admin can withdraw it",
		"Ask its author, or an admin, to withdraw it.")
	ErrWithdrawn = kernel.Gone("artifact_withdrawn", "this artifact was withdrawn and its content is gone",
		"Open the version that replaced it (get_artifact lists the versions), or ask its author for a new one.")
	ErrContentMissing = kernel.Gone("artifact_content_missing", "the content of this artifact is not in the hub's data directory",
		"The hub's data directory (HUB_DATA_DIR) was restored without it, or lost files. Restore the data directory from the same backup as the database, or ask the author to post the design again.")

	// Cards that name artifacts (design@1, checked when the message is posted).
	ErrCardArtifactNotInThread = kernel.Invalid("card_artifact_not_in_thread", "a card names an artifact that is not in this thread",
		"A design@1 or diff@1 card may only name artifacts posted in the same thread, and never in the message that starts it. Post the artifact in this thread first (post_artifact, hub design post, hub diff post), then reply with the card.")
	ErrCardArtifactWrongKind = kernel.Invalid("card_artifact_wrong_kind", "a card names an artifact of another kind than the card shows",
		"A design@1 card names artifacts of kind design, a diff@1 card one of kind diff.")
	ErrCardArtifactWithdrawn = kernel.Invalid("card_artifact_withdrawn", "a card names an artifact that was withdrawn",
		"Name artifacts that are still there; post the artifact again if you need it.")
)

// Post is a request to keep a new artifact. Size and SHA256 are those of the content, which the app has checked (CheckContent)
// and stored by now.
type Post struct {
	ID         string
	ThreadID   string
	Kind       string
	Name       string
	Rationale  string
	Size       int64
	SHA256     string
	Supersedes string
	// Source and Revision are a diff's (DiffSourceOf); Withheld the files of a fetched diff the secret guard left out.
	Source, Revision string
	Withheld         []WithheldFile
	// CompareFrom and CompareTo make it the comparison of two versions of a diff (#849); WithheldSource is the pull request the files
	// were withheld from, which such a diff has no Source for.
	CompareFrom, CompareTo, WithheldSource string
}

// Usage is what a thread already keeps: how many artifacts, and how many bytes of live content.
type Usage struct {
	Count     int
	LiveBytes int64
}

// Predecessor is what the artifact a new one supersedes is; Exists is false for an unknown one.
type Predecessor struct {
	Exists    bool
	Kind      string
	ThreadID  string
	Withdrawn bool
}

// Artifact is the state a withdrawal decides about; Exists is false for an unknown artifact.
type Artifact struct {
	Exists    bool
	ID        string
	ThreadID  string
	AuthorID  string
	SHA256    string
	Withdrawn bool
}

// CheckRequest checks what a post says before its content is looked at or stored: the kind, the name and the rationale (cleaned
// of surrounding space).
func CheckRequest(kind, name, rationale string) (cleanName, cleanRationale string, err error) {
	if _, ok := KindOf(kind); !ok {
		return "", "", ErrUnknownKind
	}
	if cleanName, err = oneLine(name, 1, MaxNameRunes, ErrInvalidName); err != nil {
		return "", "", err
	}
	if strings.TrimSpace(rationale) == "" {
		return cleanName, "", nil
	}
	if cleanRationale, err = oneLine(rationale, 1, MaxRationaleRunes, ErrInvalidRationale); err != nil {
		return "", "", err
	}
	return cleanName, cleanRationale, nil
}

func oneLine(s string, minRunes, maxRunes int, invalid error) (string, error) {
	s = strings.TrimSpace(s)
	if n := utf8.RuneCountInString(s); n < minRunes || n > maxRunes {
		return "", invalid
	}
	for _, r := range s {
		if unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) {
			return "", invalid
		}
	}
	return s, nil
}

// CheckContent checks the content of an artifact of the kind: not empty, valid UTF-8 without NUL, and within the kind's size. What a
// kind's content must be beyond that is its own check (CheckDiff).
func CheckContent(kind, content string) error {
	k, ok := KindOf(kind)
	if !ok {
		return ErrUnknownKind
	}
	switch {
	case content == "":
		return ErrEmptyContent
	case len(content) > k.MaxBytes:
		return k.TooLarge
	case !utf8.ValidString(content) || strings.ContainsRune(content, 0):
		return ErrBadContent
	}
	return nil
}

// Decide keeps a new artifact in a thread that has usage already; supersedes is what p.Supersedes names, if anything.
func Decide(p Post, usage Usage, supersedes Predecessor) ([]kernel.Event, error) {
	k, ok := KindOf(p.Kind)
	if !ok {
		return nil, ErrUnknownKind
	}
	if usage.Count >= MaxPerThread || usage.LiveBytes+p.Size > MaxThreadBytes {
		return nil, ErrThreadFull
	}
	if p.CompareFrom != "" && (p.CompareTo == "" || p.Supersedes != "") {
		return nil, ErrSupersedesInvalid // a comparison names two versions and is in no chain
	}
	if p.Supersedes != "" {
		switch {
		case !supersedes.Exists || supersedes.ThreadID != p.ThreadID || supersedes.Kind != p.Kind:
			return nil, ErrSupersedesInvalid
		case supersedes.Withdrawn:
			return nil, ErrSupersedesWithdrawn
		}
	}
	events := []kernel.Event{ArtifactPosted{
		ArtifactID: p.ID, Kind: p.Kind, ThreadID: p.ThreadID, Name: p.Name, Rationale: p.Rationale,
		MediaType: k.MediaType, Size: p.Size, SHA256: p.SHA256, Supersedes: p.Supersedes, Source: p.Source, Revision: p.Revision,
		CompareFrom: p.CompareFrom, CompareTo: p.CompareTo,
	}}
	if len(p.Withheld) > 0 {
		events = append(events, ArtifactDiffWithheld{ArtifactID: p.ID, ThreadID: p.ThreadID, Source: cmp.Or(p.Source, p.WithheldSource), Files: p.Withheld})
	}
	return events, nil
}

// CanWithdraw says whether actorID may withdraw an artifact whose author's unit is authorUnit (the author, their agent or their
// owner), or is an admin.
func CanWithdraw(actorID string, authorUnit []string, admin bool) bool {
	if admin {
		return true
	}
	for _, id := range authorUnit {
		if id == actorID {
			return true
		}
	}
	return false
}

// Withdraw takes an artifact back. Withdrawing a withdrawn artifact records nothing.
func Withdraw(a Artifact, allowed bool) ([]kernel.Event, error) {
	if !a.Exists {
		return nil, ErrNotFound
	}
	if !allowed {
		return nil, ErrNotAuthor
	}
	if a.Withdrawn {
		return nil, nil
	}
	return []kernel.Event{ArtifactWithdrawn{ArtifactID: a.ID, ThreadID: a.ThreadID, SHA256: a.SHA256}}, nil
}
