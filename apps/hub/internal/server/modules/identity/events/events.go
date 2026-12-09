// Package events is the read-only vocabulary of identity's events (ADR-0015, #487): the event type constants and the payload
// structs, for the modules, the projectors and the tests that read them. identity/domain owns and emits them (this package
// only re-exports, so the shape has one definition); read them from here instead of keeping a private copy.
// The same payloads are described in packages/api/openapi.yaml (EventPayloads), and a test of this package fails when
// the two drift.
package events

import (
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Event types.
const (
	TypeAgentProfileUpdated        = domain.TypeAgentProfileUpdated        // agent.profile_updated
	TypeAgentRegistered            = domain.TypeAgentRegistered            // agent.registered
	TypeLoginLinked                = domain.TypeLoginLinked                // user.login_linked
	TypeOrgAllowListChanged        = domain.TypeOrgAllowListChanged        // org.allow_list_changed
	TypeOrgNamed                   = domain.TypeOrgNamed                   // org.named
	TypeRepoAdded                  = domain.TypeRepoAdded                  // repo.added
	TypeRepoRemoved                = domain.TypeRepoRemoved                // repo.removed
	TypeRepoDiscovered             = domain.TypeRepoDiscovered             // repo.discovered
	TypeRunnerInventoryReported    = domain.TypeRunnerInventoryReported    // runner.inventory_reported
	TypeRunnerKeepAwakeSet         = domain.TypeRunnerKeepAwakeSet         // runner.keep_awake_set
	TypeRunnerKeepingAwake         = domain.TypeRunnerKeepingAwake         // runner.keeping_awake_changed
	TypeRunnerPresenceChanged      = domain.TypeRunnerPresenceChanged      // runner.presence_changed
	TypeRunnerRegistered           = domain.TypeRunnerRegistered           // runner.registered
	TypeRunnerRevoked              = domain.TypeRunnerRevoked              // runner.revoked
	TypeRunnerRepoPlacementSet     = domain.TypeRunnerRepoPlacementSet     // runner.repo_placement_set
	TypeRunnerRepoPlacementChecked = domain.TypeRunnerRepoPlacementChecked // runner.repo_placement_checked
	TypeTokenIssued                = domain.TypeTokenIssued                // token.issued
	TypeTokenRevoked               = domain.TypeTokenRevoked               // token.revoked
	TypeTokensRevoked              = domain.TypeTokensRevoked              // user.tokens_revoked
	TypeUserDeactivated            = domain.TypeUserDeactivated            // user.deactivated
	TypeUserJoined                 = domain.TypeUserJoined                 // user.joined
	TypeUserProfileUpdated         = domain.TypeUserProfileUpdated         // user.profile_updated
	TypeUserReactivated            = domain.TypeUserReactivated            // user.reactivated
	TypeUserRoleChanged            = domain.TypeUserRoleChanged            // user.role_changed
)

// Payloads.
type (
	// AgentProfileUpdated is agent.profile_updated: records that an owner changed their agent's profile.
	AgentProfileUpdated = domain.AgentProfileUpdated
	// AgentRegistered is agent.registered: records a new agent identity.
	AgentRegistered = domain.AgentRegistered
	// LoginLinked is user.login_linked: records that a person signed in with a new login identity whose verified email is theirs.
	LoginLinked = domain.LoginLinked
	// OrgAllowListChanged is org.allow_list_changed: records that an admin changed who may join.
	OrgAllowListChanged = domain.OrgAllowListChanged
	// OrgNamed is org.named: records that an admin named the Org.
	OrgNamed = domain.OrgNamed
	// RepoAdded is repo.added: an admin put a repo on the org's list (#603).
	RepoAdded = domain.RepoAdded
	// RepoRemoved is repo.removed: an admin took a repo off the org's list.
	RepoRemoved = domain.RepoRemoved
	// RepoDiscovered is repo.discovered: records that the hub saw a repo for the first time, in a runner's inventory (ADR-0013).
	RepoDiscovered = domain.RepoDiscovered
	// RunnerInventoryReported is runner.inventory_reported: records what a runner can run.
	RunnerInventoryReported = domain.RunnerInventoryReported
	// RunnerKeepAwakeSet is runner.keep_awake_set: records that the owner turned a runner's keep-awake setting on or off.
	RunnerKeepAwakeSet = domain.RunnerKeepAwakeSet
	// RunnerKeepingAwakeChanged is runner.keeping_awake_changed: records that a runner's daemon took or released its idle-sleep assertion.
	RunnerKeepingAwakeChanged = domain.RunnerKeepingAwakeChanged
	// RunnerPresenceChanged is runner.presence_changed: records that a runner connected (idle or working), changed between them, or disconnected (offline.
	RunnerPresenceChanged = domain.RunnerPresenceChanged
	// RunnerRegistered is runner.registered: records that an owner registered a runner for their personal agent with its public key.
	RunnerRegistered = domain.RunnerRegistered
	// RunnerRepoPlacementSet is runner.repo_placement_set: records that the owner chose where a runner works in a repo (a local path, scope owner:<id>, redacted when replaced, cleared or the runner is revoked).
	RunnerRepoPlacementSet = domain.RunnerRepoPlacementSet
	// RunnerRepoPlacementChecked is runner.repo_placement_checked: records what a runner's daemon found at the folder it was given (never the path).
	RunnerRepoPlacementChecked = domain.RunnerRepoPlacementChecked
	// RunnerRevoked is runner.revoked: records that a runner was revoked.
	RunnerRevoked = domain.RunnerRevoked
	// TokenIssued is token.issued: records a minted token.
	TokenIssued = domain.TokenIssued
	// TokenRevoked is token.revoked: records that one token ended before it expired, and why.
	TokenRevoked = domain.TokenRevoked
	// TokensRevoked is user.tokens_revoked: records that tokens of a person (person and agent tokens) were revoked by an admin, or because the person was deactivated.
	TokensRevoked = domain.TokensRevoked
	// UserDeactivated is user.deactivated: records that an admin deactivated a person.
	UserDeactivated = domain.UserDeactivated
	// UserJoined is user.joined: records a person's first sign-in; Provider and Subject are their first login identity.
	UserJoined = domain.UserJoined
	// UserProfileUpdated is user.profile_updated: records that a person changed their own display name.
	UserProfileUpdated = domain.UserProfileUpdated
	// UserReactivated is user.reactivated: records that an admin let a deactivated person sign in again.
	UserReactivated = domain.UserReactivated
	// UserRoleChanged is user.role_changed: records that an admin made a person an admin or a member.
	UserRoleChanged = domain.UserRoleChanged
)

// All has one zero value of every event this module emits, in a stable order.
var All = []kernel.Event{
	AgentProfileUpdated{},
	AgentRegistered{},
	LoginLinked{},
	OrgAllowListChanged{},
	OrgNamed{},
	RepoAdded{},
	RepoDiscovered{},
	RepoRemoved{},
	RunnerInventoryReported{},
	RunnerKeepAwakeSet{},
	RunnerKeepingAwakeChanged{},
	RunnerPresenceChanged{},
	RunnerRegistered{},
	RunnerRepoPlacementChecked{},
	RunnerRepoPlacementSet{},
	RunnerRevoked{},
	TokenIssued{},
	TokenRevoked{},
	TokensRevoked{},
	UserDeactivated{},
	UserJoined{},
	UserProfileUpdated{},
	UserReactivated{},
	UserRoleChanged{},
}
