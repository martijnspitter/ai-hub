package app

import "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/store"

// The read models this module's use cases return. httpapi names them here and never imports store (ADR-0015); they are
// the stored rows as they are, so no conversion sits between the query and the handler.
type (
	// User is a person.
	User = store.User
	// Agent is an agent identity.
	Agent = store.Agent
	// APIToken is a bearer token's row (never its secret).
	APIToken = store.ApiToken
)
