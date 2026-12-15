// Package domain holds the rules of connections (ADR-0037, #423): a connector set up with credentials. Pure: no IO.
//
// A connection's secrets (the GitHub App's private key and webhook secret) are never part of an event or of this
// package: they are stored encrypted beside the read model by the app layer (ADR-0037 decision 8).
package domain

import (
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Event types.
const (
	TypeConnectionCreated = "connection.created"
	TypeConnectionRevoked = "connection.revoked"
	TypeEventReceived     = "connection.event_received"
)

// Connector kinds.
const (
	KindGitHub = "github"
	KindLinear = "linear"
)

// Statuses of a connection.
const (
	StatusActive  = "active"
	StatusRevoked = "revoked"
)

// ConnectionCreated records that an admin set up a connection. The event's actor is who did. It holds no secret: the
// App's id and the installation's id are identifiers, not credentials.
type ConnectionCreated struct {
	ConnectionID   string `json:"connection_id"`
	Kind           string `json:"kind"`
	AppID          int64  `json:"app_id"`
	InstallationID int64  `json:"installation_id"`
	// Workspace and Teams are a Linear connection's: the workspace's url key (linear.app/<workspace>) and the keys of the
	// teams the API key can read, which the hub links issues of. Empty for GitHub.
	Workspace string   `json:"workspace,omitempty"`
	Teams     []string `json:"teams,omitempty"`
}

// EventType implements kernel.Event.
func (ConnectionCreated) EventType() string { return TypeConnectionCreated }

// ConnectionRevoked records that an admin revoked a connection; its stored secrets are erased with it. The event's
// actor is who did.
type ConnectionRevoked struct {
	ConnectionID string `json:"connection_id"`
	Kind         string `json:"kind"`
}

// EventType implements kernel.Event.
func (ConnectionRevoked) EventType() string { return TypeConnectionRevoked }

// EventReceived is the one inbound path of a connector (ADR-0037 decision 16): a verified delivery of an outside system,
// trimmed to what the hub's read model of linked items needs (#424). Every text passed the secret guard: one that held a
// secret is empty here and its field is named in Withheld. The event's actor is the hub itself.
type EventReceived struct {
	ConnectionID string   `json:"connection_id"`
	Source       string   `json:"source"`      // the connector kind: "github" or "linear"
	DeliveryID   string   `json:"delivery_id"` // the provider's id of the delivery, processed once
	Event        string   `json:"event"`       // the provider's event type: "pull_request" or "issues"; Linear's "Issue" or "Comment"
	Action       string   `json:"action"`      // opened, closed, synchronize, edited, …
	Repository   string   `json:"repository"`  // owner/name; a Linear issue's team key
	Number       int64    `json:"number"`
	Title        string   `json:"title"`
	State        string   `json:"state"` // open or closed
	Merged       bool     `json:"merged"`
	Draft        bool     `json:"draft"`
	URL          string   `json:"url"`
	HeadBranch   string   `json:"head_branch"` // pull requests only
	BaseBranch   string   `json:"base_branch"` // pull requests only
	Author       string   `json:"author"`      // login of who opened it
	Sender       string   `json:"sender"`      // login of who caused this delivery
	Labels       []string `json:"labels"`
	Reviewers    []string `json:"reviewers,omitempty"` // logins asked to review (pull requests only)
	UpdatedAt    string   `json:"updated_at"`
	Withheld     []string `json:"withheld"`          // fields left empty because they held a secret ("withheld: secret detected")
	Fetched      bool     `json:"fetched,omitempty"` // the hub fetched this state itself (reconciliation, ADR-0037 decision 12); no delivery

	// A pull request's head commit, and the checks of a commit (#424): a pull_request holds HeadSHA; check_suite and check_run
	// deliveries hold the one check they tell of, a fetch's "checks" all the checks of the commit it saw (Number is the pull request).
	HeadSHA string  `json:"head_sha,omitempty"`
	Checks  []Check `json:"checks,omitempty"`

	// An issue's workflow status ("In progress") and its type: Linear's state type (#425), GitHub's status category (#761;
	// empty in a repo without statuses). Linear's: an issue's assignee and priority; its id; a comment's id, author and text
	// (in full, secret-guarded).
	Status        string `json:"status,omitempty"`
	StateType     string `json:"state_type,omitempty"`
	Assignee      string `json:"assignee,omitempty"`
	Priority      string `json:"priority,omitempty"`
	IssueID       string `json:"issue_id,omitempty"`
	CommentID     string `json:"comment_id,omitempty"`
	CommentAuthor string `json:"comment_author,omitempty"`
	CommentBody   string `json:"comment_body,omitempty"`
}

// EventType implements kernel.Event.
func (EventReceived) EventType() string { return TypeEventReceived }

// Connection is what deciding about a connection needs to know.
type Connection struct {
	Exists bool
	ID     string
	Kind   string
	Status string
}

// Active reports whether the connection exists and isn't revoked.
func (c Connection) Active() bool { return c.Exists && c.Status == StatusActive }

// Errors.
var (
	ErrInvalidKind = kernel.Invalid("invalid_connection_kind", "no connector of that kind",
		"Connectors: github, linear.")
	ErrInvalidApp = kernel.Invalid("invalid_github_app", "the GitHub App id and the installation id are positive numbers",
		"Find the App id on the App's settings page and the installation id in the URL of the installation (github.com/organizations/<org>/settings/installations/<id>).")
	ErrConnectionExists = kernel.Conflict("connection_exists", "this hub already has a connection of that kind",
		"There is one connection per service. Revoke it first (hub admin connections revoke <id>), then set up the new one.")
	ErrConnectionNotFound = kernel.NotFound("connection_not_found", "no such connection",
		"List them with hub admin connections list.")
	ErrDeliveryReplayed = kernel.Conflict("delivery_replayed", "this delivery was received already",
		"Nothing to do: each delivery is processed once. A new event has a new delivery id.")
	ErrInvalidLinear = kernel.Invalid("invalid_linear_connection", "a Linear connection needs an API key and a webhook secret",
		"Create a read-only API key in Linear (Settings → Account → Security & access) and the webhook with its signing secret (deploy/README.md).")
)

// Create sets up a connection when the hub has no active one of that kind.
func Create(id, kind string, appID, installationID int64, kindIsActive bool) ([]kernel.Event, error) {
	if kind != KindGitHub {
		return nil, ErrInvalidKind
	}
	if appID <= 0 || installationID <= 0 {
		return nil, ErrInvalidApp
	}
	if kindIsActive {
		return nil, ErrConnectionExists
	}
	return []kernel.Event{ConnectionCreated{ConnectionID: id, Kind: kind, AppID: appID, InstallationID: installationID}}, nil
}

// CreateLinear sets up the Linear connection when the hub has no active one: workspace and teams are what Linear said the API
// key reads, checked by the app before.
func CreateLinear(id, workspace string, teams []string, kindIsActive bool) ([]kernel.Event, error) {
	if workspace == "" || len(teams) == 0 {
		return nil, ErrInvalidLinear
	}
	if kindIsActive {
		return nil, ErrConnectionExists
	}
	return []kernel.Event{ConnectionCreated{ConnectionID: id, Kind: KindLinear, Workspace: workspace, Teams: teams}}, nil
}

// Revoke ends a connection. Revoking a revoked one records nothing.
func Revoke(c Connection) ([]kernel.Event, error) {
	if !c.Exists {
		return nil, ErrConnectionNotFound
	}
	if c.Status == StatusRevoked {
		return nil, nil
	}
	return []kernel.Event{ConnectionRevoked{ConnectionID: c.ID, Kind: c.Kind}}, nil
}

// Receive records a verified delivery for an active connection; seen says the delivery id was received before.
func Receive(c Connection, e EventReceived, seen bool) ([]kernel.Event, error) {
	if !c.Active() {
		return nil, ErrConnectionNotFound
	}
	if seen {
		return nil, ErrDeliveryReplayed
	}
	e.ConnectionID, e.Source = c.ID, c.Kind
	return []kernel.Event{e}, nil
}

// ErrInvalidPayload is a delivery whose body isn't what its event type says (after its signature was verified).
var ErrInvalidPayload = kernel.Invalid("invalid_webhook_payload", "the delivery's body is not a pull request or issue event",
	"Check that the GitHub App sends the pull_request and issues events as JSON (content type application/json).")
